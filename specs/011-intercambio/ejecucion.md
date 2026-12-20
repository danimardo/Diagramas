# Ejecución · 011 Intercambio y exportación

Registro de la prueba primero (TST-002), de los pilotos y de las comprobaciones. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Copia `plaza3`, rama `011-intercambio`, base 8e6d7b4.

## Pilotos y decisiones

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T001 | `DIAGRAMAS_PILOTO=1 go test -run TestPiloto -count=1 ./...` en `tests/piloto-pintor/` | PASS: 5 escenas del corpus y la escala de D-003-1 a PDF, SVG y PNG | Resultado en [research.md R-007](research.md). Comparación con el lienzo pendiente: 005 aún no tiene lienzo. |
| 20-12-2026 | T001 | `go list -deps` y lectura de `LICENSE*` en la caché de módulos | MIT en tdewolff/canvas; LGPL-2.1, GUST, Knuth y un módulo sin licencia en el grafo transitivo | Ver tabla de R-007. |
| 20-12-2026 | T002 | — | **Detenida, pendiente del promotor** | Decidido por delegación (20-12-2026): la regla delegada exige detenerse ante una licencia dudosa. No se añade a `go.mod`. T004 y T005 (pintor), T011, T014 y T027 esperan esa decisión. |
| 20-12-2026 | — | — | Fuentes copiadas a `internal/export/fuentes/` | Decidido por delegación (20-12-2026): las exportaciones Go no pueden incrustar archivos de `frontend/node_modules`; se copian los WOFF2 latinos con su OFL. Sirven a cualquier opción del pintor. |
| 20-12-2026 | T018 | — | Decidido por delegación | Sin marcas propias de MariaDB, la familia MySQL se detecta como MySQL (MariaDB se analiza igual según D-011-3); un empate de marcas devuelve los candidatos (`IMP-DIALECTO-AMBIGUO`). `DELIMITER` se avisa como directiva de cliente (`SQL-DIRECTIVA-CLIENTE`); `CREATE OR REPLACE` y `CREATE SEQUENCE` como construcción propia de MariaDB. |
| 20-12-2026 | T018, T030 | — | Parte JS pendiente | El análisis por sentencia con @dbml/core necesita una entrada nueva en `motores/js/entradas/`, fuera de la zona de esta copia. El divisor expone `Sentencia` con línea y clase para que el adaptador JS la analice. |
| 20-12-2026 | T020, T028 | — | Decidido por delegación | El esquema neutro vive en `internal/interchange/ddl` y no conoce 011 (lo reutilizan 014 y 015); `DesdeModelo` adapta el modelo de 006. Un identificador vacío, con NUL, con UTF-8 no válido o más largo que el límite del dialecto (PostgreSQL 63 bytes, MySQL y MariaDB 64 caracteres, SQL Server 128) se rechaza con `DDL-IDENTIFICADOR-NO-VALIDO`: truncarlo inventaría otro nombre. La cabecera no lleva fecha para que la salida sea reproducible. |
| 20-12-2026 | T019 | — | Decidido por delegación | SQLite no tiene esquemas: se omite con aviso `DDL-SIN-EQUIVALENTE` (`esquema`) salvo `public`, `main` y `dbo`; dos tablas con el mismo nombre en esquemas distintos dan `DDL-COLISION`. Un tipo o un predeterminado de expresión que no supera la lista blanca (sin `;` ni comentarios) se avisa y no se escribe. Una enumeración se emite como `TEXT CHECK (col IN (…))`. Un índice sin nombre no único recibe `<tabla>_<columnas>_idx` con aviso; uno único sin nombre va como `UNIQUE (…)` de tabla. `ALTER TABLE`, disparadores, vistas, índices de expresiones o parciales y `CREATE TABLE … AS` se informan como no interpretados. |
| 20-12-2026 | T020, T028 | — | Parte JS pendiente | Los emisores de PostgreSQL, SQL Server y MySQL con @dbml/core necesitan una entrada en `motores/js/entradas/` (fuera de zona). `ddl.Exportar` devuelve `DDL-DIALECTO-NO-ADMITIDO` para ellos hasta que se registren. La prueba hostil de T028 debe repetirse sobre su salida. |
| 20-12-2026 | T015, T016 | — | Decidido por delegación | Draw.io reutiliza `internal/xmlsafe` (revisión de 008) también para el XML descomprimido. Tope de descompresión 16 MiB y proporción 100:1 (D-002-2, valores propuestos). Se bloquean con `DRAWIO-CONTENIDO-ACTIVO` los enlaces `javascript:`, `vbscript:` y `data:`, el HTML con scripts, manejadores, `img`, `iframe` y afines, y las imágenes que no estén incrustadas como PNG, JPEG, GIF o WebP (recurso remoto). Una tabla se recupera solo si es un `swimlane` con `stackLayout` y todas sus filas son «nombre: tipo»; una relación, solo con flechas ER en ambos extremos entre columnas de tablas recuperadas. La semántica BPMN no se recupera en esta iteración: sus formas quedan como gráficos con la pérdida `forma-desconocida`. La exportación escribe colores del tema claro (pérdida `estilo`) y declara siempre la pérdida `semantica`. El corpus se corrigió para que la flecha «muchos» esté en el origen de la clave foránea. |

