# Corpus de intercambio · 011

Casos de Draw.io y SQL para T015 a T021 (RF-067, RF-068 y RF-117). Archivos pequeños, sin datos reales, escritos para este repositorio. **Ningún SQL de esta carpeta se ejecuta**: solo se divide y se analiza como texto.

| Archivo | Caso |
|---|---|
| `drawio/sin-comprimir.drawio` | Dos tablas, una nota y una relación entre columnas, en XML sin comprimir. |
| `drawio/comprimido.drawio` | El mismo `mxGraphModel` comprimido como Draw.io (URL-encode, deflate sin cabecera y base64). |
| `drawio/hostil-bomba.drawio` | 8 MiB de espacios comprimidos en 33 kB: supera la proporción 100:1 de D-002-2. |
| `drawio/hostil-entidades.drawio` | DTD con expansión de entidades y entidad externa `SYSTEM`. |
| `drawio/hostil-activo.drawio` | Enlace `javascript:`, HTML con `<script>` y `onerror`, imagen remota y forma de complemento (RF-113). |
| `drawio/hostil-truncado.drawio` | XML cortado a mitad de un elemento. |
| `sql/postgres.sql` | CREATE, ALTER, índice, bloques `$$` y `$cuerpo$`, comentarios con `;`, INSERT, UPDATE, DELETE y una sentencia inválida. |
| `sql/mssql.sql` | Corchetes, separador `GO`, CREATE, ALTER, INSERT y una inválida. |
| `sql/mysql.sql` | Comillas invertidas, `COMMENT`, comentario `#`, escape `\"`, CREATE, ALTER, INSERT y una inválida. |
| `sql/mariadb.sql` | `CREATE OR REPLACE`, `SEQUENCE` y `DELIMITER`: construcciones propias que se avisan al analizar como MySQL. |
| `sql/sqlite.sql` | Clave compuesta, `WITHOUT ROWID`, `AUTOINCREMENT`, índice único, `ALTER ... ADD COLUMN`, disparador con `BEGIN ... END`, INSERT y una inválida. |

`comprimido.drawio` y `hostil-bomba.drawio` se generaron con `zlib` de Python (nivel 9, ventana −15) sobre el texto codificado como URL; para regenerarlos basta con repetir la codificación de Draw.io sobre el `mxGraphModel` de `sin-comprimir.drawio`.
