# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-006
- **Funcionalidad:** `006-dbml`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-003`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Los equipos de datos y BI interpretan modelos con cientos de tablas. Necesitan ver claves y relaciones con el nivel de detalle adecuado, distinguir lo que existe en la base de datos de lo que solo es una relación lógica o sugerida, y explorar dependencias sin perder su distribución. 006 ofrece DBML y entidad-relación con esas capacidades.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-003):** Un modelo DBML se abre, se interpreta, se guarda y se reabre con sus claves, cardinalidades y nombres.
- **FOBJ-002 (→ OBJ-003):** Relaciones físicas, lógicas y sugeridas se distinguen por el trazo, también sin color.
- **FOBJ-003 (→ OBJ-003):** La exploración de dependencias se previsualiza, se expande por ramas y se guarda como vista estática o dinámica.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Lectura de bases de datos, que corresponde a 013 y 014.
- **FNOBJ-002:** Generación de SQL de migración, que corresponde a 015.
- **FNOBJ-003:** Convertir una relación sugerida en clave foránea sin una acción explícita.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Una relación lógica nunca se trata como clave foránea en exportaciones ni migraciones. Los estilos no se escriben en la fuente.
- **Preferencias (`FPREF`):** Niveles de detalle configurables globalmente, por tabla y por zoom.
- **Supuestos (`FASM`):** Los umbrales de zoom por nivel de detalle se fijan en el plan con un modelo de referencia.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Aceptar una sugerencia, exportar a SQL y generar una migración: la relación no aparece en ninguna.
- **FOUT-002:** Reabrir un modelo con un ciclo A → B → C → A explorado a tres niveles: no hay tablas duplicadas y la distribución se conserva.

---

## 6. Prioridades específicas y desempates

- La claridad sobre qué es real en la base de datos prevalece sobre la comodidad de las sugerencias.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Tipos de relación | Física, lógica y sugerida por trazo (DEC-076) | Distinguir sin depender del color. |
| **FDEC-002** | Exploración | ACL-011 a ACL-013, ratificadas en REV-003 | Elegidas por el promotor en la revisión transversal. |

## 8. Dudas pendientes o riesgos

- **Rendimiento con modelos de 1.000 tablas:** depende del presupuesto de 003 y 005.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
