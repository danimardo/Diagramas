---
description: Revisar en modo solo lectura si las especificaciones, el plan o el código implementado cumplen realmente la intención humana aprobada.
---

## Entrada del usuario

```text
$ARGUMENTS
```

## Misión y límites

Realiza una **auditoría independiente en modo solo lectura** para comprobar la alineación real del proyecto o de la funcionalidad activa con su intención aprobada (`.specify/memory/product-intent.md` y, si existe, `specs/<NNN-funcionalidad>/intent.md`), respetando siempre la jerarquía documental (`constitution.md` → `product-intent.md` → `intent.md` → `spec.md` → `plan.md` → `tasks.md` → Código).

- **Prohibido en esta fase:** modificar código, reescribir `intent.md` para justificar lo implementado o editar silenciosamente `spec.md`, `plan.md` o `tasks.md`.

## Cuándo se aplica y qué comprueba

Detecta automáticamente en qué momento del ciclo se encuentra la funcionalidad (o usa el alcance indicado en `$ARGUMENTS`):

### A. Revisión previa a implementar (junto a `/speckit.analyze`)

Compara `product-intent.md` / `intent.md` contra `constitution.md`, `spec.md`, `plan.md` y `tasks.md`:

1. **Cobertura de objetivos (`OBJ` / `FOBJ`) y criterios de éxito (`OUT` / `FOUT`):** ¿cada objetivo tiene requisitos verificables en `spec.md` y tareas/pruebas asociadas en `tasks.md`?
2. **Respeto de no-objetivos (`NOBJ` / `FNOBJ`):** ¿se han colado pantallas, dependencias, servicios o funciones que la intención dejó fuera de alcance (*scope creep*)?
3. **Prioridades y restricciones (`CON`, `PREF`, `ASM`):** ¿`constitution.md` y `plan.md` respetan todas las restricciones `CON`? Si se descartó alguna preferencia `PREF`, ¿está justificado? ¿Tienen verificación prevista los supuestos `ASM`?
4. **Autonomía:** ¿algún documento ha tomado por su cuenta una decisión de negocio o permisos que requería aprobación humana?

### B. Revisión de cierre tras implementar (después de `/speckit.converge`)

Además de las comprobaciones anteriores, inspecciona el código implementado, las pruebas ejecutadas y las evidencias:

1. **Resolución del problema real:** aunque todas las pruebas técnicas pasen y `/speckit.converge` no detecte tareas pendientes respecto a `spec.md`, ¿el comportamiento resultante satisface de verdad el propósito y los criterios `OUT-XXX` sin degradar la experiencia ni incumplir el orden de prioridades?
2. **Ausencia de alcance no solicitado o complejidad artificial:** ¿existe código, configuración o comportamiento que contradiga algún `NOBJ-XXX`?
3. **Integridad de gobierno:** ¿se conservan intactos los documentos de intención y constitución aprobados?

## Formato del informe de salida

Entrega un informe claro y accionable con:

1. **Veredicto de alineación:** `ALINEADO` | `ALINEADO CON OBSERVACIONES MENORES` | `DESALINEADO (REQUIERE ACCIÓN)`.
2. **Matriz de trazabilidad rápida:** estado de cada `OBJ-XXX`, `OUT-XXX`, `NOBJ-XXX` y `CON-XXX` (`CUBIERTO` / `PARCIAL` / `INCUMPLIDO`), citando archivo y evidencia concreta.
3. **Hallazgos ordenados por gravedad (`CRÍTICO`, `ALTO`, `MEDIO`, `BAJO`):** qué ocurre, qué punto de la intención afecta y qué acción concreta recomiendas (corregir código/tareas, ajustar `spec.md`/`plan.md`, o —solo si se descubrió una imposibilidad real validada— proponer `/speckit.intent.update`).
