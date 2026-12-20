-- sqlserver/columnas: columnas con tipo, longitud, precisión, nulabilidad y valor por defecto.
SELECT s.name, o.name, c.name, c.column_id, TYPE_NAME(c.user_type_id),
       CAST(c.max_length AS int), CAST(c.precision AS int), CAST(c.scale AS int), c.is_nullable,
       dc.definition
FROM sys.columns AS c
JOIN sys.objects AS o ON o.object_id = c.object_id
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
LEFT JOIN sys.default_constraints AS dc ON dc.object_id = c.default_object_id
WHERE o.type IN ('U', 'V') AND o.is_ms_shipped = 0
ORDER BY 1, 2, 4
