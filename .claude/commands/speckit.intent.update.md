---
description: Proponer y gestionar de forma controlada una actualización de la intención aprobada cuando cambia el propósito o aparece una limitación real.
---

## Entrada del usuario

```text
$ARGUMENTS
```

## Regla de oro

**Nunca modifiques `.specify/memory/product-intent.md` ni `specs/**/intent.md` para justificar un error, una omisión o código ya escrito sin permiso.** Una actualización de intención solo procede cuando la persona responsable decide cambiar el rumbo o cuando se demuestra con evidencia verificada una limitación técnica/operativa que impide cumplir una restricción, supuesto o objetivo tal como se aprobó.

## Procedimiento obligatorio

1. **Diagnóstico y evidencia:**
   - Lee el documento de intención vigente (`product-intent.md` y/o `specs/<NNN>/intent.md`), `constitution.md` y los artefactos afectados (`Historias.md`, `spec.md`, `plan.md`, `tasks.md`).
   - Verifica si el cambio solicitado choca con `constitution.md` o con políticas de seguridad (si choca, adviértelo explícitamente).
2. **Clarificación breve (si falta algún dato):**
   - Si el motivo o el nuevo alcance de `$ARGUMENTS` admite varias opciones, formula **una pregunta cada vez** con alternativas, pros/contras y recomendación.
3. **Propuesta de enmienda e informe de impacto (antes de editar):**
   - Presenta en el chat:
     - **Motivo del cambio** (decisión de negocio del usuario o limitación técnica verificada).
     - **Diferencias exactas (diff)** propuestas sobre el documento de intención (incrementando versión y añadiendo fila en *Historial de cambios*).
     - **Mapa de impacto aguas abajo:** qué apartados concretos de `constitution.md`, `Historias.md`, `spec.md`, `plan.md`, `tasks.md` o código quedarán desactualizados y habrá que revisar después.
   - Solicita **aprobación explícita** de la persona responsable.
4. **Aplicación controlada:**
   - Solo tras el OK explícito (y superando la confirmación `ask` del Grupo 2 de gobierno), actualiza el documento de intención y enumera en orden los pasos exactos para propagar el cambio a las fuentes dependientes sin perder historial.
