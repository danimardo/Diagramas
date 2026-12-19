# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-004
- **Funcionalidad:** `004-editor`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-001`, `OBJ-013`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Quien escribe un diagrama como código necesita saber al momento qué está mal y dónde, sin perder lo escrito y sin que un aviso antiguo le lleve a corregir algo que ya está bien. También necesita encontrar una tabla o una referencia en todo el proyecto. 004 ofrece el editor con resaltado, diagnósticos en línea, búsqueda, correcciones deterministas y una vista previa que nunca muestra una revisión equivocada.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-013):** Los errores aparecen en su línea mientras se escribe y desaparecen al corregirlos, sin mover el cursor.
- **FOBJ-002 (→ OBJ-001):** Resaltado, errores en línea y vista previa cubren PAR-009 a PAR-011.
- **FOBJ-003 (→ OBJ-013):** Buscar un identificador en el proyecto lleva al código y al elemento en el lienzo.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Sugerencias o correcciones mediante IA (NOBJ-004).
- **FNOBJ-002:** Correcciones que exijan interpretar el negocio, como inventar una clave primaria.
- **FNOBJ-003:** Renombrado semántico multidocumento, que corresponde a 010.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Los diagnósticos vienen del contrato de 003 con código y parámetros; el editor compone el texto en el idioma activo. Ningún diagnóstico impide guardar manualmente.
- **Preferencias (`FPREF`):** Reglas de buenas prácticas activables por lenguaje.
- **Supuestos (`FASM`):** El editor de código elegido en el plan admite resaltado por lenguaje y marcas por rango sin red.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Introducir y corregir un error antes de recibir el primer diagnóstico: la respuesta tardía no repone el error ni desplaza el cursor.
- **FOUT-002:** Con teclado y lector de pantalla, recorrer los diagnósticos de un documento y llegar a cada rango.

---

## 6. Prioridades específicas y desempates

- No perder texto prevalece sobre mostrar el diagnóstico más reciente.
- Una corrección dudosa no se ofrece: es mejor un aviso sin corrección que una corrección que cambie el significado.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Gravedades | Error, advertencia, recomendación e información (DEC-071) | Separar lo que rompe de lo que mejora. |
| **FDEC-002** | Correcciones | Solo deterministas, con diferencias y deshacer (DEC-072) | La persona decide las interpretaciones de negocio. |

## 8. Dudas pendientes o riesgos

- **Dependencia de 005 y 010 para cerrar CA-048 y RF-051:** se prueban antes con dobles; no bloquea el plan.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
