-- mysql/dependencias: tablas y vistas que usa cada vista (solo MySQL 8.4 y 9.7; MariaDB no lo ofrece).
SELECT VIEW_SCHEMA, VIEW_NAME, TABLE_SCHEMA, TABLE_NAME
FROM information_schema.VIEW_TABLE_USAGE
WHERE VIEW_SCHEMA NOT IN ('mysql', 'information_schema', 'performance_schema', 'sys')
ORDER BY 1, 2, 3, 4
