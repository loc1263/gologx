// Pruebas de la salida por consola: alineación de tablas, ajuste de ancho, banner y color de celdas.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04

package gologx

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/loc1263/gologx/ui"
)

func capture(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	Out = &buf
	t.Cleanup(func() { Out = os.Stdout })
	return &buf
}

func TestTableAlignsColumnsAndRightAlignsFromTheGivenOne(t *testing.T) {
	buf := capture(t)
	Table([]string{"Ticker", "Retorno"}, [][]string{{"AAPL", "+12.3%"}, {"MSFT", "-4.0%"}, {"BRK-B", "+100.0%"}}, 1)
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	want := []string{
		"Ticker │ Retorno",
		"────────────────",
		"AAPL   │  +12.3%",
		"MSFT   │   -4.0%",
		"BRK-B  │ +100.0%",
	}
	for i, w := range want {
		if lines[i] != w {
			t.Errorf("línea %d: %q, quiero %q", i, lines[i], w)
		}
	}
}

func TestTableShrinksWideColumnsToTheMaximumWidth(t *testing.T) {
	buf := capture(t)
	long := strings.Repeat("x", 200)
	Table([]string{"A", "B"}, [][]string{{"1", long}}, 1)
	for _, l := range strings.Split(strings.TrimRight(buf.String(), "\n"), "\n") {
		if utf8.RuneCountInString(l) > 130 {
			t.Fatalf("línea de %d caracteres", utf8.RuneCountInString(l))
		}
	}
	if !strings.Contains(buf.String(), "…") {
		t.Fatal("el texto recortado debe terminar en «…»")
	}
}

func TestBannerAndLineWrapLongText(t *testing.T) {
	buf := capture(t)
	Banner("TÍTULO", 10)
	Line(strings.Repeat("palabra ", 40))
	out := buf.String()
	if !strings.Contains(out, "==========\nTÍTULO\n==========") {
		t.Fatalf("marco: %q", out)
	}
	for _, l := range strings.Split(out, "\n") {
		if utf8.RuneCountInString(l) > 130 {
			t.Fatalf("línea sin partir: %d caracteres", utf8.RuneCountInString(l))
		}
	}
}

func TestCellToneColorsGainsAndLossesOnly(t *testing.T) {
	if got := SignedPercentTone("+1.0%"); got != ui.Green {
		t.Errorf("ganancia: %v", got)
	}
	if got := SignedPercentTone("-1.0%"); got != ui.Red {
		t.Errorf("pérdida: %v", got)
	}
	for _, plain := range []string{"+0.0%", "n/d", "AAPL", "12.5%"} {
		if got := SignedPercentTone(plain); got != ui.Plain {
			t.Errorf("%q no debía pintarse: %v", plain, got)
		}
	}
}
