-- sqlserver/restricciones: claves primarias y únicas, una fila por columna.
SELECT s.name, o.name, kc.name, RTRIM(kc.type), CAST(ic.key_ordinal AS int), c.name
FROM sys.key_constraints AS kc
JOIN sys.objects AS o ON o.object_id = kc.parent_object_id
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
JOIN sys.index_columns AS ic ON ic.object_id = kc.parent_object_id AND ic.index_id = kc.unique_index_id
JOIN sys.columns AS c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
WHERE o.is_ms_shipped = 0 AND ic.key_ordinal > 0
ORDER BY 1, 2, 3, 5
