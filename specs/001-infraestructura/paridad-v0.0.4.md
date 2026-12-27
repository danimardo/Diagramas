# Contraste de paridad con Diagrams v0.0.4 (093a4f9)

001 T043 · RF-001, RF-001a · 19-12-2026

## Método y límites

- **Fuente.** Clon de solo lectura de `https://github.com/dquinteros/diagrams` en la etiqueta `v0.0.4`. `git rev-parse --short HEAD` da `093a4f9`, con fecha de commit 15-07-2026. El clon está en la carpeta temporal de la sesión, fuera del repositorio.
- **Tipo de contraste.** Lectura estática del código fuente de la versión etiquetada. No se compiló ni se ejecutó, porque exige Rust, Tauri y sus dependencias nativas. Cada fila queda **Contrastada**: la capacidad existe en el código y se cita el archivo. El estado **Verificada** queda para 017, con evidencia ejecutada sobre Diagramas.
- **Rutas.** Son relativas a la raíz del repositorio de referencia.
- **Observaciones.** La columna «Diferencia» indica lo que la comprobación de Diagramas pide además de lo que hace la referencia. Según RF-001, esas mejoras ya figuran en los requisitos de Diagramas o se elevan a decisión humana; no cambian el estado de la fila.

## Filas

| ID | Observado en 093a4f9 | Evidencia | Diferencia con la comprobación de Diagramas |
|---|---|---|---|
| <a id="par-001"></a>PAR-001 | Las relaciones dibujan extremos «uno» y «muchos» (pata de gallo). La cardinalidad sale de la fuente DBML, así que se conserva al reabrir. | `src/components/Diagram/RelationshipEdge.tsx:19-20` | — |
| <a id="par-002"></a>PAR-002 | Distribución automática con dagre. «Reset layout» borra todas las posiciones manuales. | `src/hooks/useDiagramLayout.ts`, `src/lib/layoutEngine.ts`, `src/hooks/useNodePositions.ts:78-79`, `src/components/Diagram/ZoomControls.tsx:16` | La referencia reordena todo. Reordenar solo la selección, sin mover lo de fuera, es una mejora de Diagramas (HU-005). |
| <a id="par-003"></a>PAR-003 | Participantes, mensajes ordenados y líneas de vida. | `src/lib/sequence/parse.ts`, `src/lib/sequence/layout.ts`, `src/components/Sequence/SequenceCanvas.tsx:10-14` | — |
| <a id="par-004"></a>PAR-004 | `activate` y `deactivate` con su glifo de activación. | `src/components/Editor/sequenceLanguage.ts:8-9`, `src/components/Sequence/SequenceCanvas.tsx:12` | — |
| <a id="par-005"></a>PAR-005 | Notas `over`, `left` y `right` asociadas a participantes. Sin destino, la nota abarca a todos. | `src/lib/sequence/layout.ts:141`, `src/lib/diagramTypes.ts:103` | — |
| <a id="par-006"></a>PAR-006 | Fragmentos `alt` y `loop`, y además `opt` y `par`. | `src/components/Editor/sequenceLanguage.ts:16-19` | `opt` y `par` existen en la referencia y no tienen fila. Se elevan a decisión (ver hallazgos). |
| <a id="par-007"></a>PAR-007 | Fuente BPMN textual (no XML) con carriles en orden de declaración. | `src/lib/bpmn/parse.ts`, `src/lib/bpmn/types.ts:18,31-32`, `src/components/Bpmn/BpmnCanvas.tsx:73-75` | — |
| <a id="par-008"></a>PAR-008 | Eventos de inicio y fin, y compuertas exclusiva (`xor`) y paralela (`and`) con sus ramas. | `src/lib/bpmn/types.ts:4-11,46-53`, `src/components/Bpmn/BpmnGlyphs.tsx:67-78` | — |
| <a id="par-009"></a>PAR-009 | Resaltado por lenguaje con CodeMirror 6: palabras clave, cadenas y comentarios. | `src/components/Editor/dbmlLanguage.ts:126,165,183-189`, `src/components/Editor/languages.ts`, `sequenceLanguage.ts`, `bpmnLanguage.ts` | — |
| <a id="par-010"></a>PAR-010 | Diagnóstico en línea con `@codemirror/lint`: subraya el tramo del error DBML y desaparece al volver a analizar sin error. | `src/components/Editor/CodeEditor.tsx:22`, `src/App.tsx:130-134` | — |
| <a id="par-011"></a>PAR-011 | Un identificador monótono impide que un análisis lento sobrescriba un resultado más reciente. | `src/hooks/useDbmlParser.ts` (`requestIdRef`) | — |
| <a id="par-012"></a>PAR-012 | El desplazamiento aplica una transformación a la vista, no a las coordenadas del modelo. | `src/hooks/useViewTransform.ts:73,83` | — |
| <a id="par-013"></a>PAR-013 | Acercar y alejar cambian la escala de la transformación; la fuente no cambia. | `src/hooks/useViewTransform.ts`, `src/components/Diagram/ZoomControls.tsx` | — |
| <a id="par-014"></a>PAR-014 | «Fit to screen» en los lienzos ER, BPMN y de arquitectura. | `src/components/Diagram/DiagramCanvas.tsx:316`, `src/components/Bpmn/BpmnCanvas.tsx:119` | — |
| <a id="par-015"></a>PAR-015 | Minimapa con rectángulo del área visible. | `src/components/Diagram/MiniMap.tsx:9,126`, `src/components/Diagram/MiniMapViewport.tsx` | — |
| <a id="par-016"></a>PAR-016 | Pasar el puntero resalta las conexiones. | `src/components/Architecture/ArchGlyphs.tsx:52,108`, `src/App.tsx:53,331` | La referencia no ofrece un equivalente con teclado. Diagramas lo exige por accesibilidad (constitución, CA-094). |
| <a id="par-017"></a>PAR-017 | Un clic selecciona una conexión y la resalta. | `src/components/Diagram/DiagramCanvas.tsx:57,147,191` | No se puede seleccionar con teclado. Diagramas lo exige. |
| <a id="par-018"></a>PAR-018 | Animación continua de hormigas en marcha en la conexión seleccionada. | `src/index.css:37-48` (`.edge-animated`) | La referencia no respeta el movimiento reducido. Diagramas lo sustituye por una señal estática (RF-093, `data-motion`). |
| <a id="par-019"></a>PAR-019 | Importa DDL de PostgreSQL, MySQL, SQL Server y SQLite con `sqlparser`, solo analizándolo; no hay conexión ni ejecución. | `src-tauri/src/sql_import/mod.rs:7-25` | — |
| <a id="par-020"></a>PAR-020 | Genera SQL desde DBML para los cuatro dialectos, con claves primarias y foráneas. | `src-tauri/src/sql/{postgres,mysql,mssql,sqlite}.rs`, `src-tauri/src/sql/mssql.rs:49` | — |
| <a id="par-021"></a>PAR-021 | Exporta SVG clonando el lienzo con su espacio de nombres. | `src/lib/exportImage.ts:20`, `src/App.tsx:253-255` | — |
| <a id="par-022"></a>PAR-022 | Exporta PNG con las dimensiones del diagrama y el fondo del tema. | `src/App.tsx:262-264`, `src/lib/exportImage.ts` | — |
| <a id="par-023"></a>PAR-023 | Exporta PDF como una sola página del tamaño del diagrama, con la imagen PNG incrustada (jsPDF). | `src/lib/exportImage.ts:5,126-128` | La referencia no pagina y el PDF es una imagen, no un vector. La paginación de la comprobación es una mejora de Diagramas (HU-011). |
| <a id="par-024"></a>PAR-024 | Pestañas con documentos independientes. | `src/components/Toolbar/TabBar.tsx`, `src/hooks/useDocuments.ts` | No se observa que se guarde la selección o el cursor de cada pestaña. Recuperarlos es una mejora de Diagramas (HU-002). |
| <a id="par-025"></a>PAR-025 | Lista de recientes. Si abrir falla, quita la entrada sin explicar el motivo. | `src/components/Toolbar/RecentMenu.tsx`, `src/App.tsx:29-31,55,169-171` | Explicar que el archivo ya no existe es una mejora de Diagramas. |
| <a id="par-026"></a>PAR-026 | Autoguardado activable que escribe los documentos con archivo y cambios 1500 ms después de la última edición, ignorando los fallos. | `src/App.tsx:32-33,56,383-416` | La referencia no tiene intervalo configurable ni detecta conflictos con cambios externos. RF-004 y RF-005 son requisitos de Diagramas. |
| <a id="par-027"></a>PAR-027 | Al cerrar una pestaña con cambios, un diálogo permite guardar, descartar o cancelar. | `src/App.tsx:200-211`, `src/components/ConfirmDialog.tsx` | — |
| <a id="par-028"></a>PAR-028 | La sesión (pestañas abiertas y activa) se guarda 500 ms después de cada cambio y se restaura al arrancar. | `src/lib/session.ts`, `src/App.tsx:35,417-419` | La referencia tiene una sola ventana. Restaurar varias ventanas (RF-006) es una mejora de Diagramas. |
| <a id="par-029"></a>PAR-029 | Temas claro y oscuro en todos los tipos de diagrama sin tocar la fuente. | `src/lib/themes.ts`, `src/context/ThemeContext.tsx` | — |
| <a id="par-030"></a>PAR-030 | Aplicación local sin cuenta; el DBML se analiza en Rust dentro del proceso. | `src-tauri/src/commands/parse.rs`, `src/hooks/useDbmlParser.ts` | — |
| <a id="par-031"></a>PAR-031 | No hay cliente HTTP ni telemetría en `src` ni en `src-tauri/src`; los permisos no incluyen el complemento HTTP. | Búsqueda de `fetch(`, `http`, `telemetry`, `analytics` y `sentry`: solo aparecen el espacio de nombres SVG y un texto de ejemplo. `src-tauri/capabilities/default.json` | La referencia no declara CSP (`"csp": null` en `src-tauri/tauri.conf.json`). Diagramas sí la declara. |
| <a id="par-032"></a>PAR-032 | Fragmentos `opt` y `par` en el lenguaje de secuencias. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Editor/sequenceLanguage.ts:18-19` | — |
| <a id="par-033"></a>PAR-033 | Rectángulo de grupo de tablas en el lienzo ER. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Diagram/TableGroupRect.tsx` | — |
| <a id="par-034"></a>PAR-034 | Nodo de enumeración en el lienzo ER. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Diagram/EnumNode.tsx` | — |
| <a id="par-035"></a>PAR-035 | Notas adhesivas en el lienzo ER. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Diagram/StickyNoteNode.tsx` | — |
| <a id="par-036"></a>PAR-036 | Barra de búsqueda de tablas. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Diagram/SearchBar.tsx` | — |
| <a id="par-037"></a>PAR-037 | Autocompletado de DBML en el editor. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Editor/dbmlCompletion.ts` | — |
| <a id="par-038"></a>PAR-038 | Plegado de bloques DBML en el editor. Fila añadida por decisión del promotor (T044, 19-12-2026). | `src/components/Editor/dbmlFolding.ts` | — |

