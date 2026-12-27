# Ejecución · 006 DBML y entidad-relación

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0, Node 24.22.2 del PATH (desarrollo). Rama `006-dbml`, creada desde `integracion` (e7ed5b6), en la copia aislada `.local/worktrees/plaza1`.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T001 | `npm install --save-exact @dbml/core@13.1.1` en `motores/js`, `node construir.mjs`, `wails3 task motores:js`, `go test ./internal/engines/js/paquetes` | ok. IIFE de 15,6 MB en `internal/engines/js/paquetes/generados/dbml.js`; la tarea vuelve a generarlo; `Leer` rechaza nombres no válidos y devuelve `ErrNoGenerado` si falta. | Decidido por delegación (R-006 de `research.md`): fuentes en `motores/js`, generados fuera de Git e incrustados con `go:embed all:generados` y el marcador `generados/.gitkeep`. |
| 19-12-2026 | T002 | `node` con @dbml/core sobre cada archivo de `tests/corpus/dbml` | Válidos: `tienda`, `paridad`, `relaciones`, `nombres-especiales` y `sugerencias` compilan. Inválidos (`invalidos/`): llave sin cerrar (1005), referencia inexistente (4000), columna duplicada (3023) y símbolo desconocido (1000 y 4000). | `tienda.dbml` se conserva en su ruta porque la usa el piloto de 003. |
| 19-12-2026 | T003 | Sonda con @dbml/core 13.1.1 en Node (fuente con «ñ» y un emoji antes de la tabla) | Tablas, columnas, índices, referencias y sus extremos, enumeraciones y sus valores, grupos, notas y notas de tabla traen `token.start/end.offset` en unidades UTF-16. Los errores solo traen línea y columna (base 1, UTF-16); el paquete los convierte en desplazamientos. | Resultado en R-007 de `research.md`. Los esquemas y el proyecto no traen rango. |
| 19-12-2026 | T004 (rojo) | `go vet ./internal/languages/dbml/` | `undefined: Modelo`. | Pruebas de identificadores (`tabla:<esquema>.<nombre>`, T017), nulable y pk (también por índice pk compuesto), relación física con rango y cardinalidad normalizada, topes previos y posteriores, salida no válida, diagnósticos sin texto libre, grupos, enumeraciones y notas, y `FuzzConvertir`. |
| 19-12-2026 | T005 (verde) | `go test -race ./internal/languages/dbml/`, `go test -fuzz FuzzConvertir -fuzztime 20s`, `golangci-lint run ./internal/languages/dbml/...` | ok; 1,7 millones de ejecuciones de fuzzing sin hallazgos; 0 incidencias. | Conversión estricta (`DecodificarEstricto`) con rangos dentro de la fuente, identificadores únicos y extremos existentes; notas de R-008. |
| 19-12-2026 | T006, T017 y T018 (rojo) | `go vet ./internal/languages/dbml/` | `undefined: Analizador` (y `NuevoMotor`, `NuevoLenguaje`, `Escena`). | `motor_test.go`: corpus válido e inválido con el anfitrión JS real (Node del PATH), escena de `tienda.dbml` con rangos y relación `N:1` entre columnas, determinismo por la forma canónica, relaciones compuestas y `N:M`, nombres especiales (T017), grupos, enumeraciones y notas (T018), detalle resumen, rango UTF-16 de un diagnóstico tras «ñ😀», recuperación tras un fallo, reglas de calidad, aviso de D-003-1 por encima de 200 tablas, tope previo, cancelación, contrato `languages.Verificar`, símbolos y corrección de la llave. |
| 19-12-2026 | T006, T017 y T018 (verde) | `go test -race -count=1 ./internal/languages/dbml/`, `golangci-lint run ./internal/languages/dbml/...`, `go test -race -count=1 ./...`, `go build -tags server .` | ok; 0 incidencias; todo el módulo en verde. | Primero fallaron dos aserciones propias: la comparación con `fmt.Sprint` incluía punteros (se usa `canonico.Serializar`) y en `1:1` no hay extremo «muchos» (se conserva el orden de la fuente). Composición en `main.go`: anfitrión JS con `BuscarEnPATH` solo en versiones anteriores a 1.0 (decidido por delegación mientras no exista el Node empaquetado de 003) y, si falta el paquete generado, evento `DBML-MOTOR-NO-DISPONIBLE` y DBML sin motor. |
| 19-12-2026 | T006 (i18n) | `npx vitest run src/shared/i18n src/shared/diagnosticos`, `npx eslint src/shared/i18n` | 21 pruebas en verde; 0 incidencias. | Textos de los códigos `DBML-*` en es, en, pt y fr. La prueba del catálogo solo lee códigos de `internal/diagrams` e `internal/engines`; ampliarla a `internal/languages` queda pendiente (fuera de la zona de este encargo). |
| 19-12-2026 | Medición (D-003-1) | `DIAGRAMAS_MEDIR=1 go test -run TestMedirEscala -v ./internal/languages/dbml/` y un desglose temporal no versionado | 1.000 tablas, 10.000 columnas y 3.000 relaciones: 6,1 s la primera vez (incluye cargar el paquete de 15,6 MB) y 4,7–5,1 s después. Desglose: Node (análisis y extracción, 2,7 MB de JSON) 4,5 s; conversión en Go 80–95 ms; escena y reglas 60–70 ms. | No cumple el presupuesto de 2 s de D-003-1 a esa escala, como ya anticipó R-008 de 003 (2,5 s solo el análisis en un proceso aparte). El análisis dentro del contexto `vm` del anfitrión tarda casi el doble que en el piloto; investigarlo es trabajo de 003 o 017. La parte Go es despreciable. La caché del analizador evita repetir el análisis entre escena, símbolos y sugerencias de una misma revisión. |
| 19-12-2026 | T007 (rojo) | `go vet ./internal/schema/relations` | `undefined: Columna` (el paquete no existe). | Sugerencias con motivo (`<tabla>_id`, `id_<tabla>`, singular), tipos incompatibles y relación física existente sin sugerencia, decisiones guardadas, aceptar como lógica sin clave foránea, exploración del ciclo A → B → C → A a 1, 2 y 3 niveles en cada dirección, filtros de tipo y esquema, previsualización sin efectos, incorporación sin duplicar, errores y un grafo de 2.000 tablas. |
| 19-12-2026 | T008 (verde) | `go test -race -count=1 ./internal/schema/... ./internal/languages/dbml/`, `golangci-lint run ./internal/schema/... ./internal/languages/dbml/...` | ok; 0 incidencias. | Primer intento rojo por una regla de singular propia («clientes» → «client»); se generan las candidatas sin «s», sin «es» y «ces» → «z». Decidido por delegación: «ascendente» sigue cada relación del origen al destino (tablas referenciadas) y «descendente» al revés; códigos `REL-ORIGEN-DESCONOCIDO`, `REL-EXPLORACION-NO-VALIDA`, `REL-ESTADO-NO-VALIDO` y `REL-DECISION-NO-VALIDA`; profundidad de 1 a 10 (`VAL-TOPE-SUPERADO` por encima). La normalización de tipos (`NormalizarTipo`) la comparte la regla `DBML-RELACION-TIPOS`. |
| 19-12-2026 | T009 (rojo) | `go vet ./services` | `undefined: ModeloService` (y `DocumentoRevisionDTO`, `DecisionSugerenciaDTO`, `ExploracionDTO`, `NuevoModelo`). | `services/modelo_test.go`: sugerencias de `sugerencias.dbml` con el analizador real, revisión obsoleta o ausente, sugerencia desconocida, servicio sin analizador, campo desconocido, aceptar (relación lógica que ya no se propone y que la exploración recorre), rechazar, filtro de tipos, tope de profundidad y fuente inválida. Superficie de 006 en `superficie_test.go`. |
| 19-12-2026 | T009 (verde) | `go test -race -count=1 . ./services`, `golangci-lint run ./services/... .` y `--build-tags server .`, `wails3 generate bindings -clean=true -ts -i`, `npm run check`, `wails3 task build:server` y Playwright e2e (`DIAGRAMAS_PUERTO=34157`) | ok; 0 incidencias; bindings con 12 servicios y 46 métodos; svelte-check 0 errores; e2e 16 de 16. | `ModeloService` expone solo `Sugerencias`, `DecidirSugerencia` y `Explorar`; `GuardarVista`, `DiferenciasVista` y `NivelDetalle` llegan con T010 a T012. Decidido por delegación: `DecidirSugerencia` recibe `{documentoId, id, decision}` porque una sugerencia solo existe dentro de un documento; las decisiones y las relaciones lógicas viven en memoria durante la sesión hasta que T016 y T012 definan su persistencia en el proyecto; `ExploracionPreviaDTO` es la salida de `Explorar` (`PrevisualizacionDTO` ya existe en el historial). |
| 19-12-2026 | T013 (rojo) | `go vet ./internal/languages/dbml` | `undefined: Edicion` (y `Matriz`, `Editar`, `Operacion`). | `matriz_test.go`: matriz publicada (D-006-2), cada operación admitida aplicada sobre una fuente con comentario y «ñ😀», comprobando con el analizador real que compila, que el modelo cambia como se espera y que el texto fuera de los cambios queda idéntico (escenario 7); borrados con confirmación y arrastre de las referencias; operaciones de presentación sin cambios; rechazos y `FuzzEditar`. |
| 19-12-2026 | T013 (verde) | `go test -race -count=1 ./internal/languages/dbml/`, `go test -fuzz FuzzEditar -fuzztime 20s`, `golangci-lint run ./internal/languages/dbml/...` | ok; 770.000 ejecuciones sin hallazgos; 0 incidencias. | Dos rojos intermedios: la prueba renombraba una columna con referencias (renombrar referencias es de 010; se usa una sin referencias) y una referencia en línea se tomaba por una `Ref` de línea propia (ahora se exige que empiece la línea y los ajustes se quitan por solapamiento de posiciones). Decidido por delegación: borrar una tabla o una columna borra también las relaciones que la nombran, para que la fuente siga compilando, y lo muestra en las diferencias; crear una tabla exige al menos una columna (DBML rechaza tablas vacías, código 3018); los nombres que no son `[A-Za-z_][A-Za-z0-9_]*` se escriben entre comillas; el bloque de ajustes de una columna se reescribe entero con «, » como separador. |
| 19-12-2026 | T016 (rojo) | `go vet ./internal/models` | `undefined: LeerVista` (el paquete no existe). | Contrato nuevo `contracts/modelo-proyecto.md`. `internal/models/proyecto_test.go`: lectura y escritura estable de una vista y de las relaciones de un documento, conservación de desconocidos en la raíz y en objetos anidados, orden fijo de claves, formato posterior, modalidad, identificadores, dirección, tipos, nivel, topes de tablas, profundidad, decisiones y tamaño de archivo, estática sin tablas y `FuzzLeerVista`. |
| 19-12-2026 | T016 (verde) | `go test -race -count=1 ./internal/models`, `go test -fuzz FuzzLeerVista -fuzztime 30s`, `golangci-lint run ./internal/models/...` | ok; 1,8 millones de ejecuciones sin hallazgos; 0 incidencias. | Decidido por delegación: las relaciones lógicas y las decisiones viven en `relaciones/<documento>.json`, no en la vista, porque son del documento; códigos nuevos `PRY-VISTA-ILEGIBLE` y `PRY-RELACIONES-ILEGIBLE`; `PRY-FORMATO-POSTERIOR` y `PRY-TOPE-SUPERADO` son los de 002. Queda para T012 conectar estos archivos con el proyecto (lectura al abrir, escritura al decidir o guardar una vista) y con `ModeloService`, que hoy guarda las decisiones solo en memoria. |
| 20-12-2026 | Cierre del lote | `gofmt -l .`, `go vet ./...`, `go test -race -count=1 ./...`, `golangci-lint run ./...`, `go test -tags server -run 'Proteccion\|Secreto' .`, `golangci-lint run --build-tags server .` | Todo en verde; 0 incidencias. | Abiertas: T010, T011 y T014 (necesitan el dibujo del lienzo de 005), T012 (persistencia de vistas y decisiones en el proyecto e interfaz; depende de T010 y T011), T015 (cierre) y T018 en su parte de la vista ER (modelo y escena hechos: grupos, enumeraciones con su uso y notas). |
| 21-12-2026 | T010, T011, T012, T014 y T018 (interfaz) | `go test -race -count=1 ./services` (servicio de vistas, diferencias, relaciones lógicas y detalle), `npx vitest run` (30 pruebas nuevas de `features/dbml`), `npx svelte-check --fail-on-warnings`, `npx eslint`, `wails3 task build:server`, Playwright `tests/e2e/dbml.spec.ts` (`DIAGRAMAS_PUERTO=34157`) | ok: UI-TEST-024 a UI-TEST-028, 5 de 5 en navegador contra la server build; svelte-check 0 errores y 0 avisos; vitest en verde salvo las 5 pruebas conocidas de `tests/watchers/exclusiones.test.ts` dentro de `.local/worktrees`. | Rojo inicial por compilación (`undefined: VistaRefDTO`) y por pruebas de `features/dbml`. Decidido por delegación: no hay método `NivelDetalle` en Go; el nivel global y el fijado por tabla viven en la interfaz y se persisten solo dentro de la vista guardada (`personalizaciones`); se añaden al contrato `RelacionesLogicas`, `Vistas`, `AbrirVista`, `AceptarDiferenciasVista` y `DetalleTablas` (tipos, nulabilidad, valores por defecto, notas e índices que la escena no lleva), y `VistaResumenDTO.tablas`. Explorar desde el modelo completo deja como vista de trabajo solo la tabla de origen; Escape devuelve la vista exacta. Las posiciones de una vista guardada se aplican como geometría al abrirla. Las decisiones y las relaciones lógicas se persisten en `relaciones/<documento>.json` solo en documentos de un proyecto escribible. Límites: la altura del nodo viene fija de la escena y el nivel detallado puede recortar líneas; «vistas bajo su documento en el explorador» no se hizo (el explorador queda fuera de la zona: propuesta, se usa un selector de vista en la barra ER); las vistas ilegibles se omiten en `Vistas`; el recorrido con Narrador es reserva humana y la prueba en navegador no lo sustituye; el trazo punteado/discontinuo se comprueba por `stroke-dasharray`, no por captura. |
| 21-12-2026 | T015 (Gremlins) | `gremlins unleash ./internal/schema/relations` | 60 mutantes: 49 abatidos, 11 vivos y 1 sin cubrir; eficacia 81,67 % (49/60), cobertura de mutadores 98,36 %. Tiempo: 27 s. | TST-003 no bloquea; los 11 vivos no se han analizado uno a uno. No se ejecutó sobre la conversión (`internal/languages/dbml`, que arranca Node) ni sobre `services`. `wails3 task verify` sigue sin ejecutarse: lo hace el coordinador. T015 sigue abierta. |
| 21-12-2026 | UI-TEST-025 (inestable) | `playwright test -c tests/e2e dbml.spec.ts -g UI-TEST-025 --repeat-each=12 --workers=1 --trace=retain-on-failure` | Antes: fallaba en 7 de 12 repeticiones seguidas (y 1 vez en la suite completa) en `motivo-sugerencia`; la captura de la traza muestra seleccionada la tabla `clientes`, no la relación. Después de la corrección: 10 de 10 y 1 de 1 con la suite. | Causa: la prueba. `click({ force: true })` pulsa el centro de la caja del trazo, y con el lienzo aún colocando las tablas ese punto cae en una tabla. La aplicación no pierde la selección. Corrección: `clicEnElTrazo` espera a que el punto medio del trazo (`getPointAtLength`, en coordenadas de pantalla) se repita en dos lecturas separadas por dos fotogramas y pulsa ese punto con el ratón. Sin subir tiempos de espera. |
| 22-12-2026 | T015 (Gremlins de la conversión) | `gremlins unleash ./internal/languages/dbml --workers 2` sobre una copia limpia de `dbff5e9` | Exit 0 en 42 min 33 s: 259 abatidos, 185 vivos, 32 sin cubrir; eficacia 58,33 % (259/444), cobertura de mutadores 93,28 % | TST-003 no bloquea. Con la fila de `internal/schema/relations` (81,67 %) y `wails3 task verify` en verde (21-12-2026) se cierra T015. La eficacia de la conversión es baja: los vivos no se han analizado uno a uno; queda como propuesta reforzar pruebas de `internal/languages/dbml` (p. ej. `motor.go:recortar`, sin cubrir). |
| 22-12-2026 | Refuerzo de pruebas de la conversión (TST-003) | `go test ./internal/languages/dbml/...`, `golangci-lint run --allow-parallel-runners ./internal/languages/...`, `gremlins unleash ./internal/languages/dbml --workers 2` sobre una copia limpia de `af3620d` | ok; 0 incidencias. Gremlins en 52 min 18 s: antes 259 abatidos, 185 vivos, 32 sin cubrir (58,33 %, 259/444; cobertura de mutadores 93,28 %); después 423 abatidos, 51 vivos, 1 sin cubrir, 1 agotó el tiempo (89,24 %, 423/474; 99,79 %). Cobertura de sentencias: de 88,6 % a 97,1 %. | Sin cambios de producción. Límites: tras la pasada se añadieron casos para 17 de los 51 vivos, comprobados uno a uno aplicando el cambio a mano, sin repetir Gremlins; los 34 restantes y el no cubierto se consideran equivalentes, cosméticos o inalcanzables por lectura del código, sin prueba formal. `TestModeloDeEstres` fallaba en la copia hasta regenerar los paquetes JS (`wails3 task motores:js`), anteriores a `claves-dbml.js`. No se ejecutó `wails3 task verify`. Defectos hallados: ver la sección siguiente. |

