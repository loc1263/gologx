// Salida de resultados por terminal: líneas, secciones y tablas que pasan por Tee (así quedan también en el log de consola).
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package gologx

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/loc1263/gologx/ui"
)

// Out es la salida de resultados; las pruebas la reemplazan para capturarla.
var Out io.Writer = os.Stdout

var signedPercent = regexp.MustCompile(`^[+-]\d[\d,]*(\.\d+)?%$`)

func useColor() bool { return Out == io.Writer(os.Stdout) && ui.Enabled(os.Stdout) }

func out() io.Writer { return Tee(Out) }

// Println escribe una línea en Out y en el log de consola.
func Println(args ...any) { fmt.Fprintln(out(), args...) }

// Line escribe el texto partido al ancho de la consola.
func Line(text string) {
	for _, l := range ui.WrapDefault(text) {
		fmt.Fprintln(out(), l)
	}
}

// Linef es Line con formato.
func Linef(format string, args ...any) { Line(fmt.Sprintf(format, args...)) }

// Banner escribe un título entre dos líneas de signos igual, con una línea en blanco antes y después.
func Banner(text string, width int) {
	on := useColor()
	StartBlock()
	ui.Section(out(), on, text, width)
	EndBlock()
}

// SignedPercentTone colorea los porcentajes con signo: verde si suben y rojo si bajan.
func SignedPercentTone(cell string) ui.Tone {
	if signedPercent.MatchString(cell) {
		if v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSuffix(cell, "%"), ",", ""), 64); err == nil && v != 0 {
			if strings.HasPrefix(cell, "+") {
				return ui.Green
			}
			return ui.Red
		}
	}
	return ui.Plain
}

// Table dibuja una tabla seguida de una línea en blanco; las columnas desde rightFrom van alineadas a la derecha. Colorea los
// porcentajes con signo. Para pedir la línea en blanco antes de la tabla, llamar antes a StartBlock.
func Table(headers []string, rows [][]string, rightFrom int) {
	ui.Table(out(), useColor(), headers, rows, rightFrom, SignedPercentTone)
	EndBlock()
}
