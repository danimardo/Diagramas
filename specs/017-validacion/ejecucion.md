# Ejecución · 017 Rendimiento, accesibilidad y validación integral

Registro de prueba primero (TST-002) y de evidencias. Copia `.local/worktrees/plaza5`, rama `015-017-base`, base c1ac80a. Windows 11 Pro x64, Go 1.27.5. **No se midió rendimiento** (equipo cargado por otro proyecto): nada de lo registrado aquí es una medida de FPS, tiempos ni memoria.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 21-12-2026 | T003 (rojo) | `go vet ./tests/rendimiento/generador/` | FAIL: `undefined: Escenario` | Motivo esperado: el paquete no existe. |
| 21-12-2026 | T004, T003 (verde) | `go test -count=1 -race ./tests/rendimiento/generador/` y `golangci-lint run ./tests/rendimiento/...` (con y sin `-tags server`) | ok; 0 issues | Tamaños de RNF-071, CA-072 y D-017-1 por lenguaje (DBML, secuencias de Mermaid, BPMN y Mermaid); la misma semilla da el mismo texto y otra semilla otro; concurrencia sin estado compartido; XML de BPMN bien formado con referencias existentes; tamaños no válidos → `ErrEscenario`. |
| 21-12-2026 | T003 (estabilidad) | `go test -count=1 -run Estabilidad ./tests/rendimiento/generador/` | Primero FAIL con marcadores `HASH_*`; después ok | **Incidencia de proceso:** las huellas SHA-256 de `TestEstabilidadDelGenerador` se capturaron de la propia implementación ya verde, no se escribieron antes. Su objeto es detectar cambios accidentales posteriores. |
| 21-12-2026 | T005 (rojo) | `go vet ./internal/performance/` | FAIL: `undefined: Muestra` | Motivo esperado. |
| 21-12-2026 | T006, T005 (verde) | `go test -count=1 -race ./internal/performance/` y `golangci-lint run ./internal/performance/...` | ok; 0 issues | Tras corregir una prueba mía (`TestUnaCaidaSostenidaImpideDesactivar` suponía que una sola muestra baja impedía desactivar; con percentil 5 interpolado se tolera una). Cubre: activación por cada tamaño de RNF-071 y D-017-1 (en el límite no, +1 sí), por fluidez (p5 < 45 en 3 s), desactivación (p5 ≥ 50 en 10 s), la zona de histéresis, dos entradas sin oscilaciones (44/49 y diente de sierra), entradas no válidas atómicas, memoria acotada tras 100.000 muestras e independencia de `internal/migrations` y Wails. |
| 21-12-2026 | T007 (rojo) | `go vet ./services/` | FAIL: `undefined: RendimientoModoEventoDTO` | Motivo esperado. |
| 21-12-2026 | T008, T007 (verde) | `go test -count=1 -race ./services/ .`, `go vet -tags server .`, `golangci-lint run` y `golangci-lint run --build-tags server` de `./services/... ./internal/... . ./tests/rendimiento/...` | ok; 0 issues | Estado inicial inactivo, activación por fluidez con un solo evento, desactivación con evento, aislamiento entre documentos, tope de 120 muestras por llamada (121 → `VAL-TOPE-SUPERADO`), muestras no válidas sin cambio ni evento, identificadores de documento no válidos, tope de 256 documentos con `OlvidarRendimiento`, activación por tamaño, campos desconocidos rechazados (VAL-002) y concurrencia con `-race`. La prueba de superficie incluye `RendimientoService: Estado, Muestras`. |
| 21-12-2026 | T008 (bindings) | `wails3 generate bindings -clean=true -ts -i` (dos veces) y `npx svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` en `frontend/` | Regeneración idempotente (huella del diff idéntica); svelte-check: 629 archivos, 0 errores, 0 avisos | Altas únicamente: `rendimientoservice.ts`, modelos y el evento `rendimiento:modo`. |
| 21-12-2026 | T015 | — (documento) | `tests/accesibilidad/criterios.md`: 22 criterios (10 `ambas`, 12 `manual`), todos `No ejecutado` | No se ejecutó ninguna comprobación. Las reglas de axe-core están marcadas como «confirmada» (`image-alt`, `aria-valid-attr`, `target-size`) o «por confirmar». |
| 21-12-2026 | T019 (preliminar) | Lectura del inventario de `specs/001-infraestructura/spec.md` | [inventario-par-preliminar.md](inventario-par-preliminar.md): 38 filas, todas «Contrastada» | T019 **no** se marca. Faltan ejecuciones sobre el paquete instalado (T018). El plan cita 31 filas y hay 38. |
| 21-12-2026 | T001, T002, T012, T017, T018, T020 | — | **Reservas humanas, sin tocar** | En T001 se propone herramienta, versión y licencia en `tests/accesibilidad/criterios.md` (axe-core y `@axe-core/playwright` 4.14.1, MPL-2.0, verificado con `npm view`). |
| 21-12-2026 | T009 (rojo) | `go vet ./services` y `npx vitest run src/features/rendimiento` | FAIL: `undefined: tamanoDeEscena`; no se resuelve `./medidor` | Motivo esperado. Los componentes Svelte se escribieron junto a su e2e, sin ejecutarla antes en rojo. |
| 21-12-2026 | T009, T010 | `go test -race -run 'Rendimiento|Tamano|Renderizado' ./services`, `npx vitest run src`, `npx playwright test … rendimiento` | ok; Vitest 340; e2e 3 de 3 | La escena terminada informa de su tamaño a `RendimientoService`; cerrar el documento libera su monitor. CA-072: 5.000 tablas, 15.000 relaciones, carga detenida, búsqueda de una tabla sin dibujar y carga reanudada hasta 5.000. No es una medida de rendimiento. |
| 21-12-2026 | T003 (corrección) | `go test ./tests/rendimiento/...` | ok | El escenario `dbml-estres` tenía 50.000 columnas y no cabía en el tope de 25.000 elementos de 003 (PLN-002). Pasa a 5.000. Sustituye a D-EJ-01. |
| 21-12-2026 | T001, T016 | `wails3 task test:accesibilidad` (mismo comando de Playwright) | 6 de 6, 0 violaciones | axe-core autorizado por el promotor el 21-12-2026. Dos defectos corregidos; detalle en `tests/accesibilidad/criterios.md`. Se añade a `verify`. |
| 21-12-2026 | T010 (defecto de 006) | `go test -run 'Duplicados|Estres' ./internal/languages/dbml` antes y después | Antes: `REN-MOTOR-FALLO (tiempo-maximo)` a los 30 s. Después: ok en 12,6 s | La primera pasada completa de e2e falló en UI-TEST-052: con el equipo cargado, `@dbml/core` superaba el plazo por tres comprobaciones cuadráticas. `motores/js/entradas/indices-dbml.js` las sustituye por índices sin modificar la biblioteca. Los duplicados se rechazan con los mismos códigos y rangos. |
| 21-12-2026 | T011 | `node --test tests/rendimiento/serie.test.mjs` y `wails3 task rendimiento OPCIONES='--escenario=dbml,secuencias --ejecuciones=1'` | 4 de 4; arnés operativo | Pasada de prueba con el equipo ocupado por otros procesos: **no son medidas de aceptación**. Orientativas en DBML: arranque 5,0 s, apertura 9,0 s, editor 536 ms, 12 FPS y 2,0 GB. Apuntan a incumplimientos que T012 debe confirmar en el equipo de referencia. |
| 21-12-2026 | T011 | `wails3 task rendimiento` con 1 ejecución por escenario; `go test ./services -run AbrirPorRuta`; `go test ./internal/export`; Vitest de `lienzo` | Los siete indicadores se miden en los cuatro escenarios | El arnés descubrió y se corrigieron cuatro defectos: un archivo de un proyecto abierto se abría como suelto al llegar por su ruta; las secuencias Mermaid usaban el motor de grafos, sin puntas ni operadores; una secuencia larga se encuadraba ilegible y se dibujaba entera (de 14 a 54 FPS); y el botón central activaba el desplazamiento del navegador, que se tragaba la tecla siguiente. **Orientativo, por debajo del objetivo con el equipo ocupado:** DBML (editor 485 ms, 18 FPS, 1,76 GB), Mermaid (editor 1.073 ms, 20 FPS) y BPMN (9-12 FPS). |
| 21-12-2026 | T013, T014 | `go test -race -run "Recalculo\|Umbrales\|Preferencias" ./tests/integracion` | ok (8,3 s) | 1.000 tablas: automático; 1.001: manual por «tablas». Cancelación atendida en unos 48 ms en los dos modos. Halló y corrigió en 015: faltaba el recálculo automático, las preferencias viajaban con el proyecto y las operaciones no seguían al modelo (015 · D-EJ-19 a D-EJ-22). |
| 21-12-2026 | T016 (ampliación) | `playwright test -c ../tests/accesibilidad/playwright.config.ts` | 12 passed | Añade conexiones, historial, avisos, comparación, correspondencias, migración y conversión, en los dos temas. |
| 21-12-2026 | Puerta `verify` y guía manual | `go test -count=1` de `tests/{integracion,cli,tokens,rendimiento}`, `build` y `cmd`; `tests/recorridos/preparar.ps1` | ok (CLI: 15 pruebas, 101 s) | Se añade `test:integracion` a `verify` (autorizado por el promotor). [Guía única](../../docs/recorridos-manuales.md) de las reservas humanas; ninguna se marca. |
| 21-12-2026 | T012 (previo, no cierra) | `wails3 task rendimiento OPCIONES="--escenario=dbml --ejecuciones=1 --puerto=34158 --salida=…"` antes de tocar nada | DBML: apertura 7,25 s, editor 432 ms, navegación 15,2 FPS, búsqueda 717 ms, memoria 1,91 GB | Base 8ddce64, equipo al 85-94 % de CPU por otros proyectos. Orientativo. |
| 21-12-2026 | T012 (previo) | `node tests/rendimiento/perfilar.mjs --escenario=… --fase=navegacion\|apertura\|editor\|experimentos` | Hallazgos de [R-007](research.md#r-007--perfil-de-dbml-mermaid-y-bpmn-con-1000-tablas-optimización-del-motor-actual) | Perfilador nuevo (diagnóstico, no mide aceptación). `medir.mjs` y `perfilar.mjs` aceptan `--puerto` y `--exe`. |
| 21-12-2026 | D-EJ-10 (rojo) | `npx vitest run src/features/lienzo/panoramica.test.ts` | FAIL: el módulo no existe | Motivo esperado. |
| 21-12-2026 | D-EJ-10 a D-EJ-12 | `npx vitest run` de `lienzo`, `escena` e `i18n`; `npx playwright test … rendimiento.spec.ts lienzo.spec.ts` | ok; e2e 10 de 10 + 2 nuevas de panorámica | La prueba del panel de problemas se escribió primero y falló (`LOTE_PROBLEMAS` sin exportar). Las e2e de panorámica se escribieron después del código, sin pasada previa en rojo. |
| 21-12-2026 | D-EJ-13 (rojo y verde) | `npx vitest run src/features/lienzo/estilo-nodo.test.ts` | Antes: 2 rojas; después: ok | Prueba de regresión sobre el CSS del nodo contenedor (jsdom no calcula estilos con `<style>` de Svelte). |
| 21-12-2026 | D-EJ-14 | `node --test motores/js/entradas/claves-dbml.test.mjs` | 4 de 4 | Rojo previo para la ruta (módulo inexistente). La prueba de la clave de nodo se escribió junto a su implementación, sin pasada previa en rojo. Análisis de 1.000 tablas en Node: de 5,3-7,5 s a 2,7-3,4 s (CPU 3,6-4,5 s). |
| 21-12-2026 | T021 (`wails3 task verify`) | `wails3 task verify` en una copia limpia de `dbff5e9` fuera de `.local` (`Z:\dvl`), servidor recompilado | **rc=0** en una sola pasada (13 min): verify:impact (Go, Vitest 464/464, svelte-check, eslint, bindings estables), test:integracion (integración, CLI, tokens, rendimiento, instalador), e2e 98/98, aislado 29/29, accesibilidad 18/18, equivalencia, licencias y paquete sin modo servidor | Windows 11 Pro 10.0.26300, Go 1.27.5, Node 24.22.2. Límites: dentro de `.local/worktrees` fallan por diseño 5 pruebas de `tests/watchers/exclusiones.test.ts` (dan por hecho que la raíz no está bajo `.local`); con rutas muy largas el PATH supera 8.191 caracteres y `npx` anidado no encuentra `vite`. Antes de esta pasada se corrigieron dos pruebas inestables (e2e de migraciones y `TestTiempoMaximoNoCuentaElArranque`). Log privado: scratchpad `verify-final.log`. |

## Decisiones por delegación

- **D-EJ-01 · Escenario de estrés (CA-072).** 5.000 tablas, 50.000 columnas (diez por tabla, el mismo reparto del escenario DBML de 1.000/10.000) y 15.000 relaciones. La especificación no fija las columnas.
- **D-EJ-02 · Secuencias en Mermaid y fragmentos planos.** El generador emite `sequenceDiagram` de Mermaid; los 200 fragmentos (`alt`, `loop`, `opt`) no se anidan y cada uno envuelve la primera mitad de su bloque de mensajes.
- **D-EJ-03 · Ventanas del modo.** Con una muestra por segundo, una ventana está cubierta si sus muestras abarcan la ventana menos un segundo: 2 s para activar (ventana de 3 s) y 9 s para desactivar (ventana de 10 s). El percentil 5 usa interpolación lineal (método 7), de modo que una caída aislada leve no activa y una muestra aislada baja no impide desactivar; dos muestras bajas sí.
- **D-EJ-04 · Motivo fijo mientras dura el modo.** El motivo es el del momento de la activación; si después el tamaño supera el límite o deja de superarlo no cambia el motivo ni se vuelve a avisar (el aviso se hace una sola vez). El tamaño por encima del límite impide desactivar; al volver por debajo, desactiva la regla de 10 s a 50 FPS.
- **D-EJ-05 · Tamaño por una función de paquete.** El contrato solo define `Estado` y `Muestras`, pero la activación por tamaño necesita el tamaño del modelo. Se añadió `services.FijarTamanoRendimiento(s, documentoID, tamaño, ahora)` como función del paquete (no método) para que Wails no la exponga al frontend. Quien conozca el modelo (003 o 005) debe llamarla; esa integración queda fuera de mi zona.
- **D-EJ-06 · Estado en memoria con tope.** El servicio guarda un monitor por documento (máximo 256, VAL-003) sin persistir; `services.OlvidarRendimiento` lo libera al cerrar el documento.
- **D-EJ-07 · Cuándo se mide la fluidez.** Solo mientras se navega (rueda o arrastre) y hasta un segundo después. En reposo no se piden cuadros, para no gastar energía ni activar el modo por carga ajena.
- **D-EJ-08 · Carga por zonas.** Por encima de 1.000 nodos entran 250 por cuadro, de arriba abajo. Un modelo grande se abre por su esquina superior izquierda al 50 % y no se aleja por debajo del 20 %: encuadrarlo entero dibujaría todos los nodos a la vez.
- **D-EJ-09 · Ir a un resultado.** Buscar selecciona y centra el elemento en el lienzo solo si la escena corresponde a la revisión del texto.
- **D-EJ-10 · Vista panorámica de los grafos grandes.** Con más de 150 nodos y zoom inferior a 0,25 (histéresis de 0,02), los nodos y aristas de @xyflow se desmontan y un lienzo (`canvas`) dibuja cajas, relaciones y selección; al acercar vuelven los nodos reales. Un clic elige el elemento de debajo; arrastrar con la caja de selección no selecciona nada en panorámica. Nombre accesible con el número de elementos y remisión a la vista estructurada; indicador visible con `role="status"`. Colores solo de tokens. Sustituye a la parte de D-EJ-08 que impedía alejar por debajo del 20 %: el zoom mínimo pasa a 0,02 para que el modelo entero quepa. El encuadre inicial de un modelo de más de 150 nodos (hasta 1.000) lo hace `fitBounds` desde `InteriorGrafos`, porque sin nodos montados @xyflow no puede encuadrar.
- **D-EJ-11 · Nivel de detalle compartido.** `MotorGrafos` lo calcula una vez por paso de zoom (`onmove`) y los nodos lo leen por contexto (`CONTEXTO_NIVEL`). Sin contexto, `NodoElemento` conserva la lectura del zoom.
- **D-EJ-12 · Lotes de problemas.** `PanelEscena` dibuja 100 problemas y un botón «Mostrar N problemas más» añade otro lote; no se pierde ninguno y solo se componen los visibles.
- **D-EJ-13 · Contorno de contenedor.** El borde discontinuo (`border-style: dashed`) de los carriles pasa a cuatro degradados repetidos: igual aspecto, coste independiente del tamaño. Un color de borde propio del contenedor se aplica por `--contenedor-borde`.
- **D-EJ-14 · Claves memoizadas de @dbml/parse.** `motores/js/entradas/claves-dbml.js` guarda la clave de `Filepath` y la identidad de `SyntaxNode` en la instancia (inmutables). Si cambia la versión del paquete, revisar `Filepath.toKey` y `SyntaxNode.intern`.
- **D-EJ-15 · Puerto del arnés.** `medir.mjs` usaba el 34191 fijo; ahora `--puerto=` o `DIAGRAMAS_PUERTO_MEDIDA`, para que varios escritores no choquen.

## Propuestas fuera de zona

- **Contrato `contracts/rendimiento.md`:** documentar `FijarTamanoRendimiento` como entrada interna de Go, los códigos `REN-MUESTRA-NO-VALIDA` y `REN-DOCUMENTO-NO-VALIDO`, el tope de 256 documentos y el tipo `MuestraFpsDTO` (instante RFC 3339 y `fps`). Está en mi zona pero no cambié el contrato aprobado.
- **`services/documentos.go` (002) y la integración con 003/005:** llamar a `OlvidarRendimiento` al cerrar un documento y a `FijarTamanoRendimiento` al cargar o cambiar el modelo.
- **`docs/versiones.md` (T001):** registrar la herramienta de accesibilidad cuando el promotor la fije.
- **Especificaciones y plan de 017:** el inventario de 001 tiene 38 filas, no 31 (`research.md` R-006).
- **Frontend (T009 y T010, fuera de mi encargo):** el adaptador debe enviar muestras como mucho una vez por segundo y escuchar `rendimiento:modo`.
- **Editor (RNF-071, ≤ 100 ms) sin cerrar.** La cola de 250-450 ms no está en `AplicarCambios` (14-22 ms) sino, según la ejecución, en una tarea nativa del renderizador al recibir el texto o en la llamada a Go. Propuesta para quien tenga el equipo de referencia: repetir `perfilar.mjs --fase=editor --traza` allí; si el bloque nativo persiste, es del WebView2 con un texto de 342 KB.
- **`internal/storage` (001):** el historial persistente usa el modo de diario por omisión de SQLite (varios `fsync` por confirmación). Mide 9 ms de mediana en este disco, pero con el disco ocupado puede ser la cola de la llamada. Cambiar a WAL con `synchronous=NORMAL` altera la durabilidad y los archivos que se copian; no se tocó.
- **Búsqueda de BPMN en el arnés:** antes de las mejoras, `busqueda` fallaba por plazo (30 s) en BPMN con la GPU saturada; ahora responde en 226-245 ms. No se investigó otra causa.
- **`Taskfile.yml`:** añadir `node --test motores/js/entradas/claves-dbml.test.mjs` a `verify:quick` (no es mi zona).
- **Contrato/UI de 005:** documentar la vista panorámica en `ui-spec.md` de 005 (estado «panorámica» del lienzo).

## Límite conocido aceptado (22-12-2026)

- **Editor (RNF-071, ≤ 100 ms).** Con 1.000 tablas (texto de 342 KB), algunas pulsaciones tardan 250-450 ms. `AplicarCambios` tarda 14-22 ms; la causa del resto no está identificada y la medida no se ha hecho con el equipo en reposo y 4 núcleos. El promotor lo acepta como límite conocido en proyectos muy grandes. La cifra del requisito no cambia y en ese caso queda sin cumplir.

## Medición de RNF-071 (23-12-2026)

Base `1f2f98c`. Equipo: AMD Ryzen 7 5700X (8 núcleos), 48 GB, SSD, Windows 11 Pro 10.0.26300, WebView2 155.0.4283.45. Por decisión del promotor es el equipo de referencia, con la aplicación limitada a 4 núcleos físicos (afinidad `0xFF`, 8 hilos, heredada de `node`). El campo `nucleos` de las series registra el equipo, no el límite. 20 ejecuciones por escenario; series en [resultados](../../tests/rendimiento/resultados/).

| Indicador (objetivo) | DBML | Secuencias | BPMN | Mermaid |
|---|---|---|---|---|
| Arranque (≤ 3000 ms) | 1873 | 1041 | 1045 | 1092 |
| Apertura (≤ 5000 ms) | 2986 | 788 | 885 | 1376 |
| Editor (≤ 100 ms) | 69 | **122** | 64 | 43 |
| Navegación (≥ 45 FPS) | 57 | 57 | 57 | 57 |
| Búsqueda (≤ 1000 ms) | 238 | 62 | 243 (3 sin medida) | 218 (4 sin medida) |
| Exportación SVG (≤ 5000 ms) | 272 | 875 | 161 | 181 |
| Memoria (≤ 1024 MiB) | 652 | 491 | 1001 | 452 |

Valores: percentil 95; en navegación, percentil 5.

**Incumplimientos y observaciones**

- **Editor en secuencias (009).** 122 ms. Dos de las 20 ejecuciones tardaron 122 y 490 ms; las otras 18, 49 ms o menos.
- **Búsqueda en BPMN y Mermaid (001/010).** 7 de 40 ejecuciones sin resultado en 30 s. En una reproducción instrumentada con Mermaid, el primer Intro llegó al campo (`keydown`, `keypress`, `keyup`) pero no hubo evento `submit` ni llamada a la búsqueda; un segundo Intro sí buscó. Causa desconocida; no consta que ocurra al teclear a mano. Sin corregir.
- **Memoria en BPMN.** Cumple con un margen del 2 %.

**Límites.** La medida empezó con tres muestras de CPU por debajo del 20 %. Durante ella, la carga total (incluida la propia aplicación) tuvo mediana del 53 %, percentil 90 del 76 % y máximo del 100 %; no se puede descartar actividad de otros procesos. No se vació la caché de disco. La primera compilación de esta noche no incluía los paquetes de los motores (se ejecutó solo una de las tareas previas) y se rehízo antes de medir.

T012 queda sin marcar: faltan las 7 muestras de búsqueda.

## Segunda medición (23-12-2026, tarde)

Base `c2585b9`, mismo equipo, límite de 4 núcleos y 20 ejecuciones. Se repitieron Secuencias, BPMN y Mermaid; DBML no se repitió.

| Indicador (objetivo) | Secuencias | BPMN | Mermaid |
|---|---|---|---|
| Arranque (≤ 3000 ms) | 808 | 802 | 806 |
| Apertura (≤ 5000 ms) | 704 | 756 | 1201 |
| Editor (≤ 100 ms) | 31 | 51 | 32 |
| Navegación (≥ 45 FPS) | 32 (no válida) | 32 (no válida) | 32 (no válida) |
| Búsqueda (≤ 1000 ms) | 53 | 244 | 171 |
| Exportación SVG (≤ 5000 ms) | 904 | 186 | 303 |
| Memoria (≤ 1024 MiB) | 480 | 981 | 442 |

- **Sin muestras ausentes.** Las 21 series tienen sus 20 ejecuciones. La búsqueda, que perdió 7 muestras en la primera medición, respondió siempre tras la corrección del Intro.
- **Editor en secuencias.** 31 ms: los 122 ms de la primera medición no se reprodujeron. No se cambió código por ello.
- **Navegación no válida.** El equipo se usaba por Escritorio remoto, cuyo adaptador de pantalla informaba 32 Hz; las muestras quedan entre 31,8 y 32,0 FPS en los tres escenarios. El valor vigente es el de la primera medición (57 FPS). Las series se conservan con `cumple: false`.
- **Memoria en BPMN.** Cumple con un margen del 4 %.

**Límites.** La carga total durante la medida tuvo mediana del 13 %, percentil 90 del 40 % y máximo del 46 %. La sesión era remota durante toda la medida, lo que puede afectar también a los demás tiempos de interfaz. No se vació la caché de disco.

T012 queda marcada por decisión del promotor: no falta ninguna muestra, contando DBML de la primera medición. Con datos válidos no queda ningún incumplimiento sin repetir con éxito.

## Prueba de accesibilidad intermitente (23-12-2026)

`tests/accesibilidad/automatica.spec.ts`, «Explorador con las vistas guardadas de un modelo», tema claro: falló en `wails3 task verify` por contraste (4,40–4,45 frente a 4,5) y 1 de 20 veces al repetirla. Los colores variaban entre fallos: axe analizaba el diálogo durante el fundido de entrada. Defecto de la prueba. `revisar` espera ahora a que terminen las animaciones finitas, sin cambiar reglas ni umbrales: 60 de 60 pasadas y 18 de 18 en la suite.

## Memoria en BPMN (23-12-2026, noche)

**Causa.** Del total, el renderizador de WebView2 ocupaba 460-740 MiB y solo unos 140 MiB tras forzar la recogida de basura. El resto (Go, GPU, navegador y Node) sumaba unos 290 MiB. `MotorGrafos` reconstruía los nodos sin `measured` y, con `onlyRenderVisibleElements`, `@xyflow` volvía a montar en el DOM todo el modelo para medirlo: hasta 175.000 nodos DOM sin recoger, con unos 8.700 tras la recogida. **Cambio:** los nodos que no cambian de tamaño conservan su medida (`features/lienzo/medidas.ts`).

| Fecha | Comando | Resultado |
|---|---|---|
| 23-12-2026 | `npx vitest run src/features/lienzo/medidas.test.ts` antes de crear `medidas.ts` | falla (módulo inexistente) |
| 23-12-2026 | `npx vitest run src/features/lienzo`, `npm run check`, `npx eslint src/features/lienzo` | 45 pruebas ok; 0 errores |
| 23-12-2026 | `wails3 task test:e2e` | 109 pasadas |
| 23-12-2026 | `node tests/rendimiento/medir.mjs --escenario=bpmn --ejecuciones=3 --capturas`, afinidad `0xFF`, base `3f5d1c6`, antes y después | Memoria: 810, 1147 y 809 MiB → 592, 438 y 598 MiB. Captura de la apertura sin diferencias visibles. |
| 23-12-2026 | El mismo arnés, `--escenario=dbml,mermaid --ejecuciones=1` | DBML 644 → 604 MiB; Mermaid 462 → 442 MiB |

**Límites.** Solo memoria: los tiempos no se midieron porque había otra actividad en el equipo. Son 3 ejecuciones, no las 20 de aceptación; no sustituyen a la segunda medición.

## RNF-072a (23-12-2026, rama `noche-migraciones`)

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 23-12-2026 | T022 (rojo) | `go test ./internal/performance`; `go test -run "TopeDe200\|InformaDelTamano" ./services` | FAIL | `m.Distribucion undefined`; con 201 tablas y al rechazar la distribución el modo seguía inactivo. |
| 23-12-2026 | T022 (verde) | Las mismas órdenes | ok | La prueba de T009 cambia su límite DBML de 1.000 a 200 tablas. |

**Abierto.** No está escrito si la disposición que BPMN y Mermaid calculan al dibujar cuenta como «distribución automática» a efectos del tope; hoy solo lo activan el dibujo de DBML y la orden de distribuir.

## T019 · Revisión de enlaces del inventario PAR (26-12-2026)

Rama `d28-cache`, base `741c600`, Windows 11 Pro 26300. **T019 sigue sin marcar**: el inventario no se puede cerrar. No se cambió ningún estado ni ninguna fila; no había enlaces rotos que corregir.

| Comprobación | Resultado |
|---|---|
| Estados de las 38 filas de [001](../001-infraestructura/spec.md#inventario-preliminar-de-referencia) | 38 «Contrastada», 0 «Verificada», 0 «Excluida», 0 «Propuesta». No hay ninguna «Verificada» cuya evidencia comprobar. |
| Enlaces relativos y anclas de `spec.md`, `paridad-v0.0.4.md` e `inventario-par-preliminar.md` | Todos resuelven, incluidas las 38 anclas `#par-NNN`. |
| Pruebas citadas en PAR-024 a PAR-028 | Existen. `playwright test proyectos/proyectos.spec proyectos/guardado.spec` (puerto 34511, server build): 12 de 12. `go test ./services -run SesionRestaura`: correcto. |
| Rutas de la referencia v0.0.4 citadas en `paridad-v0.0.4.md` | No comprobadas: el clon no está en el repositorio. |

Discrepancias (la evidencia citada no cubre toda la comprobación de la fila, o el documento no está al día):

- **PAR-025.** UI-TEST-011 mueve la carpeta de un proyecto, no un archivo suelto; comprueba el motivo «No encontrado», Relocalizar y Quitar, pero no reabre desde la lista un reciente que sigue disponible.
- **PAR-026.** La prueba activa el guardado automático con 5 s y espera el guardado (hasta 15 s); no acota el intervalo por abajo una vez activado. El conflicto lo cubre UI-TEST-008 con guardado manual y el automático desactivado: el conflicto de RF-005 durante el guardado automático no está en la evidencia citada.
- **PAR-028.** Las pruebas cubren pestañas, activa, selección y borrador tras recargar la página, y el reinicio en Go. «Ventanas» (RF-006) no se cubre: queda en el recorrido nativo (002 T027).
- **HALL-001.** `001/spec.md` e `intent.md` lo dan por abierto, aunque RF-001a (T043 y T044 de 001, marcadas) dejó todas las filas fuera de «Propuesta». Falta que el promotor lo declare resuelto o no.
- **Recuento.** 001 T043 habla de 31 filas; el inventario tiene 38 (PAR-032 a PAR-038 se añadieron en T044).

## Verificación del inventario PAR (26-12-2026)

Rama `d30-paridad`, código de la aplicación en `736f3f8` y pruebas hasta `e810bb8`; Windows 11 Pro 26300, server build y Edge. Decisión del promotor del 26-12-2026: marcar «Verificada» solo lo que la ejecución demuestre por completo. **T019 sigue sin marcar**: quedan 5 filas. T020 no se toca. HALL-001 quedó cerrado por el promotor el 26-12-2026, sin diferencias. PAR-009 y PAR-016 se verificaron después, en la rama `d31-funciones`, al implementar lo que faltaba.

| Comando | Resultado |
|---|---|
| `wails3 task build:server` y `playwright test` de `paridad`, `proyectos/proyectos`, `proyectos/guardado`, `vista-lienzo`, `editor`, `dbml`, `bpmn`, `seq`, `secuencias`, `intercambio` y `rendimiento` (puerto 34721) | 95 de 96. Falló una vez `vista-lienzo` «por encima del límite de carga por zonas»; aislada, 3 de 3 (intermitente). |
| `playwright test e2e.lienzo\.spec` | 10 de 10. |
| `playwright test -g "PAR-029" --repeat-each=3`, tras ajustar lo que captura | 3 de 3. |
| `go test ./internal/languages/... ./internal/rendering ./internal/interchange/... ./internal/export ./internal/documents` y `./services -run "SesionRestaura\|Autoguardado\|Exportar\|Importa"`, con PyMuPDF en un entorno temporal fuera del repositorio | Correcto. |
| `npx vitest run` de `editor`, `escena`, `lienzo`, `dbml` y `preferencias/ajustes` | 199 de 199. |

Las pruebas marcadas `test.fail` en `paridad.spec.ts` (PAR-020 en PostgreSQL y SQL Server) cuentan como superadas en Playwright porque documentan un fallo conocido. Al corregirlo, hay que convertirlas en pruebas normales.

**Límites.** Ninguna fila se probó sobre el paquete instalado ni en la ventana nativa. PAR-023 usa una escena sintética. PAR-022 comprueba el fondo configurado (transparente por omisión, RF-041), mientras la referencia usa el del tema.

### Filas verificadas (33)

| Fila | Pruebas que la demuestran |
|---|---|
| PAR-001 | e2e `paridad.spec.ts` «PAR-001» |
| PAR-002 | e2e `paridad.spec.ts` «PAR-002» |
| PAR-003 | e2e `paridad.spec.ts` «PAR-003 a PAR-006»; Go `TestEscenaDelModelo`, `TestOrdenDePasosYParticipantes` |
| PAR-004 | e2e `paridad.spec.ts` «PAR-003 a PAR-006»; Go `TestActivacionesReconstruidas`, `TestEscenaDelModelo` |
| PAR-005 | e2e `paridad.spec.ts` «PAR-003 a PAR-006»; Go `TestEscenaDelModelo`, `TestNotaYFragmento` |
| PAR-006 | e2e `paridad.spec.ts` «PAR-003 a PAR-006»; Go `TestEscenaDistingueAltYLoop`; Vitest `secuencia.test.ts` |
| PAR-007 | e2e `paridad.spec.ts` «PAR-007 y PAR-008»; Go `TestAnalizarPedido` |
| PAR-008 | e2e `paridad.spec.ts` «PAR-007 y PAR-008»; Go `TestSemanticaDeReferencia`; `bpmn.spec.ts` UI-TEST-045 |
| PAR-009 | e2e `paridad.spec.ts` «PAR-009» (dos pruebas); Vitest `resaltado.test.ts` |
| PAR-010 | e2e `editor.spec.ts` UI-TEST-014 (claro y oscuro) |
| PAR-011 | Go `TestVigencia*` (`internal/rendering`); Vitest `escena.test.ts` |
| PAR-012 | e2e `vista-lienzo.spec.ts` UI-TEST-098 |
| PAR-013 | e2e `paridad.spec.ts` «PAR-013» |
| PAR-014 | e2e `vista-lienzo.spec.ts` UI-TEST-096 a 098 |
| PAR-015 | e2e `lienzo.spec.ts` UI-TEST-034 |
| PAR-016 | e2e `paridad.spec.ts` «PAR-016» (grafo y secuencia); teclado en `lienzo.spec.ts` UI-TEST-033 |
| PAR-017 | e2e `paridad.spec.ts` «PAR-017» (clic); `lienzo.spec.ts` UI-TEST-033 (teclado) |
| PAR-018 | e2e `paridad.spec.ts` «PAR-018» |
| PAR-019 | e2e `paridad.spec.ts` «PAR-019»; Go `TestAnalizarSQLConDBMLCore` |
| PAR-021 | e2e `paridad.spec.ts` «PAR-021»; Go `TestCompararSVGConNavegador` |
| PAR-022 | e2e `paridad.spec.ts` «PAR-022» y `intercambio.spec.ts` UI-TEST-053; Go `TestPNGAlfaYProporciones` |
| PAR-023 | Go `TestPDFMosaicoConservaLasEtiquetas`, `TestPDFIndividualMosaicoConMarcas` (con PyMuPDF); e2e `intercambio.spec.ts` UI-TEST-055 |
| PAR-024 | e2e `proyectos.spec.ts` «PAR-024» |
| PAR-025 | e2e `proyectos.spec.ts` «PAR-025» y UI-TEST-011 |
| PAR-026 | e2e `guardado.spec.ts` «PAR-026» (tres pruebas); Go `autoguardado_test.go` y planificador de `internal/documents` |
| PAR-027 | e2e `proyectos.spec.ts` «PAR-027» y UI-TEST-007 |
| PAR-032 | Go `TestOptYParEnLasTresSintaxis`; e2e `paridad.spec.ts` «PAR-003 a PAR-006 y PAR-032» |
| PAR-033 | e2e `paridad.spec.ts` «PAR-033 a PAR-035» |
| PAR-034 | e2e `paridad.spec.ts` «PAR-033 a PAR-035» |
| PAR-035 | e2e `paridad.spec.ts` «PAR-033 a PAR-035» |
| PAR-036 | e2e `rendimiento.spec.ts` UI-TEST-052 |
| PAR-037 | e2e `editor.spec.ts` «PAR-037»; Vitest `dbml-edicion.test.ts` |
| PAR-038 | e2e `editor.spec.ts` «PAR-038»; Vitest `dbml-edicion.test.ts` |

### Filas que siguen «Contrastada» (5)

| Fila | Motivo |
|---|---|
| PAR-020 | Defecto: desde la interfaz fallan PostgreSQL (el predeterminado) y SQL Server; el diálogo envía `postgresql` y `sqlserver` y Go admite `postgres` y `mssql`. SQLite, MySQL y MariaDB pasan. |
| PAR-028 | Manual y nativa: «ventanas» (RF-006). Pestañas, activa y selección pasan en la server build (UI-TEST-013). |
| PAR-029 | Defecto: al alternar el tema la fuente no cambia, pero en oscuro los rótulos de fragmento de las secuencias (`alt`, `loop`, `opt`, `par`) no se leen. |
| PAR-030 | Manual y nativa: abrir y editar con la red del equipo desconectada. La server build se sirve por red local y no lo demuestra. |
| PAR-031 | Manual: monitor de red sobre el paquete instalado (017 T018). |

## Reparación de PAR-020 y PAR-029 (26-12-2026)

Rama `d30-integracion`, base `5cb38db`; Windows 11 Pro 26300, server build y Edge. Flujo `assess → fix → test` a mano (la extensión `bug` no está instalada). Con estas dos filas quedan **33 «Verificada» y 5 «Contrastada»** (PAR-009, PAR-016, PAR-028, PAR-030 y PAR-031). **T019 sigue sin marcar.**

| Fila | Diagnóstico | Corrección |
|---|---|---|
| PAR-020 | `Exportar.svelte` enviaba `postgresql` y `sqlserver`; Go (011, DDL, CLI, migraciones y motor JS) usa `postgres` y `mssql`. Ese valor no se guarda en ningún sitio. El motor de una conexión sigue siendo `sqlserver` (013) y no cambia. | El diálogo envía `postgres` y `mssql` y muestra el nombre del producto. |
| PAR-029 | El canvas de secuencias leía los tokens al dibujar y no se redibujaba al cambiar de tema: los rótulos sin relleno conservaban la tinta clara (contraste 1,1:1). | `MotorSecuencias.svelte` redibuja cuando cambian los atributos de la raíz. Las exportaciones usan su propio tema (`internal/export`) y no se tocan. |

| Comando (puerto 34731) | Resultado |
|---|---|
| Rojo: `playwright test paridad.spec.ts -g "PAR-020\|PAR-029"` con las pruebas ya convertidas y el código anterior | 3 fallos: `postgres`, `mssql` y contraste en oscuro. |
| Verde: `playwright test` de `paridad`, `intercambio`, `vista-lienzo`, `secuencias` y `lienzo` | 56 de 56. |
| `npx vitest run src/features/exportacion src/features/lienzo`; `svelte-check`; `eslint` de esas carpetas | 91 de 91; sin errores ni avisos; correcto. |

**Límites.** Sin prueba en ventana nativa ni sobre el paquete. El SQL de PostgreSQL y SQL Server se comprueba por sus claves, sin ejecutarlo en un servidor.

**Intermitencia de `vista-lienzo` «por encima del límite de carga por zonas».** No se reprodujo la diferencia de escala tras «Ajustar». En 40 ejecuciones sueltas pasaron 39 y 1 falló al cerrar pestañas en la limpieza. En una tanda de 40 con trazas fallaron 16 al cerrar pestañas o al abrir (en cascada, con el equipo al 100 % de CPU por otros procesos), ninguno en la comparación de la escala. Otra tanda anterior de 40 tuvo 2 fallos cuyo detalle no se conservó. No se cambió nada.

**Recuento tras integrar (26-12-2026).** 35 «Verificada» y 3 «Contrastada» (PAR-028, PAR-030 y PAR-031, pendientes de prueba manual o nativa). No queda ningún `test.fail` en `paridad.spec.ts`. Sustituye a los recuentos parciales anteriores.
