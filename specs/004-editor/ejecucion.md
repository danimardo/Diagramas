# Ejecución · 004 Editor de código

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Rama `004-editor`, creada desde `integracion` (0e846a5).

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T001, T002 | `npm view <paquete> version license` y `npm install --save-exact` en `frontend/` | Diez paquetes de CodeMirror 6 y Lezer, todos con licencia MIT (también las transitivas añadidas al lock: crelt, style-mod, w3c-keyname, @lezer/lr, @lezer/xml, @marijn/find-cluster-break). | Decidido por delegación (19-12-2026, D-004-1). Versiones en `docs/versiones.md`. Mermaid no publica gramáticas de CodeMirror: queda para T021. Vitest: los 5 fallos de `tests/watchers/exclusiones.test.ts` son de entorno (la copia vive en `.local/worktrees/`) y no cambian con esta tarea. |
| 19-12-2026 | T003 (rojo) | `go vet ./internal/languages/` | `no non-test Go files`: el paquete y sus símbolos (`Verificar`, `Registro`, `Fuente`…) no existen. | Prueba de contrato con un lenguaje de prueba: 13 incumplimientos y el registro con rechazo y recuperación. |
| 19-12-2026 | T004 (verde) | `go test -race ./internal/languages/`, `golangci-lint run ./internal/languages/...`, `go test ./internal` | ok; 0 incidencias. | `Verificar(l, fuente, diagnosticos)` es la comprobación de contrato que reutilizan 006 a 009. Códigos propios: `LEN-DUPLICADO`, `LEN-NO-VALIDO`, `LEN-CONTRATO-INCUMPLIDO` (con `motivo`). |
