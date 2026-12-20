-- sqlserver/foraneas: claves foráneas, una fila por columna.
SELECT s.name, o.name, fk.name, fkc.constraint_column_id, pc.name,
       rs.name, ro.name, rc.name,
       fk.update_referential_action_desc, fk.delete_referential_action_desc
FROM sys.foreign_keys AS fk
JOIN sys.objects AS o ON o.object_id = fk.parent_object_id
JOIN sys.schemas AS s ON s.schema_id = o.schema_id
JOIN sys.foreign_key_columns AS fkc ON fkc.constraint_object_id = fk.object_id
JOIN sys.columns AS pc ON pc.object_id = fkc.parent_object_id AND pc.column_id = fkc.parent_column_id
JOIN sys.objects AS ro ON ro.object_id = fk.referenced_object_id
JOIN sys.schemas AS rs ON rs.schema_id = ro.schema_id
JOIN sys.columns AS rc ON rc.object_id = fkc.referenced_object_id AND rc.column_id = fkc.referenced_column_id
WHERE o.is_ms_shipped = 0
ORDER BY 1, 2, 3, 4
