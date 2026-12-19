# Ejecución · 003 Contrato de renderizado

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Rama `003-renderizado`, creada desde `002-proyectos` (f37c821), porque 002 aún no está integrada.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T005, T006 (rojo) | `go vet ./internal/diagrams/...` | `undefined: SolicitudEscena`. | Pruebas de solicitud, identificadores, escena, diagnósticos y forma canónica. |
| 19-12-2026 | T007 (verde) | `go test -race ./internal/diagrams/...`, `golangci-lint run ./internal/diagrams/...` y `go test ./internal` (arquitectura) | ok; 0 incidencias. | Decidido por delegación: las revisiones de 002 empiezan en 0, así que «sin revisión» es `SinRevision` (-1). Una escena o un diagnóstico mal formados de un motor devuelven `REN-MOTOR-FALLO` con `motivo`; unas opciones fuera del contrato devuelven `REN-SOLICITUD-NO-VALIDA`, el único código nuevo. El tope de 25.000 cuenta elementos más relaciones. La forma canónica no escapa `<`, `>` ni `&`. |
