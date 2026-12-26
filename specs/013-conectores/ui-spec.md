# Especificación UX/UI · 013 Conectores

Propuesta del 19-12-2026 · Lote 4 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define la gestión de conexiones, la identificación del entorno, la autorización de comprobaciones automáticas en producción, la petición de credenciales sin quitar el foco y la presentación de cada clase de fallo. Todas las conexiones son de solo lectura.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Crear o editar una conexión | USR-004 · ocasional | Actividad Conexiones › Nueva conexión | Conexión probada, del proyecto o de la biblioteca global. |
| T2 · Saber en qué entorno estoy | USR-004 · continua | Barra de estado y lista de conexiones | Entorno activo identificado por nombre, icono y color. |
| T3 · Autorizar comprobaciones en producción | USR-004 · rara | Conexión › Comprobaciones | Autorización explícita para esa conexión y sus horarios. |
| T4 · Aportar credenciales que faltan | USR-004 · ocasional | Aviso del centro de notificaciones | Comprobación reanudada sin haber perdido el foco. |
| T5 · Entender un fallo | USR-004 · ocasional | Estado de la conexión | Clase de fallo, política aplicada y acción posible. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| — | Actividad Conexiones | UI-REG-003 | Contrato. Lista con carpetas, etiquetas, favoritos y estado. |
| UI-SCR-009 | Conexión | UI-REG-012, diálogo | Contrato. Secciones General, Credenciales, Entorno y Comprobaciones (014). |
| UI-SCR-026 | Autorizar comprobaciones en producción | UI-REG-012, diálogo | Aceptación explícita (RF-CONEX-03, UI-DEC-017). |
| UI-SCR-027 | Credenciales | UI-REG-012, diálogo | Solo se abre por acción de la persona desde el aviso (RF-CRED-06). |

Esquema: [conexiones](design/wireframes/conexiones.md).

## UI-DEC-017 · Autorización de comprobaciones automáticas en producción

- **Tarea comparada.** T3: activar comprobaciones diarias de una conexión de producción. Caso de error: tras autorizarlas, se cambia el servidor de la conexión (RF-CONEX-04).
- **A · Casilla en la sección Comprobaciones.** Rápido, pero no muestra a qué se compromete la persona y se marca sin leer.
- **B · Diálogo de autorización** (elegida). Activar comprobaciones en una conexión de clase producción abre UI-SCR-026. Muestra conexión, entorno con su icono y texto, servidor y base de datos, franjas autorizadas, zona horaria y las tres próximas ejecuciones en hora local con fecha y zona (RF-ACL-061). «Autorizar» queda deshabilitado hasta marcar «Entiendo que se leerá el catálogo de producción en estos horarios». La autorización vale para esa conexión en este proyecto (RF-124).
- **Invalidación.** Al guardar un cambio sensible, la sección Comprobaciones pasa a «Suspendidas: la conexión cambió · [Revisar y autorizar]», y el centro de notificaciones añade un aviso. Lo mismo ocurre si cambia la zona del equipo (RF-ACL-061a).

## PR-013 · Interfaz de conexión y comprobación (aprobada el 24-12-2026)

- **PR-013-1 · Aviso antes de conectar a producción.** Diálogo de confirmación («Vas a conectar a producción», conexión, insignia del entorno y destino; «Cancelar» o «Conectar») antes de «Probar», «Comprobar ahora», «Importar catálogo» y «Comparar» con una conexión. Las comprobaciones automáticas no lo muestran (UI-DEC-017). Reenviar las credenciales rechazadas no vuelve a preguntar.
- **PR-013-2 · Desactivar el aviso.** Casilla «Avisar antes de conectar a las conexiones de «categoría»» en la sección Entorno, solo en categorías de producción. Al desmarcarla se confirma mostrando la lista de conexiones afectadas de esa categoría; sin confirmar no se puede guardar ni probar. Cambia la categoría (todas sus conexiones) al guardar. Forma de la confirmación, **propuesta sin aprobar**: bloque dentro de la misma sección, con la lista (biblioteca global y proyecto abierto), un texto que avisa de las conexiones de otros proyectos y una casilla de confirmación.
- **PR-013-3 · Reintentos.** Casilla «Reintentar automáticamente» y «Esperas en minutos» (1 a 16 valores de 1 a 1440) al principio de la sección Comprobaciones, también sin proyecto abierto porque son de la conexión.
- **PR-013-4 · «Comprobar ahora».** Botón en la fila de cada conexión, con proyecto abierto. Sin importaciones de la conexión solo lee el catálogo y lo dice. «Cancelar» descarta el resultado en la interfaz.

## UI-DEC-026 · Categorías de entorno

Categorías editables (nombre, color, icono, etiqueta y nuevas) sin borrar las que estén en uso: aprobado por el promotor. La forma de la pantalla y la regla de la única categoría son **propuesta sin aprobar**.