Decidido por delegación (20-12-2026), T009 y T010:

- Una unidad de escena es un píxel CSS (25,4/96 mm). Margen de 10 mm. Texto relevante nominal de 12 unidades (9 pt a escala natural). Si el texto natural es menor que el umbral, el umbral efectivo de legibilidad a escala natural es el natural, para no forzar detalles en escenas que ya se leen a escala 1.
- Modo automático (sin `--fit` ni `--tile`): una página sin ampliar si el texto es legible; si no, vista general a escala de ajuste y detalles en mosaico con el texto en el umbral (RF-039). La orientación automática elige la que da más escala.
- Tope de 500 páginas por salida (`EXP-TOPE-SUPERADO`, campo `paginas`). Imagen: escala 2x por omisión, una sola de escala, ancho, alto o DPI; lado máximo 65535 px; aviso a partir de 300 MB estimados y tope de 1 GB (research.md R-007).
- Plantillas: logotipo solo PNG o JPEG relativo al proyecto; tipografías limitadas a Inter y JetBrains Mono; marcadores `{titulo}`, `{descripcion}`, `{autor}`, `{fecha}`, `{pagina}` y `{paginas}`. Los nombres y colores de las tres plantillas son propios, sin activos de marca.

Decidido por delegación (20-12-2026), T012 y T013:

- Nombre de perfil limitado a `[A-Za-z0-9._-]`, hasta 64, porque es el nombre del archivo `perfiles/<nombre>.json`. Escritura en temporal y renombrado bajo `os.Root`, que impide salir del proyecto. `Listar` omite los perfiles dañados sin tocarlos.
- Dinámica: dentro de cada criterio basta una coincidencia; entre criterios, todos los no vacíos. Las carpetas incluyen subcarpetas; los nombres son patrones sobre el nombre del archivo. Exclusiones de documentos por ruta, patrón o carpeta.
- La fuente queda excluida si `exclusiones.fuente` falta (RF-035). Pedir con un parámetro ordinario la fuente, el SQL o un documento excluido devuelve `EXP-PERFIL-EXCLUYE` con el campo y nada más. Cambiar el tema sí se permite (CA-PERFIL-01). Un perfil no guarda el tema `actual`, porque también lo usa la CLI (RF-042).
- Credenciales: además de rechazar campos desconocidos, se rechaza cualquier cadena con un esquema de URL (`algo://`) o con la forma `usuario:clave@servidor`. Código nuevo `EXP-PERFIL-NO-ENCONTRADO` para cargar o borrar un perfil inexistente.

Decidido por delegación (20-12-2026), T026:

