# Investigación · 003 Núcleo y motores de renderizado

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), ADR-001 y ADR-006, HALL-003 de [Historias](../../Historias.md), RNF-071 y [versiones](../../docs/versiones.md).

## R-001 · Forma física del contrato (RF-099 a RF-101)

- **Decisión.** Tipos Go en `internal/diagrams`, sin dependencias de Wails ni de motores: `SolicitudEscena`, `Escena`, `Elemento`, `Relacion`, `Diagnostico` y `ResultadoEscena`. Los motores implementan una interfaz pequeña del consumidor, `Motor.Renderizar(ctx, SolicitudEscena) (ResultadoEscena, error)`, y declaran sus capacidades: lenguajes, si dan rangos de fuente y su versión.
- **Serialización.** JSON canónico para comparar escritorio y CLI (RF-103):
  - claves en orden fijo;
  - números con un máximo de 3 decimales y sin `-0`;
  - elementos ordenados por identificador;
  - sin campos vacíos.

  El codificador vive en `internal/diagrams/canonico` y una prueba de ida y vuelta lo protege.
- **Alternativa descartada.** Protocol Buffers: añade una dependencia y una generación de código para un contrato interno que ya tiene tipos Go y bindings generados.

## R-002 · Identificadores estables (RF-100)

- **Decisión.** Cada lenguaje deriva el identificador de su identidad estructural, nunca de la geometría ni de la etiqueta:
  - DBML: esquema y nombre de la tabla;
  - secuencias: alias del participante;
  - BPMN: atributo `id`;
  - Mermaid: identificador del nodo.

  Un elemento anónimo usa la ruta del padre y su ordinal entre hermanos del mismo tipo. El identificador es una cadena con prefijo de tipo, por ejemplo `tabla:ventas.pedidos`. Cambiar una etiqueta lo conserva; renombrar la identidad lo cambia, y 010 lo trata como renombrado.

## R-003 · Planificador de escenas y vigencia (RF-102)

- **Decisión.** Un planificador por documento en `internal/rendering`:
  - una sola operación activa por documento y vista;
  - una solicitud nueva cancela la anterior por `context`;
  - el resultado se aplica solo si su revisión coincide con la vigente que publica 002 (`documento:revision`);
  - los resultados tardíos, duplicados o de otra revisión se descartan y registran por código;
  - sin interpretación válida, se conserva la última escena válida con estado `obsoleta`.

  La aceptación devuelve el identificador de operación y la finalización llega como resultado consultable. El evento solo avisa.
- **Limpieza.** Cancelar libera el contexto del motor, cierra temporales con `defer` y termina con estado `cancelada` (UI-EST-009).

## R-004 · Motor híbrido y piloto HALL-003

- **Hallazgo.** Mermaid (009), @dbml/core (006) y bpmn-moddle (008) son JavaScript. github.com/fastschema/qjs v0.0.6 está aprobado como piloto para ejecutarlos en Go con QuickJS, y Node.js empaquetado es la alternativa.
- **Decisión.** El piloto es la condición de salida de 003. Mide con el corpus de cada lenguaje y con 1.000 tablas y 3.000 relaciones:
  - fidelidad frente a la biblioteca de referencia;
  - duración y memoria;
  - texto accesible en SVG;
  - exportación parcial con errores.

  Ejecución sin red, sin sesión gráfica y sin Node instalado. Mientras no haya resultado, las aristas de 003 hacia 004–009 no se acotan (especificación).
- **Aislamiento.** El motor JS no tiene acceso a red, archivos ni al puente nativo. Se le pasa solo la fuente y se limitan memoria y tiempo por operación.

## R-005 · Presupuesto de escala (RF-104)

- **Propuesta. Pendiente del promotor (D-003-1).** Partir de RNF-071 en el equipo de referencia (cuatro núcleos, 16 GB y SSD). Con 1.000 tablas, 10.000 columnas y 3.000 relaciones:
  - escena producida en 2 s o menos en el percentil 95 de 20 ejecuciones;
  - 300 MB de memoria del motor como máximo;
  - por encima de 25.000 elementos o 16 MiB de fuente, diagnóstico `REN-TOPE-SUPERADO` sin escena truncada (VAL-003).

  Las cifras se confirman o corrigen con la medición del piloto antes de cerrar 003.

## R-006 · Diagnósticos sin texto libre (RF-101)

