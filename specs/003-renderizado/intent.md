# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-003
- **Funcionalidad:** `003-renderizado`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-004`, `OBJ-014`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Cuatro lenguajes, el editor, el lienzo, la edición bidireccional, la exportación y la CLI necesitan hablar de lo mismo: qué elementos tiene un diagrama, de qué parte de la fuente salen y qué está mal. Sin un contrato común, cada funcionalidad inventaría el suyo, y el escritorio y la CLI podrían producir resultados distintos para la misma fuente. 003 define ese contrato en Go, sin pantalla, cancelable y capaz de manejar modelos grandes.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-014):** Un contrato único de solicitud, escena y diagnóstico que implementan los cuatro lenguajes y consumen las demás funcionalidades.
- **FOBJ-002 (→ OBJ-014):** La misma fuente produce la misma escena en el escritorio y en la CLI sin sesión gráfica.
- **FOBJ-003 (→ OBJ-004):** El contrato admite modelos de al menos 1.000 elementos y miles de relaciones dentro de un presupuesto medido.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Los adaptadores de cada lenguaje, que corresponden a 006–009.
- **FNOBJ-002:** La interacción en el lienzo, que corresponde a 005.
- **FNOBJ-003:** Los formatos de exportación, que corresponden a 011.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** El contrato vive en Go y no depende de Wails. Ningún motor recibe una solicitud sin validar. El núcleo no produce texto libre para la persona: los diagnósticos llevan código y parámetros.
- **Preferencias (`FPREF`):** Motores nativos o web según evidencia por lenguaje (ADR-006), sin dar por disponible un navegador.
- **Supuestos (`FASM`):** El motor híbrido con QuickJS es viable con fidelidad y accesibilidad suficientes. Lo confirma el piloto HALL-003.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** La serialización canónica de la escena de un corpus de cada lenguaje es idéntica desde la ventana y desde la CLI.
- **FOUT-002:** Un resultado tardío de una revisión anterior nunca sustituye la escena vigente.
- **FOUT-003:** Un modelo sintético de 1.000 tablas y 3.000 relaciones se procesa dentro del presupuesto que fije el plan.

---

## 6. Prioridades específicas y desempates

- La corrección de la revisión vigente prevalece sobre la rapidez: es mejor mostrar una escena marcada como obsoleta que una escena de otra revisión.
- La estabilidad del contrato prevalece sobre la comodidad de un consumidor concreto: un cambio del contrato actualiza a todos sus consumidores.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Contenido del contrato | RF-099 a RF-104, redactados como concreción de B-01 sobre ADR-001, ADR-006 y ARCHITECTURE.md | El hallazgo bloqueante de la revisión independiente. |
| **FDEC-002** | Deshacer y restaurar | Producen una revisión nueva | La revisión identifica siempre la base de edición. |

## 8. Dudas pendientes o riesgos

- **Piloto HALL-003 pendiente:** condición de salida de 003; bloquea acotar las aristas hacia 004–009, no el plan.
- **Presupuesto de escala:** se fija en el plan a partir del piloto.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
