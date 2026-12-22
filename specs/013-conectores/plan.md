# Plan de implementación · 013 Conectores

**Rama**: `013-conectores` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 4 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md), [consultas admitidas](contracts/consultas.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-017).

## Resumen

013 lee catálogos de bases de datos sin modificarlas nunca:
- **Controladores.** Go por motor, más ODBC.
- **Consultas.** Un conjunto fijo y revisado por motor, sin SQL de la persona.
- **Fallos.** Clasificados, con reintentos según su clase.
- **Credenciales.** Opcionales en el almacén del sistema.
- **Producción.** Autorización por proyecto y conexión, invalidada ante cambios sensibles.
- **Planificación.** Un planificador compartido con 014, con una consulta por conexión, agrupación segura y registro de actividad.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: go-mssqldb v1.12.0, pgx v5.13.0, go-sql-driver/mysql v1.11.0, alexbrainman/odbc y go-keyring v0.2.9, todas candidatas en [versiones](../../docs/versiones.md). El controlador SQLite de 002.

**Almacenamiento**: conexiones del proyecto sin secretos; biblioteca, autorizaciones y actividad en el almacén de 001.

**Pruebas**: bases locales desechables por motor; reloj simulado para reintentos; monitor de sentencias.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: adaptadores de infraestructura.

**Objetivos de rendimiento**: los tiempos de espera de D-013-1.

**Restricciones**: nunca SQL de la persona ni migraciones; CON-010 (sin cuentas propias).

**Escala y alcance**: 16 requisitos y UI-TEST-065 a UI-TEST-070.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Bases externas nunca modificadas; SQLite sin auxiliares. | Cumple |
| IV · Seguridad | Consultas fijas; secretos fuera del proyecto y de los registros; producción autorizada. | Cumple |
| V · Evidencia | Monitor de sentencias y secretos sembrados. | Cumple |

### Comprobación de solo lectura por motor (T023, R2-20)

La garantía de solo lectura se fijó con el piloto ([R-002](research.md)) y queda así. En todos los motores la barrera común es el conjunto fijo de consultas y el único punto de ejecución `connectors.Consultar`, comprobados por la prueba estática y por los monitores de sentencias de las pruebas con bases reales (etiqueta `bases`, `wails3 task test:bases`).

| Motor | Sesión de solo lectura | Prueba de rechazo de escrituras |
|---|---|---|
| PostgreSQL | `default_transaction_read_only=on` como parámetro de arranque, aplicado después de las opciones de la persona, y transacción `READ ONLY` | `internal/connectors/postgres`: la sesión rechaza `CREATE`, `INSERT`, `DELETE` y `SET` de vuelta a escritura (`25006`); los datos no cambian |
| MySQL y MariaDB | Transacción `READ ONLY` | `internal/connectors/mysql`: la transacción rechaza `DELETE` (`1792`); los datos no cambian |
| SQLite | `mode=ro` o `immutable=1`, `query_only(1)` y transacción de lectura; no abre con `-wal` vivo ni diario en caliente (D-EJ-03) | `internal/connectors/sqlite`: escrituras rechazadas y directorio idéntico (nombres, fechas y SHA-256) |
| SQL Server | Sin garantía de sesión: go-mssqldb v1.12.0 rechaza `ReadOnly` y `ApplicationIntent=ReadOnly` no protege bases normales (D-EJ-09) | Solo el conjunto fijo: monitor de Extended Events con un usuario `db_owner` |
| ODBC | `SQL_ATTR_ACCESS_MODE` de solo lectura, orientativo según la norma (D-EJ-10) | Solo funciones de catálogo ODBC; monitores de los controladores de SQL Server y MySQL sin escrituras |

En los motores sin garantía de sesión se recomienda un usuario de solo lectura (RF-121).

## Estructura

```text
internal/connectors/{sqlserver,postgres,mysql,sqlite,odbc}/   # Conector, consultas incrustadas y fallos
internal/connections/      # conexiones, categorías, autorizaciones y huella sensible
internal/scheduling/       # cola por conexión, reintentos y agrupación (compartido con 014)
internal/credentials/      # de 002
services/conexiones.go
frontend/src/features/conexiones/   # UI-SCR-026, UI-SCR-027 y panel Datos
```

## Entregas por orden

1. `Conector` de SQLite, con la prueba de solo lectura primero.
2. PostgreSQL, SQL Server, MySQL y MariaDB, y ODBC.
3. Clasificación de fallos.
4. Conexiones, categorías y autorización.
5. Planificador y reintentos.
6. Credenciales, actividad, interfaz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-009 y OBJ-011 → OUT-010 y OUT-012. ADR-004 y ADR-009. |
| Dueño del estado | Lecturas: `internal/scheduling`. Autorizaciones: el almacén local, por usuario del sistema. |
| Seguridad | Generador de migraciones (015) separado del acceso a conexiones (ARCHITECTURE). |
| Impacto | 014 consume `Catalogo` y el planificador. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-013-1 (tras medición), D-013-2 (consultas como contrato revisado en tareas) y D-013-3 aprobadas. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-013-1 | Tiempos de espera | 15 s y 120 s, confirmados tras la medición |
| D-013-2 | Conjunto de consultas de catálogo | Revisarlo como contrato en las tareas ([consultas.md](contracts/consultas.md)) |
| D-013-3 | Versiones de servidor admitidas | Las que tengan soporte del fabricante, fijadas en el arranque con su fuente |

## Seguimiento de complejidad

Sin infracciones.
