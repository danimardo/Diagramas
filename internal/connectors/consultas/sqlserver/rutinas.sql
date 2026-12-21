-- sqlserver/rutinas: procedimientos y funciones de usuario con su definición (solo memoria; RF-058).
SELECT s.name, o.name, RTRIM(o.type), m.definition
FROM sys.objects AS o
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
LEFT JOIN sys.sql_modules AS m ON m.object_id = o.object_id
WHERE o.type IN ('P', 'FN', 'IF', 'TF') AND o.is_ms_shipped = 0
ORDER BY 1, 2
