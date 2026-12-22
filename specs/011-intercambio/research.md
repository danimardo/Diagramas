# Investigación · 011 Intercambio y exportación

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-014 y UI-DEC-015), [plan de 003](../003-renderizado/plan.md), [plan de 006](../006-dbml/plan.md) y [plan de 008](../008-bpmn/plan.md). Documentación consultada mediante Context7 el 19-12-2026: @dbml/core (importador y exportador) y tdewolff/canvas (escritores de PDF, SVG y PNG).

## R-001 · Motor de exportación

- **Problema.** La exportación debe dar el mismo resultado en el escritorio y en la CLI sin pantalla (RF-103 y RF-047), con Inter y JetBrains Mono incrustadas (DS-003).
- **Hallazgo.** tdewolff/canvas es una biblioteca de Go para dibujo vectorial:
  - **Salidas.** Escribe PDF, SVG y PNG y rasteriza sin navegador.
  - **Fuentes.** Carga fuentes desde bytes incrustados y las incrusta en subconjunto en PDF y SVG.
  - **Pendiente de comprobar.** La documentación consultada no muestra la lectura de SVG como entrada. La licencia queda por comprobar en el piloto.
- **Decisión del promotor (21-12-2026, D-011-1 y T002): pintor propio en Go sobre `golang.org/x/image`** (BSD-3: `vector` para rasterizar y `font/sfnt` para los glifos), con escritores propios de SVG y PDF e incrustación de TrueType. No se incorpora tdewolff/canvas por sus licencias transitivas (LGPL-2.1 de fribidi y `scanx` sin licencia, R-007) ni hay auxiliar Rust. Dibujar las salidas desde la escena de 003, que ya tiene la geometría, con un único `Pintor` en Go:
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

## R-007 · Informe del piloto del pintor (T001, D-011-1)

20-12-2026 · Windows 11 x64, Go 1.27.5 · Código en [tests/piloto-pintor](../../tests/piloto-pintor/) (módulo anidado, fuera de `go.mod` raíz; se retira en T025) · `DIAGRAMAS_PILOTO=1 go test -run TestPiloto -count=1 ./...` dentro de esa carpeta.

### Versión y licencia del módulo

- **Versión probada.** `github.com/tdewolff/canvas v0.0.0-20261216130104-4a6c3b3d28c0` (`go list -m github.com/tdewolff/canvas@latest`, 20-12-2026). El proyecto **no publica etiquetas**: no hay «versión estable» con número; solo seudoversiones de la rama principal. Context7 (`/tdewolff/canvas`) confirma los escritores PDF, SVG y PNG y la carga de fuentes TTF, OTF, WOFF y WOFF2 desde bytes.
- **Licencia de tdewolff/canvas.** MIT (`LICENSE.md` del módulo, «Copyright (c) 2015 Taco de Wolff»). Compatible con Apache-2.0.
- **Dependencias transitivas compiladas** (`go list -deps` de `canvas`, `renderers/pdf`, `renderers/svg` y `renderers/rasterizer`; el paquete raíz `canvas` importa siempre `canvas/text`, el LaTeX y las fuentes Latin Modern, sin forma de excluirlos):

| Módulo | Licencia (archivo del módulo) | Observación |
|---|---|---|
| tdewolff/font, parse/v2, minify/v2 | MIT | Del mismo autor. |
| golang.org/x/image, x/net, x/text, x/sys; modernc.org/token | BSD-3-Clause | |
| go-text/typesetting | Unlicense o BSD-3-Clause | |
| srwiley/rasterx, BurntSushi/graphics-go, BurntSushi/xgb | BSD-3-Clause | xgb es un cliente X11 que arrastra `srwiley/scanx`. |
| srwiley/scanx | **sin archivo de licencia** | Dudosa. |
| BurntSushi/xgbutil | WTFPL 2 | Permisiva atípica. |
| golang/freetype, BurntSushi/freetype-go | FreeType License o GPL-2.0 (a elegir) | Se elegiría la FTL. |
| **benoitkugler/textprocessing** (`fribidi`) | **LGPL-2.1** («As a derivative work, this module is licensed as LGPL») | Importado sin condición por `canvas/text`. Copyleft débil enlazado estáticamente en el binario. |
| go-fonts/latin-modern | BSD-3-Clause el código; **GUST Font License** las fuentes incrustadas (8 MB en el módulo) | Datos de fuentes ajenas dentro del ejecutable. |
| modernc.org/knuth | Licencia de Knuth (TeX) | Atípica. |
| star-tex.org/x/tex, ByteArena/poly2tri-go, codeberg.org/go-pdf/fpdf, yuin/goldmark, andybalholm/brotli, benoitkugler/textlayout | BSD o MIT | |

