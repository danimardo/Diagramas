# Ejecución · 012 CLI

Registro de la prueba primero (TST-002), de las comprobaciones, de las decisiones tomadas por delegación y de lo que queda abierto. Windows 11 x64, Go 1.27.5, Node 24. Copia aislada `.local/worktrees/plaza5`, rama `012-cli`, base `ed7f9d2` (`integracion-lote2`).

El motor de exportación de 011 (`internal/export`: pintor y consolidados) lo escribe otro agente. 012 define un puerto pequeño (`Exportador`, `internal/cli/exportador.go`) y lo prueba con un doble; las tareas que dependen del motor real quedan abiertas con lo que falta.

## Pruebas

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 21-12-2026 | T001, T021 | `go test ./cmd/diagramas-cli` | FAIL: «el binario diagramas-cli no existe o no usa internal/cli» | Rojo esperado: sin `main.go` el grafo de dependencias está vacío (sin la comprobación de existencia la prueba pasaba en vacío). |
| 21-12-2026 | T001, T021 | `go test ./cmd/diagramas-cli` | PASS | `go list -deps` (GOOS=windows) sin Wails, `services`, `internal/connectors`, `internal/credentials`, controladores ni `database/sql`. Prueba de control: `internal/projects` sí arrastra `database/sql`, de modo que la lista detecta lo prohibido. |
| 21-12-2026 | T002 | `go test ./internal/cli` | PASS | Las pruebas se escribieron antes que `opciones.go`, pero no se ejecutó una corrida roja separada (habría fallado por símbolos indefinidos). Cubre las cinco exclusiones de la tarea y otras 14 combinaciones inválidas, todas con código 2. |
| 21-12-2026 | T003 | `go test ./internal/cli` | FAIL: «diagramas-cli: sin implementar», código 2 | Rojo esperado para el despachador (`help`, `version`, errores a la salida de errores). |
| 21-12-2026 | T003 | `go test ./internal/cli ./cmd/...` | PASS | Ayuda generada de la tabla de órdenes; cada opción documentada existe en el analizador. |
