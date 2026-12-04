// Ejemplos ejecutables de la librería, visibles en pkg.go.dev.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package gologx_test

import (
	"os"

	"github.com/loc1263/gologx"
)

func ExampleTable() {
	gologx.Out = os.Stdout
	gologx.Table([]string{"Sección", "Filas"}, [][]string{{"Acciones", "168"}, {"ETF", "295"}}, 1)
	// Output:
	// Sección  │ Filas
	// ────────────────
	// Acciones │   168
	// ETF      │   295
}
