// Resumen de avisos y errores de una corrida: recuadro, tabla por código y, debajo, ejemplo y acción de cada código del catálogo.
// También el traspaso del resumen de un proceso hijo al padre (pipelines) y el envoltorio de main que lo imprime.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package gologx

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/loc1263/gologx/ui"
)

const summaryWidth = 78

func summaryTone(cell string) ui.Tone {
	switch strings.TrimSpace(cell) {
	case "ERROR":
		return ui.Red
	case "AVISO":
		return ui.Yellow
	}
	return ui.Plain
}

// FormatSummary arma las líneas del resumen: primero los errores y luego los avisos, cada grupo por código. Termina con dos líneas
// en blanco que separan esta corrida de la siguiente en el log de consola.
func FormatSummary(items []SummaryItem, logPath string) []string {
	var nErr, nWarn int
	for _, i := range items {
		if i.Level >= Error {
			nErr += i.Count
		} else {
			nWarn += i.Count
		}
	}
	ordered := append([]SummaryItem(nil), items...)
	sort.SliceStable(ordered, func(a, b int) bool {
		if ordered[a].Level != ordered[b].Level {
			return ordered[a].Level > ordered[b].Level
		}
		return ordered[a].Code < ordered[b].Code
	})

	mu.Lock()
	cat := catalog
	mu.Unlock()

	on := ui.Enabled(os.Stderr)
	var buf strings.Builder
	ui.Section(&buf, on, fmt.Sprintf("RESUMEN DE AVISOS Y ERRORES: %d errores, %d avisos", nErr, nWarn), summaryWidth)
	buf.WriteString("\n")
	const countHeader = "Veces"
	countW := len(countHeader)
	for _, i := range ordered {
		countW = max(countW, len(strconv.Itoa(i.Count)))
	}
	rows := make([][]string, len(ordered))
	for n, item := range ordered {
		kind := "AVISO"
		if item.Level >= Error {
			kind = "ERROR"
		}
		title := item.Sample
		if entry, known := cat[item.Code]; known {
			title = entry.Title
		}
		rows[n] = []string{kind, item.Code, ui.PadLeft(strconv.Itoa(item.Count), countW), title}
	}
	ui.Table(&buf, on, []string{"Tipo", "Código", ui.PadLeft(countHeader, countW), "Descripción"}, rows, 4, summaryTone)

	for _, item := range ordered {
		entry, known := cat[item.Code]
		if !known && len(item.Steps) == 0 {
			continue
		}
		head := ui.Style(on, ui.Bold, item.Code)
		if len(item.Steps) > 0 {
			head += "  [" + strings.Join(item.Steps, ", ") + "]"
		}
		buf.WriteString("\n" + head + "\n")
		if !known {
			continue
		}
		sample := item.Sample
		if len(sample) > len(item.Code)+2 {
			sample = sample[len(item.Code)+2:]
		}
		indent := strings.Repeat(" ", 4)
		deep := strings.Repeat(" ", 6)
		for _, l := range ui.Wrap("  ej.: "+sample, ui.MaxWidth, &indent) {
			buf.WriteString(l + "\n")
		}
		if entry.Action != "" {
			for _, l := range ui.Wrap("  qué hacer: "+entry.Action, ui.MaxWidth, &deep) {
				buf.WriteString(l + "\n")
			}
		}
	}
	if logPath == "" {
		logPath = "log/"
	}
	four := strings.Repeat(" ", 4)
	buf.WriteString("\n")
	for _, l := range ui.Wrap(fmt.Sprintf("Detalle: %s  (buscar por código, p. ej. grep %s)", logPath, ordered[0].Code), ui.MaxWidth, &four) {
		buf.WriteString(l + "\n")
	}
	return append(strings.Split(strings.TrimRight(buf.String(), "\n"), "\n"), "", "")
}

func summaryItems() []SummaryItem {
	mu.Lock()
	defer mu.Unlock()
	out := make([]SummaryItem, 0, len(summary))
	for _, i := range summary {
		out = append(out, *i)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Code < out[b].Code })
	return out
}

// PrintSummary imprime el resumen de la corrida. Si hay un proceso padre esperando (variable SummaryFileEnv), le deja los
// datos en su archivo en lugar de imprimirlos.
func PrintSummary() {
	items := summaryItems()
	if len(items) == 0 {
		return
	}
	if path := os.Getenv(SummaryFileEnv()); path != "" {
		f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err == nil {
			defer f.Close()
			step := os.Getenv(StepEnv())
			for _, i := range items {
				i.Step = step
				b, _ := json.Marshal(i)
				fmt.Fprintln(f, string(b))
			}
		}
		return
	}
	Eprintln("\n" + strings.Join(FormatSummary(items, logfile), "\n"))
}

// MergeSummaries junta los resúmenes que dejaron los procesos hijos en path, sumando por código y anotando los pasos.
func MergeSummaries(path string) []SummaryItem {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	merged := map[string]*SummaryItem{}
	var order []string
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var item SummaryItem
		if json.Unmarshal([]byte(line), &item) != nil {
			continue
		}
		out, ok := merged[item.Code]
		if !ok {
			c := item
			c.Count, c.Steps = 0, nil
			out = &c
			merged[item.Code] = out
			order = append(order, item.Code)
		}
		out.Count += item.Count
		out.Level = max(out.Level, item.Level)
		if item.Step != "" && !slices.Contains(out.Steps, item.Step) {
			out.Steps = append(out.Steps, item.Step)
		}
	}
	res := make([]SummaryItem, 0, len(order))
	for _, code := range order {
		m := *merged[code]
		m.Step = ""
		res = append(res, m)
	}
	return res
}

// RunCLI corre main, registra su error o su pánico, imprime el resumen y cierra los logs; devuelve el código de salida.
func RunCLI(main func() error) (code int) {
	defer func() {
		if r := recover(); r != nil {
			msg := fmt.Sprintf("%v", r)
			if file != nil {
				Errorf("panic: %s", msg)
			} else {
				Eprintln(Paint("panic: "+msg, Error))
			}
			code = 1
		}
		PrintSummary()
		Close()
	}()
	if err := main(); err != nil {
		if file != nil {
			Errorf("%s", err.Error())
		} else {
			Eprintln(Paint(err.Error(), Error))
		}
		return 1
	}
	return 0
}