- **Decisión.** `Diagnostico{codigo, gravedad, clase, rango?, parametros, documentoId}`. Las gravedades son `error`, `advertencia`, `recomendacion` e `informacion`, y la clase es `sintaxis` o `semantica`. Los textos viven en el catálogo i18n de 001 (`frontend/src/shared/i18n/diagnosticos/`). Una prueba comprueba que cada código emitido por un motor tiene texto en los cuatro idiomas.

## R-007 · Equivalencia sin pantalla (RF-103)

- **Decisión.** El escritorio y la CLI llaman al mismo caso de uso `ProducirEscena` de `internal/rendering`. La prueba compara la serialización canónica de un corpus por lenguaje generado desde la *server build* y desde un binario de prueba sin Wails. En Windows, una sesión sin escritorio se simula con un proceso sin consola ni ventana y se registra como límite.

## R-008 · Informe del piloto HALL-003

T003, 19-12-2026. Arnés en `tests/piloto-motor-js/` (T002), ejecutado con `node informe.mjs`, equivalente a la tarea `piloto:motor-js` de entonces. Base: rama `003-renderizado` sobre 6747116, sin confirmar. Sistema: Windows 11 Pro 26300, Go 1.27.5 y Node.js 24.22.2. Datos en bruto en `tests/piloto-motor-js/resultados/informe.json`. El piloto se retiró con T017 (20-12-2026); el arnés, su README y los datos en bruto se conservan en el historial en el commit 5dedb95 (`git show 5dedb95:tests/piloto-motor-js/README.md`).

- **Método.** Se usan los mismos paquetes IIFE con @dbml/core 13.1.1, bpmn-moddle 10.4.0 y mermaid 13.0.0, empaquetados con el rolldown de `frontend/`. Se ejecutan en dos motores:
  - QuickJS: `fastschema/qjs` v0.0.6 sobre wazero, con una carpeta vacía como sistema de archivos.
  - Node.js 24: un contexto `vm` nuevo, sin DOM y sin módulos de Node.

  Ningún motor tiene red. Cada caso corre en su propio proceso y repite el análisis 5 veces. Se mide la carga del paquete, la primera ejecución, la mediana y el pico del conjunto de trabajo del proceso. La fidelidad es la igualdad exacta de la salida JSON entre los dos motores.
- **Corpus.** `tests/corpus` (T001) más un caso de escala por lenguaje:
  - DBML: 1.000 tablas, 10.000 columnas y 3.000 relaciones;
  - Mermaid y BPMN: 1.000 nodos.

| Lenguaje | Caso | Fiel | Node: carga / 1.ª / mediana · pico | QuickJS: carga / 1.ª / mediana · pico | Etiquetas |
|---|---|---|---|---|---|
| DBML | tienda | no | 498 / 31 / 9 ms · 338 MB | pánico de wasm al inicializar el paquete | 16 |
| DBML | escala | no | 535 / 2.709 / 2.514 ms · 951 MB | pánico de wasm al inicializar el paquete | 11.000 |
| BPMN | pedido | sí | 3 / 9 / 3 ms · 63 MB | 407 / 24 / 27 ms · 77 MB | 10 |
| BPMN | escala | sí | 3 / 76 / 66 ms · 109 MB | 408 / 704 / 704 ms · 80 MB | 1.000 |
| Mermaid | flujo | no | 78 / 34 / 3 ms · 83 MB | pánico de wasm al inicializar el paquete | 9 |
| Mermaid | secuencia | no | 83 / 20 / 2 ms · 83 MB | pánico de wasm al inicializar el paquete | 18 |
| Mermaid | escala | no | 90 / 133 / 63 ms · 171 MB | pánico de wasm al inicializar el paquete | 1.000 |

### Hallazgos

1. **QuickJS no ejecuta dos de los tres lenguajes.** Inicializar los paquetes de @dbml/core y de mermaid produce un `wasm error: out of bounds memory access` dentro de `QJS_Eval`.
   - Es un pánico de Go, no un error de JavaScript; después, el runtime tampoco se puede liberar (`QJS_Free` falla).
   - El análisis sintáctico del paquete sí termina (1,2 s para Mermaid); el fallo llega al ejecutar.
   - Cada dependencia de @dbml/core, cargada por separado, funciona.
   - No se reproduce con ninguna construcción suelta probada en `sonda/`: unas cuarenta, entre clases con miembros privados, bloques estáticos, generadores asíncronos, expresiones regulares Unicode y asignaciones de 512 MB.
   - No se ha localizado la construcción exacta.
