// Ejemplo de uso de gologx: logs, tabla, aviso con tabla y resumen final.
//
// Autor: Luis Oyanader C + Claude
// Fecha: 2026-12-04
package main

import (
	"os"

	"github.com/loc1263/gologx"
)

func main() {
	os.Exit(gologx.RunCLI(run))
}

func run() error {
	err := gologx.Open(gologx.Options{
		Dir:         "log",
		DebugFile:   "demo.log",
		ConsoleFile: "demo_console.log",
		KeepDays:    7,
		Code:        `DEM-[A-Z]{3}-\d{3}`,
		Catalog: map[string]gologx.Entry{
			"DEM-DAT-001": {Title: "Dato a revisar", Action: "Revisa el origen del dato y vuelve a correr."},
		},
		EnvPrefix: "DEMO",
	})
	if err != nil {
		return err
	}
	gologx.Infof("Cargando datos...")
	gologx.Debugf("detalle solo para el archivo de depuración")
	gologx.WarnTable([]string{"Símbolo", "Motivo"},
		[][]string{{"ARES", "sin_acciones"}, {"BRK.B", "sin_acciones"}, {"PCG", "inconsistente"}},
		"DEM-DAT-001: %d empresas sin capitalización", 3)
	gologx.StartBlock()
	gologx.Table([]string{"Sección", "Filas"}, [][]string{{"Acciones", "168"}, {"ETF", "295"}}, 1)
	gologx.Banner("OTRA SECCIÓN", 70)
	gologx.Line("Texto de la sección.")
	return nil
}
