# Contrato · Consultas de catálogo admitidas

Versión 1 · 013 · RF-121. Este documento es el contrato que revisa el promotor (D-013-2). Las tareas lo completan antes de implementar cada motor. Ningún cambio se acepta sin revisión.

| Motor | Fuentes de catálogo admitidas | Sentencias |
|---|---|---|
| PostgreSQL | `information_schema` y `pg_catalog` | Solo `SELECT` parametrizado |
| SQL Server | `INFORMATION_SCHEMA` y vistas `sys` | Solo `SELECT` parametrizado |
| MySQL y MariaDB | `information_schema` | Solo `SELECT` parametrizado |
| SQLite | `sqlite_schema` y pragmas de lectura de tablas, índices y claves | Solo lectura |
| ODBC | Funciones de catálogo del controlador | Sin SQL propio |

Cada consulta tiene un identificador estable, el motor, las versiones y los objetos que lee. Su prueba comprueba que no modifica nada.
