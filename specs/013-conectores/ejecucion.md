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

## Decisiones por delegación

- **D-EJ-01 · Filtro de esquemas en Go.** Las consultas no llevan parámetros; el filtro y los topes (VAL-003: 5.000 objetos, 4.096 columnas por objeto y 250.000 elementos) se aplican al armar el catálogo. Así ningún motor recibe valores de la persona en el texto ni en los argumentos. Lo que supera un tope se anota como parte no leída con motivo `tope`.
- **D-EJ-02 · Opciones por lista blanca.** Solo `sslmode` (PostgreSQL), `encrypt` y `TrustServerCertificate` (SQL Server), `tls` (MySQL y MariaDB) y las equivalentes en ODBC. Se rechazan con `CON-PARAMETRO-PROHIBIDO` las claves de secreto (`PWD`, `Password`…), de sesión (`options`, `init_command`, `ApplicationIntent`, `default_transaction_read_only`…) y las que duplican campos propios (`Server`, `Database`, `UID`, `Driver`, `DSN`). Los valores no pueden contener `;`, `{`, `}`, `=` ni caracteres de control.
