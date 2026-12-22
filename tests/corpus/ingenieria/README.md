# Corpus de ingeniería inversa (014)

Catálogos sintéticos en el formato `reverse.Fuente` (JSON de `internal/reverse`), sin datos reales. Los usan las pruebas de `internal/reverse` y de `services/ingenieria_inversa.go` (014 T001).

| Archivo | Qué prueba |
|---|---|
| `catalogos/v1-completo.json` | Todos los tipos de objeto (tablas, vistas, vista materializada, función, procedimiento, trigger y secuencia), claves compuestas y únicas, claves foráneas entre esquemas y el esquema `auditoria` sin permiso de lectura. La definición de `resumen_ventas` tiene agregación, conversión, unión y un filtro con el literal `secreto-filtro`, que nunca debe guardarse. |
| `catalogos/v2-sucesiva.json` | Versión siguiente: alta (`devoluciones`), cambio de tipo y nulabilidad (`pedidos.importe`), bajas (`registro.eventos` y `clientes.alta`), renombrado (`fac_detalle` → `fac_lineas`) y definición de función cambiada; `auditoria` sigue sin permiso. |
| `catalogos/v3-permisos-restaurados.json` | Como v2 con el permiso de `auditoria` restaurado: aparece `auditoria.registro` como alta y no hay bajas ficticias. |
| `catalogos/v1-esquema-oculto.json` | Como v1 sin el esquema `maestros` (oculto por permisos sin que el conector lo informe) y con una columna nueva en `pedidos`: solo la columna es un cambio confirmado (CA-ACL-064). |
