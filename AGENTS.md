# Instrucciones de trabajo para Diagramas

Claude Code usa este archivo como guía común. Comprueba los archivos y comandos reales antes de actuar. El diseño describe el destino del proyecto. La presencia de un documento no demuestra que su automatización exista.

## Antes de cambiar algo

1. Lee [PI-001](.specify/memory/product-intent.md), [Historias](Historias.md) y la constitución ratificada cuando exista. La [propuesta](docs/governance/constitution-proposal.md) aún requiere el flujo de Spec Kit.
2. Localiza la funcionalidad en el [mapa](docs/governance/feature-map.md). Consulta [arquitectura y ADR](ARCHITECTURE.md), la especificación vigente, el plan, los contratos y las tareas disponibles. Si falta el traspaso, conserva la fuente anterior. No inventes lo que falta.
3. Identifica objetivo, rutas, base, recursos, prueba y autorización. Respeta las [reservas humanas y el aislamiento](docs/governance/agent-orchestration.md). No leas archivos de secretos. No cambies gobierno, hooks ni permisos sin aprobación.
4. Si hay una decisión de comportamiento abierta, presenta alternativas y consecuencias, pregunta una vez y continúa con lo independiente. No conviertas una hipótesis en un requisito.

## Flujo y límites

- Preparación global de las 17 funcionalidades. Especificaciones y revisión, UX aplicable, planes y revisión, tareas y análisis global, arnés y arranque acompañado. No crear el ejecutable durante la preparación. Aplicar la [revisión de planes](docs/governance/architecture-check.md).
- En implementación, trabajar solo sobre tareas autorizadas. Cada escritor usa una copia aislada. El coordinador revisa el diff, integra y marca el progreso. No delegar desde un subagente. Una validación pesada a la vez.
- Mantener reglas en Go sin Wails. Acceder a bindings únicamente desde adaptadores. Preservar la fuente, mostrar diferencias antes de regenerar y validar entradas en Go. Nunca ejecutar SQL de migración sobre conexiones externas.
- Justificar capas y dependencias. No añadir servicios remotos, activos de marca o dependencias no autorizadas. Seguir las convenciones de [arquitectura](ARCHITECTURE.md) también en pruebas.
- Redactar en español técnico claro, con acciones observables e identificadores estables. Usar enlaces relativos. Al editar documentos mediante scripts, exigir anclas únicas, idempotencia y comprobación del resultado.

## Reparaciones después de implementar

Para un defecto de comportamiento existente, usar la extensión oficial `bug` una vez instalada y comprobada. Seguir `assess → fix → test`. Diagnosticar y reproducir, limitar la edición de código a fix y repetir el caso original en test. Conservar informes por identificador y revisión. Sin reproducción, indicar la limitación. Para mantenimiento interno usar su flujo normal. Si cambia el comportamiento esperado, actualizar primero la especificación y propagar los cambios. No instalar el paquete bugfix por defecto.

## Antes de entregar

Consultar [TESTING.md](TESTING.md) y las [puertas de calidad](docs/governance/quality-gates.md). Verificar qué tareas existen antes de invocar `wails3 task verify:quick`, `verify:impact` o `verify`. Crear pruebas de éxito, fallo y recuperación para el riesgo afectado. Registrar base, comando, sistema, resultado, evidencia y límites. No declarar superada una comprobación ausente ni confundir una prueba de navegador con una prueba nativa.

Si una regla entra en conflicto con la intención o la constitución, detener solo el alcance afectado y presentar el conflicto. No cambiar una regla para legitimar código ya escrito.