## Corrección de D1 a D3 (22-12-2026, T019 a T022)

Aprobada por el promotor. Base `6f0cf89`, rama `defectos-edicion-dbml`, Windows x64.

**Rojo.** Antes de corregir se reprodujeron con `editing.EditorDBML` y el analizador real (prueba temporal, `go test ./internal/editing -run ZZRepro -v`): D1 escribía `v."estado [not null] pedido"`; D2 aplicaba sin aviso el renombrado, el cambio de tipo y el borrado (`TablePartial t {}`) y también el borrado de una relación declarada en el parcial; D3 escribía `/* [not null, */ [pk]`, también a través del servicio. Después, `go test ./internal/editing -run "Ajuste|Parcial"` con solo las declaraciones nuevas falló en `dbml_defectos_test.go` por esos motivos; `go test ./services -run TablasAfectadas` y la prueba de componente UI-TEST-084 fallaron por faltar el campo y el aviso.

**Verde.** `go test ./internal/... ./services` sin fallos; `golangci-lint run ./...` sin incidencias, también con `--build-tags server`; `npx vitest run` 460 de 465, con las 5 pruebas conocidas de `tests/watchers/exclusiones.test.ts` en rojo dentro de `.local/worktrees`; `npx svelte-check --fail-on-warnings` 0 errores y 0 avisos; `npx eslint .` sin incidencias; `wails3 task build:server` y Playwright `edicion.spec.ts` y `dbml.spec.ts`, 11 de 11. No se ejecutó `wails3 task verify`.

