# Especificación UX/UI · 014 Ingeniería inversa

Propuesta del 19-12-2026 · Lote 4 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define la importación del catálogo, la revisión de cambios detectados, la programación de comprobaciones, los avisos con su importancia, reglas y exclusiones, y la exploración del linaje.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Importar un catálogo | USR-004 · ocasional | Conexión › Importar catálogo… | Modelo con los objetos elegidos y sus dependencias. |
| T2 · Revisar un cambio detectado | USR-004 · semanal | Aviso o actividad Cambios del catálogo | Cambio incorporado, descartado o pendiente, sin aplicar nada sin confirmar. |
| T3 · Programar comprobaciones | USR-004 · rara | Conexión › Comprobaciones | Intervalo, días, franjas y zona; próxima ejecución visible. |
| T4 · Ajustar reglas y exclusiones | USR-004 · rara | Cambios del catálogo › Reglas | Importancia y notificaciones a la medida del proyecto. |
| T5 · Seguir el linaje de una columna | USR-004 · ocasional | Columna › Ver linaje | Dependencias ascendentes y descendentes con su transformación. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-028 | Importación de catálogo | UI-REG-006, pestaña | Selección jerárquica con dependencias y previsualización (UI-DEC-018). |
| UI-SCR-003 | Comparación de esquemas | UI-REG-006, pestaña | Contrato. Cambios entre la importación anterior y el catálogo actual (RF-059). Compartida con 015. |
| UI-SCR-029 | Reglas y exclusiones de avisos | UI-REG-006, pestaña | Reglas del proyecto y exclusiones personales (RF-059f, RF-059g, RF-059l). |
| UI-SCR-009 | Conexión › Comprobaciones | UI-REG-012 | Contrato. Programación (RF-059a, RF-059b). |

Esquemas: [importación de catálogo](design/wireframes/importacion-catalogo.md) y [avisos](design/wireframes/avisos.md).

## UI-DEC-018 · Importación del catálogo

- **Tarea comparada.** T1: importar el esquema `ventas` con las tablas que empiezan por `fac_` y sus dependencias ascendentes hasta profundidad 2. Caso de error: sin permiso de lectura en el esquema `auditoria`.
- **A · Asistente modal de cuatro pasos.** Guía, pero obliga a volver atrás para ver cómo cambia la selección al variar la profundidad.
- **B · Pestaña de importación** (elegida, coherente con UI-DEC-015). Izquierda: árbol esquema › tipo › objeto con casillas y filtros por nombre y tipo. Centro: dependencias con dirección (ascendentes, descendentes o ambas) y profundidad, y el recuento resultante, que se actualiza al momento. Derecha: perfil reutilizable sin credenciales y la casilla «Conservar definiciones completas», desmarcada, con su advertencia de datos sensibles (RF-058). Lo no legible por permisos aparece en el árbol como «Sin permiso de lectura» y no se puede marcar.

## UI-DEC-019 · Descartar un aviso

- **Tarea comparada.** T2: descartar un cambio de tipo en una columna que el equipo acepta temporalmente. Caso de error: la diferencia vuelve a cambiar después del descarte.
- **A · Descartar simple y configuración aparte.** Un clic, pero obliga a ir a otra pantalla para elegir el alcance y lo hace invisible.
- **B · Menú Descartar con alcance** (elegida). «Descartar ▾» ofrece «Durante…» (plazo), «Mientras no cambie» y «Siempre (regla)», con un motivo opcional. Las reglas permanentes se ven y se eliminan en UI-SCR-029. Si la diferencia cambia, «Mientras no cambie» deja de aplicarse y el aviso vuelve. Las exclusiones son personales y nunca ocultan diferencias en la comparación manual (RF-059k, RF-059l).

## UI-DEC-021 · Renombrar y borrar vistas guardadas

Aprobado por el promotor el 22-12-2026 (RF-061c). Las acciones están en la fila de la vista, en el explorador (UI-REG-003).

