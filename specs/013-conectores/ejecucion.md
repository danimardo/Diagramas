# Ejecución · 013 Conectores

Registro de prueba primero (TST-002) y de evidencias. Copia `.local/worktrees/plaza4`, rama `013-conectores`, base c049448. Windows 11 Pro x64, Go 1.27.5, Docker Desktop 28.4.0.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T001, T027 | `go get` de go-mssqldb v1.12.0, pgx v5.13.0, mysql v1.11.0 y odbc `v0.0.0-20261208063826-a1826c3cff41` | Añadidos | Licencias leídas en el `LICENSE` de cada módulo. `govulncheck` no está instalado: se ejecuta con `go run` tras usar los paquetes (fila posterior). |
| 20-12-2026 | T002 | Consulta de las páginas oficiales de ciclo de vida | Versiones fijadas en `docs/versiones.md` | Decidido por delegación (19-12-2026). |
| 20-12-2026 | T006 (rojo) | `go test ./internal/connectors/` | FAIL: `package diagramas/internal/connectors/contratotest is not in std` | Motivo esperado: aún no existen `Conector`, `Consultar` ni el paquete de contrato. |
| 20-12-2026 | T006, T007, T024 (verde) | `go test -race ./internal/connectors/...` | ok | Contrato con doble, política por clase, fallos sin texto, secreto borrable, único punto de ejecución, conjunto fijo frente a `contracts/consultas.md` y cadenas hostiles. |
| 20-12-2026 | T006 (mutante) | Archivo temporal con `db.ExecContext(ctx, "DROP TABLE x")` | FAIL en `TestUnicoPuntoDeEjecucion` con las dos infracciones | La prueba estática detecta la llamada y el literal. Archivo borrado. |
| 20-12-2026 | T004, T005 | Redacción de `contracts/consultas.md` versión 2 | Aprobado por delegación del promotor (19-12-2026); pendiente de revisión independiente | 21 consultas SQL y 5 funciones de catálogo ODBC. |
| 20-12-2026 | T002 | `go test ./internal/connectors/ -run Versiones` | ok | Escrita junto con la implementación: no se registró el rojo previo (incidencia de proceso). |
| 20-12-2026 | T009, T025 (rojo) | `go test ./internal/connectors/sqlite/` | FAIL: `undefined: Nuevo`, `undefined: abrir`, `undefined: CodigoNoSoloLectura` | Motivo esperado: el conector no existe. |
| 20-12-2026 | T009, T025 (verde) | `go test -race ./internal/connectors/...` y `golangci-lint run ./internal/connectors/...` | ok; 0 issues | Contrato en diario clásico y WAL con directorio idéntico (nombres, fechas y SHA-256); escrituras rechazadas por la sesión; diario en caliente y `-wal` vivo no se abren y se recuperan al cerrar el escritor; archivo ausente sin crearse, formato no válido, parámetros no válidos, tiempo agotado y filtro. |

## Decisiones por delegación

- **D-EJ-01 · Filtro de esquemas en Go.** Las consultas no llevan parámetros; el filtro y los topes (VAL-003: 5.000 objetos, 4.096 columnas por objeto y 250.000 elementos) se aplican al armar el catálogo. Así ningún motor recibe valores de la persona en el texto ni en los argumentos. Lo que supera un tope se anota como parte no leída con motivo `tope`.
- **D-EJ-02 · Opciones por lista blanca.** Solo `sslmode` (PostgreSQL), `encrypt` y `TrustServerCertificate` (SQL Server), `tls` (MySQL y MariaDB) y las equivalentes en ODBC. Se rechazan con `CON-PARAMETRO-PROHIBIDO` las claves de secreto (`PWD`, `Password`…), de sesión (`options`, `init_command`, `ApplicationIntent`, `default_transaction_read_only`…) y las que duplican campos propios (`Server`, `Database`, `UID`, `Driver`, `DSN`). Los valores no pueden contener `;`, `{`, `}`, `=` ni caracteres de control.
- **D-EJ-03 · SQLite sin escribir (T025, R2-22).** Se lee la cabecera: en diario clásico se abre con `mode=ro`; en WAL sin `-wal` se abre con `immutable=1` (no crea `-shm`); con un `-wal` presente o un `-journal` no vacío no se abre y se devuelve la clase `permisos` con el código `SQLITE-NO-SOLO-LECTURA` y el parámetro `auxiliar`. Siempre `query_only(1)` y transacción de lectura. Mensaje para la interfaz: «No se puede leer este archivo sin modificarlo: otra aplicación lo está usando o quedó una escritura pendiente. Ciérrela y vuelva a intentarlo.» Un archivo ausente es `conectividad` (se reintenta, por ejemplo en unidades de red) y nunca se crea; un archivo que no es SQLite es `controlador`.
- **D-EJ-04 · T023 documentado en research.md.** `plan.md` está fuera de la zona de escritura de este encargo: la garantía de solo lectura por motor queda en `research.md` (R-002) y en `contracts/consultas.md`.
