-- sqlite/triggers: triggers con su definición (solo memoria; RF-058).
SELECT name, tbl_name, sql
FROM sqlite_schema
WHERE type = 'trigger'
ORDER BY tbl_name, name