## Hallazgos para decisión humana (RF-001)

Están en el código de la versión etiquetada y no tienen fila PAR. No se añaden filas ni identificadores: el promotor decide si entran en la paridad.

1. **Tipo de diagrama de arquitectura.** `src/lib/diagramTypes.ts:5,141`, `src/lib/architecture/`, `src/components/Architecture/`. El README de la versión no lo menciona.
2. **Fragmentos `opt` y `par` en secuencias.** `src/components/Editor/sequenceLanguage.ts:18-19`.
3. **Capacidades del editor y del lienzo ER:** búsqueda de tablas (`SearchBar.tsx`), notas adhesivas (`StickyNoteNode.tsx`), grupos de tablas (`TableGroupRect.tsx`), enumeraciones (`EnumNode.tsx`), autocompletado (`dbmlCompletion.ts`) y plegado (`dbmlFolding.ts`) de DBML.

## Decisión del promotor sobre los hallazgos (T044, 19-12-2026)

- **Entran en la paridad:**
  - el hallazgo 2, los fragmentos `opt` y `par`, que pertenecen a la funcionalidad de secuencias;
  - el hallazgo 3, los extras del editor y del lienzo ER, que corresponden a 004 y 006.
- **Exclusión aprobada:** el hallazgo 1, el tipo de diagrama de arquitectura. Puede plantearse como funcionalidad futura.
- **Filas añadidas** (propagación delegada):
  - PAR-032 en 007;
  - PAR-033 a PAR-035 en 006;
  - PAR-036 a PAR-038 en 004.

  Cada funcionalidad añade su tarea de implementación y prueba al empezar. Ninguna fila queda en *Propuesta*.

