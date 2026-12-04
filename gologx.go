// Package gologx es el logging de consola y archivo con las reglas de los proyectos de Luis Oyanader:
//
//   - Archivo de depuración a nivel DEBUG, en modo append, con limpieza por días.
//   - Consola a nivel INFO (avisos en amarillo, errores en rojo) y una copia en disco de lo mismo, sin colores y con el mismo formato.
//   - Cada línea de log lleva sello «AAAA-MM-DD HH:MM:SS,mmm [NIVEL]».
//   - Los avisos y errores llevan un código estable al inicio del mensaje y se agrupan en un resumen final.
//   - Tablas y secciones con una línea en blanco antes y después, sin duplicarlas; los avisos repetidos por fila van en una tabla.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package gologx

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/loc1263/gologx/ui"
)

// Niveles de log, de menor a mayor gravedad.
const (
	Debug   = 10
	Info    = 20
	Warning = 30
	Error   = 40
)

var levelNames = map[int]string{Debug: "DEBUG", Info: "INFO", Warning: "WARN", Error: "ERROR"}

const (
	defaultCode   = `[A-Z][A-Z0-9]*-[A-Z]{3}-\d{3}`
	defaultPrefix = "GOLOGX"
	noCode        = "sin código"
)

// Entry describe un código del catálogo: el título que sale en el resumen y qué hacer cuando aparece.
type Entry struct {
	Title  string
	Action string
}

// Options configura la librería. Los campos vacíos toman su valor por defecto.
type Options struct {
	// Dir es la carpeta de los archivos de log; DebugFile y ConsoleFile son sus nombres (vacío = ese log no se escribe).
	Dir         string
	DebugFile   string
	ConsoleFile string
	// KeepDays es cuántos días se conservan en cada archivo; 0 desactiva la limpieza.
	KeepDays int
	// Code es la expresión (sin anclas ni grupos) de los códigos de aviso, p. ej. `TOP-[A-Z]{3}-\d{3}`.
	Code string
	// Catalog trae el título y la acción de cada código para el resumen final.
	Catalog map[string]Entry
	// EnvPrefix da el nombre a las variables que pasan el resumen de un proceso hijo al padre: <PREFIJO>_SUMMARY_FILE y <PREFIJO>_STEP.
	EnvPrefix string
}

