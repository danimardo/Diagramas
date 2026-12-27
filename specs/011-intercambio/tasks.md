---
description: "Tareas de 011 Intercambio y exportación"
---

# Tareas · 011 Intercambio y exportación

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-014 y UI-DEC-015), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). Comparación visual, corpus de Draw.io y SQL, y fuzzing del divisor de sentencias.

**Organización**: una historia, HU-011 (US1). **Requisitos previos**:
- contrato de 003 (T007) y lienzo de 005 (T010) para comparar la fidelidad;
- modelo de 006 (T005) y revisión XML de 008 (T004).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-011.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Piloto del pintor (D-011-1) en `tests/piloto-pintor/`:
  - comprobar la licencia de tdewolff/canvas (resultado: LGPL-2.1 y un módulo sin licencia en su grafo);
  - dibujar escenas del corpus a PDF, PNG y SVG con Inter y JetBrains Mono incrustadas;
  - comparar con el lienzo y fijar el umbral de diferencia de píxeles;
  - medir la memoria con D-003-1.

  Registrar el resultado en `specs/011-intercambio/research.md`.

  **Estado (21-12-2026):** cerrada. Licencia, escenas, fuentes y memoria en [R-007](research.md); el piloto motivó la decisión del promotor de escribir un pintor propio ([R-008](research.md)). La comparación con el lienzo de 005 sigue pendiente de que exista el lienzo; mientras tanto el pintor se compara con lectores independientes (PyMuPDF y Edge).
- [x] T002 Reserva humana: confirmar la incorporación de tdewolff/canvas con el resultado de T001 y fijar su versión en `docs/versiones.md`.
  **Estado (21-12-2026):** resuelta por decisión del promotor: **no se incorpora tdewolff/canvas** (LGPL-2.1 de fribidi y `scanx` sin licencia en su grafo, [R-007](research.md)). Se escribe un pintor propio sobre `golang.org/x/image` ([R-008](research.md)); sin auxiliar Rust.
- [x] T003 [P] Crear en `tests/corpus/intercambio/` el corpus de Draw.io (comprimido, sin comprimir y hostil) y de SQL por dialecto (CREATE, ALTER, INSERT, bloques `$$` y una sentencia inválida).

---

## Fase 2: Base de la funcionalidad

- [x] T004 Escribir en rojo en `internal/export/pintor_test.go` las pruebas del `Pintor` desde la escena de 003: PDF, PNG, JPEG al 95 % con fondo blanco y SVG, con proporciones, canal alfa y fuentes incrustadas (CA-041 y DS-003).
- [x] T005 Implementar `internal/export/pintor.go` (con `raster.go`, `pdf.go`, `svgout.go` y `tipografias.go`) como **pintor propio** sobre `golang.org/x/image` e `image/jpeg` (decisión del promotor del 21-12-2026, sustituye a tdewolff/canvas), hasta pasar T004. Mermaid reutiliza su SVG determinista para la salida SVG.
- [x] T006 [P] Escribir en rojo en `internal/export/webp/webp_test.go` las pruebas del codificador WebP sin pérdida (D-011-2): conformidad con un decodificador de referencia y canal alfa.
- [x] T007 Implementar el codificador WebP limitado al modo sin pérdida en `internal/export/webp/`, hasta pasar T006.

---

## Fase 3: Historia 1. Exportar, publicar e importar sin perder contenido (P1) 🎯 MVP

**Objetivo**: paginación legible, consolidados, plantillas, perfiles con exclusiones prioritarias, Draw.io, SQL y DDL.

**Comprobación independiente**: escenarios 1 a 11 de la [guía](quickstart.md).

### Paginación y legibilidad (RF-037 a RF-041)

- [x] T008 [P] [US1] Escribir en rojo en `internal/export/paginas_test.go` las pruebas de paginación según `data-model.md`:
  - `OpcionesPagina.modo` con `ajuste` incompatible con `mosaico` y con `escala`;
  - `OpcionesPagina.solape` de 10 mm;
  - `OpcionesPagina.umbralTexto` entre 7 y 14 pt, con sus extremos;
  - marcas de continuidad en ambos lados de cada conexión que cruza un borde.
- [x] T009 [US1] Implementar en `internal/export/` la paginación, el umbral de legibilidad y el `PlanExportacion` con el número de páginas y los avisos antes de escribir, hasta pasar T008.
  - Estado (20-12-2026): la paginación es geometría pura sobre la escena; el tamaño del texto relevante es el nominal (12 unidades) o `OpcionesPagina.TextoEscena`. Cuando exista el pintor (T005), su medida real sustituye al nominal; T005 sigue pendiente de T002.