2. **Donde funciona, QuickJS es más lento.** En BPMN la salida es idéntica a la de Node. La escala tarda 704 ms frente a 66 ms, unas 10 veces más, y cargar el paquete cuesta unos 400 ms.
3. **Compatibilidad de QuickJS.** Faltan `Intl`, `structuredClone`, `TextEncoder` y `Atomics`. El indicador `v` de las expresiones regulares no se admite. Un NUL literal dentro de una plantilla de texto corta el código, porque qjs lo recibe como cadena C; el empaquetado lo escapa como `\\u0000`.
4. **Mermaid 13 dibuja sin DOM.** En Node, `render(id, texto)` devuelve SVG sin navegador: 6,8 KB el flujo y 590 KB la escala. El SVG lleva `role="img"` y `aria-roledescription`, y las etiquetas van como texto; no lleva `<title>` ni `<desc>` si la fuente no declara `accTitle` ni `accDescr`. `prepare(texto).parse.model` da un modelo serializable con diagnósticos y rangos, útil para la escena de 009. La API `mermaidAPI` de la versión 12 ya no existe.
5. **Escala de DBML.** Con @dbml/core, analizar las 1.000 tablas tarda 2,5 s de mediana y alcanza 951 MB de pico, incluso en Node. Supera la propuesta de D-003-1 (p95 de 2 s y 300 MB) solo con el análisis, antes de producir la escena. La medición usa 5 repeticiones, no el p95 de 20.
6. **Sin red ni archivos.** Ninguna ejecución necesitó red. QuickJS corrió con un sistema de archivos vacío. Node se ejecutó en `vm` sin `require` ni `process`; en producción, esto exigiría aislar el proceso.

### Recomendación para D-003-2 (la decide el promotor en T004)

- **Recomendado: Node.js empaquetado como proceso auxiliar**, la alternativa del plan. Es el único motor que ejecuta los tres lenguajes, con fidelidad de referencia y mejor rendimiento.
  - Un proceso aparte permite cancelar matándolo, limitar la memoria y aislar fallos, lo que encaja con RF-102.
  - Coste: el tamaño del paquete y una licencia más que revisar en 016.
  - El escritorio y la CLI usarían el mismo auxiliar (RF-103).
- **Alternativa A: QuickJS solo para BPMN y Node.js para el resto.** Dos motores que mantener, para ahorrar solo en el lenguaje más ligero. No se recomienda.
- **Alternativa B: investigar el fallo de qjs o probar otra versión.** No hay otra versión aprobada y el plazo es incierto.
- **Consecuencia para D-003-1.** El presupuesto de 2 s y 300 MB con 1.000 tablas no se cumple con @dbml/core en ningún motor. Opciones:
  - revisar las cifras, por ejemplo p95 de 4 s y 1 GB, tras medir el p95 de 20 ejecuciones;
  - o que 006 produzca la escena DBML con un analizador Go (`docs/versiones.md` ya habla de «modelo semántico Go» en 006) y use @dbml/core solo como referencia.

## R-009 · Distribución a escala y Mermaid determinista (T019)

19-12-2026, el mismo sistema que R-008. Se usan @dagrejs/dagre 3.1.1 y elkjs 0.12.2, las versiones de `docs/versiones.md` para 005, instaladas solo en el piloto. El grafo tiene 1.000 nodos de 180 × 228 y 3.000 aristas distintas, la forma de la escala de D-003-1; la fórmula de la escala DBML repetía cada par tres veces y se corrigió para este grafo. Las cifras de pico son del conjunto de trabajo del proceso.