**Decisiones.**

- El aviso cubre también nulabilidad, nota y el borrado de una relación declarada en un `TablePartial`, porque modifican igualmente las demás tablas.
- Las tablas afectadas salen de comparar el modelo anterior y el propuesto. Una tabla con columna propia homónima puede aparecer al renombrar: gana la columna nueva del parcial.
- Borrar la única columna de un `TablePartial` se rechaza (`EDI-NO-ADMITIDA`, motivo `parcial-sin-columnas`), aunque solo lo use una tabla.
- Cambiar la nulabilidad o la nota se rechaza si la propuesta cambiara el tipo de la columna.

**Límites.**

- El lienzo y la vista estructurada de DBML no permiten seleccionar columnas, así que hoy ningún gesto de la interfaz propone esos cambios. El aviso se comprueba como prueba de componente, sin recorrido de extremo a extremo.
- La confirmación es un indicador (`confirmarAfectadas`) sobre una propuesta ligada a su revisión; Go no puede comprobar que la persona leyó el aviso.
- D4 a D7 siguen sin corregir.

## Corrección de D4 a D7 (22-12-2026)

Aprobada por el promotor. Base `b3b4b49`, rama `dbml-menores`, Windows x64.

**Rojo.** Con `matriz_defectos_test.go` y `dbml_menores_test.go` antes de tocar el código, `go test ./internal/languages/dbml ./internal/editing` falló en: ajustes y tipo de `int[]` (y `int[][]` rechazado como tipo); índice y entradas de grupo sin borrar; única columna sin rechazo (`nil` en `dbml.Editar`, `EDI-VERIFICACION-FALLIDA` en el servicio); `pk,` con coma suelta; y `y int` con final LF en una fuente CRLF.

