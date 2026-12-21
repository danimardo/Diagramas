-- postgres/version: versión del servidor (pg_catalog, configuración de solo lectura).
SELECT current_setting('server_version_num'), current_setting('server_version')
