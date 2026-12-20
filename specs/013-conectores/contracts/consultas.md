# Contrato · Consultas de catálogo admitidas

Versión 2 · 013 · RF-121 · D-013-2. Este documento es el contrato de las consultas que pueden ejecutar los conectores. Ningún cambio se acepta sin revisión.

**Estado.** Aprobado por delegación del promotor (19-12-2026); pendiente de revisión independiente. Completado en T004 y aprobado en T005 el 20-12-2026.

## Reglas

- **Solo lectura.** Cada consulta es una única sentencia `SELECT` (o `WITH … SELECT`) sobre catálogos del sistema. Ninguna ejecuta DDL, DML de escritura, procedimientos, funciones con efectos ni acceso a archivos. Nunca se ejecuta SQL de migración sobre conexiones externas.
- **Sin texto de la persona.** Las consultas están incrustadas en el binario (`internal/connectors/consultas/<motor>/<nombre>.sql`). No llevan parámetros: el filtro de esquemas se aplica en Go. Ninguna ruta de código acepta SQL de la persona ni del proyecto.
- **Único punto de ejecución.** `connectors.Consultar` recibe un `IDConsulta` (tipo sin campos exportados) y nunca texto. La prueba estática de `internal/connectors/contrato_test.go` falla si otro archivo llama a `Query`, `Exec`, `Prepare` o similares, si aparece un literal que empieza como sentencia SQL, si una consulta incrustada no figura aquí o si contiene una palabra de escritura o de sesión.
- **Sesión de solo lectura donde el motor la ofrece** (R2-20, T023):

| Motor | Defensa de la sesión | Barrera cuando el motor no la ofrece |
|---|---|---|
| PostgreSQL | Parámetro de arranque `default_transaction_read_only=on`, aplicado después de las opciones de la persona, y transacción `READ ONLY`. | — |
| MySQL y MariaDB | Transacción `START TRANSACTION READ ONLY` (opción `ReadOnly` de `database/sql`). Sin `multiStatements` ni `init_command`. | — |
| SQL Server | El controlador no admite transacciones de solo lectura y `ApplicationIntent=ReadOnly` solo enruta en grupos de disponibilidad. | Lista fija de consultas y único punto de ejecución. Se recomienda un usuario de solo lectura. |
| SQLite | Apertura `mode=ro` (o `immutable=1` en WAL sin archivo `-wal`), `query_only(1)` y comprobación de que no hay diario en caliente ni `-wal` vivo. | — |
| ODBC | Atributo `SQL_ATTR_ACCESS_MODE = SQL_MODE_READ_ONLY` (orientativo según el controlador). | Solo funciones de catálogo de ODBC; ninguna sentencia SQL propia. |

## Consultas por motor