**Verde.** `go test ./internal/... ./services`: todo en verde salvo `connectors/sqlite` `TestTiempoAgotado`, ajeno al cambio, que pasó 3 de 3 al repetirlo aislado. `go test -fuzz FuzzEditar -fuzztime 30s` sin hallazgos; `golangci-lint run ./...` sin incidencias, también con `--build-tags server`; `npx vitest run src/features/edicion src/shared/i18n` 41 de 41; `npx eslint` de esas carpetas y `npx svelte-check --fail-on-warnings` sin incidencias. No se ejecutó `wails3 task verify`.

**Decisiones.**

- D4: `[]` o `[n]` pegados al tipo forman parte de él, también al cambiar el tipo. Separado por un espacio, @dbml/core lo lee como ajustes vacíos y así se sigue tratando.
- D5: el índice que nombra la columna borrada se borra entero; quitar solo la columna endurecería una restricción compuesta. Los bloques `indexes` y los `TableGroup` vacíos compilan y se conservan.
- D5: si la columna está en un `TablePartial`, el arrastre (índices y relaciones) alcanza a todas las tablas que la reciben, no a las que tienen una columna propia homónima. Las que pierden índices cuentan como afectadas (RF-055f).
- D5: la única columna de una tabla se rechaza (`EDI-NO-ADMITIDA`, motivo `tabla-sin-columnas`), aunque venga de un parcial.
- D6: una referencia contenida en una columna es en línea, aunque su `ref:` empiece línea. El bloque de ajustes se reescribe en una sola línea, como ya se decidió para la matriz.
- D7: las inserciones usan el final de línea mayoritario de la fuente; la edición parcial (RF-052) toma el de la fuente entera.

