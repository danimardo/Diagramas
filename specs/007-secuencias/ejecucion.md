# Ejecución · 007 Secuencias

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5. Copia aislada `plaza3`, rama `007-secuencias`, base 75fd9a9.

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T004 | `go test ./internal/languages/sequence/` | FAIL: `undefined: Pos`, `Secuencia`, `SintaxisMermaid`, `ParticipanteActor`, `Paso`… | Rojo esperado: el modelo aún no existe. |
| 19-12-2026 | T004, T005 | `go test -race ./internal/languages/sequence/` | PASS | Verde: modelo con pasos ordenados, tipos, notas, fragmentos y activaciones reconstruidas (éxito, sobrantes ignoradas y abiertas al final). |
| 19-12-2026 | T010 (rojo) | `go test ./internal/languages/sequence/diagrams/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador de Diagrams sin escribir; casos del corpus `.seq` según R-007. |
| 19-12-2026 | T010 (verde) | `go test -race ./internal/languages/sequence/diagrams/` | PASS | Corpus `.seq`, palabra clave como participante, línea no reconocida con rango UTF-16 y recuperación, `end` suelto, bloque sin cerrar, tope de anidamiento. |
| 19-12-2026 | T008 (rojo) | `go test ./internal/languages/sequence/mermaid/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador Mermaid sin escribir. |
| 19-12-2026 | T009 (verde) | `go test -race ./internal/languages/sequence/mermaid/` | PASS | Corpus `.mmd` (tipos `@{type}`, flechas de mermaid 13, cajas, `rect`, numeración, título, comentarios), atajo `-` tras flecha (D875), errores y recuperación. |
| 19-12-2026 | T006 (rojo) | `go test ./internal/languages/sequence/plantuml/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador PlantUML y filtro sin escribir. |
| 19-12-2026 | T007 (verde) | `go test -race ./internal/languages/sequence/plantuml/` | PASS | Corpus `.puml` (8 tipos de participante, flechas, `++`/`--`, `return`, notas en bloque, `group`, `ref`, divisor, retardo, cajas, estilos y colores), 9 casos hostiles con un diagnóstico por directiva, prueba de importaciones sin `os`/`net`/`syscall`, clases y actividad rechazados con la fuente intacta. |
| 19-12-2026 | T006, T008, T010 (fuzzing) | `go test -run=^$ -fuzz=FuzzAnalizar -fuzztime=30s` en `diagrams`, `mermaid` y `plantuml` | FAIL en `mermaid`: rango que parte una runa con `"\u2005\x85"` | `Lineas` buscaba el texto recortado con `strings.Index`, que encuentra el byte `\x85` dentro de U+2005. |
| 19-12-2026 | T006, T008, T010 (fuzzing, tras corregir) | ídem, 30 s cada uno | PASS (diagrams 2,0 M ejecuciones; mermaid y plantuml sin fallos) | Recorte por funciones de espacio; el caso queda como regresión en `testdata/fuzz`. |
| 19-12-2026 | T005-T010 | `golangci-lint run ./internal/languages/sequence/...` | 0 issues | — |
