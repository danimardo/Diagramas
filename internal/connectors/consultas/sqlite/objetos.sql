-- sqlite/objetos: tablas y vistas de sqlite_schema, sin las internas.
SELECT type, name
FROM sqlite_schema
WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
ORDER BY name