### Consolidados, plantillas y tema (RF-032, RF-033, RF-036, RF-042, RF-053)

- [x] T010 [P] [US1] Crear las tres plantillas incluidas en `internal/export/plantillas/`, validadas con campos desconocidos rechazados. Según `data-model.md`: `Plantilla.logotipo` es una ruta relativa y `Plantilla.autor` lo escribe la persona.
- [x] T011 [US1] Implementar los consolidados en PDF, HTML autónomo sin recursos externos y Markdown con carpeta de imágenes:
  - portada, índice enlazado, secciones por carpeta y numeración;
  - secciones de error que sustituyen a los gráficos fallidos;
  - el tema claro por defecto, independiente del editor.

  Deben pasar los escenarios 1, 2 y 6 en `internal/export/consolidado_test.go`.

### Perfiles y exclusiones (RF-034, RF-035, RF-087)

- [x] T012 [P] [US1] Escribir en rojo en `internal/profiles/profiles_test.go` las pruebas de perfiles según `data-model.md`:
  - `PerfilExportacion.exclusiones` prevalece sobre los parámetros ordinarios;
  - `PerfilExportacion.seleccion` dinámica;
  - sin credenciales ni rutas absolutas;
  - `--dry-run` sin archivos;
  - error sin revelar contenido (CA-PERFIL-01).
- [x] T013 [US1] Implementar `internal/profiles/` hasta pasar T012.
- [x] T014 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/exportacion.go` (`ExportacionService`), con escritura en temporal y renombrado, los estados de RF-118 y la superficie de [servicios.md](contracts/servicios.md). `ResultadoExportacion.estado` y `ResultadoExportacion.omisiones` según `data-model.md`.

### Draw.io (RF-067)

- [x] T015 [P] [US1] Escribir en rojo en `internal/interchange/drawio/drawio_test.go` las pruebas de ida y vuelta y de XML hostil:
  - revisión de 008;
  - descompresión con límite de tamaño y proporción (D-002-2);
  - semántica recuperada solo si es inequívoca;
  - contenido activo bloqueado (RF-113).
- [x] T016 [US1] Implementar la importación y exportación de Draw.io en `internal/interchange/drawio/`, hasta pasar T015.
  **Estado (20-12-2026):** tablas y relaciones ER recuperadas; la semántica BPMN no se recupera todavía (sus formas quedan como gráficos con pérdida declarada).

### SQL y DDL (RF-068, RF-117)

- [x] T017 [P] [US1] Escribir en rojo y con fuzzing en `internal/interchange/sql/divisor_test.go` las pruebas del divisor de sentencias: comillas, comentarios y bloques `$$`; `INSERT`, `UPDATE` y `DELETE` descartados con aviso; error en su línea; nada ejecutado.
- [x] T018 [US1] Implementar en `internal/interchange/sql/` el divisor, la detección del dialecto y el análisis por sentencia con @dbml/core en el anfitrión JS (PostgreSQL, SQL Server y MySQL; MariaDB como MySQL), hasta pasar T017.
  **Estado (21-12-2026):** hecho. Divisor y dialecto en Go; análisis por sentencia con @dbml/core en el anfitrión Node (D-003-2) mediante `motores/js/entradas/sql.js` y `internal/interchange/sql/dbmlcore`; fusión en Go (`importar.AnalizarCon`).
- [x] T019 [US1] Escribir en rojo y después implementar en `internal/interchange/sql/sqlite/` el analizador y el emisor propios de SQLite, limitados a `CREATE TABLE`, `CREATE INDEX` y claves (D-011-3).
- [x] T020 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar en `internal/interchange/ddl/` la exportación de DDL por dialecto, con la prueba de reimportación de CA-117: las claves coinciden y la relación lógica no aparece.
  **Estado (21-12-2026):** hecho. Emisor de SQLite (propio) y de PostgreSQL, SQL Server, MySQL y MariaDB con @dbml/core; reimportación de CA-117 en los cinco dialectos.
- [x] T021 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/importacion.go` (`ImportacionService`), con `ImportacionPropuesta` sin efectos hasta confirmar (`data-model.md`).
  - Estado (20-12-2026): caso de uso en `internal/interchange/importar` (propuesta, confirmación y DBML aceptado por @dbml/core) y servicio con su superficie de contrato. Por T018 y T020, el análisis por sentencia y los emisores de PostgreSQL, SQL Server y MySQL/MariaDB devuelven `IMP-ANALIZADOR-PENDIENTE` o `DDL-DIALECTO-NO-ADMITIDO`; solo SQLite está completo. Los gráficos de Draw.io no se convierten en documento (pérdida `sin-documento`).

