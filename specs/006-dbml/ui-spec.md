# Especificación UX/UI · 006 DBML

Propuesta del 19-12-2026 · Lote 1 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2**, revisado desde el nivel 1 propuesto inicialmente. Además de la forma de las tablas, 006 introduce un patrón nuevo: explorar relaciones con previsualización y guardar la exploración como vista (RF-055a a RF-055c). Encaja en las regiones del contrato.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Ajustar el detalle | USR-001, USR-003 · frecuente | Controles del lienzo o inspector | Nivel global, por tabla o por zoom aplicado sin cambiar la fuente. |
| T2 · Revisar relaciones sugeridas | USR-003, USR-004 · ocasional | Lienzo o inspector | Sugerencia aceptada como lógica, rechazada u ocultada. |
| T3 · Explorar desde una tabla | USR-003 · frecuente | Tabla seleccionada | Previsualización de las tablas relacionadas y expansión progresiva. |
| T4 · Guardar la exploración | USR-003 · ocasional | Exploración activa | Vista estática o dinámica en el explorador. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-002 | Vista de documento | UI-REG-006 y UI-REG-007 | Contrato. Esta especificación concreta tablas y relaciones. |
| UI-SCR-017 | Exploración de relaciones | UI-REG-008, inspector | Parámetros junto a la previsualización en el lienzo (UI-DEC-009). |
| UI-SCR-018 | Guardar vista | UI-REG-012, diálogo | Nombre y tipo, estática o dinámica (RF-055c). |

Esquema: [exploración](design/wireframes/exploracion.md).

## UI-DEC-009 · Exploración de relaciones

- **Tarea comparada.** T3 con un ciclo A → B → C → A (CA-055c). Caso de error: cancelar a mitad sin alterar la vista.
- **A · Diálogo de exploración** con parámetros y una miniatura del resultado. Aislado y fácil de cancelar, pero la miniatura no muestra la distribución real y tapa el lienzo.
- **B · Modo de previsualización en el lienzo con parámetros en el inspector** (elegida). Al pulsar «Explorar relaciones», el inspector muestra profundidad, dirección, tipos de relación y esquemas, y el lienzo dibuja las tablas candidatas en forma atenuada, con borde discontinuo y la etiqueta «Previsualización». Cambiar un parámetro actualiza la previsualización. «Incorporar» las añade a la vista y «Cancelar» o Escape restaura la vista exacta. Las ramas incorporadas se contraen y expanden desde el indicador de la tabla sin perder la distribución personalizada (RF-055b).

## Recorridos y foco

- **T1.** En los controles flotantes, «Detalle» abre un menú con los cinco niveles de RF-054: esquemático, relaciones, compacto, completo y detallado. En el inspector, «Fijar nivel para esta tabla» la excluye del cambio por zoom y muestra un candado en la cabecera de la tabla. Los umbrales de zoom se configuran en Preferencias › Editor.
- **T2.** Las relaciones físicas, lógicas y sugeridas usan trazo continuo, discontinuo y punteado, y la leyenda lo explica con texto. Seleccionar una sugerida muestra en el inspector su motivo (nombre, tipo o convención) y las acciones Aceptar como lógica, Rechazar y Ocultar. Aceptar no crea una clave foránea (CA-055).
- **T3.** Las relaciones con tablas ausentes de la vista se indican con un contador en el borde de la tabla: «+2 relacionadas». Su menú ofrece Previsualizar, Incorporar a esta vista e Ir a la vista que las contiene (RF-055a). En la previsualización, Tab recorre las tablas candidatas y Narrador anuncia «previsualización, no incorporada».
- **T4.** «Guardar como vista» abre UI-SCR-018 con nombre y tipo. Estática conserva la estructura capturada. Dinámica sigue el modelo y, cuando cambia, muestra una marca en el explorador y una previsualización de diferencias antes de incorporar cambios. Las vistas aparecen bajo su documento en el explorador.

## Componentes

