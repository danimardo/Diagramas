# Investigación · 009 Mermaid

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), [plan de 003](../003-renderizado/plan.md) y [plan de 007](../007-secuencias/plan.md). Documentación oficial de mermaid 13.0.0, consultada mediante Context7 el 19-12-2026: lista de paquetes, configuración segura, `securityLevel` y fuentes.

## R-001 · Inventario de familias de mermaid 13.0.0 (RF-114)

- **Hallazgo.** mermaid 13.0.0 publica 34 paquetes de diagrama de primera parte:
  - **Clásicos:** flowchart (incluye `swimlane`), sequence, class, state, er, gantt, journey, gitGraph y pie.
  - **Esquemas y cronologías:** mindmap y timeline.
  - **Gráficos:** sankey, quadrantChart, xychart, radar y treemap.
  - **Arquitectura y requisitos:** requirement, c4, block, packet, kanban y architecture.
  - **Nuevos en 13:** venn, ishikawa, wardley, cynefin, treeView, eventmodeling, usecase, railroad (EBNF, ABNF y PEG), agentflow, json (incluye yaml) e info.
  - **Aparte:** zenuml.

  La implementación de referencia de mermaid declara que ZenUML y los complementos externos no se admiten.
- **Propuesta. Pendiente del promotor (D-009-1).**

| Familia | Estado propuesto | Motivo |
|---|---|---|
| sequence | Admitida y delegada en 007 | Obligatoria (RF-114); usa el modelo de 007. |
| Las demás 32 de primera parte | Admitidas | Se renderizan con la biblioteca sin red. |
| zenuml | Excluida | Depende de un renderizador externo que mermaid no admite en su implementación de referencia; solapa con secuencias. |
| Complementos externos y HTML en etiquetas | Excluidos | Exigen cargar código adicional; contrarios a RF-115. |

## R-002 · Configuración segura (RF-115)

- **Hallazgo.**
  - **Niveles de seguridad.** `securityLevel` tiene tres niveles en mermaid 13: `loose`, `strict` y `stricter`.
  - **`stricter`.** Solo admite enlaces relativos, rechaza enlaces e imágenes externas con el aviso `URL_REFUSED` y rechaza `data:image/svg+xml`.
  - **Claves solo del integrador.** El texto del diagrama no puede cambiarlas y el intento produce `CONFIG_SECURE_KEY`: `securityLevel`, `secure`, `linkSchemes`, `limits`, `deterministic`, `measurer`, `idPrefix`, `output` e `imageLabels`, entre otras.
  - **`click`.** Las llamadas solo funcionan en `loose` y con el complemento de interacciones.
  - **HTML en etiquetas.** Requiere un complemento aparte.
- **Decisión.** Instancia propia con `createMermaid()` por operación:
  - `securityLevel: 'stricter'`, `deterministic: true` y `linkSchemes` vacío;
  - `limits` con los topes de D-003-1;
  - sin complementos de interacciones ni de HTML.

  Cada aviso de la biblioteca (`CONFIG_SECURE_KEY`, `URL_REFUSED`, `SECURITY_LEVEL`, …) se convierte en un diagnóstico con código `MMD-` en su línea. Así cada caso de CA-115 tiene su diagnóstico.

## R-003 · Ejecución sin navegador y fuentes

- **Hallazgo.** Sin canvas, o con `deterministic: true`, mermaid 13 mide el texto con tablas de métricas (`fontTables`), que solo el integrador puede pasar. `mermaid font-table` genera la tabla de una fuente. Con `deterministic`, el SVG es idéntico entre equipos.
- **Decisión.** Generar en el arranque las tablas de métricas de Inter y JetBrains Mono y pasarlas en `fontTables`. Ejecutar en el anfitrión JS de 003 (D-003-2) con salida SVG determinista. Esto cumple RF-103 sin pantalla y alinea las exportaciones con DS-003. La biblioteca y sus paquetes se incluyen en el paquete de la aplicación; nunca se cargan de la red.

## R-004 · Escena y rangos

