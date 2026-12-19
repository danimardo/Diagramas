-- sqlserver/indices: índices no hipotéticos con sus columnas clave.
SELECT s.name, o.name, i.name, i.is_unique, CAST(ic.key_ordinal AS int), c.name
FROM sys.indexes AS i
JOIN sys.objects AS o ON o.object_id = i.object_id
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
JOIN sys.index_columns AS ic ON ic.object_id = i.object_id AND ic.index_id = i.index_id
JOIN sys.columns AS c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
WHERE o.type IN ('U', 'V') AND o.is_ms_shipped = 0 AND i.type > 0
  AND i.is_hypothetical = 0 AND ic.key_ordinal > 0
ORDER BY 1, 2, 3, 5
