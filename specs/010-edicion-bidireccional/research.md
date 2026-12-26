# Investigación · 010 Edición bidireccional

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-013), [plan de 002](../002-proyectos/plan.md) (D-002-1, deshacer persistente) y las matrices propuestas por [006](../006-dbml/research.md), [007](../007-secuencias/research.md), [008](../008-bpmn/research.md) y [009](../009-mermaid/research.md).

## R-001 · De la operación gráfica al cambio de texto

- **Decisión.** Una operación gráfica (`renombrar`, `cambiar propiedad`, `crear`, `borrar`, …) se envía al adaptador del lenguaje. El adaptador devuelve los cambios mínimos de texto sobre los rangos de su analizador, sin reformatear lo demás y conservando los comentarios (CA-FUENTE-01). Si no puede editar de forma mínima y necesita regenerar un fragmento, devuelve el fragmento regenerado marcado como regeneración. La interfaz muestra entonces las diferencias y pide confirmación; cancelar conserva los bytes.
- **Comprobación.** Antes de aplicar, se vuelve a analizar el texto resultante y se coteja que la escena coincide con la operación pedida. Si no coincide, no se aplica y se informa.

## R-002 · Historial compartido (RF-011, RF-012)

- **Decisión.** Se usa el deshacer persistente de 002 (D-002-1). Cada grupo lleva `origen` (`codigo` o `lienzo`) y una descripción. Los cambios de texto y los visuales de 005 entran en el mismo historial cronológico. Editar con la pila de rehacer llena guarda antes el estado abandonado como punto `previo-a-operacion` (RF-012). La pestaña Historial (UI-SCR-020) lee esta lista.

## R-003 · Edición parcial y escena obsoleta (RF-052, RF-ACL-075)

- **Decisión.** El adaptador declara qué fragmentos son aislables y válidos: tablas, participantes, procesos, etc. Con errores en la fuente:
  - una operación sobre un fragmento válido cuyo rango no se solapa con el error se admite;
  - el resto se deshabilita con su motivo.

  Con la escena obsoleta, solo se admiten las operaciones cuyo identificador existe en la revisión vigente y cuyo rango puede ubicarse sin ambigüedad.

## R-004 · Renombrado multidocumento (RF-049)

- **Decisión.** Se usan los índices de símbolos de 004. Cada ocurrencia se clasifica como:
  - **Inequívoca:** referencia resuelta al mismo símbolo.
  - **Ambigua:** otro símbolo con el mismo nombre o contexto dudoso.
  - **Texto libre:** comentarios y cadenas.

  Solo las inequívocas se marcan por defecto; las ambiguas aparecen deshabilitadas con motivo (wireframe aprobado). El renombrado se aplica como operación multidocumento de 002, con diario, punto recuperable y verificación.

## R-005 · Grupos de cambios (RF-089)

- **Decisión.** Un cambio masivo se divide en grupos por dependencia: los cambios que deben ir juntos para no romper referencias.
  - **Comprobaciones por grupo.** Permisos, conflicto externo (huella de 002) y ambigüedad.
  - **Estados.** `aplicable`, `bloqueado` o `independiente`.
  - **Aplicación.** Solo los aplicables tras confirmar, cada uno como operación de 002.
  - **Fallo.** Un grupo que falla se revierte con sus respaldos; si la reversión se interrumpe, se recupera según RF-090.

## R-006 · Matrices (RF-116)

- **Decisión.** 010 reúne las matrices de 006, 007, 008 y 009 en un registro de capacidades. La interfaz consulta el registro para habilitar o deshabilitar cada operación con su motivo. CA-BASE-010 se verifica contra las cuatro matrices.
- **D-009-2 aprobada (opción A).** RF-116 y CA-116 se han ajustado en la especificación: «En Mermaid, salvo la familia de secuencias, el mínimo común se limita a estilos y etiquetas; mover y redimensionar se deshabilitan con su motivo».
- **D-009-2, sustituida en parte (decisión del promotor, 26-12-2026).** En Mermaid, salvo secuencias, mover sí se admite (posiciones en el complemento, fuente sin cambios). Redimensionar sigue deshabilitado. Sustituye a la frase anterior sobre mover.
