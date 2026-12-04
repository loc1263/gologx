# gologx

[![CI](https://github.com/loc1263/gologx/actions/workflows/ci.yml/badge.svg)](https://github.com/loc1263/gologx/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/loc1263/gologx.svg)](https://pkg.go.dev/github.com/loc1263/gologx)
[![Licencia: MIT](https://img.shields.io/badge/licencia-MIT-blue.svg)](LICENSE)

Logging de consola y archivo con las reglas de los proyectos de Luis Oyanader, extraído de `sp500-momentum-top-n-golang`.
Módulo: `github.com/loc1263/gologx` (mismo estilo que `gohoo`). Requiere Go 1.26 o superior.

```
go get github.com/loc1263/gologx@latest
```

## Reglas

1. **Dos logs en disco, ambos en modo append y con limpieza por días** (`KeepDays`, 7 por defecto en los proyectos):
   - `DebugFile`: nivel DEBUG (todo el detalle). Los avisos y errores se vuelcan al disco al instante.
   - `ConsoleFile`: copia exacta de lo que sale por consola, sin colores y con el mismo formato.
2. **Formato de cada línea de log**: `AAAA-MM-DD HH:MM:SS,mmm [NIVEL] mensaje`. Niveles: `DEBUG`, `INFO`, `WARN`, `ERROR`.
   Un mensaje de varias líneas o muy largo continúa sangrado bajo el inicio del mensaje.
3. **Consola a nivel INFO**: los avisos salen en amarillo y los errores en rojo. Sin terminal (o con `NO_COLOR`) no hay colores.
4. **Encabezado de corrida** en el log de consola: `... [INFO] Comando: <programa> <argumentos>`. De esa línea sale la limpieza por días.
5. **Códigos de aviso**: todo aviso y error empieza con un código estable (`TOP-BKT-003: ...`). Al terminar, un resumen agrupa
   por código con la cantidad, la descripción del catálogo, un ejemplo y qué hacer.
6. **Líneas en blanco entre bloques**: toda tabla y toda sección llevan una línea en blanco antes y después, sin duplicarlas y sin
   dejar la corrida terminada en blanco (`StartBlock` / `EndBlock`).
7. **Un aviso por tabla, no una línea por fila**: cuando un aviso se repetiría por cada símbolo, gestor, etc., se junta en un solo
   `WarnTable` con la tabla debajo. El resumen cuenta ese aviso una vez.
8. **Los resultados también son tablas**: nada de líneas de texto con columnas a mano; se usa `Table`.
9. **Resumen de procesos hijos**: un pipeline que lanza otros programas los deja escribir su resumen en un archivo
   (`<PREFIJO>_SUMMARY_FILE`) y el padre lo une con `MergeSummaries` para imprimir un solo resumen.

## Uso

```go
func main() { os.Exit(gologx.RunCLI(run)) }

func run() error {
	err := gologx.Open(gologx.Options{
		Dir:         "log",
		DebugFile:   "app.log",
		ConsoleFile: "app_console.log",
		KeepDays:    7,
		Code:        `APP-[A-Z]{3}-\d{3}`, // patrón de los códigos de aviso
		Catalog: map[string]gologx.Entry{
			"APP-DAT-001": {Title: "Dato a revisar", Action: "Revisa el origen del dato."},
		},
		EnvPrefix: "APP",
	})
	if err != nil {
		return err
	}
	gologx.Infof("Cargando datos...")
	gologx.WarnTable([]string{"Símbolo", "Motivo"}, rows, "APP-DAT-001: %d empresas sin capitalización", len(rows))
	gologx.StartBlock()                       // línea en blanco antes de la tabla, si hace falta
	gologx.Table([]string{"Sección", "Filas"}, rows2, 1) // el 1 es la primera columna alineada a la derecha
	return nil
}
```

`examples/demo` corre este ejemplo completo: `cd examples/demo && go run .`.

## API

| Función | Qué hace |
|---|---|
| `Open(Options)` / `Configure(Options)` | Abre los logs / solo fija patrón de códigos, catálogo y prefijo |
| `Debugf` `Infof` `Warnf` `Errorf` | Escriben una línea de log |
| `WarnTable(headers, rows, formato, args...)` | Un aviso con una tabla debajo |
| `RunCLI(main)` | Corre `main`, registra error o pánico, imprime el resumen y cierra los logs |
| `Println` `Line` `Linef` `Banner` `Table` | Salida de resultados (pasa por `Tee`, queda en el log de consola) |
| `StartBlock` `EndBlock` | Línea en blanco perezosa antes / después de un bloque |
| `Tee(w)` / `Eprintln` | Escribir en `w` (o stderr) y en el log de consola |
| `FormatSummary` `PrintSummary` `MergeSummaries` | Resumen final y traspaso de hijos a padre |
| `SummaryFileEnv()` `StepEnv()` | Variables de entorno para los procesos hijos |
| `SetConsole(w, nivel)` | Redirige la consola (pruebas) |

El paquete `ui` (público) trae lo de terminal: colores sobre pterm, `Table`, `Section`, `Wrap`, `PadLeft`/`PadRight`.

## Migrar un proyecto

1. `go get github.com/loc1263/gologx` y cambiar `logx.Infof(...)` por `gologx.Infof(...)`.
2. Pasar el patrón de códigos y el catálogo del proyecto en `Options` (`Code`, `Catalog`).
3. Reemplazar `logx.Setup` y `logx.SetupConsole` por un único `gologx.Open`.
4. Las salidas de resultados (`console.Table`, `console.Banner`, `console.Line`) pasan a `gologx.Table`, `gologx.Banner`, `gologx.Line`.
   Lo específico del proyecto (por ejemplo el resumen de etapas del Panel) queda en el proyecto y escribe con `gologx.Line` y `gologx.Table`.
5. Si hay un pipeline, el padre abre solo el log de consola (`ConsoleFile`) y pasa `SummaryFileEnv()` y `StepEnv()` a sus hijos.

## Licencia

[MIT](LICENSE) © 2026 Luis Oyanader C

## Desarrollo

```
go vet ./... && go test ./...
```
