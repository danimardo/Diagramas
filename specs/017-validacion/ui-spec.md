# Especificación UX/UI · 017 Validación

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md)

## Impacto

**Nivel 1.** 017 verifica el producto y no tiene pantallas propias. Su único elemento visible es el modo de rendimiento de RNF-072. Los criterios de accesibilidad de RF-134 se aplican a los `ui-spec` de cada funcionalidad.

| Elemento | Región | Componente | Estados | Criterio |
|---|---|---|---|---|
| Indicador de modo de rendimiento | UI-REG-010 | Elemento de la barra de estado con texto | «Modo de rendimiento» con el motivo en la información emergente: tamaño superado o fluidez insuficiente. Pulsarlo explica qué se reduce. | UI-TEST-051 |
| Detalle por zoom y carga progresiva | UI-REG-006 | Niveles de 006 y progreso de 003 | Al alejar se simplifican las tablas; las zonas aún no cargadas se indican con un patrón y texto. | UI-TEST-052 |
| Efectos reducidos | Todas | Política de RF-093 | En modo de rendimiento el vidrio pasa a opaco sin aviso adicional. | UI-TEST-051 |
| Búsqueda y cancelación | UI-REG-003 y UI-REG-009 | Búsqueda de 004 y Actividad | Siguen completas; la búsqueda encuentra tablas no dibujadas y las muestra al elegirlas. | UI-TEST-052 |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-051 | RNF-072 | Abrir un modelo por encima de los tamaños de RNF-071: aparece el indicador con su motivo, los paneles son opacos y Narrador lo anuncia una vez. |
| UI-TEST-052 | CA-072 | Con 5.000 tablas, buscar una tabla no dibujada y elegirla: el lienzo la muestra. Cancelar una carga no pierde el modelo. |

## Reglas UXEF aplicadas

UX-INT-004, UX-DATA-005, UX-A11Y-006.
