# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-002
- **Funcionalidad:** `002-proyectos`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-008`, `OBJ-011`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Quien documenta un sistema trabaja con muchos diagramas a la vez y no puede permitirse perder trabajo por un cierre inesperado, un cambio externo del archivo o un disco lleno. Tampoco quiere que su proyecto dependa de una base de datos local para abrirse en otro equipo. 002 hace que la fuente guardada sea la autoridad, que el historial local permita volver atrás y que el proyecto viaje completo como carpeta o como archivo `.diagramas`.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-008):** Un proyecto con varios diagramas se abre, se guarda y se reabre en otro equipo con sus posiciones, estilos, vistas guardadas y metadatos.
- **FOBJ-002 (→ OBJ-008):** Tras un cierre inesperado, la persona recupera sus borradores y su sesión sin que se haya sobrescrito ningún original.
- **FOBJ-003 (→ OBJ-011):** Un cambio externo del archivo nunca se pisa en silencio: se detecta al guardar y la persona decide.
- **FOBJ-004 (→ OBJ-011):** El proyecto compartido no contiene rutas personales, confianza local, credenciales ni registros.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Sincronización, nube o edición colaborativa (NOBJ-001, NOBJ-002).
- **FNOBJ-002:** Vigilancia permanente de archivos: los conflictos se detectan al guardar.
- **FNOBJ-003:** Atomicidad entre varios archivos o entre archivos y SQLite: se ofrece recuperación verificable, no transacción global.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Guardado manual por defecto. La fuente guardada y el manifiesto gobiernan, y SQLite solo guarda historial, sesión, preferencias e índices reconstruibles. Validar paquetes antes de extraerlos. Nunca eliminar la última copia recuperable.
- **Preferencias (`FPREF`):** La carpeta como formato legible en Git y el paquete con el mismo manifiesto.
- **Supuestos (`FASM`):** PRO-001 y PRO-002 sirven de punto de partida, pero deben contrastarse con los casos de conflicto, interrupción y migración en el plan (HALL-005).

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Interrumpir el proceso durante una escritura de 30 archivos y reabrir: ningún original se pierde y la aplicación ofrece solo opciones verificables.
- **FOUT-002:** Un proyecto guardado en un equipo se abre en otro sin su almacén local y conserva todo lo que OUT-009 promete.
- **FOUT-003:** Un paquete manipulado con rutas `..` o enlaces simbólicos se rechaza sin escribir fuera de la ubicación temporal.

---

## 6. Prioridades específicas y desempates

- Conservar el trabajo de la persona prevalece sobre la comodidad: ante la duda, se mantiene el borrador y se pregunta.
- La fuente legible prevalece sobre la eficiencia del formato: nada imprescindible para abrir el proyecto vive solo en SQLite.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Guardado por defecto | Manual, con automático opcional (DEC-023) | El original solo cambia por decisión de la persona. |
| **FDEC-002** | Conflicto externo | Comparar al guardar y dejar decidir (DEC-026, ACL-074) | Evita sobrescrituras silenciosas sin vigilancia permanente. |
| **FDEC-003** | Dónde vive un vínculo externo | Solo en el almacén local; el manifiesto marca el vínculo sin ruta (RF-098) | Las rutas locales no viajan (PRO-001, ADR-003). |

## 8. Dudas pendientes o riesgos

- **Formato físico del contenedor `.diagramas`:** se decide en el plan; no bloquea la especificación.
- **Retención del historial de deshacer y esquema criptográfico de las copias (M-2, L-2):** decisiones explícitas del plan.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
