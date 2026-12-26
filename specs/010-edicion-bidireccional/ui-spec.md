# Especificación UX/UI · 010 Edición bidireccional

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define el historial compartido entre código y lienzo, el renombrado multidocumento, la aplicación de grupos de cambios y el comportamiento de las operaciones gráficas que la fuente no admite. Requiere ampliar el contrato con una pestaña Historial en el panel inferior.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Volver a un estado anterior | USR-001, USR-002 · frecuente | Panel inferior › Historial | Documento en el estado elegido, sin perder el abandonado. |
| T2 · Renombrar en varios documentos | USR-001, USR-002 · ocasional | F2 sobre un elemento o Editar › Renombrar | Referencias inequívocas actualizadas tras revisar diferencias. |
| T3 · Editar en el lienzo | USR-001 · diaria | Lienzo | Cambio reflejado en la fuente con la edición mínima, o motivo de por qué no se puede. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-020 | Historial del documento | UI-REG-009, pestaña | Junto a Problemas y Actividad, siempre del documento activo (UI-DEC-013). |
| UI-SCR-008 | Diferencias antes de aplicar | UI-REG-012, diálogo | Contrato. Renombrado multidocumento (RF-049) y grupos de cambios (RF-089). |

Esquemas: [historial](design/wireframes/historial.md) y [renombrado](design/wireframes/renombrado.md).

## UI-DEC-013 · Ubicación del historial

- **Tarea comparada.** T1: tras varias ediciones en código y lienzo, volver al estado anterior a una reorganización. Caso de error: el estado elegido ya no se puede restaurar por retención.
- **A · Actividad en el panel lateral.** Mucho alto disponible, pero compite con Explorador y Estructura, que se usan a la vez que se edita.
- **B · Pestaña Historial en el panel inferior** (elegida). Está junto a Problemas y Actividad, que también se refieren al documento activo, y no tapa la navegación. Cada entrada muestra hora, origen (código o lienzo) y descripción del grupo de operaciones. Elegir una entrada previsualiza ese estado en el documento con la etiqueta «Previsualización del historial»; Restaurar lo aplica y Escape vuelve al actual. El estado abandonado queda como versión recuperable (RF-012).
- **Cambio de contrato, aplicado el 19-12-2026.** Añadir `historial-del-documento` a UI-REG-009 y la pantalla UI-SCR-020.

## Recorridos y foco

- **T1.** Ver la decisión UI-DEC-013. Ctrl+Z y Ctrl+Y siguen deshaciendo un grupo cada vez; el historial muestra la posición actual con una marca y texto.
- **T2.** F2 sobre un elemento abre el campo de nombre en línea. Entrar comprueba duplicados y, si hay referencias en otros documentos, abre UI-SCR-008 con las ocurrencias agrupadas por documento y casillas marcadas. Las ambiguas aparecen sin marcar y deshabilitadas con su motivo. Aplicar crea un punto recuperable (RF-049).
- **T3.** Lo que la matriz de RF-116 admite se aplica al momento y la fuente se actualiza con la edición mínima. Lo que no admite aparece deshabilitado con su motivo en la información emergente y en el inspector. Con la escena obsoleta, los cambios gráficos no vinculables se deshabilitan con «La vista está obsoleta: corrige la fuente» y la edición textual sigue disponible (RF-ACL-075).
- **Grupos de cambios.** Si una operación afecta a varios elementos o documentos, UI-SCR-008 muestra los grupos con su estado: aplicable, bloqueado con motivo o independiente. Solo se aplican los seguros con confirmación; un grupo que falla se revierte y se informa (RF-089).

Las columnas DBML son seleccionables y usan esta misma sección «Edición» (RF-055h y UI-DEC-022 de [006](../006-dbml/ui-spec.md)).

## Redimensionar en el lienzo (aprobado el 24-12-2026)

- **Asas** en las cuatro esquinas y los cuatro lados del elemento seleccionado, con objetivo de 24×24 px.
- **Teclado.** Alt+flecha derecha o izquierda cambia el ancho y Alt+flecha abajo o arriba el alto, 1 paso de cuadrícula; con Mayús, 10. La esquina superior izquierda no se mueve.
- **Mínimo** 24×24; un elemento que ya es menor no crece al tocarlo.
- **Proporción.** Los eventos y las compuertas de BPMN mantienen la proporción, con asas y con teclado: manda el eje pedido y el otro lado se escala.
- **Alcance.** DBML y BPMN. En Mermaid aparece deshabilitado con su motivo. Se vuelve atrás con deshacer.