- En la actividad Conexiones, «Categorías de entorno» abre un diálogo con la lista (insignia, clase en texto) y «Nueva categoría». Cada fila tiene «Editar» y «Borrar», con el nombre de la categoría en su nombre accesible.
- El formulario pide nombre y etiqueta (obligatorios), color en formato #rrggbb (vacío: sin color), icono de una lista cerrada, clase (solo al crear; después se muestra como texto) y, en producción, el aviso antes de conectar. El color nunca va solo y la insignia se ve mientras se edita.
- «Borrar» pide confirmación. Si la categoría está en uso o es la única, el diálogo lo explica y no cambia nada.

## UI-DEC-027 · Suspender temporalmente las comprobaciones

Desarrolla UI-DEC-017. Las duraciones, los textos y la forma de reanudar son **propuesta sin aprobar**.

- Con la autorización vigente, la sección Comprobaciones ofrece «Suspender durante» (1 hora, 24 horas o 7 días) y «Suspender».
- Suspendida, muestra «Suspendidas temporalmente hasta {fecha y hora}» y «Reanudar». Reanudar no pide volver a autorizar. Al llegar la hora se reanudan solas.
- La fila de la conexión indica la suspensión y «Gestionar» abre la sección.

## Recorridos y foco

- **T1.** El diálogo abre en General con el foco en el nombre. Motor, servidor, puerto, base de datos y modo de autenticación. «Probar» lee solo el catálogo y muestra el resultado en línea. Un controlador ausente se nombra: «Falta el controlador ODBC Driver 18 for SQL Server» y no afecta a las demás conexiones (RF-122). «Guardar en la biblioteca global» decide el ámbito.
- **T2.** Cada conexión muestra su entorno con icono, etiqueta y color de la categoría; el color nunca va solo. La barra de estado muestra el entorno de la conexión activa y cambia al cambiar de conexión (RF-CONEX-02). Sacar una conexión de una categoría de producción pide confirmación con el nombre de ambas categorías (RF-124).
- **T3.** Ver UI-DEC-017. La sección permite suspender temporalmente sin perder la autorización.
- **T4.** Si una comprobación automática necesita credenciales, se omite y el centro de notificaciones añade un aviso sin abrir nada ni mover el foco. «Introducir credenciales» abre UI-SCR-027 con «Solo esta sesión» seleccionado y «Guardar en el almacén de Windows» desmarcado. Si el almacén no está disponible, la segunda opción aparece deshabilitada con motivo.
- **T5.** El estado de cada conexión usa la clase de RF-123 con texto: «Sin conexión · reintento 2 de 3 a las 10:42», «Credenciales rechazadas · reintentos suspendidos · [Revisar credenciales]», «Permiso insuficiente en ventas.facturas», «Tiempo de espera agotado (120 s)». «Comprobar ahora» se deshabilita con motivo si ya hay una lectura en curso y muestra su progreso (RF-CRED-05).

## Componentes

Árbol con carpetas, etiquetas y favoritos, insignia de entorno con icono y texto, diálogo por secciones, lista de próximas ejecuciones, casilla de aceptación, etiqueta de estado por clase de fallo.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Probando | «Probar» o «Comprobar ahora» | Progreso en línea con Cancelar. |
| Controlador ausente | RF-122 | Nombre del controlador; el resto de conexiones sigue. |
| Reintento pendiente | Fallo transitorio | Número de intento y hora del siguiente. |
| Reintentos suspendidos | Credenciales rechazadas o cuenta bloqueada | Acción para revisar credenciales. |
| Sin credenciales | Comprobación automática | Aviso sin foco (RF-CRED-06). |
| Autorización invalidada | Cambio sensible | Comprobaciones suspendidas con acción. |
| Modo restringido | RF-130 | Conectar y comprobar deshabilitados con motivo. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-065 | RF-CONEX-02 | Cambiar entre una conexión de desarrollo y una de producción: la barra de estado cambia de entorno con texto e icono, y es distinguible en escala de grises. |
| UI-TEST-066 | RF-CONEX-03 | Activar comprobaciones en producción: «Autorizar» está deshabilitado hasta marcar la casilla y el diálogo muestra las tres próximas ejecuciones con fecha y zona. |
| UI-TEST-067 | RF-CONEX-04 | Cambiar el servidor de una conexión autorizada: las comprobaciones quedan suspendidas con acción para volver a autorizar. |
| UI-TEST-068 | RF-CRED-06 | Mientras se escribe en el editor, una comprobación sin credenciales añade un aviso y el foco no se mueve. |
| UI-TEST-069 | RF-123 | Simular conectividad, credenciales rechazadas y permiso insuficiente: cada estado muestra su texto y su acción; Narrador lo lee. |
| UI-TEST-070 | RF-122 | Sin el controlador ODBC, la conexión que lo necesita lo nombra y otra conexión de PostgreSQL sigue funcionando. |

## Reglas UXEF aplicadas

UX-INT-001, UX-INT-002, UX-INT-007, UX-FORM-002, UX-FORM-005, UX-A11Y-003, UX-PLAT-002.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 4.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
