# Ejecución · 001 Infraestructura

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0.

## Rojo previo

| Fecha | Tareas | Comando | Resultado | Motivo esperado |
|---|---|---|---|---|
| 19-12-2026 | T009, T010, T011, T012, T013 | `go test ./internal/...` | FAIL: `undefined: Migracion`, `Abrir`, `ErrIlegible`, `NuevoFijo`, `Nuevo`… en clock, instance, logging, storage y validation | Los paquetes aún no implementan el contrato que fijan las pruebas. |
| 19-12-2026 | T014 | `go test ./internal` | PASS | Prueba de frontera: pasa sin código porque `internal/` no importa Wails. Se comprobó que falla añadiendo temporalmente una importación de Wails. |
| 19-12-2026 | T014 (comprobación) | `go test -count=1 ./internal` con `internal/tmpprueba` importando Wails | FAIL: «internal/ depende de Wails» | Confirma que la prueba de frontera detecta la dependencia. El paquete temporal se borró. |
| 19-12-2026 | T020 | `go test ./internal/platform/windows` | FAIL: `undefined: AparienciaSistema`, `RutasDesde`, `IdiomaSistema` | Adaptador de Windows sin implementar. |
| 19-12-2026 | T032 | `go test ./internal/preferences` | FAIL: `undefined: ResolverIdioma`, `Abrir`… | Caso de uso sin implementar. |
| 19-12-2026 | T021, T035, T048 | `go test ./services` | FAIL: `undefined: Registrados`, `NuevoAplicacion`, `CambioPreferenciaDTO`… | Servicios sin implementar. |