- **Coste en el binario.** Un ejecutable mínimo que solo usa los tres escritores ocupa 6,9 MB (`go build -trimpath -ldflags="-s -w"`).

### Resultado funcional

| Escena | Elementos | PDF | SVG | PNG (2x) |
|---|---|---|---|---|
| `tests/corpus/dbml/tienda.dbml` | 20 + 4 | 8,9 kB · 8 ms | 14,8 kB · 3 ms | 85 kB · 71 ms |
| `relaciones.dbml` | 17 + 4 | 6,5 kB · 5 ms | 11,7 kB · 2 ms | 58 kB · 55 ms |
| `nombres-especiales.dbml` | 6 + 1 | 6,0 kB · 3 ms | 7,9 kB · 2 ms | 20 kB · 14 ms |
| `tests/corpus/secuencias/comentarios.puml` | 6 + 1 | 3,1 kB · 2 ms | 3,6 kB · 1 ms | 14 kB · 12 ms |
| `activaciones.puml` | 9 + 3 | 3,4 kB · 3 ms | 4,7 kB · 1 ms | 19 kB · 17 ms |
| Escala D-003-1 (1.000 tablas, 10.000 columnas, 3.000 relaciones; 11.472 × 7.952 u) | 11.000 + 3.000 | 217 kB · 0,6–1,0 s · +49–55 MB | 3,4 MB · 0,7–1,2 s · +52–60 MB | **95 MB · 15–25 s · +760–780 MB** (a 1x) |

- **Fuentes.** El PDF incrusta Inter Regular, Inter SemiBold y JetBrains Mono como `Type0`/`CIDFontType2` con `FontFile2` en subconjunto. El SVG conserva el texto como `<text>` e incrusta las tres fuentes en `@font-face` con `data:` (tipo MIME `type/opentype`, no estándar; los navegadores lo aceptan, pero un validador estricto no). Archivos WOFF2 latinos de @fontsource copiados en `internal/export/fuentes/` con su OFL: los caracteres fuera del subconjunto latino (latin-ext, griego, cirílico) no se dibujarían; habría que añadir esos subconjuntos o una fuente completa.
- **Memoria.** PDF y SVG cumplen el presupuesto de 300 MB de D-003-1 con holgura. El PNG a escala lo supera: el mapa RGBA de 91 Mpx ocupa 365 MB y el rasterizador duplica ese pico. Fórmula propuesta para el aviso previo de RF-041 y VAL-003: memoria ≈ 2,2 × ancho × alto × 4 bytes; avisar por encima de 300 MB y rechazar por encima de un tope que fije el plan (propuesta: 1 GB).
- **Determinismo.** El PNG es idéntico byte a byte entre ejecuciones. El PDF y el SVG **no**: `tdewolff/font` escribe la fecha actual en el campo `modified` de la tabla `head` de cada subconjunto (`sfnt.go`, `time.Now()`), y la etiqueta de subconjunto del PDF se deriva de esos bytes. Las pruebas de PDF y SVG deben comparar estructura y texto, no bytes, o normalizar ese campo.
- **Comparación con el lienzo. Pendiente.** El lienzo de 005 no existe todavía (su decisión T003 espera al promotor). Umbral propuesto para cuando exista: rasterizar ambos a 2x con las mismas fuentes y comparar con vecindad de 1 px (un píxel coincide si alguno de sus vecinos inmediatos coincide); un píxel difiere si algún canal se separa más de 24/255; la escena falla si difiere más del 1 % de los píxeles. Justificación: el suavizado de bordes y la rasterización de glifos (DirectWrite en WebView2 frente al rasterizador de canvas) difieren en el borde de cada trazo y de cada letra sin cambiar el contenido; la vecindad absorbe desplazamientos subpíxel, y lo que queda indica geometría, color o texto distintos. La comparación estructural (textos y geometría) va antes, como pide [TESTING.md](../../TESTING.md). El umbral se ajustará con la primera medición real.

### Dictamen del piloto