- **Problema.** El contrato de 003 pide elementos con identificador, geometría y rango. mermaid devuelve SVG.
- **Decisión.** Piloto: obtener los rangos del analizador de cada paquete (entrada `./language`) y la geometría de los atributos del SVG, con `idPrefix` fijo, para construir la escena. Si una familia no permite enlazar elementos con rangos, su escena es de solo visualización y lo declara en sus capacidades.

## R-005 · Edición gráfica (RF-116)

- **Problema.** RF-116 exige a cada adaptador mover y redimensionar en el complemento. mermaid calcula la distribución y no admite posiciones manuales, así que mover un nodo no tendría efecto al volver a renderizar.
- **Opciones.**
  - **A.** En Mermaid, salvo sequence (que es de 007), el mínimo común se limita a estilos y etiquetas. Mover y redimensionar aparecen deshabilitados con el motivo «Mermaid calcula la distribución». Requiere ajustar RF-116 en la especificación de 010.
  - **B.** Dibujar las familias de grafo (flowchart, class, state y er) con el lienzo de 005 a partir del modelo de mermaid y con posiciones propias. El coste es alto y el aspecto deja de coincidir con mermaid.
- **Recomendación. Pendiente del promotor (D-009-2).** Opción A, con la modificación de RF-116 propagada a la especificación de 010 y a CA-116.
- **Sustituida en parte (decisión del promotor, 26-12-2026).** Mover se admite en Mermaid, salvo secuencias: la posición del complemento desplaza el nodo en el lienzo propio y la fuente no cambia. Redimensionar sigue deshabilitado. Ver RF-116 de [010](../010-edicion-bidireccional/spec.md).

## R-006 · Piloto de rangos y escena por familia (T009)

20-12-2026. Base: rama `009-mermaid`. Arnés provisional en Node (contexto `vm` sin globales, como el anfitrión) sobre el paquete de producción y `tests/corpus/mermaid/familias`; la prueba permanente es `escena_test.go`.

- **Hallazgo.** mermaid 13 marca en el SVG los elementos ligados al AST con `data-id` (identificador del dibujo) y `data-ast` (identificador del nodo del AST, como `n:A`, `e:A>B`, `service:api` o `link:a->b`). `prepare()` devuelve el AST (`AstNode.id` y `range` en unidades UTF-16) y los símbolos del analizador (`symbols`: nombre, tipo, rango y papel `def` o `ref`). Con `idPrefix` fijo (el id del dibujo, `mmd`) el SVG no depende de la operación.
- **Decisión. Decidido por delegación.** La escena se construye sin código por familia:
  - cada elemento del SVG con `data-ast` y `data-id` es un elemento; su rango es el del nodo del AST con ese identificador;
  - la geometría es la caja de las formas de su subárbol (`rect`, `circle`, `ellipse`, `line`, `polygon`, `polyline`, `path` y la posición de `text`) con las traslaciones acumuladas; los límites, el `viewBox`;
  - un `data-ast` de relación (`e`, `edge`, `rel`, `relation`, `link`, `transition`) cuyos dos extremos son elementos es una relación, con los puntos de su primera ruta o línea;
  - el contenedor más cercano es el padre; la etiqueta es el texto del subárbol.
  Las familias sin `data-ast` son de **solo visualización**: lo declaran en sus capacidades y su escena no tiene elementos.

| Familia | Elementos | Relaciones | Rangos | Capacidad |
|---|---|---|---|---|
| flowchart, state, class, er, block, c4, architecture, requirement, usecase, agentflow, sankey, wardley | Sí | Sí | Todos | Escena con rangos |
| mindmap, kanban, gantt, journey, gitGraph, pie, timeline, quadrantChart, radar, treemap, treeView, packet, venn, cynefin, eventmodeling, railroad, json | Sí | No (o no ligadas a extremos) | Todos | Escena con rangos |
| sequence | — | — | — | Delegada en 007 (escena del modelo de secuencias) |
| info, ishikawa, xychart | No | No | — | **Solo visualización** |

- **Límites conocidos.** La caja es aproximada: no aplica `rotate` ni `scale`, y un elemento formado solo por texto o por una línea horizontal tiene alto o ancho cero (miembros de clase, `treeView`, puntos de `quadrantChart`). El dibujo fiel es el SVG; la escena sirve para enlazar elementos con la fuente y para las capacidades de edición (D-009-2), no para redibujar.