### Interfaz

- [x] T022 [US1] Implementar en `frontend/src/features/exportacion/` Exportar (UI-SCR-006) y Publicación (UI-SCR-021), y en `frontend/src/features/importacion/` la Revisión de importación (UI-SCR-022).
- [x] T023 [US1] Escribir y pasar UI-TEST-053 a UI-TEST-058 en `tests/e2e/intercambio.spec.ts`.

---

## Fase 4: Cierre

- [ ] T024 Reserva humana: prueba manual guiada de impresión real del umbral de legibilidad (CA-039).
- [x] T025 Retirar `tests/piloto-pintor/` y ejecutar `wails3 task verify`.

## Dependencias y orden

- **Pintor y WebP.** T001 → T002 → T005←T004. T007←T006.
- **Paginación y consolidados.** T009←T008, y depende de T005. T011 depende de T009 y T010.
- **Perfiles y servicio.** T013←T012. T014 depende de T009, T011 y T013.
- **Draw.io y SQL.** T016←T015. T018←T017. T020 depende de T018 y T019. T021 depende de T016 y T018.
- **Consumidores.** 012 usa T014 y T020. 014 y 015 reutilizan el divisor (T018) y el DDL (T020).

## Ejecución en paralelo

```text
T001 y T003 a la vez; T004 y T006 a la vez; T008, T010, T012, T015 y T017 a la vez.
```

## Estrategia

1. **MVP.** Pintor y exportación individual (T004, T005, T008, T009 y T014).
2. **Después.** Consolidados, perfiles, Draw.io, SQL e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T026 Antes de T014: el caso de uso de exportación (temporal, estados de RF-118) vive en `internal/exporting` con prueba primero; `services/exportacion.go` solo adapta. 012 depende de esta tarea (R2-02).
- [x] T027 Tras el piloto T001: registrar en `research.md` y `docs/versiones.md` que el **pintor propio sobre `golang.org/x/image`** sustituye al auxiliar Rust aprobado (svg2pdf y resvg) y que tdewolff/canvas queda descartada (decisión del promotor del 21-12-2026; R2-07).
  **Estado (21-12-2026):** registrado en [R-008](research.md) y en `docs/versiones.md`.
- [x] T028 Con T020: prueba en rojo con identificadores hostiles por dialecto (comillas, `;`, saltos de línea, `--`, `]]`, longitud) en el DDL y en sus comentarios y cabecera (R2-09).
  **Estado (21-12-2026):** hecho también sobre la salida de @dbml/core. Hallazgo: la biblioteca no duplica la comilla de cierre del identificador ni entrecomilla el nombre del tipo enumerado, así que Go rechaza antes de emitir esos nombres y revisa la salida (solo CREATE, ALTER, COMMENT y EXEC). Ver `ejecucion.md`.
- [x] T029 Antes de T014: lector SVG propio en `internal/exporting/svg` (trazados, texto, formas básicas y transformaciones) para PDF y PNG de Mermaid; piloto con el SVG de 009 (R2-29).
  - Estado (20-12-2026): el lector devuelve figuras planas (trazados absolutos con cúbicas y textos con su matriz); pintarlas en PDF y PNG es de T005, que sigue pendiente de T002. Piloto: las 33 familias del corpus de 009 se leen sin colores ni unidades sin resolver; solo quedan los avisos `filtro` (sombra de Mermaid, omitida) y `gradiente` (sankey, aproximado por la media de sus paradas).
- [x] T030 Con T018: piloto en rojo con `ALTER` aislado, bloques `$$` y ejecución de `@dbml/core` en el anfitrión **Node** (D-003-2 vigente; donde decía QuickJS rige Node); la fusión de resultados parciales se hace en Go (R2-28).
  **Estado (21-12-2026):** hecho con Node, no con QuickJS (decisión D-003-2 vigente): un `ALTER` o un `CREATE INDEX` aislados no producen nada en @dbml/core, así que se validan junto a los `CREATE TABLE` aceptados.
- [x] T031 Con T019: Go filtra las relaciones lógicas antes de generar DBML; prueba con el modelo de 006 (R2-40).
  **Estado (20-12-2026):** el filtro está en `ddl.DesdeModelo`, por el que pasa cualquier emisor (también el futuro de @dbml/core, que recibirá el DBML generado desde el esquema ya filtrado).

## Huecos del diálogo Exportar (23-12-2026)

Detectados al revisar RF-041, CA-041, RF-042 y RF-053 contra la interfaz de escritorio.

