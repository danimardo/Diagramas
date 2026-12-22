-- sqlserver/vistas: texto de la definición de las vistas (solo memoria; RF-058). Nulo sin permiso.
SELECT s.name, o.name, m.definition
FROM sys.objects AS o
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
LEFT JOIN sys.sql_modules AS m ON m.object_id = o.object_id
WHERE o.type = 'V' AND o.is_ms_shipped = 0
ORDER BY 1, 2