- **Teclado.** Con el foco en la vista, F2 abre «Renombrar vista» y Supr abre «Borrar vista». La fila las anuncia como atajos.
- **Ratón.** Cada fila lleva dos botones de icono, Renombrar y Borrar, con nombre accesible que incluye el de la vista. No son paradas de tabulación: el árbol conserva una sola.
- **Renombrar.** Diálogo con el nombre actual seleccionado; Entrar confirma y Escape cancela. Un rechazo se explica en el diálogo, que sigue abierto. Al cerrar, el foco vuelve a la fila.
- **Borrar.** Confirmación que nombra la vista y dice que el modelo y las demás vistas no cambian y que no se puede deshacer. El foco inicial está en «Cancelar». Después de borrar, el foco pasa a la vista siguiente, a la anterior o, si no quedan, al modelo.
- **Solo lectura.** Con el documento abierto en solo lectura, los botones están deshabilitados y los diálogos no permiten confirmar. Con el documento cerrado, el servicio rechaza la acción y el diálogo lo explica.

## UI-DEC-024 · Retirar definiciones, recordatorios y notificaciones

**Propuesta del 23-12-2026, aprobada por el promotor el 24-12-2026.** La especificación exige las tres funciones (RF-058, RF-059e, RF-059h) y esta ui-spec no decía dónde estaban.

- **Retirar definiciones.** Con un documento DBML importado activo que conserva definiciones, la actividad Cambios del catálogo muestra cuántas son y «Retirar definiciones». Un diálogo explica que la estructura y el linaje se conservan y que no se puede deshacer. No consulta la base.
- **Recordatorios.** En UI-SCR-029, horas entre recordatorios por importancia; `0`, el valor inicial, no recuerda. Valen para todos los proyectos de la cuenta.
- **Notificaciones del sistema.** En Preferencias › Notificaciones (categoría de [001](../001-infraestructura/ui-spec.md)), un interruptor por importancia. Inicialmente activadas salvo la informativa, como hasta ahora.

## UI-DEC-025 · Vistas de la base de datos y panel de linaje

Vistas como elementos del diagrama y panel de linaje: aprobado por el promotor. La colocación y los controles concretos son **propuesta sin aprobar**.

- Cada vista es un nodo con el subtítulo «Vista de la base de datos» o «Vista materializada», sus columnas como líneas y un trazo de raya y punto, con entrada en la leyenda, hacia cada tabla o vista de la que depende. El botón «Vistas de la base» de la barra del diagrama las oculta o muestra.
- Las vistas empiezan en una columna a la derecha de las tablas; se pueden mover y la posición se guarda como la de cualquier elemento. En una vista de trabajo filtrada solo aparecen las que dependen de alguna tabla visible.
- El inspector lista las vistas (cada una se selecciona con teclado) y, con una tabla, vista o columna seleccionada, ofrece «Linaje»: dirección, profundidad y la lista de enlaces por nivel con su transformación; «(incierto)» marca los indeterminados. El diagrama resalta los elementos de la cadena con contorno.
- La exportación del diagrama y del linaje no incluye todavía estas vistas.

## UI-DEC-028 · Pulsar la notificación del sistema

RF-059e exige el acceso a la comparación desde el aviso; lo que sigue es **propuesta sin aprobar**.

- Pulsar el cuerpo de la notificación trae la ventana principal al frente y abre la comparación, igual que «Ver comparación»: la del documento DBML activo, sin cambiar de documento ni de proyecto y sin aplicar nada. Sin un documento DBML activo, el diálogo lo explica.
- Con la aplicación cerrada, la pulsación no abre la comparación.

## Recorridos y foco