Las versiones son las admitidas en [versiones](../../../docs/versiones.md#versiones-de-servidor-admitidas-d-013-3).

### PostgreSQL (15 a 19)

| Identificador | Objetos leídos | Devuelve |
|---|---|---|
| `postgres/version` | `current_setting('server_version_num')`, `current_setting('server_version')` | Versión numérica y texto. |
| `postgres/objetos` | `pg_catalog.pg_class`, `pg_catalog.pg_namespace` | Tablas (`r`, `p`), vistas (`v`, `m`) y tablas externas (`f`), sin particiones ni esquemas del sistema. |
| `postgres/columnas` | `pg_attribute`, `pg_class`, `pg_namespace`, `pg_attrdef`; `format_type`, `pg_get_expr` | Columnas con tipo, nulabilidad y valor por defecto. |
| `postgres/restricciones` | `pg_constraint`, `pg_class`, `pg_namespace`, `pg_attribute` | Claves primarias, únicas y foráneas, una fila por columna. |
| `postgres/indices` | `pg_index`, `pg_class`, `pg_namespace`, `pg_attribute` | Índices y columnas clave; vacío para expresiones. |

### SQL Server (2017 a 2025)

| Identificador | Objetos leídos | Devuelve |
|---|---|---|
| `sqlserver/version` | `SERVERPROPERTY('ProductVersion')`, `SERVERPROPERTY('Edition')` | Versión y edición. |
| `sqlserver/objetos` | `sys.objects`, `sys.schemas` | Tablas de usuario (`U`) y vistas (`V`) de la base actual. |
| `sqlserver/columnas` | `sys.columns`, `sys.objects`, `sys.schemas`, `sys.default_constraints`; `TYPE_NAME` | Columnas con tipo, longitud, precisión, escala, nulabilidad y valor por defecto. |
| `sqlserver/restricciones` | `sys.key_constraints`, `sys.index_columns`, `sys.columns`, `sys.objects`, `sys.schemas` | Claves primarias (`PK`) y únicas (`UQ`). |
| `sqlserver/foraneas` | `sys.foreign_keys`, `sys.foreign_key_columns`, `sys.columns`, `sys.objects`, `sys.schemas` | Claves foráneas y acciones referenciales. |
| `sqlserver/indices` | `sys.indexes`, `sys.index_columns`, `sys.columns`, `sys.objects`, `sys.schemas` | Índices no hipotéticos y columnas clave. |

### MySQL (8.4 y 9.7) y MariaDB (10.11 a 13.2)

| Identificador | Objetos leídos | Devuelve |
|---|---|---|
| `mysql/version` | `VERSION()` | Texto de versión; `MariaDB` en el texto identifica MariaDB. |
| `mysql/objetos` | `information_schema.TABLES` | Tablas y vistas fuera de `mysql`, `information_schema`, `performance_schema` y `sys`. |
| `mysql/columnas` | `information_schema.COLUMNS` | Columnas con tipo, nulabilidad y valor por defecto. |
| `mysql/restricciones` | `information_schema.KEY_COLUMN_USAGE`, `TABLE_CONSTRAINTS`, `REFERENTIAL_CONSTRAINTS` | Claves primarias, únicas y foráneas con acciones. |
| `mysql/indices` | `information_schema.STATISTICS` | Índices y columnas. |

`information_schema` solo muestra los objetos sobre los que el usuario tiene algún privilegio; lo que no ve no se interpreta como borrado (spec, casos límite).

### SQLite (biblioteca integrada)

| Identificador | Objetos leídos | Devuelve |
|---|---|---|
| `sqlite/version` | `sqlite_version()` | Versión de la biblioteca. |
| `sqlite/objetos` | `sqlite_schema` | Tablas y vistas, sin las internas `sqlite_%`. |
| `sqlite/columnas` | `sqlite_schema`, `pragma_table_xinfo` | Columnas, tipo declarado, nulabilidad, valor por defecto y posición en la clave primaria. |
| `sqlite/foraneas` | `sqlite_schema`, `pragma_foreign_key_list` | Claves foráneas. |
| `sqlite/indices` | `sqlite_schema`, `pragma_index_list`, `pragma_index_info` | Índices, unicidad, origen y columnas. |

Los pragmas se usan como funciones de tabla dentro de `SELECT`; ninguno cambia el estado.

### ODBC

Sin SQL propio. Solo estas funciones de catálogo de la API ODBC, cargadas de `odbc32.dll`:

| Identificador | Función | Devuelve |
|---|---|---|
| `odbc/tablas` | `SQLTablesW` con tipos `TABLE` y `VIEW` | Esquema, nombre y tipo. |
| `odbc/columnas` | `SQLColumnsW` | Columnas, tipo, nulabilidad, valor por defecto y posición. |
| `odbc/primarias` | `SQLPrimaryKeysW` por tabla | Clave primaria. |
| `odbc/foraneas` | `SQLForeignKeysW` por tabla | Claves foráneas. |
| `odbc/version` | `SQLGetInfoW` (`SQL_DBMS_NAME`, `SQL_DBMS_VER`) | Nombre y versión del gestor. |

## Comprobación

- **Prueba estática** (sin bases): `go test ./internal/connectors/`.
- **Monitor de sentencias** (bases desechables, `wails3 task test:bases`): por motor, el registro del servidor (PostgreSQL `log_statement=all`, MySQL y MariaDB `general_log`, SQL Server sesión de Extended Events) solo contiene estas consultas, las de arranque de sesión del controlador y ninguna escritura.