**Límites.**

- El texto de `tabla-sin-columnas` en los cuatro idiomas es el único cambio de interfaz. No se ejecutó ningún recorrido de extremo a extremo.
- Los bloques `records` no se han revisado: si nombran lo borrado, la verificación debería rechazar la propuesta (no comprobado).
- Quitar una `ref:` de unos ajustes con comentarios puede llevarse el comentario contiguo (se ve en las diferencias) o rechazarse.

## Defectos hallados al reforzar las pruebas (22-12-2026)

D1 a D7 están corregidos (secciones anteriores). «Servicio» es `editing.EditorDBML.Proponer`, que vuelve a analizar la propuesta.

| Id | Fuente y operación | Resultado |
|---|---|---|
| D1 | Columna `e v."estado pedido"` con la clave primaria en `indexes { e [pk] }`; `cambiar-nulabilidad` a `false`. | **El servicio lo acepta** y escribe `e v."estado [not null] pedido"`: el tipo cambia sin aviso. |
| D2 | `TablePartial t { x int }` usado con `~t` en `a` y `b`; renombrar, retipar o borrar `a.x`. | **El servicio lo acepta** y cambia el parcial, también para `b`; al borrar deja `TablePartial t {}`. |
| D3 | `x int /* [ */ [pk]`; `cambiar-nulabilidad` a `false`. | `dbml.Editar` escribe los ajustes dentro del comentario (`/* [not null, */ [pk]`) y compila. No se probó con el servicio. |
| D4 | Columna `tags int[]`; cambiar tipo, nulabilidad o nota. | Se toma `[]` por el bloque de ajustes (`int[not null]`). El servicio rechaza (`EDI-VERIFICACION-FALLIDA`): no se puede editar. |
| D5 | Borrar una columna usada en `indexes { (id, x) }`, una tabla incluida en un `TableGroup` o la única columna de una tabla. | La fuente resultante no compila (4000 o 3018). El servicio rechaza: no se puede borrar. |
| D6 | Ajustes en varias líneas con `ref:` (`x int [\n pk,\n ref: > b.id\n ]`); borrar la relación o la tabla `b`. | La `ref:` se trata como una línea `Ref` propia y deja una coma suelta (1010). Probado con `dbml.Editar`. |
| D7 | Fuente con finales CRLF; crear columna, tabla o relación. | Se insertan finales LF y quedan mezclados. Cosmético. |

`wails3 task verify` sobre f5e8295 en copia limpia (22-12-2026): rc=0; Vitest 465/465, e2e 98/98, aislado 29/29, accesibilidad 18/18.

## RF-055h · Selección y edición de columnas desde la interfaz (22-12-2026, T030 a T033)

Base `b3b4b49`, rama `dbml-columnas`, Windows x64. Sin cambios en Go ni en los bindings.

**Rojo.** `npx vitest run src/features/edicion/edicion.componentes.test.ts src/features/estructura`: 5 fallos y 31 correctas antes de implementar. Motivo esperado: la vista estructurada no tenía columnas y la sección «Edición» no nombraba la columna ni ofrecía tipo o nulabilidad.

**Regresión detectada y corregida.** Con «pulsar una fila selecciona la columna», 3 pruebas de `edicion.spec.ts` fallaban: pulsar el centro de una tabla pasaba a seleccionar una columna. Ahora la primera pulsación selecciona la tabla y solo la siguiente selecciona la columna.

**Verde.**

