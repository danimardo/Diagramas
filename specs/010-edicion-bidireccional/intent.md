# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-010
- **Funcionalidad:** `010-edicion-bidireccional`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-002`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Quien trabaja con diagramas como código quiere ajustar gráficamente lo que es más fácil de ver que de escribir, sin que la herramienta le reescriba la fuente, le borre comentarios o aplique un cambio a una versión que ya no existe. Al deshacer, quiere volver de verdad al estado anterior en código y lienzo a la vez. Y al renombrar en muchos documentos, necesita ver qué va a cambiar antes de aceptarlo. 010 une código y lienzo con estas garantías.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-002):** Un cambio gráfico produce la edición mínima de la fuente y conserva comentarios y formato.
- **FOBJ-002 (→ OBJ-002):** Deshacer revierte en un paso una acción completa en código y lienzo.
- **FOBJ-003 (→ OBJ-002):** Un renombrado multidocumento muestra las diferencias y las ambigüedades antes de aplicarse y se deshace en conjunto.
- **FOBJ-004 (→ OBJ-002):** Nunca se aplica una edición gráfica sobre una escena obsoleta que no corresponda a la fuente actual.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Edición estructural desde el lienzo que la matriz del lenguaje no admite.
- **FNOBJ-002:** Regenerar la fuente completa sin mostrar las diferencias.
- **FNOBJ-003:** Conversiones entre sintaxis, que corresponden a 007.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Toda edición lleva la revisión base. Cancelar conserva los bytes originales. Mostrar diferencias antes de regenerar. Crear punto recuperable antes de cambios masivos.
- **Preferencias (`FPREF`):** Edición mínima de la fuente frente a regeneración.
- **Supuestos (`FASM`):** Los cuatro adaptadores pueden ofrecer el mínimo común de RF-116 con edición mínima de la fuente; cada plan lo confirma en su matriz.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** En cada lenguaje, mover, aplicar estilo y renombrar desde el lienzo: la fuente solo cambia donde corresponde y conserva los comentarios.
- **FOUT-002:** Mover 20 tablas y deshacer en un paso: código y lienzo vuelven al estado anterior.
- **FOUT-003:** En 50 documentos con dos conflictos y uno de solo lectura, ningún grupo aplicado deja referencias rotas.
- **FOUT-004:** Editar un elemento en una escena obsoleta no modifica la fuente.

---

## 6. Prioridades específicas y desempates

- **La fuente es la autoridad:** ante un conflicto entre lo que muestra el lienzo y lo que dice la fuente, gana la fuente.
- **Preservar sobre automatizar:** si una edición gráfica no puede hacerse sin reescribir partes ajenas, se deshabilita en lugar de regenerar.
- **Coherencia del grupo sobre progreso parcial:** en cambios masivos, se aplican solo grupos completos y seguros.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Deshacer | Historial compartido por documento entre código y lienzo (DEC-032) | Una sola línea temporal evita estados imposibles. |
| **FDEC-002** | Editar tras deshacer | Conservar el estado abandonado como versión recuperable (DEC-033) | No perder trabajo descartado sin querer. |
| **FDEC-003** | Escena obsoleta | Deshabilitar cambios gráficos no vinculables (ACL-075, ratificada en REV-003) | Evita aplicar una edición a otra revisión. |
| **FDEC-004** | Capacidades por lenguaje | Mínimo común y matriz por adaptador (RF-116) | Hace verificable CA-BASE-010 (A-12). |

## 8. Dudas pendientes o riesgos

- **Retención del historial de deshacer:** se decide en el plan de 002 (M-2).
- **Matrices de los cuatro adaptadores:** dependen de los planes de 006 a 009; bloquean el cierre, no el plan de 010.
- **Edición mínima en Mermaid:** la biblioteca no expone una correspondencia completa entre elementos y fuente; el plan debe demostrarla o reducir la matriz.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
