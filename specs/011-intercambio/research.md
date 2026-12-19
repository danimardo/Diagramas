# Investigación · 011 Intercambio y exportación

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-014 y UI-DEC-015), [plan de 003](../003-renderizado/plan.md), [plan de 006](../006-dbml/plan.md) y [plan de 008](../008-bpmn/plan.md). Documentación consultada mediante Context7 el 19-12-2026: @dbml/core (importador y exportador) y tdewolff/canvas (escritores de PDF, SVG y PNG).

## R-001 · Motor de exportación

- **Problema.** La exportación debe dar el mismo resultado en el escritorio y en la CLI sin pantalla (RF-103 y RF-047), con Inter y JetBrains Mono incrustadas (DS-003).
- **Hallazgo.** tdewolff/canvas es una biblioteca de Go para dibujo vectorial:
  - **Salidas.** Escribe PDF, SVG y PNG y rasteriza sin navegador.
  - **Fuentes.** Carga fuentes desde bytes incrustados y las incrusta en subconjunto en PDF y SVG.
  - **Pendiente de comprobar.** La documentación consultada no muestra la lectura de SVG como entrada. La licencia queda por comprobar en el piloto.
- **Decisión propuesta. Pendiente del promotor (D-011-1).** Dibujar las salidas desde la escena de 003, que ya tiene la geometría, con un único `Pintor` en Go sobre tdewolff/canvas:
  - **Formatos.** PDF, PNG y SVG; JPEG con `image/jpeg` de la biblioteca estándar.
  - **Mermaid.** Su escena se obtiene del SVG (R-004 de 009). La salida SVG reutiliza directamente el SVG determinista de mermaid; las demás salidas pasan por la escena.
  - **Piloto.** Comparar con la vista del lienzo con un umbral de diferencia de píxeles fijado en el piloto, y medir la memoria con D-003-1.
  - **Alternativa descartada.** Imprimir desde WebView2: no funciona en la CLI sin pantalla y depende de la versión del componente del sistema.

## R-002 · WebP sin pérdida (RF-041)

- **Problema.** La biblioteca estándar de Go y `golang.org/x/image` solo leen WebP; no lo escriben.
- **Pendiente del promotor (D-011-2).**
  - **A (recomendada).** Codificador WebP sin pérdida propio en Go, limitado al modo sin pérdida. Es acotado, pero exige pruebas de conformidad con un decodificador de referencia.
  - **B.** Una dependencia de terceros, a elegir en el arranque.
  - **C.** Aplazar WebP con una modificación de RF-041 y RF-119.

## R-003 · Consolidados, plantillas y paginación

- **Decisión.**
  - **Consolidados (RF-032 y RF-033).** Portada, índice enlazado, secciones por carpeta y numeración de página. Un gráfico fallido se sustituye por una sección con su motivo.
  - **Plantillas (RF-036).** Tres plantillas incluidas en el paquete, en formato de datos validado (VAL-002), sin editor. El logotipo es un recurso del proyecto con ruta relativa.
  - **Paginación (RF-037 a RF-040).** En Go:
    - ajuste, página adaptativa o mosaico con solapamiento de 10 mm;
    - marcas de continuidad en ambos lados de cada conexión que cruza un borde;
    - la comprobación del umbral de texto, en puntos de la página final, calcula el número de páginas antes de escribir.
  - **HTML autónomo.** Un archivo con los SVG y las fuentes en línea, sin recursos externos ni scripts remotos.
  - **Markdown.** Un archivo `.md` con imágenes en una carpeta al lado.

## R-004 · Perfiles de exportación (RF-034, RF-035 y RF-087)

- **Decisión.** Perfiles en el proyecto, en `perfiles/<nombre>.json`, con formato versionado y campos desconocidos rechazados (VAL-002):
  - **Selección.** Manual o dinámica (carpeta, nombre, tipo y etiquetas), con las exclusiones siempre por delante.
  - **Exclusiones.** La fuente, el SQL y los documentos excluidos prevalecen sobre cualquier parámetro ordinario. Un conflicto devuelve un error sin revelar el contenido (CA-PERFIL-01).
  - **Contenido prohibido.** Credenciales, permisos y rutas absolutas; un perfil que los traiga se rechaza.
  - **Orden de configuración.** Es el de RF-047, que aplica 012.

## R-005 · Draw.io (RF-067)

- **Decisión.** Lectura del `mxGraphModel` con la misma revisión XML de 008 (sin DTD ni entidades, con topes). Si el diagrama viene comprimido, se descomprime con límite de tamaño y de proporción, como en D-002-2.
  - **Correspondencias.** Geometría, estilo y conexiones van al complemento. La semántica de tablas, relaciones y BPMN se recupera solo si es inequívoca. Lo demás se conserva como gráfico si no contiene contenido activo.
  - **Contenido activo (RF-113).** Se bloquea con su diagnóstico.
  - **Revisión.** La importación se revisa en la pestaña UI-SCR-022 con las pérdidas antes de crear nada. La exportación escribe un `.drawio` sin comprimir.

## R-006 · SQL y DDL (RF-068 y RF-117)

- **Hallazgo.** @dbml/core 13.1.1, ya aprobado, importa SQL a DBML y exporta DBML a SQL:
  - **Importación.** Formatos `mysql`, `postgres`, `mssql`, `oracle` y `snowflake`, entre otros.
  - **Exportación.** `mysql`, `postgres`, `mssql` y `oracle`.

  SQLite no aparece en ninguno de los dos. 013 conecta con SQL Server, PostgreSQL, MySQL, MariaDB y SQLite.
- **Decisión de diseño.** Go divide el archivo en sentencias, respetando comillas, comentarios y bloques `$$`, sin ejecutar nada:
  - **Descarte previo.** `INSERT`, `UPDATE` y `DELETE` se descartan con aviso.
  - **Análisis.** Cada sentencia se analiza por separado en el anfitrión JS, de modo que cada error queda en su línea y cada sentencia no interpretada se informa.
  - **Dialecto.** Se detecta por marcas sintácticas; si es ambiguo, se pregunta (RF-068).
  - **Comprobación de CA-117.** La exportación de DDL se vuelve a importar y se coteja con el modelo de 006.
- **Pendiente del promotor (D-011-3) · dialectos de la primera versión.**

| Dialecto | Importar y exportar DDL |
|---|---|
| PostgreSQL, SQL Server y MySQL | @dbml/core |
| MariaDB | Como MySQL, con aviso de construcciones propias |
| SQLite | Emisor y analizador propios en Go, limitados a `CREATE TABLE`, `CREATE INDEX` y claves (recomendado), o excluido de la importación y exportación de DDL en la primera versión |