## Comparación con `main`, incidencias y solicitudes de cambio (HALL-001)

26-12-2026 · RF-001 · CA-001. Consulta de solo lectura con `gh api` a `https://github.com/dquinteros/diagrams`; no se compiló ni ejecutó nada del proyecto ni se escribió en él.

| Origen consultado | Revisión | Resultado observado | ¿Capacidad nueva? |
|---|---|---|---|
| Comparación `v0.0.4...main` | `v0.0.4` = `093a4f9`; `main` = `093a4f9` | Idénticas: 0 commits y 0 archivos de diferencia. | No |
| Ramas | Solo `main` (`093a4f9`) | No hay otras ramas publicadas. | No |
| Publicaciones | `v0.0.1` a `v0.0.4` | `v0.0.4` es la más reciente. | No |
| Incidencias, abiertas y cerradas | Consulta del 26-12-2026 | Ninguna. | No |
| Solicitudes de cambio, abiertas y cerradas | [#1](https://github.com/dquinteros/diagrams/pull/1), integrada en `2c40084` | El commit de integración es anterior a `v0.0.4` (la etiqueta va 1 commit por delante), así que la versión de referencia ya la contiene. Describe arreglos: nombre de archivo en Windows, exportación SQL con notas, comprobaciones y parciales, carril sin nombre en BPMN y subrayado de errores en los cuatro tipos. | No respecto de `v0.0.4` |

**Capacidades nuevas para decidir: ninguna.** No se revisaron las bifurcaciones de terceros, que RF-001 no incluye. **HALL-001 cerrado el 26-12-2026 con la aprobación del promotor. Resultado: sin diferencias.**

**Observación.** La solicitud #1 describe el subrayado de errores en los cuatro tipos de diagrama, mientras la fila PAR-010 de este documento solo cita DBML. No es una diferencia entre la etiqueta y `main`.