var (
	mu         sync.Mutex
	file       io.WriteCloser
	logfile    string
	consoleOut io.Writer = os.Stderr
	consoleMin           = Info
	summary              = map[string]*SummaryItem{}
	catalog    map[string]Entry
	envPrefix  = defaultPrefix

	codePattern = regexp.MustCompile(`^(` + defaultCode + `): `)
	codeToken   = regexp.MustCompile(defaultCode)
	prefix      = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d{3}) \[(\w+)\]`)
	prefixDate  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} `)
	prefixText  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2},\d{3} \[\w+\] `)
)

// SummaryItem es una fila del resumen: un código con su cantidad, su peor nivel y un ejemplo.
type SummaryItem struct {
	Code   string   `json:"code"`
	Count  int      `json:"count"`
	Level  int      `json:"level"`
	Sample string   `json:"sample"`
	Step   string   `json:"step,omitempty"`
	Steps  []string `json:"steps,omitempty"`
}

// SummaryFileEnv y StepEnv son las variables de entorno con que un proceso padre recibe el resumen de sus hijos.
func SummaryFileEnv() string { return envPrefix + "_SUMMARY_FILE" }
func StepEnv() string        { return envPrefix + "_STEP" }

// Heading pinta un título en verde si el stream (stderr si es nil) es una terminal con colores.
func Heading(text string, stream *os.File) string {
	if stream == nil {
		stream = os.Stderr
	}
	return ui.Paint(stream, ui.Green, text)
}

// Paint pinta un mensaje de aviso (amarillo) o de error (rojo) según su nivel; los demás quedan sin color.
func Paint(text string, level int) string {
	switch {
	case level >= Error:
		return ui.Paint(os.Stderr, ui.Red, text)
	case level >= Warning:
		return ui.Paint(os.Stderr, ui.Yellow, text)
	}
	return text
}

// Configure fija el patrón de códigos, el catálogo y el prefijo de variables sin abrir archivos.
func Configure(o Options) error {
	mu.Lock()
	defer mu.Unlock()
	code := o.Code
	if code == "" {
		code = defaultCode
	}
	pat, err := regexp.Compile(`^(` + code + `): `)
	if err != nil {
		return fmt.Errorf("gologx: patrón de código inválido: %w", err)
	}
	codePattern, codeToken = pat, regexp.MustCompile(code)
	catalog = o.Catalog
	envPrefix = defaultPrefix
	if o.EnvPrefix != "" {
		envPrefix = o.EnvPrefix
	}
	return nil
}

// Open aplica Configure y abre los archivos de log: descarta antes lo que supere KeepDays y agrega al final de cada uno.
func Open(o Options) error {
	if err := Configure(o); err != nil {
		return err
	}
	if o.DebugFile != "" {
		if err := openDebug(o.DebugFile, o.Dir, o.KeepDays); err != nil {
			return err
		}
	}
	if o.ConsoleFile != "" {
		return openConsole(o.ConsoleFile, o.Dir, o.KeepDays)
	}
	return nil
}

func openDebug(name, dir string, keepDays int) error {
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		file.Close()
		file = nil
	}
	summary = map[string]*SummaryItem{}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	logfile = filepath.Join(dir, name)
	if keepDays > 0 {
		if err := pruneOld(logfile, time.Now().AddDate(0, 0, -keepDays)); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(logfile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	file = &bufferedFile{bw: bufio.NewWriterSize(f, 64<<10), f: f}
	return nil
}

// pruneOld reescribe el log sin las entradas anteriores a cutoff. Las líneas sin sello (continuaciones) siguen a su entrada.
// El archivo crece en orden cronológico: si su primera línea ya es reciente no hay nada que borrar.
func pruneOld(path string, cutoff time.Time) error {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	day := cutoff.Format("2006-01-02")
	lines := strings.SplitAfter(string(raw), "\n")
	if !prefixDate.MatchString(lines[0]) || lines[0][:10] >= day {
		return nil
	}
	var kept strings.Builder
	drop := true
	for _, l := range lines {
		if prefixDate.MatchString(l) {
			drop = l[:10] < day
		}
		if !drop {
			kept.WriteString(l)
		}
	}
	return os.WriteFile(path, []byte(kept.String()), 0o644)
}

type bufferedFile struct {
	bw *bufio.Writer
	f  *os.File
}

func (b *bufferedFile) Write(p []byte) (int, error) { return b.bw.Write(p) }
func (b *bufferedFile) Flush() error                { return b.bw.Flush() }
func (b *bufferedFile) Close() error {
	err := b.bw.Flush()
	if cerr := b.f.Close(); err == nil {
		err = cerr
	}
	return err
}

type flusher interface{ Flush() error }

// Close vuelca y cierra los archivos de log.
func Close() {
	closeConsole()
	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		file.Close()
		file = nil
	}
}

// SetConsole redirige la salida de consola y fija el nivel mínimo (lo usan las pruebas para capturar mensajes; w nil vuelve a stderr).
func SetConsole(w io.Writer, min int) {
	mu.Lock()
	defer mu.Unlock()
	if w == nil {
		w = os.Stderr
	}
	consoleOut, consoleMin = w, min
}

func stamp(t time.Time) string {
	return t.Format("2006-01-02 15:04:05") + fmt.Sprintf(",%03d", t.Nanosecond()/1e6)
}

func logf(level int, format string, args ...any) {
	if level < Warning {
		mu.Lock()
		quiet := file == nil && level < consoleMin
		mu.Unlock()
		if quiet {
			return
		}
	}
	msg := format
	if len(args) > 0 {
		msg = fmt.Sprintf(format, args...)
	}
	line := fmt.Sprintf("%s [%s] %s", stamp(time.Now()), levelNames[level], msg)

	mu.Lock()
	defer mu.Unlock()
	if file != nil {
		fmt.Fprintln(file, line)
		if f, ok := file.(flusher); ok && level >= Warning {
			f.Flush()
		}
	}
	if level >= consoleMin {
		fmt.Fprintln(Tee(consoleOut), formatConsole(line, level))
	}
	if level >= Warning {
		code := noCode
		if m := codePattern.FindStringSubmatch(msg); m != nil {
			code = m[1]
		}
		item, ok := summary[code]
		if !ok {
			item = &SummaryItem{Code: code, Level: Warning, Sample: strings.SplitN(msg, "\n", 2)[0]}
			summary[code] = item
		}
		item.Count++
		item.Level = max(item.Level, level)
	}
}

// alignWrap parte la línea al ancho de la consola y sangra las continuaciones bajo el inicio del mensaje de la primera.
func alignWrap(line string) []string {
	head := prefixText.FindString(line)
	if head == "" {
		return ui.WrapDefault(line)
	}
	indent := strings.Repeat(" ", len(head))
	var out []string
	for i, seg := range strings.Split(line, "\n") {
		if i > 0 {
			seg = indent + seg
		}
		out = append(out, ui.Wrap(seg, ui.MaxWidth, &indent)...)
	}
	return out
}

func formatConsole(line string, level int) string {
	lines := alignWrap(line)
	if consoleOut != io.Writer(os.Stderr) || !ui.Enabled(os.Stderr) {
		return strings.Join(lines, "\n")
	}
	if level >= Warning {
		for i := range lines {
			lines[i] = Paint(lines[i], level)
		}
		return strings.Join(lines, "\n")
	}
	lines[0] = prefix.ReplaceAllStringFunc(lines[0], func(m string) string {
		p := prefix.FindStringSubmatch(m)
		return ui.Style(true, ui.Dim, p[1]) + " [" + ui.Style(true, ui.Cyan, p[2]) + "]"
	})
	for i := range lines {
		lines[i] = codeToken.ReplaceAllStringFunc(lines[i], func(s string) string { return ui.Style(true, ui.Bold, s) })
	}
	return strings.Join(lines, "\n")
}

// Debugf escribe una línea DEBUG: solo va al archivo de depuración.
func Debugf(format string, args ...any) { logf(Debug, format, args...) }

// Infof escribe una línea INFO: va a la consola, al log de consola y al archivo de depuración.
func Infof(format string, args ...any) { logf(Info, format, args...) }

// Warnf escribe un aviso (WARN, en amarillo) y lo cuenta en el resumen final según su código.
func Warnf(format string, args ...any) { logf(Warning, format, args...) }

// Errorf escribe un error (ERROR, en rojo) y lo cuenta en el resumen final según su código.
func Errorf(format string, args ...any) { logf(Error, format, args...) }
