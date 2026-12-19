# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-009
- **Funcionalidad:** `009-mermaid`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-003`, `OBJ-011`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Muchos autores ya escriben diagramas en Mermaid y quieren revisarlos sin conexión y sin que el contenido salga de su equipo. Mermaid admite enlaces, HTML y directivas que podrían ejecutar código o cargar recursos. 009 renderiza localmente las familias inventariadas con la configuración más restrictiva.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-003):** Cada familia admitida de mermaid 13.0.0 se renderiza sin red.
- **FOBJ-002 (→ OBJ-011):** Ningún diagrama ejecuta código ni carga recursos remotos.
- **FOBJ-003 (→ OBJ-003):** Las secuencias Mermaid comparten el modelo de 007.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Familias excluidas en el inventario con aprobación del promotor.
- **FNOBJ-002:** Cargar la biblioteca o sus módulos desde la red.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Biblioteca y módulos dentro del paquete. Topes antes de invocar la biblioteca. Las directivas que relajan la seguridad se ignoran con diagnóstico.
- **Supuestos (`FASM`):** mermaid 13.0.0 permite una configuración restrictiva que el plan verifica.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Sin red, abrir un ejemplo de cada familia admitida y renderizarlo.
- **FOUT-002:** Un diagrama con directiva de seguridad relajada, `click` con llamada, `<script>` e imagen remota no ejecuta nada ni accede a la red.

---

## 6. Prioridades específicas y desempates

- La seguridad prevalece sobre la fidelidad a la representación interactiva de Mermaid.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Qué familias se admiten | Inventario de mermaid 13.0.0 con aprobación del promotor; secuencias obligatoria (RF-114) | Cierra A-12 sin decidir de antemano el alcance. |

## 8. Dudas pendientes o riesgos

- **Inventario de familias pendiente:** bloquea el plan de 009, que debe empezar por él.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
