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
