# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-005
- **Funcionalidad:** `005-lienzo`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-004`, `OBJ-007`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Un arquitecto que explica una parte de un sistema grande necesita reorganizar solo esa parte sin desordenar el resto, moverse con soltura por miles de elementos y dar estilo sin tocar la fuente. Quien no usa ratón o usa lector de pantalla necesita una forma equivalente de recorrer el diagrama. 005 ofrece el lienzo, la distribución, los estilos y una vista estructurada accesible.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-007):** Reorganizar una selección deja intactas las posiciones de lo no seleccionado y se deshace en un paso.
- **FOBJ-002 (→ OBJ-004):** Navegar con fluidez por un diagrama de 1.000 elementos con desplazamiento, zoom, encuadre y minimapa.
- **FOBJ-003 (→ OBJ-007):** Los estilos se aplican con una precedencia visible y nunca modifican la fuente.
- **FOBJ-004 (→ OBJ-004):** La vista estructurada permite recorrer elementos y relaciones con teclado y lector de pantalla.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Edición estructural desde el lienzo, que corresponde a 010 según la matriz de cada lenguaje.
- **FNOBJ-002:** Exploración de dependencias y vistas guardadas de modelo, que corresponden a 006 y 014.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Lienzo siempre opaco. Colores desde tokens del sistema de diseño. Ninguna información solo por color. Movimiento reducido según el ajuste Efectos.
- **Preferencias (`FPREF`):** Distribución inteligente que minimiza el desplazamiento respecto a la disposición anterior.
- **Supuestos (`FASM`):** La biblioteca de dibujo elegida en el plan alcanza el presupuesto de OUT-004 en WebView2.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Reordenar dos nodos unidos a un tercero externo y deshacer: las coordenadas externas no cambian y las conexiones conservan sus extremos.
- **FOUT-002:** Con Narrador de Windows y sin ratón, encontrar una relación en la vista estructurada y oír sus extremos.

---

## 6. Prioridades específicas y desempates

- Respetar la disposición que la persona ha construido prevalece sobre la optimización del algoritmo.
- La fluidez con modelos grandes prevalece sobre los efectos visuales.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Precedencia de estilos | Manual de vista, manual de modelo, regla, estilo reutilizable, tipo y tema (DEC-065, ACL-010) | Origen visible y reversible. |
| **FDEC-002** | Modos de distribución | Manual, automática e inteligente definidos en RF-107 | Concreción de M-5. |

## 8. Dudas pendientes o riesgos

- **Presupuesto de rendimiento:** se fija en el plan con el piloto HALL-003.
- **Criterios que dependen de 006, 014 y 015:** se cierran cuando sus productores estén integrados.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
