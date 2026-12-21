-- sqlite/vistas: texto de la definición de las vistas (solo memoria; RF-058).
SELECT name, sql
FROM sqlite_schema
WHERE type = 'view' AND name NOT LIKE 'sqlite\_%' ESCAPE '\'
ORDER BY name