- `internal/exporting` recibe la raíz (`os.Root`), las entradas del plan y un generador por formato; no dibuja. El temporal se crea junto al destino (`.<nombre>.<aleatorio>.tmp`) y se renombra solo si el resultado se escribe; en cualquier otro caso se borra.
- Sin `--strict` ni `--allow-partial`, un documento incompleto se escribe con sus secciones de error y el resultado es `fallido` (RF-033: «devolver error»). Con `--allow-partial`, `incompleto`. Con `--strict`, `fallido` y se conserva el destino anterior, también ante la advertencia de legibilidad.
- `requiere-decision` no escribe. Con `--fail-fast`, las entradas posteriores al primer fallido o conflicto quedan `omitido` con motivo `EXP-LOTE-DETENIDO`. Un error sin código del generador se informa como `EXP-ESCRITURA`, sin su texto, que puede llevar rutas o contenido. La detección de conflictos de RF-027 se recibe como función: la implementa 012.

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T017 | `go test ./internal/interchange/sql/` | FAIL: `undefined: sql.Clase`, `sql.Division`, `sql.Dividir` | Rojo esperado: el divisor no existe. |
| 20-12-2026 | T017, T018 | `go test -race -count=1 ./internal/interchange/sql/` | PASS | Divisor y detección de dialecto (parte Go de T018). |
| 20-12-2026 | T017 | `go test -run '^$' -fuzz FuzzDividir -fuzztime=30s ./internal/interchange/sql/` | FAIL a los 13 s: `\v` daba una sentencia vacía | Hallazgo guardado en `testdata/fuzz/FuzzDividir/`; se tratan `\v`, `\f` y los espacios Unicode como espacio. |
| 20-12-2026 | T017 | mismo fuzzing, 30 s | PASS: 4,7 millones de ejecuciones | — |
| 20-12-2026 | T017, T018 | `golangci-lint run ./internal/interchange/...` | 0 issues | — |
| 20-12-2026 | T019, T020, T028, T031 | `go test ./internal/interchange/ddl/ ./internal/interchange/sql/sqlite/` | FAIL: `undefined: sqlite.Resultado`, `sqlite.Analizar`, `ddl.ClaveForanea`, `ddl.Ref`… | Rojo esperado: ni el esquema neutro ni el analizador y emisor de SQLite existen. |
| 20-12-2026 | T019, T020, T028, T031 | `go test -race -count=1 ./internal/interchange/...` | PASS | Analizador y emisor de SQLite; esquema neutro `ddl`, entrecomillado por dialecto y cabecera saneada (T028); filtro de relaciones lógicas y sugeridas en Go (T031); reimportación de CA-117 con SQLite. |
| 20-12-2026 | T019, T020 | `golangci-lint run ./internal/interchange/...` | 0 issues | Tras corregir formato, una sombra de `err` y una función sin uso. |
| 20-12-2026 | T015 | `go test ./internal/interchange/drawio/` | FAIL: `undefined: drawio.Propuesta`, `drawio.Analizar`, `drawio.Opciones` | Rojo esperado tras integrar `internal/xmlsafe` de 008 (merge de `integracion`, 1cba09d, sin conflictos). |
| 20-12-2026 | T015, T016 | `go test -race -count=1 ./internal/interchange/...` | PASS | Lectura sin comprimir y comprimida, bomba, DTD, truncado, base64 y deflate corruptos, contenido activo, HTML seguro, semántica ambigua, original intacto e ida y vuelta de la exportación. |
| 20-12-2026 | T015 | `go test -run '^$' -fuzz FuzzAnalizar -fuzztime=30s ./internal/interchange/drawio/` | PASS: 1,4 millones de ejecuciones | Sin hallazgos. |
| 20-12-2026 | T015, T016 | `golangci-lint run ./internal/interchange/...` | 0 issues | Tras usar `errors.AsType` y renombrar un parámetro `testing.TB`. |
| 20-12-2026 | T006 | `go test ./internal/export/webp/` | FAIL: `undefined: webp.Codificar` | Rojo esperado: el codificador no existe. |
| 20-12-2026 | T006, T007 | `go test -race -count=1 ./internal/export/...` | PASS | Conformidad con `golang.org/x/image/webp` en 5 imágenes fijas y 60 aleatorias (paletas de 1 a 300 colores, con y sin alfa), cabecera RIFF, bit de alfa, determinismo, tamaño (diagrama plano 300×200 por debajo de 4 kB), topes de 1…16384 y error de escritura propagado. |
| 20-12-2026 | T007 | `golangci-lint run ./internal/export/...` | 0 issues | Conversiones de enteros justificadas con `nolint:gosec` en el escritor de bits y la cabecera. |
| 20-12-2026 | T008 | `go test ./internal/export/` | FAIL: `undefined: export.Banderas`, `export.Modo` | Rojo esperado: la paginación no existe. |
| 20-12-2026 | T008, T009 | `go test -race -count=1 ./internal/export/...` | PASS | Banderas `--fit` con `--tile` y con `--scale` rechazadas; umbral 7, 10 y 14 válidos y 6,9 y 14,1 no; mosaico con solape de 10 mm, cobertura completa y marcas recíprocas en ambas páginas; ajuste ilegible con aviso `EXP-TEXTO-ILEGIBLE`; modo automático con vista general y detalles al umbral; tope de 500 páginas; dimensiones de imagen 2x, `--width` proporcional y aviso o tope de memoria con la fórmula del piloto; `PlanExportacion` sin escribir. |
| 20-12-2026 | T010 | `go test ./internal/export/` | FAIL: `undefined: export.Plantillas` | Rojo esperado. |
| 20-12-2026 | T010 | `go test -race -count=1 ./internal/export/...` y `golangci-lint run ./internal/export/...` | PASS; 0 issues | Tres plantillas (`pizarra`, `sobria`, `tecnica`) incrustadas; rechazo de campos desconocidos, logotipo absoluto, raíz, UNC, con `..`, SVG o remoto, colores, tipografías no incrustadas, marcadores desconocidos y autor largo. |
| 20-12-2026 | T012 | `go test ./internal/profiles/` | FAIL: `no non-test Go files` | Rojo esperado: el paquete no existe. |
| 20-12-2026 | T012, T013 | `go test -race -count=1 ./internal/profiles` y `golangci-lint run ./internal/profiles/...` | PASS; 0 issues | Selección dinámica con documento nuevo incluido sin editar; manual por omisión; exclusiones por delante; errores sin revelar el documento; credenciales, rutas absolutas, raíz, `..`, tema `actual` y campos desconocidos rechazados; almacén en `perfiles/`, simulación sin cambios en disco, perfil dañado sin cargar y recuperación tras borrar. |
| 20-12-2026 | T026 | `go test ./internal/exporting/` | FAIL: `no non-test Go files` | Rojo esperado. |
| 20-12-2026 | T026 | `go test -race -count=1 ./internal/exporting` y `golangci-lint run ./internal/exporting/...` | PASS; 0 issues | CA-118: un resultado de cada estado con código 1, 3 sin fallidos y 0 solo con completos y omitidos; `--strict` con `--allow-partial` rechazado sin escribir; `--strict` conserva el destino por salida; destino fuera de la raíz rechazado; `--skip-existing`, `--fail-fast`, cancelación y error sin código sin filtrar texto; sin temporales abandonados. |
