# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-011
- **Funcionalidad:** `011-intercambio`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-006`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Los diagramas solo son útiles si llegan a quien los necesita: un cliente, un equipo de BI, una wiki o una herramienta como Draw.io. Esa persona no debe recibir lo que no le corresponde, como el código fuente o las definiciones SQL, ni un PDF ilegible porque el diagrama se ha encogido hasta 4 puntos. Y cuando un diagrama falla, el documento consolidado tiene que decirlo en lugar de parecer completo. 011 produce exportaciones fieles, legibles y filtradas por perfil, e importa SQL y Draw.io sin ejecutar nada.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-006):** Cada formato admitido (PNG, SVG, PDF, JPEG, WebP, Markdown, HTML autónomo, fuentes, SQL y Draw.io) coincide con su caso de referencia.
- **FOBJ-002 (→ OBJ-006):** Un consolidado de 50 diagramas con errores identifica cada fallo y nunca parece completo.
- **FOBJ-003 (→ OBJ-006):** Un perfil excluye fuente y definiciones SQL por defecto y ningún parámetro ordinario lo elude.
- **FOBJ-004 (→ OBJ-006):** El texto relevante nunca queda por debajo del umbral de legibilidad sin advertirlo.
- **FOBJ-005 (→ OBJ-006):** Importar SQL o Draw.io muestra las pérdidas antes de confirmar y no ejecuta nada.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Perfiles protegidos con contraseña y autorizaciones de automatización (REV-001), aplazados a una versión posterior.
- **FNOBJ-002:** Editor visual de plantillas e intercambio de plantillas.
- **FNOBJ-003:** Visio y PowerPoint (NOBJ-009).
- **FNOBJ-004:** Verificar las conversiones entre sintaxis de secuencia, que corresponde a 007.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Ninguna exportación contiene credenciales, rutas privadas ni secretos. Importar SQL nunca abre una sesión de escritura ni ejecuta sentencias. Fuentes incrustadas en las exportaciones. Las relaciones lógicas no se exportan como claves foráneas.
- **Preferencias (`FPREF`):** Tema claro por defecto, independiente del editor. Perfiles manuales por defecto.
- **Supuestos (`FASM`):** El piloto HALL-003 confirma la fidelidad y la accesibilidad del texto en SVG y la exportación parcial con errores.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Abrir sin red un HTML de 25 diagramas, seguir el índice y comprobar que el código no está.
- **FOUT-002:** Con un perfil que excluye la fuente, --include-source devuelve error sin generar contenido.
- **FOUT-003:** En mosaico, cada conexión que cruza una página tiene marca de continuidad en ambas.
- **FOUT-004:** El SQL exportado desde DBML, reimportado, tiene las mismas claves que el modelo.

---

## 6. Prioridades específicas y desempates

- **No revelar prevalece sobre completar:** ante la duda sobre si un contenido está excluido, no se incluye.
- **Legibilidad sobre compacidad:** si el texto quedaría ilegible, se generan vista general y detalles en lugar de encoger.
- **Fallo visible sobre resultado aparente:** un consolidado con errores lleva sus secciones de error y devuelve error.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Perfiles protegidos | Aplazados; RF-087 sin protección (REV-001) | Sin un modelo de confianza viable sin servicios, la protección no sería real. |
| **FDEC-002** | Consolidado con errores | Sección explicativa y error; --strict conserva el destino (DEC-054) | El fallo debe ser visible. |
| **FDEC-003** | Legibilidad | Umbral de 10 puntos, regulable de 7 a 14 (DEC-060) | Equilibrio entre tamaño y lectura. |
| **FDEC-004** | Combinaciones de parámetros de página | --fit incompatible con --tile y --scale; solapamiento inicial de 10 mm (M-17, L-10) | Concreción para hacer verificable RF-037. |

## 8. Dudas pendientes o riesgos

- **Topes de páginas y memoria:** cifras que el plan propone y mide (VAL-003).
- **Fidelidad de Draw.io en ida y vuelta:** depende de qué semántica se recupera de forma fiable; se mide con casos de referencia.
- **Solapamiento de 10 mm:** valor inicial propuesto, a validar en impresión real.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
