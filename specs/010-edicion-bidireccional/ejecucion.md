# Ejecución · 010 Edición bidireccional

Registro de prueba primero (TST-002) y de las comprobaciones de la implementación. Base: rama `010-edicion` sobre `integracion` ef7f2d3. Sistema: Windows 11 Pro x64, Go 1.27.5.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T001 | `go test ./internal/editing/` | Rojo esperado | No compila: `undefined: Capacidad`, `Admitida`, `OperacionGrafica`. El paquete `internal/editing` aún no existe. |
| 20-12-2026 | T001, T002 | `go test -race ./internal/editing/` | Verde | Interfaz `Editor`, registro y `Validar`/`ComprobarMatriz`: 4 pruebas de contrato con un adaptador de prueba (éxito, operación desconocida o no admitida, matriz sin motivo). |
| 20-12-2026 | T003, T014 | `go test -race ./internal/editing/` (`TestRegistroConLosCuatroAdaptadores`, `TestMatricesMinimoComun`, `TestSecuenciasOperacionesPendientes`) | Verde | 19 casos con los cuatro adaptadores reales y el corpus `tests/corpus/edicion/`. Desviación: estas pruebas se escribieron después de los adaptadores, sin fila de rojo previa. Ubicación en `internal/editing/matrices_test.go` en lugar de `tests/integracion/` (fuera de la reserva de escritura). |
| 20-12-2026 | T004 | `go test ./internal/editing/` | Rojo esperado | No compila: `undefined: Documento`, `Solicitud`, `NuevoServicio`. |
| 20-12-2026 | T004, T005 (núcleo) | `go test -race ./internal/editing/` | Verde | 7 pruebas: sin efectos hasta aplicar, caducidad y recuperación, regeneración con diferencias y cancelación byte a byte, matriz y revisión, escena obsoleta (RF-ACL-075), solo complemento, reversión si falla el deshacer, tope de propuestas. |
| 20-12-2026 | T001–T005 | `golangci-lint run ./internal/editing/...` | 0 incidencias | Tras corregir formato y `maps.Copy`. |
