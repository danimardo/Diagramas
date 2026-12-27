# Diagramas · Inventario de versiones

18-12-2026 · [PI-001 v1.1.0](../.specify/memory/product-intent.md) · [Historias](../Historias.md) · [Funcionalidades](governance/feature-map.md)

Este inventario recoge las decisiones técnicas para preparar la primera versión. La aprobación de una versión no acredita su instalación, compatibilidad conjunta ni revisión de seguridad. Las restricciones y permisos siguen en las fuentes de gobierno.

## Base aprobada

El promotor eligió la opción A de la pregunta 17. Las versiones siguientes son exactas para la preparación de 001 y 011.

| Componente | Versión | Uso |
|---|---|---|
| [Wails](https://pkg.go.dev/github.com/wailsapp/wails/v3@v3.1.0) | 3.1.0 | CON-001 · módulo Go de escritorio |
| wails3 | 3.1.0 | CON-005 · CLI del mismo módulo y Taskfile |
| [Go](https://go.dev/doc/devel/release) | 1.27.5 | CON-002 · núcleo y CLI |
| [Svelte](https://github.com/sveltejs/svelte/releases) | 5.61.1 | CON-003 · runes |
| [TypeScript](https://github.com/microsoft/TypeScript/releases) | 7.1.2 | CON-003 · modo estricto |
| [Vite](https://registry.npmjs.org/vite/8.4.4) | 8.4.4 | CON-004 · desarrollo y construcción |
| [Tailwind CSS](https://registry.npmjs.org/tailwindcss/4.3.5) | 4.3.5 | CON-004 · tema CSS |
| [@sveltejs/vite-plugin-svelte](https://github.com/sveltejs/vite-plugin-svelte/releases) | 7.3.3 | Integración de Svelte con Vite |
| [svelte-check](https://github.com/sveltejs/language-tools/releases) | 4.8.1 | Comprobación del frontend |
| Node.js | 24.22.2 | Herramientas de construcción |
| npm | 11.19.1 | Dependencias del frontend |
| [Rust](https://blog.rust-lang.org/releases/) | 1.100.1 | Compilador del auxiliar de exportación. **Ya no se usa en 011** (decisión del 21-12-2026: pintor propio en Go) |

CON-006 se mantiene. La interfaz empaquetada usa recursos locales sin SvelteKit, SSR, Server Actions ni servidor Node.

## Componentes seleccionados y referencias de integración

Las versiones de esta tabla corresponden a las opciones elegidas. Probarlas antes de fijar los archivos de bloqueo. Cuando se indica una referencia o un piloto, no implica redistribución ni una versión mínima para terceros.

| Funcionalidad | Componente y versión | Alcance |
|---|---|---|
| 001 | @diagramas/design-system, derivado de @becall/design-system 1.14.0 | Variante propia dentro del repositorio ([CAMBIO-006](../Historias.md#cambio-006--experiencia-de-uso-y-sistema-de-diseño)). Base en `F:\Apps\desigm-systems\becall-design-system`, versión comprobada el 19-12-2026. Paleta «D · Pizarra y teja» y exclusión de libro de marca, recursos gráficos y Poppins. La numeración inicial de la variante sigue sin asignar. Revisar licencias, recursos y ausencia de marca corporativa. |
| 001 y 011 | Inter y JetBrains Mono, licencia OFL | Tipografías de interfaz y de código incluidas en el paquete y usadas en las exportaciones. Fijar versión y origen en el plan de 001 y registrarlas en el inventario de ADR-011. |
| 002 y 013 | modernc.org/sqlite v1.64.0 con SQLite 3.54.1 | SQL directo sin ORM. Separar la base interna de los catálogos externos de solo lectura. |
| 014 | git.sr.ht/~jackmordaunt/go-toast/v2 v2.0.3 | Dependencia que ya requiere el servicio de notificaciones de Wails v3.1.0 en Windows (`pkg/services/notifications`); entra en `go.mod` como indirecta y solo la usa ese servicio. Licencia Unlicense o MIT, a elegir (compatible con Apache-2.0). Fuente: [módulo](https://pkg.go.dev/git.sr.ht/~jackmordaunt/go-toast/v2@v2.0.3). Autorizada por el promotor (21-12-2026, T014). |
| 003 y 012 | github.com/fastschema/qjs v0.0.6 | Piloto con QuickJS. Si falla, evaluar Node.js empaquetado. Probar sin red, sin sesión gráfica y sin Node instalado por el usuario. |
| 004 | codemirror 6.0.2 | Paquete base. Las extensiones llevan versiones propias. |
| 004 | @codemirror/state 6.7.6 | estado del editor y `ChangeSet.map` (T019). Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/state). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/view 6.44.3 | vista y decoraciones. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/view). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/commands 6.11.2 | historial y atajos de edición. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/commands). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/language 6.13.1 | resaltado y `StreamLanguage` para DBML y PlantUML. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/language). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/search 6.7.3 | búsqueda en el documento. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/search). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/autocomplete 6.20.4 | autocompletado. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/autocomplete). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/lint 6.9.8 | integración de diagnósticos. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/lint). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @codemirror/lang-xml 6.1.0 | modo XML de BPMN. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@codemirror/lang-xml). Decidido por delegación (19-12-2026, D-004-1). |
| 004 | @lezer/highlight 1.2.5 | etiquetas de resaltado. Licencia MIT (`npm view`, 19-12-2026). Fuente: [npm](https://www.npmjs.com/package/@lezer/highlight). Decidido por delegación (19-12-2026, D-004-1). |
| 005 | @xyflow/svelte 2.1.0 y konva 10.14.0 | Lienzo principal y escenas personalizadas sobre el mismo modelo. Licencia MIT las dos (`package.json` instalado, 21-12-2026). **Provisional** tras el piloto: 35 FPS con 1.000 tablas a la vez medidos con la CPU ocupada por otro proyecto, frente a los 45 de D-005-2; se repite en reposo para cerrar T003 (R-010). Detrás de la interfaz `MotorDibujo` (`frontend/src/features/lienzo/motor.ts`) para poder cambiarlas. |
| 005 | @dagrejs/dagre 3.1.1 y elkjs 0.12.2 | Distribución sencilla y compleja, en el anfitrión JS de 003 (`motores/js/entradas/distribucion.js`). dagre: MIT. elkjs: «EPL-2.0 OR GPL-3.0-or-later» (`package.json` instalado, 21-12-2026); se usa bajo EPL-2.0, sin modificarlo, y exige conservar su aviso en las licencias de terceros: **aceptado por el promotor bajo EPL-2.0 el 19-12-2026**. Rendimiento: tope de 200 elementos (D-003-1). |
| 006 | @dbml/core 13.1.1 | Modelo semántico Go. Verificar cobertura de cada dialecto, especialmente MariaDB y SQLite. |
| 007 | PlantUML 1.2026.10 como referencia opcional | Solo secuencias. Adaptador Go sin Java y motor oficial local opcional en SANDBOX. |
| 007 (herramienta de prueba, T021) | `plantuml-asl-1.2026.10.jar` y Eclipse Temurin JRE 21.0.13.1+2 | Solo para la prueba real `TestMotorRealEnSandbox`, fuera del repositorio (`.local/herramientas/plantuml/`), sin distribuirse con el producto y sin instalar Java en el sistema. Autorizado por el promotor. PlantUML: edición ASL (Apache-2.0, sin copyleft), release oficial de GitHub, SHA-256 `254b9041…2ad0` coincide con el publicado. Temurin: GPLv2 con Classpath Exception, API de Adoptium, SHA-256 `e15ee1e5…c6c1` coincide. Fecha 21-12-2026. |
| 008 | bpmn-moddle 10.4.0 | XML BPMN y editor propio. Conservar también la sintaxis textual original. |
| 009 | mermaid 13.0.0 | Distribución estándar. Validar fuentes y carga de módulos sin conexión. |
| 011 | ~~svg2pdf 0.13.0, resvg 0.45.1, usvg 0.45.1 e image 0.25.10~~ | **Sustituido el 21-12-2026** por el pintor propio de la fila siguiente. Ya no hay auxiliar Rust en 011 ni Cargo.lock que inventariar por esta funcionalidad. |
| 011 | golang.org/x/image v0.45.0 (`vector`, `font/sfnt`, `webp` en pruebas) | BSD-3-Clause. **Pintor propio en Go** con escritores de SVG y PDF e incrustación de TrueType: decisión del promotor del 21-12-2026 (T002 y T027), que descarta github.com/tdewolff/canvas (candidata v0.0.0-20261216130104-4a6c3b3d28c0) por la LGPL-2.1 de `benoitkugler/textprocessing`, `srwiley/scanx` sin licencia, las fuentes GUST y la licencia de Knuth de su grafo transitivo. Sin dependencias nuevas: ya estaba en `go.mod`. Detalle en [research.md R-007 y R-008](../specs/011-intercambio/research.md). |
| 011 | Inter 4 (@fontsource/inter 5.3.2) y JetBrains Mono (@fontsource/jetbrains-mono 5.3.1), subconjunto latino, convertido de WOFF2 a TrueType | OFL-1.1. Guardados en `internal/export/fuentes/` (`.ttf`, sin cambios de glifos, conversión con fontTools) con su licencia para incrustarlos en las exportaciones (DS-003); `x/image` no lee WOFF2. `OS/2.fsType` = 0 en las tres. Decidido por delegación (20-12-2026 y 21-12-2026). |
| 011 | golang.org/x/image v0.45.0 | BSD-3-Clause (`LICENSE` del módulo). Decodificador de referencia `webp` para las pruebas de conformidad del codificador WebP sin pérdida propio (D-011-2, T006). Ya estaba en el grafo de módulos como indirecta; pasa a directa sin cambiar de versión. Decidido por delegación (20-12-2026). |
| 013 | github.com/zalando/go-keyring v0.2.9 | Almacén seguro opcional. Si falta, solicitar la contraseña sin persistirla. |
| 016 | NSIS 3.13 | Herramienta de desarrollo, no va en el producto. Zlib/libpng y bzip2 (`COPYING`). Zip portátil de [SourceForge](https://sourceforge.net/projects/nsis/files/NSIS%203/3.13/), SHA-256 `ba63dffc4410ee89193e1cb5a41989991bd77c61068da17e3156d136b7b0b3d8` (coincide con el publicado). En `.local/herramientas/nsis/`; PATH sin modificar. Autorizado por el promotor (21-12-2026). |

## Controladores candidatos para 013

La estrategia aprobada usa controladores nativos preferentes y ODBC complementario. Detectar controladores instalados y ofrecer instrucciones y enlaces oficiales para los ausentes. No redistribuir controladores ODBC de fabricantes.

| Destino | Referencia para validar |
|---|---|
| SQL Server | [github.com/microsoft/go-mssqldb v1.12.0](https://pkg.go.dev/github.com/microsoft/go-mssqldb@v1.12.0) |
| PostgreSQL | [github.com/jackc/pgx/v5 v5.13.0](https://pkg.go.dev/github.com/jackc/pgx/v5@v5.13.0) |
| MySQL y MariaDB | [github.com/go-sql-driver/mysql v1.11.0](https://pkg.go.dev/github.com/go-sql-driver/mysql@v1.11.0) |
| SQLite | El mismo controlador de 002, con apertura externa de solo lectura. |
| ODBC | [github.com/alexbrainman/odbc](https://pkg.go.dev/github.com/alexbrainman/odbc), revisión a1826c3cff41. Resolver la pseudoversión completa con Go antes de fijarla. Verificar unixODBC y CGO en Linux y macOS. |

## Herramientas pendientes de fijar en el plan

Decididas en [CAMBIO-004](../Historias.md#cambio-004--registro-y-diagnóstico) y [CAMBIO-005](../Historias.md#cambio-005--estrategia-de-pruebas). Comprobar la versión vigente y su documentación antes de fijarlas. Ninguna está instalada en el proyecto.

| Uso | Candidata | Plan |
|---|---|---|
| Rotación del registro, LOG-002 | Biblioteca de rotación compatible con `log/slog`, a elegir | 001 |
| Pruebas de extremo a extremo e interfaz aislada, TST-001 | Playwright | 001 |
| Unidad y componentes del frontend | Vitest y Testing Library | 001 |
| Mutation testing, TST-003 | Gremlins para Go y StrykerJS para TypeScript | 001 |
| Motores reales en contenedores, TST-006 | testcontainers-go con Docker Desktop | 013 |
| Análisis estático de Go | golangci-lint v2 con configuración de partida | 001 |

## Destinos de la primera versión

Por decisión del promotor del 19-12-2026 ([TST-005](../Historias.md#cambio-005--estrategia-de-pruebas)), la primera versión se limita a Windows x64, escritorio y CLI. macOS Apple Silicon y Linux x64 se abordarán después. La decisión quedó aplicada como DEC-022 en PI-001 1.2.0 y en la constitución 2.0.0, que redefinen CON-007 y OUT-016. Las referencias de este inventario a Linux y macOS quedan para esa fase posterior.

## Validación pendiente

- En 001, comprobar Wails y CLI con la misma versión, generación de bindings, versión compatible de @wailsio/runtime, integración Tailwind, complementos de CodeMirror y herramientas de calidad. Fijar dependencias directas y transitivas con los manifiestos y archivos de bloqueo de cada ecosistema.
- En 003 y 012, comparar los motores JavaScript con las mismas entradas y medir fidelidad, memoria y duración. El uso de Node.js en construcción no decide el resultado del piloto.
- En 011, validar fuentes, transparencia, cancelación y paridad de exportación entre escritorio y CLI. Sin auxiliar Rust desde el 21-12-2026.
- En 013 y 016, comprobar en cada destino los requisitos externos, licencias y vulnerabilidades. Aplicar [pruebas](../TESTING.md) y [controles de calidad](governance/quality-gates.md).

## Entorno observado el 18-12-2026

Windows · Node.js 24.22.2 y npm 11.19.1 coinciden. rustc y cargo informan 1.98.1. Go y wails3 no se localizaron en PATH. No se realizó instalación ni compilación.

## Entorno observado el 19-12-2026

Windows 11 · Go 1.25.3 en `C:\Program Files\Go\bin`, inferior a CON-002 (≥ 1.26) y a la base aprobada 1.27.5. Actualizarlo es una instalación que requiere autorización antes de 001. wails3 sigue sin estar en PATH. Docker Desktop 28.4.0 activo. Claude Code 2.1.353. Antigravity (`agy`) instalado, sin versión obtenida. No se realizó instalación ni compilación.

## Instalado y fijado el 19-12-2026 (001 T001 y T002, por delegación del promotor)

El promotor autorizó instalar y delegó en el coordinador fijar las versiones pendientes. Fuente de cada versión: registro de npm (`npm view`) y proxy de módulos de Go (`go list -m -versions`) consultados el 19-12-2026; licencias según el propio registro.

| Componente | Versión | Licencia | Notas |
|---|---|---|---|
| Go | 1.27.5 | BSD-3-Clause | `%LOCALAPPDATA%\Programs\go1.27.5\go`, suma SHA-256 oficial comprobada. `go.mod` fija `toolchain go1.27.5`. |
| wails3 | v3.1.0 | MIT | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`; `wails3 doctor` sin problemas. NSIS y SignTool no instalados (016). |
| @wailsio/runtime | 3.1.0 | MIT | Misma versión que Wails. |
| Svelte | 5.61.1 | MIT | Se mantiene la aprobada; 5.62.0 existe y no se adopta sin necesidad. |
| zod | 4.6.7 | MIT | Validación en el frontend. |
| eslint, @eslint/js, globals | 10.17.0, 10.0.1, 17.15.0 | MIT | |
| typescript-eslint | 8.76.0 | MIT | Exige TypeScript ≥4.8.4 y <6.1.0 (también su canal canary). |
| TypeScript | 6.0.3 en lugar de 7.1.2 | Apache-2.0 | Decidido por delegación el 19-12-2026 (R1-30, 001 T050): typescript-eslint aún no admite TypeScript 7, cuyo compilador nativo no ofrece la API de JavaScript que usa. 6.0.3 es la última versión con esa API y la admiten svelte-check y typescript-eslint. Volver a 7.x cuando typescript-eslint la admita. |
| eslint-plugin-svelte | 3.24.1 | MIT | |
| vitest | 5.1.2 | MIT | |
| @testing-library/svelte, @testing-library/jest-dom | 5.4.2, 8.0.0 | MIT | |
| jsdom | 31.3.0 | MIT | Entorno de Vitest. |
| @playwright/test | 1.66.0 en lugar de 1.66.1 | Apache-2.0 | TST-001 contra la *server build*. Decidido por delegación el 19-12-2026: @playwright/test 1.66.1 depende de playwright 1.66.1, que el registro aún no publica (`npm error notarget`). Se usa el canal `msedge` del Edge instalado, sin descargar navegadores. |
| @axe-core/playwright y axe-core | 4.14.1 | MPL-2.0 | 017 T001 (D-017-5). Solo pruebas; no se distribuye. Autorizado por el promotor el 21-12-2026. Fuente: registro npm y https://github.com/dequelabs/axe-core-npm. |
| @stryker-mutator/core y vitest-runner | 10.2.0 | Apache-2.0 | TST-003, piloto no bloqueante. |
| golangci-lint | v2.16.0 | GPL-3.0 | Herramienta de desarrollo; no se distribuye. |
| gremlins | v0.9.2 | Apache-2.0 | TST-003, piloto no bloqueante. |
| golang.org/x/sys | v0.51.0 | BSD-3-Clause | 001 (Windows) y 007 (R1-19). |
| go.opentelemetry.io/otel, otel/trace, otel/metric y otel/log | v1.47.0 | Apache-2.0 | Transitivas de testcontainers, solo pruebas `bases`. Subidas desde v1.44.0 por GO-2026-6974 y GO-2026-6975 (govulncheck, 20-12-2026). |
| github.com/klauspost/compress | v1.20.2 | Apache-2.0 y BSD-3-Clause | Transitiva de testcontainers, solo pruebas `bases`. Subida desde v1.19.2 por GO-2026-6865. |
| golang.org/x/crypto | v0.62.0 | BSD-3-Clause | 002, cifrado de copias (R1-19). |
| Inter y JetBrains Mono | @fontsource/inter 5.3.2 y @fontsource/jetbrains-mono 5.3.1 | OFL-1.1 | Archivos WOFF2 incluidos en el paquete; sin descarga en ejecución. |
| @types/node | 24.19.5 | MIT | Decidido por delegación el 19-12-2026: tipos para las pruebas de Vitest que leen archivos y para `vite.config.ts`. Línea 24, la del Node instalado (v24.22.2). Solo desarrollo. |
| Lucide (trazos de iconos) | Los del sistema de diseño de origen | ISC | 106 iconos lineales copiados en `frontend/src/design-system/icons/catalog.ts` (70 del origen, 7 de @lucide/svelte 1.49.0 y 29 de lucide-static 1.49.0, 27-12-2026); sin paquete npm. |
| Node.js empaquetado (003, D-003-2) | 24.24.0 (LTS «Krypton», publicada el 07-12-2026) | MIT | Decidido por delegación (19-12-2026). Fuente: [índice oficial de versiones](https://nodejs.org/dist/index.json). Motor JS como proceso auxiliar de `internal/engines/js` (003 T011). En desarrollo y pruebas se usa el Node 24.22.2 del PATH. La preparación del binario empaquetado junto al ejecutable queda pendiente. |

## Instalado y fijado el 20-12-2026 (009 T001 y T014)

Fuente: registro de npm (`npm view mermaid dist-tags`, 20-12-2026: `latest` es 13.0.0) y licencias de cada `package.json` instalado.

| Componente | Versión | Licencia | Notas |
|---|---|---|---|
| mermaid | 13.0.0 | MIT | `motores/js/package.json`, solo en el paquete JS del anfitrión de 003. Trae 34 paquetes de diagrama de primera parte (`@mermaid-js/diagram-*` 13.0.0, MIT), `@mermaid-js/core`, `@mermaid-js/mermaid-base` y `@mermaid-js/shared` 13.0.0 (MIT), sin otras dependencias. El paquete de producción solo incluye la base y los 33 de las familias admitidas (D-009-1): quedan fuera zenuml, el renderizador de texto y los complementos de interacciones y de etiquetas HTML, que mermaid publica aparte y no se instalan. |

## Fijado para 013 el 20-12-2026 (T001, T002, T027 y TST-006, por delegación del promotor)

Decidido por delegación (19-12-2026). Versiones contrastadas con el proxy de módulos de Go (`go list -m`) el 20-12-2026 y licencias leídas en el archivo `LICENSE` de cada módulo descargado. Revisión independiente pendiente del coordinador.

| Componente | Versión | Licencia | Notas |
|---|---|---|---|
| github.com/microsoft/go-mssqldb | v1.12.0 | BSD-3-Clause | Última publicada. No admite transacciones de solo lectura (`BeginTx` con `ReadOnly` falla): la barrera en SQL Server es la lista fija de consultas. |
| github.com/jackc/pgx/v5 | v5.13.0 | MIT | Última publicada. Sesión con `default_transaction_read_only=on` y transacción `READ ONLY`. |
| github.com/go-sql-driver/mysql | v1.11.0 | MPL-2.0 | Última publicada. Se usa sin modificar; MPL-2.0 es compatible con Apache-2.0 y solo obliga a ofrecer el código de los archivos del módulo modificados. Transacción `READ ONLY` en MySQL y MariaDB. |
| github.com/alexbrainman/odbc | v0.0.0-20261208063826-a1826c3cff41 | BSD-3-Clause | Pseudoversión resuelta con `go list -m github.com/alexbrainman/odbc@a1826c3cff41`. En Windows llama a `odbc32.dll` sin CGO. Las funciones de catálogo (`SQLTablesW` y similares) se cargan de la misma biblioteca del sistema. |
| Transitivas nuevas | filippo.io/edwards25519 v1.2.0 (BSD-3-Clause), github.com/golang-sql/civil (Apache-2.0), github.com/golang-sql/sqlexp v0.1.0 (BSD-3-Clause), github.com/jackc/pgpassfile v1.0.0 y github.com/jackc/pgservicefile (MIT), golang.org/x/text v0.45.0 (BSD-3-Clause) | — | Resueltas por `go get`; ver `go.sum`. |
| github.com/testcontainers/testcontainers-go | v0.45.0 | MIT | TST-006. Solo pruebas con la etiqueta `bases`; no entra en el ejecutable. |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT | Transitiva de `pgx/v5/stdlib`, añadida al completar `go.sum` el 20-12-2026. |
| github.com/moby/moby/api | v1.56.1 | Apache-2.0 | Tipos de contenedor y red usados por `tests/bases` (puertos solo en 127.0.0.1). Solo pruebas con la etiqueta `bases`; `go mod tidy` la marca directa. |
| golang.org/x/crypto | v0.62.0 | BSD-3-Clause | Sin cambio de versión: `go mod tidy` la pasa de indirecta a directa porque `internal/backups` ya la importaba. |

### Versiones de servidor admitidas (D-013-3)

Regla: solo versiones con soporte vigente del fabricante a 19-12-2026 (sin contar soporte de pago posterior al fin de vida, como las ESU de Microsoft o el soporte extendido de pago de MariaDB). Decidido por delegación (19-12-2026). Fuera de esta tabla, el conector devuelve la clase `version-no-admitida`. Se revisa en cada publicación.

| Motor | Admitidas | Fuera de soporte a 19-12-2026 | Fuente consultada el 20-12-2026 |
|---|---|---|---|
| SQL Server | 2017 (14.x, extendido hasta 13-10-2027), 2019 (15.x, hasta 09-01-2030), 2022 (16.x, hasta 12-01-2033) y 2025 (17.x, hasta 07-01-2036) | 2016 (13.x) y anteriores: soporte extendido terminado el 15-07-2026 | Ciclo de vida de Microsoft: [2017](https://learn.microsoft.com/en-us/lifecycle/products/sql-server-2017), [2019](https://learn.microsoft.com/en-us/lifecycle/products/sql-server-2019), [2022](https://learn.microsoft.com/en-us/lifecycle/products/sql-server-2022), [2025](https://learn.microsoft.com/en-us/lifecycle/products/sql-server-2025) y [2016](https://learn.microsoft.com/en-us/lifecycle/products/sql-server-2016) |
| PostgreSQL | 15, 16, 17, 18 y 19 | 14 (fin el 12-11-2026) y anteriores | [Política de versiones de PostgreSQL](https://www.postgresql.org/support/versioning/) |
| MySQL | 8.4 LTS y 9.7 LTS | 8.0 (fin en abril de 2026, última 8.0.46) y anteriores. Las versiones Innovation solo tienen soporte hasta la siguiente y no se admiten. | [Modelo de publicación de MySQL](https://dev.mysql.com/doc/refman/8.4/en/mysql-releases.html) y [anuncio de MySQL 9.7 LTS y fin de 8.0](https://blogs.oracle.com/mysql/mysql-9-7-lts-is-here-upgrade-and-modernize-on-a-stronger-community-edition) |
| MariaDB | LTS 10.11, 11.4, 11.8 y 12.3; continuas 13.1 y 13.2 | 10.6 (fin comunitario el 06-07-2026), 12.0 a 12.2 y anteriores | [Política de mantenimiento de MariaDB](https://mariadb.org/about/#maintenance-policy) |
| SQLite | La biblioteca integrada (modernc.org/sqlite v1.64.0, SQLite 3.54.1) | — | Sin servidor: se admite todo archivo que esa biblioteca lea en solo lectura. |
| ODBC | Sin lista: depende del controlador instalado | — | Solo funciones de catálogo; no se comprueba la versión del servidor. |

Imágenes de las bases de prueba (TST-006), todas locales y desechables: `postgres:18-alpine`, `mcr.microsoft.com/mssql/server:2022-latest`, `mysql:8.4` y `mariadb:11.8`. La etiqueta exacta y el resumen de cada imagen usada se anotan en `specs/013-conectores/ejecucion.md`.

## Distribución y mantenimiento (016)

| Componente | Versión | Licencia | Notas |
|---|---|---|---|
| Herramienta de licencias de terceros (D-016-2, T002) | Generador propio `internal/licenses` (`wails3 task licencias`), sin dependencia nueva, ejecutado con Go 1.27.5 y los `package-lock.json` v3 de npm 11.19.1 | Apache-2.0 (código propio) | Decidido por delegación (20-12-2026). Cubre Go (`go list -deps` del binario de escritorio con GOOS=windows, textos de la caché de módulos) y npm (`frontend/package-lock.json` con las dependencias de producción más el runtime de Svelte y Tailwind, que acaban en `dist`, y `motores/js/package-lock.json`). Funciona sin red. Salida: `terceros.json`, que el binario incrusta para «Acerca de» (RF-077, UI-SCR-025), y `AVISOS-DE-TERCEROS.txt`, que acompaña a NOTICE en el paquete. `tests/licencias` bloquea `verify` si una licencia no es compatible con Apache-2.0 o le falta su aviso. Alternativas descartadas: syft (Apache-2.0; ambos ecosistemas, pero binario externo que hay que descargar, licencias Go solo con opción de caché local y sin textos completos de las licencias identificadas), go-licenses (Apache-2.0; solo Go) y license-checker-rseidelsohn (BSD-3-Clause; solo npm). Ninguna es copyleft. No se consultó en red la última versión de las alternativas porque no se adoptan. |
| golang.org/x/mod | v0.42.0 | BSD-3-Clause | Indirecta: la usa el actualizador de Wails 3.1.0 (`pkg/updater`) para comparar versiones. Ya figuraba en `go.sum`; `go mod tidy` la anota en `go.mod` (016 T010). |

## Correcciones de dependencias de desarrollo

| Fecha | Cambio | Motivo |
|---|---|---|
| 23-12-2026 | `overrides` en `frontend/package.json`: `qs` `^6.16.1` y `minimatch` `^11.0.8` (quedan 6.17.2 y 11.0.19) | Autorizado por el promotor. Cierra las alertas moderadas de Dependabot. `minimatch` 11 sustituye la `~10.2.4` que pide `@stryker-mutator/core` 10.2.0, sin versión posterior; comprobado con `npx stryker run --dryRunOnly` (261 pruebas). Retirar el `override` cuando Stryker admita la 11. |
