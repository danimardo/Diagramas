# Ejecución · 011 Intercambio y exportación

Registro de la prueba primero (TST-002), de los pilotos y de las comprobaciones. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Copia `plaza3`, rama `011-intercambio`, base 8e6d7b4.

## Pilotos y decisiones

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T001 | `DIAGRAMAS_PILOTO=1 go test -run TestPiloto -count=1 ./...` en `tests/piloto-pintor/` | PASS: 5 escenas del corpus y la escala de D-003-1 a PDF, SVG y PNG | Resultado en [research.md R-007](research.md). Comparación con el lienzo pendiente: 005 aún no tiene lienzo. |
| 20-12-2026 | T001 | `go list -deps` y lectura de `LICENSE*` en la caché de módulos | MIT en tdewolff/canvas; LGPL-2.1, GUST, Knuth y un módulo sin licencia en el grafo transitivo | Ver tabla de R-007. |
| 20-12-2026 | T002 | — | **Detenida, pendiente del promotor** | Decidido por delegación (20-12-2026): la regla delegada exige detenerse ante una licencia dudosa. No se añade a `go.mod`. T004 y T005 (pintor), T011, T014 y T027 esperan esa decisión. |
| 20-12-2026 | — | — | Fuentes copiadas a `internal/export/fuentes/` | Decidido por delegación (20-12-2026): las exportaciones Go no pueden incrustar archivos de `frontend/node_modules`; se copian los WOFF2 latinos con su OFL. Sirven a cualquier opción del pintor. |

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
