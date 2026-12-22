-- sqlserver/triggers: triggers de tabla o vista con su definición (solo memoria; RF-058).
SELECT s.name, t.name, po.name, m.definition
FROM sys.triggers AS t
JOIN sys.objects AS po ON po.object_id = t.parent_id
JOIN sys.schemas AS s ON s.schema_id = po.schema_id
LEFT JOIN sys.sql_modules AS m ON m.object_id = t.object_id
WHERE t.parent_class = 1 AND t.is_ms_shipped = 0
ORDER BY 1, 3, 2