Tabla del diagrama (componente de 005 con niveles de 006), trazos de relación con tres estilos, leyenda, menú de detalle, contador de relacionadas, panel de exploración en el inspector y diálogo de guardado.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Previsualización | Exploración activa | Tablas atenuadas con borde discontinuo y etiqueta textual; nada se guarda hasta incorporar. |
| Ciclo detectado | Recorrido vuelve a una tabla | La tabla no se duplica; el inspector indica «ciclo: vuelve a A». |
| Sin relacionadas | Profundidad o filtros sin resultados | «No hay tablas relacionadas con estos filtros». |
| Vista dinámica desactualizada | Cambio estructural del modelo | Marca en el explorador y diferencias antes de incorporar. |
| Nivel fijado | Tabla con nivel propio | Candado con texto en la cabecera. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-024 | RF-054 | Fijar una tabla en completo y cambiar el zoom: solo cambian las demás y el candado es visible y anunciado. |
| UI-TEST-025 | RF-055 | Los tres trazos se distinguen en escala de grises y con la leyenda. Aceptar una sugerencia la deja discontinua y no crea clave foránea. |
| UI-TEST-026 | RF-055a | Desde Pedidos, previsualizar Clientes de otra vista y cerrar: la vista no cambia. Incorporarla muestra la relación sin duplicar la tabla. |
| UI-TEST-027 | RF-055b | Con un ciclo de tres tablas, previsualizar a uno, dos y tres niveles: la tabla de origen no se duplica. Escape restaura la vista exacta. |
| UI-TEST-028 | RF-055c | Guardar una vista dinámica, cambiar el modelo y abrirla: aparece la marca y la previsualización de diferencias. |

## Reglas UXEF aplicadas

UX-NAV-002, UX-INT-005, UX-INT-003, UX-DATA-005, UX-A11Y-003, UX-A11Y-005, UX-VIS-002.

## Aviso de tablas afectadas (RF-055f)

Comportamiento aprobado por el promotor el 22-12-2026. Reutiliza el diálogo de diferencias de 010 (UI-SCR-008), sin pantalla nueva. Si la propuesta incluye tablas afectadas, encima de las diferencias aparece el aviso «Este cambio afecta también a otras tablas que comparten la definición:» con la lista de nombres y el diálogo pide confirmación con «Aplicar». «Cancelar» o Escape no cambian la fuente. El aviso es texto, se anuncia al abrir el diálogo y no depende del color. La interfaz solo presenta la lista que calcula Go.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-084 | RF-055f | Renombrar una columna de un parcial compartido muestra las otras tablas; cancelar no cambia la fuente y aplicar cambia el parcial. |

UI-TEST-084 se verifica como prueba de componente del diálogo; el recorrido completo desde la pantalla es UI-TEST-087 (UI-DEC-022).

## UI-DEC-023 · Aviso de expresiones sin reescribir (RF-055i)

Comportamiento aprobado por el promotor el 22-12-2026. La presentación es decisión del implementador, pendiente de revisión. Mismo diálogo de diferencias (UI-SCR-008). Si la propuesta incluye expresiones afectadas, encima de las diferencias aparece el aviso «Estas expresiones usan el nombre anterior y no se reescriben:», con una línea por expresión (tabla o parcial y expresión). Es texto, se anuncia al abrir el diálogo y no depende del color. «Aplicar» confirma; «Cancelar» o Escape no cambian la fuente.

El botón de aplicar cuenta lo que se aplicará (ocurrencias marcadas, grupos seguros o, en otro caso, los cambios listados) y concuerda en número: «Aplicar 1 cambio», «Aplicar 2 cambios».

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-090 | RF-055i | Renombrar una columna usada en un `check` muestra la expresión; cancelar no cambia la fuente y aplicar renombra sin reescribirla. |
| UI-TEST-091 | RF-055h | El botón del diálogo cuenta los cambios listados y usa el singular con uno. |

## UI-DEC-022 · Selección y edición de columnas

Comportamiento aprobado por el promotor el 22-12-2026 (RF-055h). Las decisiones de interacción son del implementador, pendientes de revisión del promotor. Sin pantalla nueva.

