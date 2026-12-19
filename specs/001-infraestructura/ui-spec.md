# Especificación UX/UI · 001 Infraestructura

Propuesta del 19-12-2026 · Lote 1 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** 001 construye la ventana base con todas las regiones del contrato, la pestaña de Preferencias y los comportamientos globales de apariencia, efectos, idioma y foco. No cambia regiones ni navegación del contrato.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Primer arranque | Todas · una vez | Abrir la aplicación | Ventana en el idioma y tema del sistema, con Bienvenida abierta. |
| T2 · Cambiar apariencia, efectos o idioma | Todas · ocasional | Ayuda › Preferencias, Ctrl+, o barra de actividades | El cambio se aplica al momento y se conserva. |
| T3 · Trabajar solo con teclado | USR-001, USR-002 · diaria | Cualquier región | Llegar a cualquier control y volver al anterior. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-004 | Preferencias | UI-REG-006, pestaña | Se edita con detalle y conviene compararla con el documento abierto. |
| — | Ventana sin pestañas | UI-REG-006 | Estado vacío de la ventana base. |

Esquemas: [ventana base](design/wireframes/ventana-base.md) y [Preferencias](design/wireframes/preferencias.md).

## UI-DEC-004 · Organización de Preferencias

- **Tarea comparada.** Cambiar el tema y, días después, encontrar el intervalo de guardado automático. Caso de error: un valor fuera de rango.
- **A · Página única con secciones** y un índice de anclas. Todo a la vista con desplazamiento. Se vuelve larga cuando 002, 004, 013, 014 y 016 añadan sus secciones.
- **B · Categorías a la izquierda y búsqueda** (elegida). Una categoría visible cada vez, más un buscador que filtra ajustes de todas las categorías. Escala con las aportaciones de otras funcionalidades y la búsqueda evita recordar dónde está cada ajuste (UX-NAV-001, UX-NAV-003).
- **Guardado.** Cada ajuste se aplica y se guarda al cambiarlo, sin botón Guardar. Un valor inválido no se aplica: se explica junto al control y se conserva el valor anterior (UX-INT-001, UX-FORM-005).

Categorías iniciales y quién las rellena:

| Categoría | Contenido | Funcionalidad |
|---|---|---|
| General | Idioma (RF-069), inicio con Bienvenida o restaurar sesión (RF-006) | 001, 002 |
| Apariencia | Sistema, Claro y Oscuro (RF-092); Efectos (RF-093) | 001 |
| Guardado y recuperación | Guardado automático e intervalo (RF-002, RF-004), versiones (RF-009), almacenamiento (RF-088) | 002 |
| Editor | Reglas de diagnóstico por lenguaje (RF-050) | 004 |
| Rendimiento | Modo de recálculo y umbrales (RF-018a) | 002, 015 |
| Notificaciones | Avisos del sistema operativo (RF-059e) | 014 |
| Actualizaciones | Canal, comprobación e instalación (HU-016-A) | 016 |
| Diagnóstico | Nivel de registro, visor y paquete (RF-077) | 016 |

## Recorridos y foco

- **T1.** Sin preferencias previas, el idioma se toma del sistema si es español, inglés, portugués o francés; si no, español. El tema es Sistema y Efectos es Automático. El foco inicial está en la primera acción de Bienvenida.
- **T2.** Al abrir Preferencias, el foco va al buscador. Escribir filtra los ajustes de todas las categorías y muestra a qué categoría pertenece cada uno. Cambiar el idioma traduce la interfaz sin cerrar pestañas ni perder cambios; el contenido del usuario no se traduce.
- **T3.** F6 y Mayús+F6 recorren las regiones visibles. Alt abre el menú nativo. Ctrl+Mayús+P abre la paleta de órdenes. Al cerrar un diálogo o la paleta, el foco vuelve al control que los abrió. Al volver a la ventana, el foco vuelve al último control activo (RF-094).

## Componentes

Del sistema de diseño derivado de BeCall 1.14.0 (RF-091): botones, grupo segmentado, casillas, botones de opción, selector, campo de texto, campo de búsqueda, pestañas, árbol, diálogo, menú, información emergente y superficie de vidrio. Se identificarán por su nombre canónico al crear el paquete en 001.

**Carencias previstas**, que requieren extensión justificada del sistema: barra de actividades, división de paneles redimensionable, barra de estado y banda de avisos. Si el paquete ya las tiene, se reutilizan.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| UI-EST-002 vacío | Sin pestañas abiertas | Área con «No hay pestañas abiertas» y accesos a Bienvenida, Abrir y paleta de órdenes. |
| Valor inválido | Fuera de rango o formato | Mensaje junto al control, valor anterior conservado y anunciado al lector. |
| Preferencias ilegibles | Archivo local dañado | Banda de avisos: se usan los valores iniciales y se ofrece restablecer. El original se conserva para diagnóstico. |
| Efecto no admitido | Windows no ofrece transparencia | Superficie opaca sin aviso, sin pérdida de función (RF-093). |
| Cambio de tema del sistema | Con Sistema elegido | Cambio inmediato sin perder foco ni selección (RF-092). |

## Ventana y adaptación

Según UI-DEC-003: mínimo 1024 × 640, paneles plegados por debajo de 1280 de ancho, escalado del 100 al 200 %. Preferencias ocupa toda el área de documento; sus categorías se pliegan a un selector por debajo de 1280.

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-001 | RF-092 | Con Sistema elegido, cambiar el tema de Windows con una edición sin guardar: la ventana cambia de tema y el texto, la selección y el foco se conservan. |
| UI-TEST-002 | RF-093 | Activar «Reducir transparencia» en Windows: todos los paneles pasan a opacos y siguen operativos. Repetir con Efectos en Sin efectos. |
| UI-TEST-003 | RF-094 | Recorrer la ventana con Tab y F6 sin ratón: cada control tiene foco visible y nombre accesible en Narrador. Cambiar de ventana y volver: el foco está donde estaba. |
| UI-TEST-004 | RF-069 | Cambiar a inglés con un documento sin guardar: la interfaz cambia, el documento y su contenido no. Repetir con un sistema en un idioma no admitido: arranca en español. |
| UI-TEST-005 | UI-DEC-004 | Buscar «intervalo» en Preferencias: aparece el ajuste de guardado automático con su categoría. Introducir un valor no admitido: se rechaza y se conserva el anterior. |
| UI-TEST-006 | RF-091 | Comprobación automática de contraste de los tokens en ambos temas y en vidrio sobre el peor fondo (UI-DEU-004). |

## Reglas UXEF aplicadas

UX-NAV-001, UX-NAV-003, UX-NAV-004, UX-INT-001, UX-FORM-005, UX-A11Y-002, UX-A11Y-003, UX-LAYOUT-001, UX-PLAT-001.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 1.
