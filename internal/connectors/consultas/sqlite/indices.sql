-- sqlite/indices: pragmas de lectura index_list e index_info como funciones de tabla.
SELECT m.name, il.name, il."unique", il.origin, ii.seqno, COALESCE(ii.name, '')
FROM sqlite_schema AS m
JOIN pragma_index_list(m.name) AS il
JOIN pragma_index_info(il.name) AS ii
WHERE m.type = 'table' AND m.name NOT LIKE 'sqlite\_%' ESCAPE '\'
ORDER BY m.name, il.name, ii.seqno
