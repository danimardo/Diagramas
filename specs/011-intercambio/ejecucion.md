# Ejecución · 011 Intercambio y exportación

Registro de la prueba primero (TST-002), de los pilotos y de las comprobaciones. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Copia `plaza3`, rama `011-intercambio`, base 8e6d7b4.

## Pilotos y decisiones

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T001 | `DIAGRAMAS_PILOTO=1 go test -run TestPiloto -count=1 ./...` en `tests/piloto-pintor/` | PASS: 5 escenas del corpus y la escala de D-003-1 a PDF, SVG y PNG | Resultado en [research.md R-007](research.md). Comparación con el lienzo pendiente: 005 aún no tiene lienzo. |
| 20-12-2026 | T001 | `go list -deps` y lectura de `LICENSE*` en la caché de módulos | MIT en tdewolff/canvas; LGPL-2.1, GUST, Knuth y un módulo sin licencia en el grafo transitivo | Ver tabla de R-007. |
| 20-12-2026 | T002 | — | **Detenida, pendiente del promotor** | Decidido por delegación (20-12-2026): la regla delegada exige detenerse ante una licencia dudosa. No se añade a `go.mod`. T004 y T005 (pintor), T011, T014 y T027 esperan esa decisión. |
| 20-12-2026 | — | — | Fuentes copiadas a `internal/export/fuentes/` | Decidido por delegación (20-12-2026): las exportaciones Go no pueden incrustar archivos de `frontend/node_modules`; se copian los WOFF2 latinos con su OFL. Sirven a cualquier opción del pintor. |
| 20-12-2026 | T018 | — | Decidido por delegación | Sin marcas propias de MariaDB, la familia MySQL se detecta como MySQL (MariaDB se analiza igual según D-011-3); un empate de marcas devuelve los candidatos (`IMP-DIALECTO-AMBIGUO`). `DELIMITER` se avisa como directiva de cliente (`SQL-DIRECTIVA-CLIENTE`); `CREATE OR REPLACE` y `CREATE SEQUENCE` como construcción propia de MariaDB. |
| 20-12-2026 | T018, T030 | — | Parte JS pendiente | El análisis por sentencia con @dbml/core necesita una entrada nueva en `motores/js/entradas/`, fuera de la zona de esta copia. El divisor expone `Sentencia` con línea y clase para que el adaptador JS la analice. |

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T017 | `go test ./internal/interchange/sql/` | FAIL: `undefined: sql.Clase`, `sql.Division`, `sql.Dividir` | Rojo esperado: el divisor no existe. |
| 20-12-2026 | T017, T018 | `go test -race -count=1 ./internal/interchange/sql/` | PASS | Divisor y detección de dialecto (parte Go de T018). |
| 20-12-2026 | T017 | `go test -run '^$' -fuzz FuzzDividir -fuzztime=30s ./internal/interchange/sql/` | FAIL a los 13 s: `\v` daba una sentencia vacía | Hallazgo guardado en `testdata/fuzz/FuzzDividir/`; se tratan `\v`, `\f` y los espacios Unicode como espacio. |
| 20-12-2026 | T017 | mismo fuzzing, 30 s | PASS: 4,7 millones de ejecuciones | — |
| 20-12-2026 | T017, T018 | `golangci-lint run ./internal/interchange/...` | 0 issues | — |
