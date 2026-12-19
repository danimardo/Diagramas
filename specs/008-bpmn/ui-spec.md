# Especificación UX/UI · 008 BPMN

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md)

## Impacto

**Nivel 1.** BPMN usa la vista de documento, el lienzo de 005, la edición de 010 y los diagnósticos de 004. Solo añade su representación y el trato del contenido ejecutable.

| Elemento | Región | Componente | Estados | Criterio |
|---|---|---|---|---|
| Carriles y participantes | UI-REG-006, lienzo | Contenedor con cabecera de texto | Los carriles conservan su cabecera visible al desplazar en horizontal. | UI-TEST-045 |
| Eventos, tareas y compuertas | UI-REG-006 | Formas BPMN con etiqueta | Tipo distinguible por forma y nombre accesible, no solo por color. | UI-TEST-045 |
| Rama sin destino | UI-REG-006 y UI-REG-009 | Diagnóstico | La conexión se marca con el subrayado de error y el problema lleva a su línea. | UI-TEST-046 |
| Contenido ejecutable | UI-REG-008 y UI-REG-009 | Etiqueta «No se ejecuta» en el inspector y diagnóstico de información | `scriptTask`, condiciones de script e importaciones se muestran como texto conservado, nunca se ejecutan ni se cargan (RF-113). | UI-TEST-047 |
| Vista estructurada | UI-REG-003 | Árbol de 005 | Procesos › carriles › elementos › flujos, en orden de recorrido. | UI-TEST-045 |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-045 | CA-BASE-008 | Abrir un proceso con dos carriles, eventos y compuertas: cada tipo se identifica por forma y Narrador lo anuncia en la vista estructurada. |
| UI-TEST-046 | HU-008 y HU-009 | Una compuerta con una rama sin destino muestra el error en el lienzo y en Problemas, y lleva a la línea sin perder el proceso. |
| UI-TEST-047 | RF-113 | Con un `scriptTask` y una importación remota, el inspector indica «No se ejecuta» y no hay accesos a red. |

## Reglas UXEF aplicadas

UX-A11Y-003, UX-A11Y-005, UX-INT-004.
