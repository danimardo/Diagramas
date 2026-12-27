# Especificación UX/UI · 005 Lienzo

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define el lienzo, la edición de estilos con su origen, la distribución, la división de paneles y ventanas, el minimapa y la vista estructurada. Requiere un cambio menor de contrato: alinear y distribuir en la barra del documento.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Colocar y alinear | USR-001 · diaria | Lienzo | Elementos movidos, alineados y ajustados a la cuadrícula. |
| T2 · Dar estilo | USR-001, USR-003 · frecuente | Selección | Estilo aplicado sin tocar la fuente, con su origen visible. |
| T3 · Reorganizar | USR-001 · ocasional | Barra del documento | Distribución automática o inteligente deshacible en un paso. |
| T4 · Trabajar en dos monitores | USR-001, USR-002 · frecuente | Pestaña | Código y lienzo en ventanas o paneles distintos. |
| T5 · Recorrer el diagrama sin ratón | Lectores de pantalla · según necesidad | Actividad Estructura | Llegar a una relación y oír sus extremos y cardinalidad. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-002 | Vista de documento | UI-REG-005 a UI-REG-008 | Contrato. Esta especificación concreta el lienzo y el inspector. |
| — | Vista estructurada | UI-REG-003 | Contrato, actividad Estructura (RF-105). |

Esquemas: [estilo en el inspector](design/wireframes/estilo.md) y [paneles divididos](design/wireframes/paneles.md).

## UI-DEC-010 · Edición de estilos

- **Tarea comparada.** T2: colorear las tablas de un esquema, cambiar el fondo de una y luego recuperar el color de la regla (CA-044). Caso de error: un color que no alcanza el contraste mínimo.
- **A · Diálogo de formato.** Agrupa todas las propiedades, pero tapa el lienzo y obliga a abrir y cerrar para comparar.
- **B · Sección Estilo en el inspector** (elegida). Cada propiedad muestra su valor y su origen: ajuste manual de la vista, ajuste manual del modelo, regla condicional, estilo reutilizable, tipo o tema (RF-044). Un ajuste manual se marca con un punto y tiene «Quitar ajuste». Con varios elementos seleccionados, las propiedades distintas muestran «Varios». El selector de color ofrece los tokens de categoría; un color libre se valida contra el contraste mínimo y se rechaza con explicación (RF-043). Estilos reutilizables y reglas condicionales se gestionan desde la misma sección.

## UI-DEC-010a · Gestión de estilos y reglas (26-12-2026, propuesta sin aprobar)

La sección Estilo añade el desplegable «Estilo reutilizable», que aplica un estilo a la selección, y el botón «Estilos y reglas», disponible también sin selección. Abre un diálogo con dos listas. Estilos: nombre editable, relleno, borde, texto y grosor, borrar y «Nuevo estilo». Reglas: condición (tipo de elemento o nombre contiene), valor, estilo, subir, bajar, borrar y «Nueva regla». «Guardar» escribe el conjunto entero; cancelar no cambia nada. Los estilos del proyecto no entran en deshacer.

## UI-DEC-011 · Reorganización

- **A · Previsualizar antes de aplicar.** Más control, pero añade un paso a una operación que ya es reversible.
- **B · Aplicar al momento con deshacer en un paso** (elegida). «Reorganizar» en la barra del documento ofrece Automática e Inteligente, para todo o para la selección. Antes se crea una versión (RF-010). Una confirmación transitoria (UI-REG-013) indica «Reorganizado · Ctrl+Z para deshacer». Las tablas fijadas muestran un alfiler con texto y no se mueven (UX-INT-003, operación reversible de bajo riesgo).

## Recorridos y foco

- **T1.** Flechas mueven 1 cuadrícula; Mayús+flechas, 10. Con varios seleccionados, «Alinear y distribuir» en la barra del documento. La cuadrícula magnética se activa en Ver. Un elemento enfocado muestra el foco con contorno de 2 px y 3:1 sobre el lienzo.
- **T2.** Ver UI-DEC-010. Copiar y pegar formato con Ctrl+Alt+C y Ctrl+Alt+V. Restablecer formato quita todos los ajustes manuales de la selección, con deshacer.
- **T4.** Arrastrar una pestaña a un borde divide el área. Por teclado, Ver › Dividir a la derecha, Dividir abajo, Mover a ventana nueva y Maximizar panel. Las distribuciones se guardan con nombre en Ver › Distribuciones y se restablece la inicial desde el mismo menú (RF-017).
- **T5.** La actividad Estructura lista elementos y, bajo cada uno, sus relaciones con destino y cardinalidad como texto: «cliente_id → clientes.id, muchos a uno». Seleccionar en la lista selecciona en el lienzo y en el código, y a la inversa; el lienzo desplaza la vista hasta el elemento si no está visible (RF-105).
- **Minimapa.** Botón en los controles flotantes; muestra el área visible y permite desplazarla con el puntero o con flechas cuando tiene el foco (PAR-015).

