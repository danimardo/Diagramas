# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-015
- **Funcionalidad:** `015-migraciones`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-010`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Un administrador de bases de datos quiere pasar de un esquema a otro y necesita un SQL que pueda revisar y aplicar él mismo, con sus propias herramientas y en su momento. Lo peligroso es un script que borra datos sin avisar, que mezcla archivos de dos generaciones o que se calculó contra un catálogo que ya cambió. 015 compara, simula y genera scripts de migración y reversión con los riesgos a la vista, y nunca los ejecuta.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-010):** Dos esquemas, del mismo o de distinto motor, se comparan con tipos equivalentes y divergencias visibles.
- **FOBJ-002 (→ OBJ-010):** El SQL generado excluye por defecto lo destructivo y lo de compatibilidad desconocida, y explica por qué.
- **FOBJ-003 (→ OBJ-010):** Cada conjunto generado se identifica y sustituye entero al anterior.
- **FOBJ-004 (→ OBJ-010):** La migración muestra la fecha de la instantánea del destino y avisa si el catálogo ha cambiado.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Ejecutar SQL de migración o de reversión en cualquier base (NOBJ-007, CON-012).
- **FNOBJ-002:** Mover o transformar registros.
- **FNOBJ-003:** Transacción global entre varios archivos.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Ninguna conexión recibe SQL de migración. Operaciones destructivas excluidas por defecto con autorización selectiva. Simulación vigente obligatoria para riesgo alto, crítico, indeterminado o destructivo. Correspondencias exportables sin credenciales.
- **Preferencias (`FPREF`):** Recomendar la estrategia transaccional sin imponerla.
- **Supuestos (`FASM`):** La compatibilidad por motor y versión puede documentarse para las operaciones habituales; lo demás queda como desconocido.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Ante DROP TABLE y reducción de VARCHAR, el informe advierte riesgo crítico y alto, y el SQL principal no incluye la eliminación.
- **FOUT-002:** Dos generaciones seguidas en modalidad múltiple no dejan archivos mezclados en el destino.
- **FOUT-003:** Un conjunto de correspondencias importado en otro equipo no aplica un extremo de igual nombre y distinta estructura.
- **FOUT-004:** Sin diferencias, o con solo una eliminación excluida, no se genera un script principal vacío.

---

## 6. Prioridades específicas y desempates

- **No destruir sobre completar:** ante la duda, la operación va al archivo de revisión manual.
- **Incertidumbre visible:** una operación de compatibilidad desconocida nunca se presenta como segura ni reversible.
- **La decisión es de la persona:** la recomendación nunca sustituye una elección explícita.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Organización, transacciones y simulación | ACL-021 a ACL-037, ratificadas en REV-003 | Elegidas por el promotor en la revisión transversal. |
| **FDEC-002** | Migración sin operaciones | Informe sin script principal, también sin diferencias y con solo destructiva excluida (ACL-067, REV-003) | Evita un archivo vacío que parezca válido. |
| **FDEC-003** | Conjunto generado | Identificador, manifiesto y sustitución completa con recuperación de RF-090 (RF-127) | Concreción de A-21. |
| **FDEC-004** | Clave de correspondencias | Nombre calificado y huella estructural (RF-062e) | Concreción de A-22. |

## 8. Dudas pendientes o riesgos

- **Compatibilidad por motor y versión:** el volumen de casos documentables condiciona cuántas operaciones quedan como desconocidas.
- **Rendimiento de la simulación en modelos grandes:** se mide con los umbrales de RF-063p.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
