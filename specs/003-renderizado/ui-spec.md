# Especificación UX/UI · 003 Renderizado

Propuesta del 19-12-2026 · Lote 1 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md)

## Impacto

**Nivel 1.** 003 no tiene pantallas propias. Su efecto visible son los estados de la escena en el lienzo, que siguen los estados comunes del contrato.

| Elemento | Región | Componente | Estados | Criterio |
|---|---|---|---|---|
| Escena en curso | UI-REG-006, lienzo | Indicador de progreso lineal en el borde superior del lienzo | UI-EST-001: aparece solo si la escena tarda más de 500 ms; la escena anterior sigue visible e interactiva. | UI-TEST-020 |
| Escena obsoleta | UI-REG-006, lienzo | Etiqueta superior y borde del lienzo con el token de cambio | UI-EST-004: «Vista obsoleta · se muestra la última escena válida», con texto e icono, no solo color (RF-102). Pulsarla lleva al primer error. | UI-TEST-021 |
| Renderizado cancelado | UI-REG-009, Actividad | Línea de actividad | UI-EST-009: «Cancelado» sin aviso modal; la escena anterior se mantiene. | UI-TEST-022 |
| Escena demasiado grande | UI-REG-006 y UI-REG-011 | Banda de avisos | Al superar el tope de VAL-003 (RF-104): explica el tope, conserva la fuente editable y ofrece el modo de rendimiento de 017. | UI-TEST-023 |
| Error del motor | UI-REG-009, Problemas | Diagnóstico con código estable (RF-101) | UI-EST-003: el texto se conserva y el problema se lista con su código. | UI-TEST-022 |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-020 | RF-102 | Con una escena lenta simulada, el progreso aparece tras 500 ms y se puede seguir desplazando la escena anterior. |
| UI-TEST-021 | RF-102 | Con un error sin corregir, la etiqueta de obsoleta es legible en ambos temas y Narrador la anuncia una vez, no en cada pulsación. |
| UI-TEST-022 | RF-101, RF-102 | Cancelar un renderizado y provocar un error del motor: la escena anterior permanece, la actividad muestra «Cancelado» y el error aparece en Problemas con su código. |
| UI-TEST-023 | RF-104 | Abrir un modelo que supera el tope: banda con la explicación y la fuente editable. |

## Reglas UXEF aplicadas

UX-INT-004, UX-A11Y-005, UX-A11Y-006.
