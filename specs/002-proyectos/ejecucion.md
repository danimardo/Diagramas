# Ejecución · 002 Persistencia, proyectos e historial

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Rama `002-proyectos`, creada desde `001-infraestructura` (9c51a52).

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T001 | `go get golang.org/x/crypto@v0.62.0 github.com/zalando/go-keyring@v0.2.9` y `go mod verify` | Versiones de `docs/versiones.md`; todos los módulos verificados. Ya eran dependencias indirectas de Wails (v0.57.0 y v0.2.6). | x/term sube a v0.49.0 por arrastre. |
| 19-12-2026 | T002 | `go run tests/fixtures/proyectos/generar.go` | Proyecto `ventas/` en carpeta y seis paquetes: uno válido y los cinco hostiles de CA-097. Generador determinista. | La entrada excesiva usa la relación 100:1 de R-004 (10 MiB de ceros en 11 KB), no 256 MiB reales. |
| 19-12-2026 | T003, T037 (rojo) | `go test ./internal/storage` | FAIL: `undefined: MigracionesHistorial`; después, `file is not a database` y copia sobrante sin borrar. | Esquema 2 y recuperación de la copia sin implementar. |
| 19-12-2026 | T003, T004, T037 (verde) | ídem | ok. `historial.db` versión 2 desde cero y desde la 1, con restricciones de clase, origen, ámbito, estado y claves. Una copia `.antes-v<N>` se restaura si la base no llegó a migrar y se borra si ya migró. | El esquema 2 incluye ya las columnas de deshacer de T030 (`grupo`, `origen`, `ambito`, `huella_complemento`). La recuperación vive en `storage.Abrir` y protege también `preferencias.db`. |
| 19-12-2026 | T005 (rojo) | `go test ./internal/history` | FAIL: `undefined: Limites`, `Historial`, `Nuevo`. | Paquete sin implementar. |
| 19-12-2026 | T005, T010 (puntos) | ídem y `golangci-lint run ./internal/history` | ok; 0 incidencias. SHA-256 inmutable con detección de alteración, clases de punto, punto manual sin duplicar contenido, protegidos fuera de la purga con aviso `SoloProtegidos` (CA-009), eliminación expresa y liberación de contenidos huérfanos. | Interpretación por delegación: los borradores son protegidos, pero solo se conservan los 20 más recientes por documento (T034, R1-11), porque se crean cada 5 s. «previo-a-operacion» de `HistorialService.Restaurar` será la etiqueta de un punto, no una clase nueva. Falta el deshacer persistente (T010, T030). |