- `npx vitest run`: 474 de 479; fallan las 5 pruebas conocidas de `tests/watchers/exclusiones.test.ts` dentro de `.local/worktrees`.
- `npx svelte-check --fail-on-warnings`: 0 errores y 0 avisos. `npx eslint .`: sin incidencias.
- `go test ./internal/editing ./services` y `golangci-lint run` de esos paquetes, también con `--build-tags server`: sin incidencias.
- `wails3 task build:server` y Playwright completo contra la server build: 102 de 103, con UI-TEST-085 a UI-TEST-088 correctas. Accesibilidad (axe, dos temas): 18 de 18. Aislado: 29 de 29.
- No se ejecutó `wails3 task verify`.

**Prueba intermitente.** UI-TEST-044 falló en la ejecución completa al esperar la pestaña «facturas.dbml, en conflicto». Repetida: 5 de 6 correctas en la rama. Con `frontend/src` de la base `b3b4b49` también falló una de 7 repeticiones terminadas, así que no se atribuye a este cambio. Queda pendiente de corregir o poner en cuarentena. Corregido el 22-12-2026: la causa estaba en la prueba (ver el `ejecucion.md` de 010).

**Decisiones para revisar.**

- Con ratón: primera pulsación, tabla; con la tabla o una de sus columnas seleccionada, pulsar una fila selecciona la columna.
- Con teclado: la vista estructurada es la vía. Cada tabla contiene sus relaciones y después sus columnas; el nombre accesible de la tabla sigue contando solo relaciones. UI-TEST-033 filtra ahora las relaciones por nombre.
- El inspector reutiliza la sección «Edición»; tipo y nulabilidad se añaden allí. Con una columna no se ofrecen mover, redimensionar, estilo, fijar ni alinear.
- La clave primaria no permite cambiar la nulabilidad.
- La nota de la columna no se expone: no se pidió.

**Límites.**

- Renombrar una columna referenciada desde otra (por ejemplo `clientes.id`) se rechaza con `EDI-VERIFICACION-FALLIDA`: la edición no actualiza las referencias. La fuente no cambia. Comprobado con una prueba temporal de `internal/editing`.
- Renombrar a un nombre de columna ya usado se rechaza con el mismo mensaje genérico, no con el de nombre duplicado.
- Tras renombrar, la selección no pasa al nombre nuevo (igual que en las tablas); hay que volver a elegir la columna.
- Con el detalle «resumen» de modelos muy grandes no hay columnas en la escena y no se pueden seleccionar.
- Sin recorrido con Narrador ni ventana nativa.

## Renombrar columnas referenciadas (22-12-2026)

Defecto anotado en los límites de RF-055h. Base `1dcc9fa`, rama `dbml-renombrar-ref`, Windows x64. Sin extensión `bug` instalada: se registra aquí.

**Rojo.** `go test ./internal/editing -run Renombrar` con `dbml_referencias_test.go` antes de tocar el código: fallaron las 11 variantes de mención, el caso de `TablePartial`, el de la fuente con errores (`EDI-VERIFICACION-FALLIDA`) y el nombre repetido (mensaje genérico).

**Verde.**

- `go test ./internal/... ./services` y `go test -fuzz FuzzEditar -fuzztime 30s`: sin fallos.
- `golangci-lint run ./...`, también con `--build-tags server`: 0 incidencias.
- `wails3 task build:server` y Playwright con `dbml-columnas.spec.ts`, `edicion.spec.ts` y `dbml.spec.ts`: 16 de 16, con UI-TEST-089 nueva.
- No se ejecutó `wails3 task verify`.

**Decisiones para revisar.**

- Se actualizan los extremos de `Ref` (cortas, largas, en línea y compuestas) y las entradas de `indexes` de las tablas que reciben la columna, también con esquema, alias, comillas y `TablePartial`.
- Si cambia algo además de la definición, se muestran las diferencias antes de aplicar (CA-FUENTE-01). Sin menciones se aplica directamente, como antes.
- Que una referencia de otra tabla siga apuntando a la columna no la cuenta como afectada. El aviso de RF-055f queda para las tablas cuyas columnas o índices cambian por un `TablePartial` compartido.
- El renombrado de tabla en un solo documento y sin ambigüedades se aplica sin diálogo; el de columna con menciones sí lo muestra, porque cambia líneas ajenas a la seleccionada.
- El nombre ya usado en cualquiera de las tablas que reciben la columna se rechaza con `EDI-NOMBRE-DUPLICADO`.

**Límites.**

- Las expresiones entre acentos graves (`indexes`, `check`, `default`) no se actualizan y @dbml/core no las valida: el renombrado se acepta y la expresión conserva el nombre anterior.
- Una columna nombrada en `records` sigue sin poder renombrarse (`EDI-VERIFICACION-FALLIDA`); la fuente no cambia.
- Solo se actualiza el documento que se edita, no otros documentos del proyecto.
- El botón del diálogo cuenta documentos, no líneas («Aplicar 1 cambios»); es anterior a este cambio.
- Sin recorrido con ventana nativa.

`wails3 task verify` sobre ba6b62d en copia limpia (22-12-2026), con todo integrado: rc=0; Vitest 482/482, e2e 105/105, aislado 29/29, accesibilidad 18/18.

## Expresiones, botón del diálogo y TableGroup (22-12-2026, T034 a T036)

Base `dd95d6d`, rama `noche-dbml`, Windows x64. Sin extensión `bug` instalada: se registra aquí.