## Separación y anchura en secuencias (aprobado el 24-12-2026)

En una secuencia se ajustan la separación y la anchura de los participantes, con arrastre y Alt+flechas, sin reordenarlos. Se guarda en el complemento (la fuente no cambia), se deshace y se rehace, y en solo lectura no se ofrece. La exportación no usa el complemento.

El gesto concreto es una **propuesta sin aprobar**:

- **Arrastrar la cabecera** de un participante cambia su separación; los de su derecha le acompañan. No puede acercarse al anterior a menos de 8 unidades.
- **Asa** en el borde derecho de la cabecera seleccionada: cambia la anchura sin mover el centro (mínimo 24).
- **Teclado**, con el lienzo enfocado: flechas izquierda y derecha cambian la separación y Alt+flechas la anchura; con Mayús, 10 pasos. El inspector lo anuncia junto a «Mover».
- Un participante fijado no se arrastra ni se ensancha.

## Geometría en archivos BPMN con DI (aprobado el 24-12-2026)

Con BPMN DI, mover y redimensionar en el lienzo escriben la geometría en el archivo. La primera vez de cada documento se muestra el cambio y se pide confirmación; la fuente no se daña (solo cambian los valores afectados) y se puede deshacer. Sin DI, y para los elementos sin forma, se usa el complemento.

Detalles, **propuesta sin aprobar**:

- La confirmación es el diálogo de diferencias (UI-SCR-008) con el título «Escribir la geometría en el archivo»; «Cancelar» devuelve los elementos a su sitio. «La primera vez» cuenta por documento mientras la aplicación está abierta; no se guarda.
- Además de los `Bounds` de la forma, se actualizan su etiqueta (`BPMNLabel`), que la acompaña, y el primer o último punto de las aristas conectadas, que conserva su posición relativa. Los puntos intermedios no cambian.
- Los valores se redondean a dos decimales.
- Si el complemento guardaba posición o tamaño de un elemento escrito, se retiran para que no tapen la fuente.
- Ctrl+Z en el lienzo deshace el último gesto, esté en la fuente o en el complemento; rehacer vuelve a escribir la misma geometría.
- Reorganizar sigue escribiendo solo en el complemento.

## Componentes

Lista cronológica con marca de posición, previsualización del estado, campo de renombrado en línea, diálogo de diferencias con casillas agrupadas y motivo de deshabilitado.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Previsualización del historial | Entrada elegida | Etiqueta textual; el documento no cambia hasta Restaurar. |
| Estado no restaurable | Retención agotada | Entrada atenuada con «Ya no disponible» y su motivo. |
| Nombre duplicado | Renombrado a un nombre existente | Error junto al campo; se conserva el nombre anterior. |
| Referencia ambigua | Varias interpretaciones | Ocurrencia sin marcar y deshabilitada con motivo. |
| Grupo bloqueado | Dependencias o conflicto | En UI-SCR-008, bloqueado con motivo; no se aplica. |
| Operación no admitida | Matriz de RF-116 | Control deshabilitado con motivo. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-040 | RF-011 | Editar en código y en lienzo, elegir una entrada del historial, previsualizar, pulsar Escape y después restaurar: el estado abandonado aparece como versión recuperable. |
| UI-TEST-041 | RF-049 | Renombrar una tabla referenciada en tres documentos: las ocurrencias ambiguas aparecen deshabilitadas con motivo; aplicar crea un punto recuperable. |
| UI-TEST-042 | RF-116 | Una operación que la matriz no admite aparece deshabilitada y Narrador lee su motivo. |
| UI-TEST-043 | RF-ACL-075 | Con la escena obsoleta, mover una tabla está deshabilitado con motivo y el texto sigue editable. |
| UI-TEST-044 | RF-089 | Aplicar un grupo con un elemento bloqueado: solo se aplican los seguros tras confirmar y el informe nombra el bloqueado. |

## Reglas UXEF aplicadas

UX-INT-002, UX-INT-003, UX-INT-004, UX-INT-005, UX-A11Y-005, UX-NAV-005.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 2.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
