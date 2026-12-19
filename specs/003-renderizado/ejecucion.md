# Ejecución · 003 Contrato de renderizado

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Rama `003-renderizado`, creada desde `002-proyectos` (f37c821), porque 002 aún no está integrada.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T005, T006 (rojo) | `go vet ./internal/diagrams/...` | `undefined: SolicitudEscena`. | Pruebas de solicitud, identificadores, escena, diagnósticos y forma canónica. |
| 19-12-2026 | T007 (verde) | `go test -race ./internal/diagrams/...`, `golangci-lint run ./internal/diagrams/...` y `go test ./internal` (arquitectura) | ok; 0 incidencias. | Decidido por delegación: las revisiones de 002 empiezan en 0, así que «sin revisión» es `SinRevision` (-1). Una escena o un diagnóstico mal formados de un motor devuelven `REN-MOTOR-FALLO` con `motivo`; unas opciones fuera del contrato devuelven `REN-SOLICITUD-NO-VALIDA`, el único código nuevo. El tope de 25.000 cuenta elementos más relaciones. La forma canónica no escapa `<`, `>` ni `&`. |
| 19-12-2026 | T008, T009 (rojo) | `go vet ./internal/rendering` | `undefined: Planificador`. | Motor de prueba con retrasos, fallos, sintaxis, tope y temporales; vigencia con `testing/synctest`. |
| 19-12-2026 | T010 (verde) | `go test -race -count=3 ./internal/rendering`, lint y prueba de arquitectura | ok; 0 incidencias. Rechazo antes del motor; resultado tardío, duplicado o de revisión superada descartado como `cancelada`; cancelar borra la carpeta temporal de la operación; fallo del motor, escena fuera del contrato o error de sintaxis conservan la última válida como obsoleta; el tope da `REN-TOPE-SUPERADO` sin escena truncada. | Decidido por delegación: una solicitud de una revisión anterior a la vigente se rechaza con `REN-REVISION-DESCONOCIDA`; `escena:lista` solo avisa de resultados aplicados; se conservan los 256 últimos resultados. |