| Caso | Rojo | Verde |
|---|---|---|
| RF-055i, Go (`dbml_expresiones_test.go`) | Con la detección anulada fallan los 5 casos de aviso y el de fuente con errores. | Éxito (columna, `checks`, índice, parcial, mención calificada), fallo (aplicar sin confirmar no cambia la fuente) y recuperación (la propuesta se conserva y se aplica al confirmar). Sin aviso con subcadenas, cadenas, comentarios, funciones, conversiones de tipo ni columnas de otras tablas. |
| RF-055i, interfaz (UI-TEST-090) | Vitest: el diálogo no mostraba el aviso. | Componente y extremo a extremo: cancelar no cambia la fuente; aplicar renombra y deja la expresión. |
| Botón «Aplicar 1 cambios» (UI-TEST-091) | Vitest: «Aplicar 1 cambios» con un cambio y con tres en un documento. | Cuenta los cambios listados y usa el singular en es, en, pt y fr. |
| Tabla en un `TableGroup` (`dbml_grupos_test.go`) | El renombrado se rechazaba con `EDI-VERIFICACION-FALLIDA` (por nombre y calificada). Por alias ya funcionaba. | Las entradas por nombre se actualizan; las de alias no cambian. |

**Validación.**

- `go test ./internal/... ./services` sin fallos. `golangci-lint run` de `internal/editing`, `internal/languages/dbml` y `services`, también con `--build-tags server`: 0 incidencias.
- Vitest: 479 de 484; fallan las 5 pruebas conocidas de `tests/watchers/exclusiones.test.ts` dentro de `.local/worktrees`. `svelte-check --fail-on-warnings` y `eslint .` sin incidencias.
- `wails3 task build:server` y Playwright con `dbml-columnas.spec.ts`, `edicion.spec.ts` y `dbml.spec.ts`: 17 de 17.
- No se ejecutó `wails3 task verify`.

**Decisiones para revisar.**

- El botón cuentaba documentos cuando no había ocurrencias ni grupos; ahora cuenta las líneas de diferencias que se muestran.
- El aviso de expresiones usa la misma confirmación (`confirmarAfectadas`) que el de `TablePartial`.
- En otras tablas solo cuentan las menciones calificadas (`tabla.columna` o `alias.columna`).
- Sin comillas, el nombre se compara sin distinguir mayúsculas, como en SQL; entre comillas dobles, distinguiéndolas.

**Límites.**

- Las expresiones se examinan por fichas, sin analizar SQL: una columna llamada como una palabra reservada puede provocar un aviso de más.
- No se revisan los valores de `records` ni otros documentos del proyecto.
- Renombrar una tabla nombrada en un bloque `records` sigue rechazándose con `EDI-VERIFICACION-FALLIDA`; la fuente no cambia. Comprobado con una prueba temporal.
- Sin recorrido con Narrador, sin axe sobre el aviso nuevo y sin ventana nativa.

## Renombrado de tablas con `records` (23-12-2026, T037)

Aprobado por el promotor el 23-12-2026. Base `6fac4c7`, rama `records-renombrado`, Windows x64. Sin extensión `bug` instalada: se registra aquí. Sintaxis contrastada con la documentación de DBML (Context7, `/holistics/dbml`) y con una prueba temporal sobre el analizador real (@dbml/core 13.1.1).

| Caso (`internal/editing/dbml_records_test.go`, RF-055j) | Rojo | Verde |
|---|---|---|
| Éxito: nombre, esquema, comillas, atributo `[example]`, cabecera tras la llave de la tabla y homónima de otro esquema | `EDI-VERIFICACION-FALLIDA (motivo=fuente-no-valida)` | La cabecera se actualiza; datos, comentarios y cabeceras de otro esquema no cambian. |
| Sin cambios en la cabecera: alias y `records` dentro de la tabla | Ya pasaban. | Siguen pasando. |
| Fallo y recuperación: nombre repetido y, después, nombre libre | El renombrado válido se rechazaba. | El repetido no cambia la fuente; el libre se aplica. |

**Validación.** `go test -race -count=1 ./internal/editing ./internal/languages/dbml ./services`: ok. `go vet` de los dos paquetes de `internal` sin avisos. `golangci-lint run --allow-parallel-runners` de ambos, normal y con `--build-tags server`: 0 incidencias. No se ejecutaron `wails3 task verify` ni las pruebas de extremo a extremo.

**Límites.**

- El renombrado de una columna nombrada en `records` sigue rechazándose (no aprobado).
- No se ha comprobado el borrado de una tabla nombrada en `records`.
- Sin recorrido en la interfaz ni con ventana nativa; no hay cambios de interfaz.

## Columnas y borrados con `records` (23-12-2026, T038 y T039)

Aprobado por el promotor el 23-12-2026. Base `3f5d1c6`, rama `noche-records`, Windows x64. Sin extensión `bug` instalada: se registra aquí. Sintaxis contrastada con la documentación de DBML (Context7, `/holistics/dbml`) y con el analizador real (@dbml/core 13.1.1).

**Antes.** Renombrar una columna nombrada en `records` y borrar una tabla o columna con filas en `records` se rechazaban con el genérico `EDI-VERIFICACION-FALLIDA`; la fuente no cambiaba y no quedaba inválida.