## UI-DEC-012 · Vista, mano y ajuste (26-12-2026)

Decisiones del promotor: RF-135 a RF-137. **Modificada el 27-12-2026** (mano inteligente): la cinta (UI-DEC-040) ofrece en «Navegar» el conmutador «Mano», con icono de mano, activado por defecto (`aria-pressed`; activado muestra una marca ✓ y borde doble, además del fondo), y el botón «Ajustar a la ventana». La mano activada desplaza al arrastrar el fondo y sigue dejando seleccionar y mover (RF-136). Espacio mantenido es la mano pura temporal; no actúa con el foco en un campo, en el editor o en un diálogo, ni sobre un botón enfocado con el teclado. La marca y el atajo Ctrl+0 son **propuesta sin aprobar**.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-096 | RF-135 | Un modelo de varias decenas de tablas se abre entero y centrado; reabierto con menos del 10 % de los elementos a la vista, o ninguno, se centra, y con el 10 % o más conserva la vista. |
| UI-TEST-097 | RF-136 | Con la mano (por defecto), arrastrar el fondo desplaza, pulsar selecciona, arrastrar una tabla la mueve y Mayús + arrastrar selecciona con recuadro; sin ella, arrastrar el fondo selecciona. Con Espacio, arrastrar sobre una tabla desplaza sin moverla ni seleccionar. Espacio en el editor escribe. |
| UI-TEST-098 | RF-137 | Alejado del contenido, «Ajustar a la ventana» y Ctrl+0 muestran todo sin cambiar fuente ni posiciones. |
| UI-TEST-099 | RF-138 | Pasar el puntero por una tabla, una relación o un participante destaca con grosor y contorno sus relaciones y extremos, sin cambiar la selección; con Espacio o arrastrando no destaca nada; con la mano inteligente sí. |

## UI-DEC-040 · Cinta del documento (promotor, 27-12-2026)

Aprobada la opción «A · Grupos, sin pestañas» de la maqueta del 27-12-2026. Sustituye las dos filas de botones del lienzo y el botón flotante «Distribución». Requiere el cambio de UI-REG-005 del contrato visual.

| Grupo | Contenido |
|---|---|
| Navegar | Mano y Ajustar, con icono grande. |
| Vista guardada | Selector de vista, Guardar como vista y Volver al modelo (DBML). |
| Mostrar | Detalle (grande, DBML), Cuadrícula, Minimapa, Indicadores, Sugeridas, Vistas de la base (si hay) y Leyenda (DBML). |
| Organizar | Reorganizar (grande), Alinear, Fijar, Quitar formato y, mientras calcula, Cancelar. |
| Ventana | Distribución (grande). |

Detalles **sin aprobar**: la conversión de secuencias es un grupo «Convertir»; la etiqueta de familia de Mermaid va al final de la cinta; el plegado usa un botón con flecha; los grupos pasan enteros a «Más», empezando por la derecha; los avisos de estado siguen bajo la cinta, en el diagrama; con el lienzo en otra ventana, la principal muestra solo «Ventana»; en pestañas con el código a la vista, los grupos del diagrama no salen (sus acciones necesitan el diagrama delante); si la cinta se plegó sola por falta de anchura, «Desplegar» está apagado y dice por qué; los botones de texto corto («Ajustar», «Alinear», «Convertir») conservan su nombre completo accesible; «Restablecer formato» pasa a llamarse «Quitar formato».

## UI-DEC-041 · División inicial (promotor, 27-12-2026)

Código a la izquierda y diagrama a la derecha, al 50 % (RF-150). Por debajo de 1024 px de ancho de ventana, pestañas. **Sin aprobar**: la distribución que la persona elija se recuerda en este equipo entre sesiones; una sesión anterior a este cambio no guardaba ninguna, así que se trata como «nunca eligió».

## UI-DEC-042 · Globos de ayuda e interrogación (promotor, 27-12-2026)