- **Técnicamente cumple** para PDF y SVG: salidas vectoriales con fuentes incrustadas, sin navegador, rápidas y dentro de la memoria de D-003-1. El PNG a escala exige el aviso de memoria de RF-041 y un tope.
- **Licencia: dudosa para incorporar por delegación.** La regla delegada (T002) obliga a detenerse: el paquete raíz arrastra sin opción `benoitkugler/textprocessing` con LGPL-2.1 enlazada estáticamente, un módulo sin licencia (`srwiley/scanx`), datos de fuentes con GUST Font License y la licencia de Knuth. **No se incorpora**; T002 queda pendiente del promotor (ver la decisión en [ejecucion.md](ejecucion.md)).
- **Alternativas para el promotor (resuelto el 21-12-2026: opción C, ver R-008).**
  - **A.** Aceptar tdewolff/canvas con su grafo y documentar en `NOTICE` la LGPL-2.1 (el código de Diagramas es abierto, lo que facilita la sustitución del componente que exige la LGPL), la GUST y la de Knuth.
  - **B.** Mantener el auxiliar Rust aprobado (svg2pdf, resvg) como dice `docs/versiones.md`.
  - **C.** Pintor propio en Go sobre `golang.org/x/image` (BSD): `vector` para rasterizar, `font/sfnt` para glifos, y escritores propios de SVG y PDF con incrustación de TrueType. Más código propio, sin licencias nuevas.
  - **D.** Pedir al autor que separe `canvas/text` de fribidi o hacer una copia adaptada (MIT) sin LaTeX ni fribidi; exige mantenimiento.

## R-008 · Pintor propio en Go (T004, T005, T027)

Decisión del promotor del 21-12-2026: opción C de R-007. No se incorpora tdewolff/canvas ni el auxiliar Rust (svg2pdf, resvg); este último deja de ser la alternativa de reserva.

- **Dependencia.** `golang.org/x/image` v0.45.0, ya en `go.mod` (la usan el codificador WebP y sus pruebas). Licencia BSD-3-Clause; `vector` y `font/sfnt` solo importan la biblioteca estándar, `x/image` y `golang.org/x/text` (BSD-3, ya en el grafo de `go.mod`) según `go list -deps`. Ninguna otra dependencia nueva.
- **Fuentes.** `x/image` no decodifica WOFF2, así que `internal/export/fuentes/` guarda las tres fuentes latinas (Inter 400 y 600, JetBrains Mono 400) en TrueType, convertidas sin cambios de glifos con fontTools (`flavor = None`); se retiran los WOFF2. Todas tienen `OS/2.fsType = 0` (instalable); el pintor lee ese campo y se niega a incrustar una fuente con la licencia restringida (`EXP-FUENTE-NO-INCRUSTABLE`). Los caracteres fuera del subconjunto latino se dibujan como `.notdef` y generan el aviso `EXP-GLIFO-AUSENTE`.
- **PDF.** Escritor propio (PDF 1.7, sin compresión de objetos): páginas con contenido comprimido con Flate, texto real con `Type0` y `CIDFontType2` (Identity-H), la fuente incrustada completa (no hay subconjunto, de modo que se respeta también el bit de «sin subconjuntos»), `ToUnicode` para buscar y copiar, anchuras en `/W`, título y autor como cadenas UTF-16BE hexadecimales (sin escapes que fallar) y enlaces internos. Sin fecha, sin `/ID` y sin aleatoriedad: la salida es idéntica byte a byte.
- **SVG.** Escritor propio: trazados `<path>`, texto `<text>` y las fuentes usadas en `@font-face` con `data:font/ttf;base64` (tipo estándar, a diferencia del piloto), con kerning y ligaduras desactivados para que Edge y el pintor coincidan. Para Mermaid la salida SVG sigue siendo su SVG determinista.
- **PNG y JPEG.** Rasterizador propio sobre `vector.Rasterizer`: relleno con regla de no cero, trazo construido en Go (uniones de inglete, redondas y biseladas, remates y guiones) y glifos desde `sfnt.LoadGlyph`. PNG con canal alfa; JPEG al 95 % sobre blanco. Antes de dibujar se aplican el aviso y el tope de memoria de RF-041 (`DimensionesImagen`).
- **Verificación con lectores independientes** (2026-12-21): PyMuPDF extrae el texto, el título y rasteriza el PDF; la diferencia con el PNG propio queda por debajo del umbral de R-007 (1 %); Microsoft Edge rasteriza el SVG y también queda por debajo. Ambas pruebas se omiten si el equipo no tiene PyMuPDF o Edge.
- **Límites.** Sin cursiva ni negrita de JetBrains Mono (se aproximan con el peso regular y avisan con `EXP-FUENTE-APROXIMADA`); sin degradados ni filtros (el lector SVG de T029 ya los aproxima o los omite); sin kerning. La comparación con el lienzo de 005 sigue pendiente de que exista el lienzo.
