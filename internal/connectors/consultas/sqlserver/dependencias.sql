-- sqlserver/dependencias: dependencias declaradas entre objetos de la base actual.
SELECT DISTINCT rs.name, ro.name, RTRIM(ro.type), ds.name, dobj.name, RTRIM(dobj.type)
FROM sys.sql_expression_dependencies AS d
JOIN sys.objects AS ro ON ro.object_id = d.referencing_id
JOIN sys.schemas AS rs ON rs.schema_id = ro.schema_id
JOIN sys.objects AS dobj ON dobj.object_id = d.referenced_id
JOIN sys.schemas AS ds ON ds.schema_id = dobj.schema_id
WHERE d.referencing_class = 1 AND d.referenced_id IS NOT NULL
  AND ro.is_ms_shipped = 0 AND dobj.is_ms_shipped = 0
  AND ro.object_id <> dobj.object_id
ORDER BY 1, 2, 4, 5
