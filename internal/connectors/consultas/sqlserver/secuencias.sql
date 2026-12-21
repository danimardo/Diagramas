-- sqlserver/secuencias: secuencias de usuario.
SELECT s.name, q.name, TYPE_NAME(q.user_type_id), CAST(q.start_value AS nvarchar(40)), CAST(q.increment AS nvarchar(40))
FROM sys.sequences AS q
JOIN sys.schemas AS s ON s.schema_id = q.schema_id
WHERE q.is_ms_shipped = 0
ORDER BY 1, 2
