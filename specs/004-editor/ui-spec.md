# Especificación UX/UI · 004 Editor

Propuesta del 19-12-2026 · Lote 1 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define el editor de código, los diagnósticos en línea y en el panel inferior, las correcciones y la búsqueda. La búsqueda en proyecto **requiere ampliar el contrato** con una actividad nueva (UI-DEC-007).

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Escribir y corregir | USR-001, USR-002 · continua | Pestaña de documento | Errores visibles en su posición sin perder texto ni cursor. |
| T2 · Aplicar una corrección | USR-002 · frecuente | Diagnóstico con corrección | Corrección aplicada y deshacible. |
| T3 · Buscar en el proyecto | USR-001, USR-003 · frecuente | Ctrl+Mayús+F | Resultados agrupados por proyecto y documento; al elegir uno, se ve en código y lienzo. |
| T4 · Buscar en el documento | Todas · continua | Ctrl+F | Coincidencias resaltadas y navegables. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-002 | Vista de documento | UI-REG-006 | Contrato. Esta especificación concreta el editor de código. |
| UI-SCR-015 | Búsqueda en proyecto | UI-REG-003 | Resultados persistentes junto al documento (UI-DEC-007). |
| UI-SCR-016 | Vista previa de correcciones | UI-REG-012, diálogo | Corrección colectiva con diferencias (RF-051). |

Esquemas: [editor y diagnósticos](design/wireframes/editor-diagnosticos.md) y [búsqueda](design/wireframes/busqueda.md).

## UI-DEC-007 · Ubicación de la búsqueda en proyecto

- **Tarea comparada.** T3: buscar IdCliente, revisar tres resultados uno tras otro y volver al primero (CA-048). Caso de error: expresión regular inválida.
- **A · Pestaña «Resultados» en el panel inferior.** Aprovecha una región existente y deja ancho al documento, pero comparte espacio con Problemas, tiene poca altura para un árbol agrupado y el campo de búsqueda queda lejos de los resultados.
- **B · Actividad «Buscar» en el panel lateral** (elegida). Campo, filtros y árbol de resultados en la misma columna. Al elegir un resultado, el documento se enfoca y el elemento se resalta en el lienzo, y el panel conserva consulta, posición y selección (UX-NAV-005). La expresión inválida se explica bajo el campo y no lanza la búsqueda.
- **Cambio de contrato, aplicado el 19-12-2026.** Añadir `busqueda` a UI-REG-002 y `resultados-de-busqueda` a UI-REG-003, y la pantalla UI-SCR-015 al módulo de documentos.

## UI-DEC-008 · Acceso a las correcciones

- **A · Solo desde el panel Problemas.** Un único sitio, pero obliga a salir del texto.
- **B · En el editor y en el panel** (elegida). Un icono en el margen de la línea y Ctrl+. abren un menú con las correcciones de esa posición. El panel Problemas ofrece las mismas y «Corregir todos los de este tipo». Una corrección individual se aplica al momento y se deshace con Ctrl+Z. Una colectiva abre UI-SCR-016 con las diferencias y casillas por cambio. Si una corrección exige elegir entre interpretaciones de negocio, no se aplica sola: se presentan las opciones (RF-051, CA-051).

## Recorridos y foco

- **T1.** Los diagnósticos aparecen subrayados en su rango con un icono de gravedad en el margen. Las cuatro gravedades se distinguen por icono, forma del subrayado y texto, no solo por color: error (cruz, ondulado), advertencia (triángulo, ondulado), recomendación (bombilla, punteado) e información (círculo, punteado). Con el cursor sobre el rango, F8 y Mayús+F8 saltan al siguiente o anterior y anuncian el mensaje. Una respuesta tardía de otra revisión no cambia ni el texto ni el cursor (CA-BASE-004).
- **T2.** El foco vuelve al editor tras aplicar. Una confirmación transitoria (UI-REG-013) indica «1 corrección aplicada · Ctrl+Z para deshacer».
- **T3.** Ctrl+Mayús+F abre la actividad Buscar con el texto seleccionado precargado. Filtros: ámbito (documento, abiertos, proyecto), tipo de elemento, coincidencia exacta, mayúsculas y expresión regular. Los resultados se agrupan por proyecto y documento con recuento. Superar el tope de VAL-003 muestra «Se muestran los primeros N resultados» sin bloquear la edición.
- **T4.** Ctrl+F abre un buscador flotante en la esquina superior del editor, con recuento «3 de 12», Entrar y Mayús+Entrar para navegar y Escape para cerrar devolviendo el foco al texto.

## Componentes

Editor de código con margen de iconos (componente propio de 004, con tokens del sistema), subrayados por gravedad, menú de correcciones, buscador flotante, campo de búsqueda con filtros, árbol de resultados con recuento y vista de diferencias compartida con 002, 010 y 015.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| UI-EST-001 analizando | Revisión nueva pendiente de diagnóstico | Sin indicador durante los primeros 500 ms; después, «Analizando…» en la barra de estado. |
| Sin problemas | Revisión vigente sin diagnósticos | «Sin problemas en la fuente» en el panel. |
| UI-EST-004 obsoleto | Error sin corregir | La vista previa indica que está obsoleta (RF-106). |
| Sin resultados | Búsqueda vacía | «Sin coincidencias» y sugerencia de ampliar el ámbito. |
| Expresión inválida | Regex no válida | Mensaje bajo el campo; no se ejecuta (VAL-001). |
| Resultados truncados | Tope de VAL-003 | Aviso con el número mostrado y opción de acotar. |
| Regla desactivada | Preferencias › Editor | Sus diagnósticos desaparecen en la siguiente revisión. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-014 | RF-106 | En ambos temas, palabras clave, literales y comentarios se distinguen con 4,5:1; un error aparece subrayado en su rango y desaparece al corregirlo. |
| UI-TEST-015 | RF-050 | Las cuatro gravedades se distinguen en escala de grises y Narrador anuncia la gravedad y el mensaje con F8. |
| UI-TEST-016 | RF-051 | Completar un delimitador con Ctrl+. y deshacer con Ctrl+Z. Una tabla sin clave no recibe una clave inventada. |
| UI-TEST-017 | RF-048 | Buscar IdCliente en el proyecto: resultados agrupados por proyecto y documento; elegir uno enfoca el código y resalta el elemento en el lienzo; volver al panel conserva la consulta y la selección. |
| UI-TEST-018 | VAL-001 | Escribir una expresión regular inválida: mensaje bajo el campo y ninguna búsqueda lanzada. |
| UI-TEST-019 | CA-BASE-004 | Introducir un error y corregirlo antes del primer diagnóstico: la respuesta tardía no repone el error ni mueve el cursor. |

## Reglas UXEF aplicadas

UX-NAV-005, UX-INT-004, UX-INT-006, UX-DATA-002, UX-DATA-005, UX-A11Y-002, UX-A11Y-003, UX-A11Y-005.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 1.
