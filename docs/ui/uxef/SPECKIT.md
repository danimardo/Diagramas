# Integración transversal en Spec Kit

Inspecciona la versión y los comandos/skills disponibles. Los identificadores `/speckit.constitution` y `/speckit-constitution` ilustran modos distintos, no son aliases garantizados. No modificar plantillas distribuidas por el toolkit salvo mecanismo de extensión compatible y aprobación. La constitución es el ancla; las instrucciones de cada agente deben dirigir la carga modular.

## Constitution (bloque candidato, fusionar, no sustituir)
> Toda funcionalidad con interfaz MUST cumplir UXEF, la identidad visual y las obligaciones aplicables de accesibilidad y seguridad. Antes de diseñar, el agente identifica tareas, perfil, contexto y patrones existentes; antes de entregar, aporta pruebas de interacción, comportamiento adaptativo y revisión visual proporcionada al riesgo. MUST NOT alterar lógica de negocio o límites transaccionales sin requisito aprobado. Los incumplimientos de obligaciones bloquean la entrega; las desviaciones SHOULD se justifican. Referencia normativa: `docs/ui/uxef/CORE.md` e índice `docs/ui/uxef/INDEX.md`, versión registrada por proyecto.

## Fases y artefactos
| Fase | Responsabilidad UXEF | Resultado |
|---|---|---|
| constitution | Fusionar principio y referencias | Constitución y revisión de impacto |
| specify | Quién, qué, por qué; tareas, accesibilidad y estados | spec.md + perfil UX + criterios de éxito medibles |
| clarify | Preguntar solo por incertidumbre material | Decisiones registradas |
| diseño (§33, entre clarify y plan) | Comparar patrones, grupos, viewport, guardado y riesgo | ui-spec.md según impacto |
| plan | Traducir el diseño aprobado a implementación y pruebas | plan.md |
| checklist | Revisar calidad de requisitos, no implementación | checklist de requisitos UX |
| tasks | Desglosar UI, estados, pruebas y evidencia por historia | tasks.md trazable a reglas y requisitos |
| analyze | Consistencia spec/plan/tasks/constitution; lectura | Hallazgos; corregir en fase propietaria |
| implement | Ejecutar tareas, tests, capturas, correcciones | código, resultados, informe de auditoría |
| cierre | Quality gate y revisión humana cuando corresponda | veredicto, pendientes, evidencia |

No convertir checklist de Spec Kit en sustituto de pruebas de implementación; no editar artefactos durante análisis de solo lectura. Usa comandos reales de tu instalación.

## Ejemplo de trazabilidad
FR-012: administrador puede editar parámetros de licencia sin perder cambios al navegar. UX-INT-002 + UX-NAV-003. Plan: pestañas con borrador por entidad, límites de guardado existentes. T021: navegación y estado; T022: prueba cambio de pestaña, error y reintento; T023: capturas 1280/1920/2560×1080. Evidencia: test ID, ruta, fixture y archivo de captura. Si falta evidencia, no marcar verificado.
