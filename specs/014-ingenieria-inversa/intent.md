# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-014
- **Funcionalidad:** `014-ingenieria-inversa`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-009`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Un analista de BI necesita saber qué se rompe si cambia una columna: qué vistas, procedimientos e informes dependen de ella. Para eso necesita un modelo reconstruido desde la base real, organizado en vistas comprensibles y que avise cuando el catálogo cambia, sin confundir un permiso denegado con una tabla eliminada y sin guardar definiciones SQL que puedan contener datos sensibles. 014 reconstruye, organiza y vigila el modelo.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-009):** Tablas, campos, índices, claves y relaciones de los cinco motores se importan con permisos de lectura.
- **FOBJ-002 (→ OBJ-009):** El linaje de una columna se recorre en ambos sentidos y distingue enlaces inciertos.
- **FOBJ-003 (→ OBJ-009):** Los cambios del catálogo se detectan, se agrupan y se notifican sin aplicarse solos al modelo.
- **FOBJ-004 (→ OBJ-009):** Una lectura parcial nunca produce bajas ficticias.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Leer registros de negocio.
- **FNOBJ-002:** Guardar el texto de expresiones, filtros o definiciones sin el permiso de RF-058.
- **FNOBJ-003:** Comprobaciones con la aplicación o el proyecto cerrados.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Solo estructura y dependencias calculadas por defecto. El linaje guarda referencias y tipos de transformación, sin texto SQL. Avisos, historial y exclusiones son locales por cuenta del sistema. Los intervalos se miden en tiempo transcurrido.
- **Preferencias (`FPREF`):** Comprobaciones manuales por defecto; automáticas solo si se activan.
- **Supuestos (`FASM`):** El análisis de dependencias con SQL dinámico solo puede marcarse como desconocido, no resolverse.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Retirar el acceso a una tabla y actualizar: aparece como inaccesible, no como eliminada.
- **FOUT-002:** Tras retirar las definiciones, ningún fragmento de expresión aparece en el proyecto ni en el linaje exportado.
- **FOUT-003:** Detectar el mismo cambio tres veces genera un único aviso con dos repeticiones.

---

## 6. Prioridades específicas y desempates

- **Desconocido antes que falso:** si no se puede confirmar, se marca como desconocido en lugar de inferir.
- **El modelo cambia solo por decisión:** ninguna detección actualiza el modelo sin confirmación.
- **Privacidad de definiciones sobre riqueza del linaje.**

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Vigilancia | ACL-039 a ACL-050, ratificadas en REV-003 | Elegidas por el promotor en la revisión transversal. |
| **FDEC-002** | Horas repetidas e intervalos | ACL-062 con intervalos en tiempo transcurrido (REV-003, A-17) | Evita lecturas duplicadas o fuera de ventana. |
| **FDEC-003** | Linaje y definiciones | Sin texto SQL en el linaje (RF-057) | Concreción de A-19 coherente con RF-058. |
| **FDEC-004** | Cuándo se comprueba | Con la aplicación y el proyecto abiertos (RF-059c) | Concreción de M-12. |

## 8. Dudas pendientes o riesgos

- **Linaje sin expresiones:** puede resultar menos explicativo; si el promotor quiere el texto, deberá conservarse bajo el permiso de RF-058.
- **Comprobaciones solo con el proyecto abierto:** limita la vigilancia de proyectos cerrados; es la opción conservadora.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