- [x] T032 Diálogo Exportar de escritorio con anchura, altura, DPI, calidad JPEG, fondo, dimensiones previas y aviso de memoria (RF-041, CA-041); validación en Go compartida con la CLI. Prueba primero (TST-002).
- [x] T033 «Exportar de todos modos (incompleto)» con confirmación en el diálogo: gráfico parcial en los formatos gráficos salvo Draw.io, y PDF con sección de error sin gráfico (RF-053, RF-033). Prueba primero (TST-002).
- [x] T034 Tema «actual» en Exportar y Publicación, resuelto a claro u oscuro antes de llegar a Go (RF-042). Prueba primero (TST-002).
- [x] T035 Decisión pendiente (RF-053): qué contiene un PNG, JPEG, WebP, SVG o Draw.io «incompleto» de un documento sin ningún gráfico vigente, y si el archivo de un gráfico parcial lleva una marca visible. Hoy esos formatos quedan deshabilitados sin gráfico y la marca está solo en el resultado.
  **Estado (26-12-2026):** decidido por el promotor y hecho: sin gráfico vigente los formatos de imagen siguen deshabilitados; un gráfico parcial lleva la marca «Incompleto» en PNG, JPEG, WebP, SVG, PDF, HTML y Markdown (UI-TEST-094). Draw.io sigue sin salida incompleta.

## Perfiles desde el escritorio (24-12-2026)

- [x] T036 Prueba primero (TST-002). RF-034, RF-035 y CA-034: guardar, sustituir y borrar (con confirmación) perfiles en Publicación; filtros por carpeta, nombre y tipo con selección calculada en Go (`ExportacionService.Seleccion`); exclusiones editables. Corrige que un perfil dinámico no seleccionaba nada en el escritorio. Pruebas en Go, Vitest y e2e.
- [x] T037 Decisión pendiente (RF-034): etiquetas de documentos. Los documentos no tienen etiquetas en el manifiesto, así que no hay filtro por etiqueta; un perfil con `etiquetas` no selecciona nada. Falta decidir dónde se guardan y cómo se editan.
  **Estado (26-12-2026):** hecho según el diseño aprobado. Etiquetas en el manifiesto, «Propiedades del documento» en el explorador y filtro en Publicación (UI-TEST-092). La CLI no selecciona con perfiles dinámicos: recibe las rutas y del perfil aplica las exclusiones.

## Campos del diálogo Exportar (25-12-2026)

- [x] T038 Prueba primero (TST-002). UI-SPEC: los campos de ancho, alto y resolución caben en el diálogo Exportar.

## Publicación como pestaña (25-12-2026)

- [x] T039 Prueba primero (TST-002). UI-SCR-021: Publicación es una pestaña del área de documento, no un diálogo; conserva la selección y las opciones al cambiar de pestaña y el diálogo Exportar la abre con «Publicar documentación…» (UI-DEC-014).

## Diseño aprobado el 26-12-2026

Resuelve las decisiones de T035 (marca en el gráfico parcial; sin gráfico, imágenes deshabilitadas) y de T037 (etiquetas en el manifiesto, editadas desde el explorador).

- [x] T040 Prueba primero (TST-002). RF-036 y UI-TEST-093: identidad de la plantilla en Publicación (logotipo validado, colores con contraste, tipografía, encabezado, pie, título, descripción y autor), guardada en el perfil y aplicada también por la CLI.
  **Estado (26-12-2026):** hecho (`internal/identidad`, UI-TEST-093). El logotipo solo se dibuja donde ya lo hacía la plantilla: portada del consolidado PDF y HTML; el PDF de un solo documento sin consolidar y el Markdown no lo llevan. La vista previa de una página no muestra encabezado ni pie.

## Nivel de detalle al exportar (26-12-2026)

- [x] T041 Prueba primero (TST-002). RF-042a: `opciones.nivel` en la exportación y selector en el diálogo Exportar.

## Marca de gráfico parcial en el idioma de la interfaz (26-12-2026)

- [x] T042 Prueba primero (TST-002). RF-053: la marca de un gráfico parcial sigue el idioma de la interfaz (Incompleto, Incomplete, Incompleto, Incomplet) en imágenes, SVG, PDF, HTML y Markdown; la CLI escribe en español.

## Aspecto de las tablas DBML (promotor, 27-12-2026)

- [x] T050 Prueba primero (TST-002). RF-042b: exportación con el aspecto de tarjeta, iconos, zonas y temas.
- [x] T051 Prueba primero (TST-002). RF-042a, RF-042c y RF-042d: la exportación usa el complemento, el nivel visto y los recorridos y colores de la pantalla.

## Aspecto por tipo de diagrama (promotor, 27-12-2026)

- [x] T052 Prueba primero (TST-002). RF-042e: exportación desde la misma escena que la pantalla.
