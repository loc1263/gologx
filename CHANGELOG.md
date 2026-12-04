# Cambios

Formato basado en [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/); versiones según [SemVer](https://semver.org/lang/es/).

## [0.1.0] - 2026-12-04

### Agregado
- Log de depuración y log de consola en modo append, con limpieza por días.
- Formato `AAAA-MM-DD HH:MM:SS,mmm [NIVEL]` y niveles `DEBUG`, `INFO`, `WARN`, `ERROR`.
- Códigos de aviso configurables, catálogo y resumen final por código.
- `WarnTable`: un aviso con una tabla en lugar de una línea por fila.
- Líneas en blanco entre bloques sin duplicarlas (`StartBlock`, `EndBlock`).
- Salida de resultados (`Table`, `Banner`, `Line`) que queda también en el log de consola.
- Traspaso del resumen de procesos hijos a un padre (`MergeSummaries`).
- Paquete `ui` con estilos, tablas y ajuste de texto sobre pterm.