| Caso | Motor | Ejecuciones | Primera / mediana | Pico | Resultado |
|---|---|---|---|---|---|
| dagre, 1.000 nodos y 3.000 aristas | Node | 1 | 224 s | 6.995 MB | 1.000 nodos colocados, 603.420 puntos de arista, lienzo de 166.060 × 126.136 |
| elkjs layered, el mismo grafo | Node | 5 | 16,2 s / 15,8 s | 1.432 MB | 1.000 nodos colocados, 13.772 puntos, lienzo de 30.414 × 116.288 |
| elkjs layered, el mismo grafo | QuickJS | 1 | — | — | pánico al cargar el paquete (`TypeError: cannot read property stack of null`) |
| Mermaid flujo, determinista | Node | 5 | 38 ms / 4 ms | 83 MB | SVG de 7,0 KB, idéntico en dos dibujos |
| Mermaid secuencia, determinista | Node | 5 | 24 ms / 3 ms | 83 MB | SVG de 8,8 KB, idéntico en dos dibujos |
| Mermaid escala (1.000 nodos), determinista | Node | 5 | 198 ms / 95 ms | 183 MB | SVG de 592 KB, idéntico en dos dibujos |

- **Mermaid.** Se usó `createMermaid()` con `initialize({ deterministic: true, fontFamily: "verdana, sans-serif", fontTables: [verdana] })`, con la tabla `mermaid/fonts/verdana.json` del propio paquete. Dibuja SVG sin DOM y dos dibujos seguidos producen el mismo texto, lo que sirve a RF-103. El texto accesible es como en R-008: `role` y `aria-roledescription`, sin `<title>` ni `<desc>` salvo con `accTitle` o `accDescr`. Cumple holgadamente cualquier presupuesto razonable. En QuickJS no carga (R-008).
- **Distribución.** Ninguna biblioteca cumple D-003-1 (p95 de 2 s y 300 MB) con 1.000 tablas y 3.000 relaciones, ni siquiera en Node:
  - dagre está dos órdenes de magnitud por encima, y además genera más de 600.000 puntos de arista;
  - elkjs está unas 8 veces por encima en tiempo y casi 5 en memoria.
- **Consecuencia, según la propia T019.** El motor no cumple a esa escala, así que hay que revisar 005 y 009 antes de implementarlas. Opciones para el promotor:
  1. fijar para la distribución automática un tope menor, por ejemplo hasta 200 tablas, y usar por encima el modo de rendimiento de 017 (cuadrícula o posiciones guardadas);
  2. distribuir en Go con un algoritmo por capas propio y elkjs como referencia;
  3. revisar D-003-1 para la distribución inicial y exigir el presupuesto solo para la redistribución incremental.

  No se decide aquí.
- **Licencia.** elkjs se publica como `EPL-2.0 OR GPL-3.0-or-later`; revisarlo en 016. dagre es MIT.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-003-1 | Presupuesto y topes de escala | p95 de 2 s y 300 MB con 1.000 tablas; tope de 25.000 elementos o 16 MiB, a confirmar con el piloto |
| D-003-2 | Motor JS tras el piloto | Decidir con los datos de HALL-003: QuickJS si cumple fidelidad y presupuesto; si no, Node.js empaquetado |

## Decisiones del promotor (19-12-2026, en el chat)

- **D-003-2 (T004).** Node.js empaquetado como proceso auxiliar, la opción recomendada en R-008. Desbloquea T011, T015, T016 y T017. La versión que se empaqueta es Node 24.24.0 (LTS «Krypton»), fijada por delegación el 19-12-2026 y anotada en `docs/versiones.md`; en desarrollo se usa Node 24.22.2, la medida.
- **D-003-1.**
  - La distribución automática tiene un tope (propuesta: 200 tablas, a fijar en la revisión de 005).
  - Por encima del tope se usa el modo de rendimiento de 017, con aviso.
  - El presupuesto de 2 s y 300 MB se mantiene para lo demás.
  - La propagación a 005, 006, 009 y 017 queda pendiente; se hará con el flujo de Spec Kit.
- **Arnés de interfaz aislada.** Una segunda entrada de Vite solo para pruebas, que no entra en el binario, con puertos falsos programables y un proyecto de Playwright propio. Sirve a UI-TEST-020 a 023 y a las funcionalidades siguientes.
- **Tope de distribución (D-003-1), 19-12-2026.** Provisionalmente, 200 tablas o nodos. T015 lo mide; si a 200 no se cumplen 2 s y 300 MB, se baja al mayor valor medido que cumpla y se comunica al promotor.
- **elkjs.** Se usa bajo EPL-2.0 (la licencia es EPL-2.0 OR GPL-3.0-or-later). Se añadirá su aviso a `NOTICE` y la indicación de dónde obtener su código fuente cuando entre en 005, y se volverá a revisar en 016.