| Caso | Rojo | Verde |
|---|---|---|
| RF-055k (`dbml_records_test.go`): fuera, calificada, comillas, atributo, alias, dentro y `TablePartial` | `EDI-VERIFICACION-FALLIDA` (o `EDI-AMBIGUA`) | La lista se actualiza, las filas no cambian y el resultado vuelve a analizarse. |
| RF-055l, Go: 6 borrados que dejarían filas sin tabla o columna y 4 que no | Los 6 daban el error genérico. | `EDI-NO-ADMITIDA (motivo=con-records)` sin cambios; los 4 se aplican y vuelven a analizarse. |
| RF-055l, texto (Vitest, `edicion.test.ts`) | Se mostraba el texto genérico. | Texto propio en es, en, pt y fr. |

**Validación.** `go test -count=1` de `internal/editing`, `internal/languages/dbml` y `services`: ok (`TestModeloDeEstres` agotó su tiempo con la máquina cargada y pasó al repetirlo). `golangci-lint` de los tres paquetes, también con `--build-tags server` en los dos de `internal`: 0 incidencias. Vitest de `src/features/edicion` y `src/shared`: 119 de 119. `svelte-check --fail-on-warnings` y `eslint` sin incidencias. No se ejecutaron `wails3 task verify` ni las pruebas de extremo a extremo.

**Decisiones para revisar.**

- Borrar se rechaza en lugar de pedir confirmación: recortar valores de las filas o eliminar bloques escritos aparte perdería datos, y no hay un diálogo previo para eso.
- También se rechaza si el bloque que nombra la tabla o la columna está vacío: la cabecera quedaría colgando.
- Borrar una tabla elimina los `records` escritos dentro de ella, como antes: se ven en las diferencias antes de aplicar.

**Límites.**

- Añadir una columna a una tabla con un `records` sin lista de columnas y con filas sigue rechazándose con el genérico `EDI-VERIFICACION-FALLIDA`.
- Las expresiones entre acentos graves dentro de las filas no se revisan.
- Solo se actualiza el documento que se edita.
- Sin recorrido en la interfaz ni con ventana nativa.

## Aspecto de las tablas DBML (27-12-2026, rama `d33-tablas`, base 1987995)

Windows 11, server build con el Go real (no nativa).

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 27-12-2026 | T040, T041 (rojo) | `go test ./internal/languages/dbml` | FAIL: no existían `Familia` ni las áreas | |
| 27-12-2026 | T040, T041 (verde) | `go test ./...`; `golangci-lint run ./...`; `go test ./tests/tokens` | PASS; 0 avisos | El tinte de zona se bajó al 7 %: con el 9 % `cat-1` quedaba en 4,45:1. |
| 27-12-2026 | T042 (rojo) | `npx vitest run src/features/dbml src/features/lienzo`; e2e `UI-TEST-120` | FAIL: 5 pruebas de niveles, `tarjeta.test.ts` sin módulo, franja de la panorámica y filas de 21 en vez de 24 | Las filas en `rem` no coincidían con la geometría de Go. |
| 27-12-2026 | T042 (verde) | vitest; `svelte-check --fail-on-warnings`; `eslint`; e2e UI-TEST-120 a 122 | PASS | UI-TEST-121 y 122 se escribieron después: sin ejecución en rojo. |
| 27-12-2026 | T043 | e2e temporal con 1.000 tablas de 8 campos, misma máquina, base 1987995 y rama | Base: apertura 3,9 y 5,0 s; rama: 4,1 y 3,9 s. Desplazar: 59,8 a 59,9 fps en ambas (panorámica, zoom 0,33 y 0,77), p95 17 ms. Elementos del DOM a zoom 0,77: 1.062 a 1.693 | Tope de fotogramas del navegador sin interfaz; no es el equipo de referencia ni WebView2. |
| 27-12-2026 | T040 a T043 | e2e completa; `npx vitest run` | 202 de 203 y, tras corregir la aserción de UI-TEST-121 (pedía el tipo, que a ese zoom no se muestra), esa en verde. Vitest: 677 en verde y los 5 fallos conocidos de `tests/watchers/exclusiones.test.ts` | |

**Límites.** Sin ventana nativa ni lector de pantalla. La enumeración conserva su caja anterior. La tarjeta no sigue el tamaño de texto de la interfaz.

## Relaciones legibles y tarjeta de enumeración (27-12-2026, rama `d34-exporta`, base a2059d9)

Windows 11, server build con el Go real (no nativa).

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 27-12-2026 | T044 (rojo) | `go test ./internal/languages/dbml`; `npx vitest run src/features/lienzo/tarjeta.test.ts` | FAIL: no existía `DetalleCompacto`; la enumeración no daba tarjeta | |
| 27-12-2026 | T045 (rojo parcial) | e2e `dbml-relaciones` antes de poner detrás las zonas | UI-TEST-141 (orden) falla: la zona tapa las líneas | Las pruebas de contraste y UI-TEST-140 se ejecutaron con el arreglo ya puesto: sin rojo. |
| 27-12-2026 | T044, T045 (verde) | e2e `dbml-relaciones`; `npx vitest run`; `svelte-check`; `eslint` | PASS (Vitest: ver 011) | Contraste calculado sobre el color ya resuelto por el navegador, en claro y oscuro. |

**Límites.** Sin ventana nativa ni lector de pantalla. La prueba de contraste mide la primera línea y la primera etiqueta.
