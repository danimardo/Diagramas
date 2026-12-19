# Ejecución · 007 Secuencias

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5. Copia aislada `plaza3`, rama `007-secuencias`, base 75fd9a9.

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T004 | `go test ./internal/languages/sequence/` | FAIL: `undefined: Pos`, `Secuencia`, `SintaxisMermaid`, `ParticipanteActor`, `Paso`… | Rojo esperado: el modelo aún no existe. |
| 19-12-2026 | T004, T005 | `go test -race ./internal/languages/sequence/` | PASS | Verde: modelo con pasos ordenados, tipos, notas, fragmentos y activaciones reconstruidas (éxito, sobrantes ignoradas y abiertas al final). |
