# Feature Intent — Intención de funcionalidad

> Usa la modalidad **Lite** (secciones 1 a 5) para mejoras pequeñas o ajustes acotados con matiz de negocio (5–15 líneas). Usa la modalidad **Standard / Extended** (documento completo) para funcionalidades nuevas relevantes, rediseños de interfaz o cambios con impacto en permisos, datos o arquitectura.

## Metadatos

- **Identificador:** INT-[NNN]
- **Funcionalidad:** `[NNN-slug-funcionalidad]`
- **Modalidad:** Lite | Standard | Extended
- **Versión:** 1.0.0
- **Estado:** Draft | Approved | Superseded
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-XXX`)
- **Responsable de aprobación:** [Nombre]
- **Fecha:** [AAAA-MM-DD]

---

## 1. Problema concreto y motivación *(Lite + Standard)*

Qué necesidad específica resuelve esta funcionalidad y por qué aporta valor respecto a `product-intent.md`.

## 2. Resultados esperados (`FOBJ`) *(Lite + Standard)*

- **FOBJ-001 (→ OBJ-XXX):** [Resultado observable para el usuario o sistema].
- **FOBJ-002 (→ OBJ-XXX):** [Resultado observable para el usuario o sistema].

## 3. Fuera del alcance de esta entrega (`FNOBJ`) *(Lite + Standard)*

- **FNOBJ-001:** [Qué no incluye esta funcionalidad aunque parezca cercano].

## 4. Restricciones, preferencias y supuestos específicos *(Lite + Standard)*

- **Restricciones (`FCON`):** [Límites obligatorios propios de esta funcionalidad].
- **Preferencias (`FPREF`):** [Opciones deseables pero negociables].
- **Supuestos (`FASM`):** [Hipótesis que `plan.md` o una prueba deberán confirmar].

## 5. Criterios de éxito observables (`FOUT`) *(Lite + Standard)*

- **FOUT-001:** [Cómo comprobaremos al cerrar que la funcionalidad resuelve el problema real y no solo que compila].

---

## 6. Prioridades específicas y desempates *(Solo Standard / Extended)*

Indica solo matices respecto al orden global de `product-intent.md` (por ejemplo: *«En esta vista prima la rapidez de lectura de un vistazo sobre mostrar todos los metadatos históricos»*).

## 7. Decisiones humanas y aclaraciones *(Solo Standard / Extended)*

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | [Duda resuelta] | [Decisión] | [Justificación] |

## 8. Dudas pendientes o riesgos *(Solo Standard / Extended)*

- **[Riesgo / duda]:** impacto y si bloquea `/speckit.specify` o `/speckit.plan`.

## 9. Validación *(Lite + Standard)*

- [ ] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md`.
- [ ] Interpretación validada expresamente por la persona responsable antes de ejecutar `/speckit.specify`.
