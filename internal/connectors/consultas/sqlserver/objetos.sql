-- sqlserver/objetos: tablas de usuario y vistas de la base actual.
SELECT s.name, o.name, RTRIM(o.type)
FROM sys.objects AS o
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
WHERE o.type IN ('U', 'V') AND o.is_ms_shipped = 0
ORDER BY 1, 2
