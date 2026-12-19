# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-017
- **Funcionalidad:** `017-validacion`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-001`, `OBJ-004`, `OBJ-013`, `OBJ-014`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Cada funcionalidad mide lo suyo, pero solo al final se sabe si el producto completo cumple lo prometido: paridad con Diagrams, fluidez con modelos grandes, accesibilidad real con lector de pantalla y funcionamiento en el paquete instalado. 017 integra esas comprobaciones y cierra el inventario de paridad con evidencia ejecutada.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-001):** El inventario de paridad queda cerrado: cada fila verificada con evidencia o excluida con aprobación.
- **FOBJ-002 (→ OBJ-004):** Los indicadores de RNF-071 se cumplen en Windows x64 con el percentil 95 de 20 ejecuciones.
- **FOBJ-003 (→ OBJ-013):** Los criterios WCAG pertinentes tienen comprobación y resultado, con Narrador y NVDA.
- **FOBJ-004 (→ OBJ-014):** Los recorridos integrados se repiten en el paquete instalado.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Verificación en macOS y Linux en la primera versión.
- **FNOBJ-002:** Ampliar automáticamente los objetivos de RNF-071 a partir de los escenarios de estrés.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Una prueba de navegador no cuenta como prueba nativa. Sin evidencia ejecutada no se declara superada una comprobación. Medidas sin redondear y con entorno registrado.
- **Preferencias (`FPREF`):** Cada responsable mide desde su primera entrega; 017 integra.
- **Supuestos (`FASM`):** Un equipo de cuatro núcleos, 16 GB y SSD representa el uso previsto.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Ninguna fila del inventario queda en «Propuesta» ni «Contrastada» al cerrar.
- **FOUT-002:** Con Narrador y con NVDA, recorrer la vista estructurada de un modelo grande y llegar a una relación.
- **FOUT-003:** En el paquete instalado, no hay telemetría ni envío de documentos durante la edición.

---

## 6. Prioridades específicas y desempates

- La evidencia ejecutada prevalece sobre la fecha: sin evidencia, la fila no se cierra.
- Un objetivo de rendimiento no se rebaja sin evidencia y decisión del promotor.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Plataforma objetivo | Windows x64 (DEC-022, TST-005) | Decisión del promotor. |
| **FDEC-002** | Medición | Percentil 95 sobre 20 ejecuciones; FPS con percentil 5 (M-1) | Concreción para hacer verificable RNF-071. |
| **FDEC-003** | Cierre del inventario | RF-133 | Cierra B-03 en 017. |

## 8. Dudas pendientes o riesgos

- **Escenarios equivalentes para secuencias, BPMN y Mermaid:** los define el plan con aprobación del promotor.
- **HALL-001:** bloquea el cierre del inventario hasta resolverse.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
