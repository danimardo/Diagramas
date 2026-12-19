# Especificación UX/UI · 009 Mermaid

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md)

## Impacto

**Nivel 1.** Mermaid usa la vista de documento, los diagnósticos de 004 y, para secuencias, el modelo y la conversión de 007. Solo añade la identificación de la familia y el trato de lo no admitido o inseguro.

| Elemento | Región | Componente | Estados | Criterio |
|---|---|---|---|---|
| Familia del diagrama | UI-REG-005 | Etiqueta de texto junto al nombre del documento | «Mermaid · Diagrama de flujo». La información emergente indica las capacidades de edición gráfica de esa familia (RF-116). | UI-TEST-048 |
| Familia excluida o desconocida | UI-REG-006 y UI-REG-009 | Estado vacío del lienzo y diagnóstico | «Esta familia no está admitida» con el motivo aprobado; la fuente sigue editable y sin cambios (RF-114). | UI-TEST-049 |
| Construcción insegura | UI-REG-009 | Diagnóstico por caso | Directiva que relaja la seguridad, `click` con llamada, HTML activo o recurso remoto: se ignora y se diagnostica en su línea (RF-115). | UI-TEST-050 |
| Construcción incompatible | UI-REG-006 | Subrayado y escena obsoleta de 003 | Se conserva el original y se señala el fragmento afectado. | UI-TEST-049 |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-048 | RF-114 | Abrir un ejemplo de cada familia admitida sin red: la etiqueta de familia es correcta y la escena se dibuja. |
| UI-TEST-049 | RF-114 | Abrir una familia excluida: estado vacío con motivo, diagnóstico en Problemas y fuente sin cambios. |
| UI-TEST-050 | RF-115 | Con una directiva de inicialización insegura, un `click` con llamada, un `<script>` y una imagen remota: cuatro diagnósticos en su línea y ningún acceso a red. |

## Reglas UXEF aplicadas

UX-INT-004, UX-A11Y-005.