Tooltip propio con nombre, atajo y una frase (y el motivo si el botón está apagado); Toggletip para explicaciones largas (RF-153, RF-154). Retardo de 500 ms con el puntero e inmediato al llegar con el teclado (**sin aprobar**). Los indicadores de la barra de estado que no son botones conservan su `title`.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-150 | RF-150 | Un documento se abre dividido al 50 %; en pestañas por debajo de 1024 px; la distribución elegida se conserva al recargar y «Restablecer» vuelve a la división. |
| UI-TEST-151 | RF-151 | A 1024 × 640 y 512 × 320, los menús de la cinta quedan dentro de la ventana. |
| UI-TEST-152 | RF-152 | La cinta agrupa las acciones, se recorre con flechas con una sola parada de tabulación, se pliega y lo recuerda, y a 1024 px no desborda. |
| UI-TEST-153 | RF-153 | El globo aparece al pasar el puntero y con el teclado, se alcanza con el puntero, se cierra con Escape y en un botón apagado dice el motivo sin actuar. |
| UI-TEST-154 | RF-154 | La interrogación abre y cierra su explicación con teclado. |
| UI-TEST-155 | RF-155 | La cinta tiene una interrogación por grupo que la necesita y una sola plegada, dentro de la única parada de tabulación; en los paneles se abren con teclado y en un diálogo Escape no lo cierra. |

## UI-DEC-043 · Colocación de las interrogaciones (promotor, 27-12-2026, punto 4)

Desplegada, la cinta pone la interrogación junto al rótulo del grupo (Vista guardada, Mostrar y Organizar); plegada o sola por falta de ancho, una junto al botón de plegar. En paneles y diálogos va junto al título o al control que explica. Una explicación con varios asuntos los separa con su nombre. **Sin aprobar**: los textos, qué grupos la llevan y las colocaciones concretas.

## Estructura agrupada de DBML (RF-105a)

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-123 | RF-105a | Los encabezados de grupo y área muestran color y recuento; cada tabla, sus relaciones; al abrirla, campos y relaciones. Todo con teclado. |
| UI-TEST-124 | RF-105a | Filtrar por tabla y por campo deja solo lo que coincide; borrar el filtro restaura el árbol. |


## Componentes

Lienzo con cuadrícula, contorno de selección, asas de redimensionado, alfiler de fijado, minimapa, menú de reorganización, menú de alineación, selector de color con tokens y validación de contraste, lista de propiedades con origen, división de paneles y menú de distribuciones.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Selección múltiple | Más de un elemento | Inspector con «Varios»; alineación disponible. |
| Elemento fijado | Alfiler | Excluido de la reorganización; texto «fijado» en el nombre accesible. |
| Operación no admitida | Matriz de RF-116 | Control deshabilitado con su motivo. |
| Color sin contraste | Color libre por debajo del mínimo | Rechazado con el contraste obtenido y el exigido. |
| Escena obsoleta | RF-102 | Cambios gráficos no vinculables deshabilitados con motivo (RF-ACL-075). |
| Movimiento reducido | Efectos o sistema | Zoom, encuadre y reorganización sin animación (PAR-018). |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-029 | RF-044 | Cambiar el fondo de una tabla: el inspector muestra «ajuste manual» y el borde «regla»; quitar el ajuste recupera el color de la regla. |
| UI-TEST-030 | RF-043 | Introducir un color libre sin contraste: se rechaza con explicación. La fuente no cambia byte a byte tras aplicar estilos. |
| UI-TEST-031 | RF-107 | Fijar dos tablas, reorganizar con Inteligente y deshacer con un Ctrl+Z: las fijadas no se mueven y todo vuelve al estado anterior. |
| UI-TEST-032 | RF-017 | Solo con teclado, dividir código y lienzo, mover el lienzo a una ventana nueva y restablecer la distribución inicial. |
| UI-TEST-033 | RF-105 | Con Narrador y sin ratón, recorrer 50 tablas en Estructura, llegar a una relación, oír extremos y cardinalidad y seleccionarla: el lienzo la destaca. |
| UI-TEST-034 | PAR-015 | El minimapa muestra el área visible y la desplaza con flechas. |

## Reglas UXEF aplicadas

UX-INT-003, UX-INT-005, UX-INT-006, UX-LAYOUT-006, UX-A11Y-002, UX-A11Y-003, UX-A11Y-004, UX-A11Y-006.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 2.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
