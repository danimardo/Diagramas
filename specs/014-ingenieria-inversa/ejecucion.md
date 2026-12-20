# Ejecución · 014 Ingeniería inversa

Registro de prueba primero (TST-002) y de evidencias. Copia `.local/worktrees/plaza4`, rama `014-ingenieria-inversa`, base 2bb6126 (`integracion`). Windows 11 Pro x64, Go 1.27.5.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T002 (rojo) | `go test ./internal/schema/diff/` | FAIL: `undefined: Elemento` | Motivo esperado: el motor de diferencias no existe. |
| 20-12-2026 | T002 (rojo de diseño) | `go test -race ./internal/schema/diff/` | FAIL: `falta el alta de la columna nota` | La prueba usaba una columna borrada con el mismo tipo, nulabilidad y posición que la nueva: el motor la propone, con razón, como renombrado. Se cambia el tipo de la columna borrada en la prueba. |
| 20-12-2026 | T002, T003 (verde) | `go test -race -count=1 ./internal/schema/diff/` y `golangci-lint run ./internal/schema/diff/...` | ok; 0 issues | Altas, cambios por propiedad y bajas por identificador; hijos de objetos nuevos o borrados sin repetir; orden determinista; renombrado de tabla con confianza (Jaccard) y de columna (propiedades idénticas); renombrado ambiguo pendiente con alternativas; estructuras distintas sin renombrado; partes no leídas por esquema, objeto o categoría sin bajas y con la referencia conservada; recuperación del acceso sin bajas ficticias; entradas sin modificar. |

## Decisiones por delegación

- **D-EJ-01 · Forma del motor de diferencias (T003).** `internal/schema/diff` compara instantáneas genéricas de elementos (objeto sin padre o parte con padre) con propiedades normalizadas como texto, para que 015 lo reutilice con su propio modelo. Los objetos se emparejan por identificador y las partes por tipo y nombre dentro de su objeto, así los hijos de una tabla renombrada se comparan con los nuevos. La posición no cuenta como cambio. Renombrados: objetos con índice de Jaccard de sus partes (tipo, nombre y tipo de dato) ≥ 0,5; partes solo con propiedades idénticas (confianza 0,8, o 1 con la misma posición). Dos candidatas a menos de 0,05 hacen el renombrado ambiguo: se presenta con sus alternativas y queda pendiente de confirmar (CA-059a). Un renombrado sustituye al par baja y alta.