- **T2.** El aviso muestra importancia con icono y texto (alta, media, baja, informativa), proyecto, conexión, objeto, primera y última detección y número de detecciones agrupadas (RF-059h). «Ver comparación» abre UI-SCR-003 en ese objeto sin aplicar nada. Desde la comparación: incorporar al modelo con diferencias y punto de restauración (RF-059), confirmar renombrados propuestos o dejar pendiente. Los avisos resueltos pasan al historial con motivo y fecha (RF-059i).
- **T3.** La sección Comprobaciones parte de «Manual». Al activar: al abrir el proyecto o periódicas, intervalo de 15 minutos a una semana, días, franjas y zona, con la próxima ejecución en hora local con fecha y zona. Pausar y reanudar por conexión. En producción se aplica UI-DEC-017. Un texto fijo recuerda que solo se comprueba con la aplicación y el proyecto abiertos (RF-059c).
- **T4.** UI-SCR-029 tiene dos listas: reglas del proyecto, ordenadas por ámbito con la que se aplica marcada, y exclusiones personales con su tipo y vigencia. Elegir un aviso muestra qué reglas lo clasifican (RF-ACL-065).
- **T5.** Reutiliza la exploración de relaciones de 006 (UI-DEC-009) a nivel de columna, con dirección y profundidad en el inspector y el tipo de transformación en cada arista. «Exportar linaje» sale por separado del diagrama.
- **Lectura parcial.** Si parte del catálogo no se pudo leer, la comparación lo marca como UI-EST-005 con la lista de lo no leído; no se infieren bajas allí (RF-ACL-064).

## Componentes

Árbol con casillas y estados por permiso, control de dirección y profundidad con recuento, menú Descartar con alcance, lista de avisos con importancia, programación con franjas y próxima ejecución, listas de reglas y exclusiones.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Leyendo catálogo | Importación o comprobación | Progreso en Actividad con Cancelar. |
| Sin permiso | Objeto o esquema no legible | Visible, no seleccionable, con motivo. |
| Resultado parcial | RF-ACL-064 | Partes no leídas listadas; sin bajas inferidas. |
| Aviso pendiente | Cambio detectado | En el centro de notificaciones y como indicador del proyecto. |
| Aviso resuelto | Incorporado, desaparecido o descartado | En el historial durante 30 días (RF-059j). |
| Comprobaciones en pausa | Pausa por conexión | Texto en la sección y en la lista de conexiones. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-071 | RF-061 | Cambiar la profundidad de dependencias actualiza el recuento sin cerrar la pestaña; un esquema sin permiso no se puede marcar y explica por qué. |
| UI-TEST-072 | RF-058 | «Conservar definiciones completas» empieza desmarcada y muestra la advertencia de datos sensibles. |
| UI-TEST-073 | RF-059e | Desde un aviso, «Ver comparación» abre el objeto sin aplicar cambios; la importancia se distingue sin color. |
| UI-TEST-074 | RF-059k | Descartar «Mientras no cambie» y modificar después la diferencia: el aviso vuelve; la comparación manual siempre la muestra. |
| UI-TEST-075 | RF-059b, RF-ACL-061 | Programar cada 15 minutos en otra zona: la próxima ejecución aparece en hora local con fecha y zona. |
| UI-TEST-076 | RF-ACL-064 | Con un esquema sin permiso, la comparación lo marca como no leído y no muestra sus tablas como bajas. |
| UI-TEST-083 | RF-061c | Solo con teclado: F2 en una vista la renombra y el selector de vista muestra el nombre nuevo; Supr y «Cancelar» no cambian nada; Supr y «Borrar vista» la quita, el foco pasa a otra fila y las tablas de la vista abierta siguen en pantalla. |

## Reglas UXEF aplicadas

UX-NAV-005, UX-INT-002, UX-INT-003, UX-INT-005, UX-FORM-003, UX-DATA-001, UX-DATA-004.

## Compartir sin definiciones (25-12-2026)

Decisión del promotor: casilla «Incluir definiciones completas», desmarcada por omisión, al exportar, publicar y convertir la carpeta en paquete. Detalles, propuesta sin aprobar:

- En Exportar solo aparece con el formato PDF; los demás formatos no pueden llevarlas. En Publicación afecta a PDF, HTML y Markdown. Se escriben en un apartado «Definiciones SQL» sin truncar.
- En Propiedades está junto a «Convertir en paquete .diagramas», con el aviso de que la carpeta original las conserva. Convertir un paquete en carpeta no las filtra.
- La elección no se recuerda ni se guarda en los perfiles. La CLI nunca las incluye.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 4.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
