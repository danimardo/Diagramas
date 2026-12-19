# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-008
- **Funcionalidad:** `008-bpmn`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-003`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Los analistas documentan procesos en BPMN y necesitan revisar sus recorridos: carriles, eventos, compuertas y destinos de cada rama. Un archivo BPMN puede contener scripts y referencias externas que Diagramas nunca debe ejecutar ni cargar. 008 permite abrir, editar y reabrir BPMN con seguridad.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-003):** Un proceso con carriles, eventos y compuertas se abre, se guarda y se reabre con los mismos destinos y carriles.
- **FOBJ-002 (→ OBJ-003):** Un error en una rama se localiza y se corrige sin perder el resto del proceso.
- **FOBJ-003 (→ OBJ-003):** Los scripts, condiciones e importaciones se conservan como texto y nunca se ejecutan.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Ejecutar o simular procesos.
- **FNOBJ-002:** Convertir BPMN a otros lenguajes.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Analizador XML con topes y sin entidades externas. Ningún acceso a red al abrir un archivo.
- **Preferencias (`FPREF`):** Conservar también la sintaxis textual original de Diagrams.
- **Supuestos (`FASM`):** bpmn-moddle 10.4.0 funciona sin red dentro del paquete.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Abrir un BPMN con `scriptTask`, condición de script e importación remota: nada se ejecuta, no hay accesos a red y el contenido se conserva al guardar.

---

## 6. Prioridades específicas y desempates

- Conservar el archivo íntegro prevalece sobre representar todos sus elementos: lo no admitido se explica y se mantiene.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Contenido ejecutable | Definido en RF-113 y aplicado también por 009 | Concreción de A-12. |

## 8. Dudas pendientes o riesgos

- **Sintaxis textual original de Diagrams para BPMN:** depende del contraste de HALL-001.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
