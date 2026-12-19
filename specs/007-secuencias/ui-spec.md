# Especificación UX/UI · 007 Secuencias

Propuesta del 19-12-2026 · Lote 2 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define la conversión entre Diagrams, Mermaid y PlantUML con revisión de degradaciones y pérdidas, la configuración opcional del motor PlantUML y los diagnósticos de directivas rechazadas. Añade una pantalla de revisión de conversión.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Convertir sin pérdidas | USR-001, USR-002 · ocasional | Diagrama › Convertir a… | Documento nuevo en la sintaxis de destino. |
| T2 · Convertir con pérdidas | USR-001, USR-002 · ocasional | Igual | Decisión informada tras revisar cada degradación o pérdida con su línea. |
| T3 · Usar el motor PlantUML oficial | USR-002 · rara | Preferencias › Editor › PlantUML | Motor disponible o motivo de su ausencia. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-019 | Revisión de conversión | UI-REG-006, pestaña | Revisar muchas diferencias navegando al origen (UI-DEC-012). |
| UI-SCR-004 | Preferencias › Editor | UI-REG-006 | Sección PlantUML (RF-110). |

Esquema: [revisión de conversión](design/wireframes/conversion.md).

## UI-DEC-012 · Revisión de una conversión con pérdidas

- **Tarea comparada.** T2: convertir un PlantUML con divisores, `group` y estilos a Mermaid y revisar 12 avisos. Caso de error: una construcción «a confirmar» del corpus.
- **A · Diálogo modal con la lista.** Rápido, pero no permite consultar el origen sin cerrarlo, y doce elementos con explicación no caben con comodidad.
- **B · Pestaña de revisión** (elegida). Origen y resultado lado a lado. Debajo, la lista de avisos agrupada en degradadas y perdidas, cada uno con construcción, línea de origen y efecto. Elegir un aviso resalta su línea en ambos lados. Acciones: Crear documento convertido y Cancelar. Cancelar no crea nada. La conversión siempre crea un documento nuevo y nunca toca la fuente (RF-108).
- **Sin avisos.** Si todo se conserva, no hay revisión: el documento nuevo se abre en una pestaña y una confirmación transitoria lo indica.

## Recorridos y foco

- **T1.** Diagrama › Convertir a… abre un menú con las dos sintaxis de destino. El documento nuevo se llama como el original con la extensión de destino y se abre junto al original.
- **T2.** Al abrir la revisión, el foco está en el primer aviso. Flechas recorren la lista; Entrar enfoca la línea en el origen. Degradadas y perdidas se distinguen por icono y texto del grupo, no solo por color.
- **T3.** La sección PlantUML muestra el estado del motor con texto: «Adaptador integrado activo», «Motor oficial disponible» o «Motor oficial no disponible: falta Java». Las rutas se eligen con el diálogo nativo y se guardan solo en este equipo.
- **Directivas rechazadas.** Cada directiva rechazada (RF-111) aparece como error en Problemas, en su línea, con el nombre de la directiva. Un `@startuml` que no es una secuencia recibe un único diagnóstico de tipo no admitido (RF-112).

## Componentes

Comparación lado a lado compartida con 010 y 015, lista agrupada con recuento, menú Convertir a…, campo de ruta con selector nativo y etiqueta de estado.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Convirtiendo | Conversión en curso | Progreso en Actividad con Cancelar. |
| Sin avisos | Todo conservado | Documento nuevo abierto; sin revisión. |
| Con avisos | Degradadas o perdidas | Pestaña de revisión. |
| Clasificación pendiente | Construcción «a confirmar» (RF-109) | Se trata como perdida y se indica «sin clasificar todavía». |
| Motor no disponible | Falta Java o el motor | Opción deshabilitada con motivo; el adaptador sigue activo. |
| Origen inválido | Errores en la fuente | Convertir deshabilitado con «Corrige los errores antes de convertir». |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-035 | RF-108 | Convertir un PlantUML con pérdidas: la revisión lista cada aviso con su línea; Cancelar no crea documento ni modifica la fuente. |
| UI-TEST-036 | RF-108 | Convertir un Mermaid sin pérdidas a PlantUML: se abre el documento nuevo sin revisión. |
| UI-TEST-037 | RF-110 | Sin Java instalado, la sección PlantUML indica el motivo y la edición de secuencias PlantUML sigue funcionando. |
| UI-TEST-038 | RF-111, RF-112 | Un `!include` aparece como error en su línea; un diagrama de clases en `@startuml` recibe el diagnóstico de tipo no admitido. |
| UI-TEST-039 | RF-108 | Recorrer la revisión solo con teclado y Narrador: cada aviso anuncia grupo, construcción y línea. |

## Reglas UXEF aplicadas

UX-INT-003, UX-INT-004, UX-INT-005, UX-DATA-002, UX-A11Y-003, UX-A11Y-005.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 2.