- **A · Lista de columnas en el inspector de la tabla**, con edición en cada fila. Cabe mal con muchas columnas y crea una segunda forma de seleccionar.
- **B · La columna es un elemento seleccionable más** (elegida). En el lienzo, la primera pulsación selecciona la tabla, como hasta ahora; con la tabla o una de sus columnas seleccionada, pulsar una fila selecciona esa columna (Ctrl o Mayús suman). También se selecciona en la vista estructurada, donde cada tabla contiene sus relaciones y después sus columnas. El inspector reutiliza la sección «Edición»: «Renombrar (F2)» y «Borrar columna», un campo «Tipo de dato» con «Cambiar tipo», y el estado de nulabilidad con un botón para cambiarlo.
- La fila seleccionada del lienzo se marca con contorno y fondo, no solo con color. El inspector nombra la columna como `tabla.columna`.
- Con una columna seleccionada no se ofrecen mover, redimensionar ni estilo: la columna se dibuja dentro de su tabla.
- La clave primaria no admite cambiar la nulabilidad: el botón se deshabilita con su motivo.
- Con el detalle «resumen» de un modelo muy grande, o a un nivel de zoom que no muestra columnas, la selección se hace en la vista estructurada.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-085 | RF-055h | Pulsar una tabla la selecciona; pulsar después la fila de una columna selecciona la columna, la marca y muestra sus operaciones. |
| UI-TEST-086 | RF-055h | Solo con teclado: desde la vista estructurada, renombrar, cambiar tipo y nulabilidad y borrar una columna con diferencias; «Deshacer» la recupera. |
| UI-TEST-087 | RF-055f, RF-055h | Renombrar desde la pantalla una columna de un `TablePartial` compartido nombra las otras tablas; cancelar no cambia la fuente y aplicar cambia el parcial. |
| UI-TEST-088 | RF-055h | En un documento de solo lectura, las operaciones de la columna aparecen deshabilitadas con su motivo. |
| UI-TEST-089 | RF-055h, RF-049 | Renombrar una columna referenciada muestra la referencia en las diferencias y la actualiza sin avisar de tablas afectadas; un nombre de columna repetido se explica como duplicado. |

## UI-DEC-035 · Tarjeta de tabla con icono de familia

Aprobado por el promotor el 27-12-2026 (estilo B de la maqueta de tablas). Cabecera tintada con borde superior de color y nombre centrado; filas con icono de familia a la izquierda, nombre, marcas y tipo a la derecha. Iconos Lucide: número `hash`, texto `type`, fecha y hora `clock`, sí o no `toggle-left`, enumeración `list`, JSON `braces`, binario `binary`, identificador `id-card`, otro `circle-dashed`; clave primaria `key-round`, foránea `link`, único `fingerprint`, índice `zap`; zona de grupo `layers`. Se pintan como máscaras CSS compartidas, no como un SVG por celda. La elección de iconos de binario, identificador y otro es **sin aprobar**.

**Sin aprobar:** las medidas de la tarjeta (cabecera 32, fila 24, texto 13 y 12) son unidades de la escena y no crecen con el tamaño de la interfaz; se agrandan con el zoom.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-120 | RF-054b, RF-054d | Las filas muestran icono de familia, marcas, tipo y «?» según el nivel, con nombre accesible completo. |
| UI-TEST-121 | RF-054e | Las tablas toman el color de la fuente, del grupo o del área; un ajuste manual manda; la zona de un grupo lleva su nombre y color. |
| UI-TEST-122 | RF-054f | Nombres largos se abrevian sin cortar filas y se leen completos al pasar el puntero. |
| UI-TEST-140 | RF-054g | La enumeración es una tarjeta con cabecera de color, icono de lista y una fila por valor. |
| UI-TEST-141 | RF-054h | En claro y oscuro, la línea de relación calculada cumple 3:1 sobre el lienzo y su etiqueta 4,5:1. |


## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 1.
