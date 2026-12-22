# Investigación · 005 Lienzo y distribución inteligente

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-010 y UI-DEC-011), planes aprobados de [002](../002-proyectos/plan.md) y [003](../003-renderizado/plan.md), y [versiones](../../docs/versiones.md).

## R-001 · Dónde se calcula la distribución

- **Problema.** @dagrejs/dagre 3.1.1 y elkjs 0.12.2 están aprobados y son JavaScript. La CLI necesita las mismas posiciones sin ventana (RF-103).
- **Decisión propuesta. Pendiente del promotor (D-005-1).** Ejecutar dagre y elkjs en el anfitrión JavaScript de 003 (D-003-2), invocado desde `internal/layout` en Go. El escritorio y la CLI obtienen la misma geometría y el frontend solo dibuja.
- **Alternativa.** Calcular en el frontend: más simple, pero la CLI no tendría la distribución y se rompería la equivalencia.

## R-002 · Modos de distribución (RF-107)

- **Automática.** elkjs por capas, o dagre en diagramas pequeños, sin posiciones previas.
- **Inteligente.** elkjs en modo interactivo con las posiciones previas como restricción y los elementos fijados como fijos. Después, un paso propio en Go reduce el desplazamiento medio cuando no aumenta los cruces. CA-107 se mide comparando el desplazamiento medio con el de la automática sobre la misma escena.
- **Selección.** Se distribuyen solo los elementos seleccionados y las coordenadas de los demás no cambian.
- **Reorganización completa.** Crea antes una versión (RF-010) y se aplica como un único grupo de deshacer (UI-DEC-011).

## R-003 · Motor de dibujo

- **Decisión propuesta. Pendiente del promotor (D-005-2).** @xyflow/svelte 2.1.0 para los diagramas de nodos y relaciones (DBML, BPMN y familias de grafo) y konva 10.14.0 para las escenas propias (secuencias). Antes de fijarlo, un piloto mide los dos motores con 1.000 tablas y 3.000 relaciones: el objetivo es 45 FPS o más en navegación y zoom, con niveles de detalle (RF-054). Si @xyflow no llega, konva dibuja también los grafos.

## R-004 · Resolución de estilos (RF-043, RF-044)

- **Decisión.** Función pura en Go (`internal/styles`) que resuelve cada propiedad con este orden:
  1. ajuste manual de la vista;
  2. ajuste manual del modelo;
  3. regla condicional, en su orden;
  4. estilo reutilizable;
  5. valor del tipo;
  6. tema.

  Devuelve el valor y su origen, que el inspector muestra (UI-DEC-010). Los colores se eligen entre los tokens de categoría o se validan contra 3:1 sobre el lienzo de ambos temas. Los estilos nunca se escriben en la fuente: van al complemento de 002 o al proyecto.

## R-005 · Cambios visuales y deshacer

- **Decisión.** Las posiciones, tamaños, fijados y estilos son cambios del complemento visual. Viajan por `ComplementoService.AplicarCambiosVisuales` con su propia revisión visual y se registran en el mismo historial de 002, con `origen = lienzo`. Así un deshacer revierte código y lienzo en orden cronológico (RF-011).

## R-006 · Paneles y ventanas (RF-017)

- **Decisión.** Gestor de distribución en el frontend con árbol de divisiones. Las pestañas se mueven entre ventanas con las varias ventanas de Wails v3, y la distribución se guarda en la sesión de 002. Todas las acciones tienen orden en el menú Ver y en la paleta, sin arrastrar (UI-DEC-003 y ui-spec).

## R-007 · Vista estructurada (RF-105)

- **Decisión.** Árbol accesible generado desde la escena vigente (elementos y relaciones con extremos y cardinalidad), con la selección sincronizada con el lienzo y el código por identificador de elemento y rango.

## R-008 · Informe del piloto HALL-005 (T002)

Banco: [`tests/rendimiento/fps/`](../../tests/rendimiento/fps/README.md) (movido desde `tests/piloto-dibujo/` en T016). 1.000 tablas de 4 campos en cuadrícula (sin distribución automática) y 3.000 relaciones bezier. Medición con Playwright y `requestAnimationFrame` sobre Microsoft Edge 156.0.4314.56 (el motor de WebView2; el runtime de WebView2 instalado es el 155.0.4283.45). **Con ventana (headed)**, 1280x800, factor de escala 1, pantalla a 60 Hz (el ocio da 59,9 FPS: ese es el techo). Equipo: AMD Ryzen 7 5700X, 16 hilos, 48 GB, Windows 11 (10.0.26300). Cada escenario mide 5 s tras 1 s de calentamiento. Dos ejecuciones completas coinciden en orden de magnitud (la segunda es la que se recoge). No se midió en una ventana de Wails: es Edge con Playwright, no la aplicación nativa.

FPS medios (entre paréntesis, el peor segundo):

| Variante | Desplazamiento, escena completa visible (zoom 0,126) | Zoom 0,126→0,5 | Desplazamiento a zoom 1 (≈20 tablas) | Zoom 0,3→1,5 |
|---|---|---|---|---|
| @xyflow, todo en el DOM (por omisión) | 18,6 (17,6) | 29,6 (15,5) | 59,9 (59,9) | 52,7 (44,7) |
| @xyflow, `onlyRenderVisibleElements` | 13,9 (12,6) | 17,7 (2,2) | 57,9 (55,5) | 40,6 (16,3) |
| @xyflow, relaciones rectas | 16,9 (15,8) | 35,8 (16,5) | 59,7 (58,9) | 55,5 (44,7) |
| konva, capa con eventos | 6,8 (6,1) | 6,9 (6,3) | 8,0 (7,1) | 7,2 (6,4) |
| konva, sin eventos | 8,4 (7,4) | 9,3 (7,1) | 9,4 (7,6) | 8,5 (7,2) |
| konva, sin eventos y con recorte a la ventana | 13,6 (12,6) | 24,1 (9,3) | 59,9 (59,9) | 45,0 (29,5) |

Lectura:
- **Ninguna de las dos bibliotecas alcanza 45 FPS** con la escena completa de 1.000 tablas y 3.000 relaciones a la vista (18,6 y 29,6 en @xyflow; 6,8 a 9,3 en konva sin cambios). Con zoom cercano (unas 20 tablas visibles) @xyflow llega a 59,9 y 52,7.
- Con la configuración por omisión konva dibuja las 10.000 formas en cada fotograma, sin recorte: 7 a 9 FPS en todos los escenarios. Con un recorte propio a la ventana (el banco oculta lo que no se ve) llega a 59,9 con zoom 1, pero no con la escena completa (13,6 y 24,1).
- `onlyRenderVisibleElements` empeora a escena completa (13,9 y 17,7): el cálculo de visibilidad por fotograma cuesta más que lo que ahorra cuando casi todo es visible.
- El caso peor, toda la escena visible, es donde RF-054 pide niveles de detalle. Este banco no los incluye, así que no mide si con ellos se alcanzarían los 45 FPS.
- Límites: una sola máquina y un solo monitor a 60 Hz; escenas de 4 campos por tabla, no de 10; relaciones sin etiquetas ni terminaciones; sin selección, minimapa ni cuadrícula; Edge con Playwright en vez de la ventana nativa de Wails.

**Resultado para T003.** Con la regla de delegación (45 FPS o más para confirmar), D-005-2 **no queda confirmada**: queda abierta y bloqueada para el promotor. No se elige alternativa.

## R-009 · FPS con niveles de detalle

Segunda medición del banco HALL-005 (`tests/rendimiento/fps`, antes `tests/piloto-dibujo`), para que el promotor decida T003 con la regla de D-005-2 (**≥ 45 FPS**). No elige alternativa.

**Qué cambia respecto a R-008.** Se añaden variantes con los niveles de detalle por zoom de RF-054 (006) y RNF-072 (017). Por debajo de zoom 0,4 cada tabla se dibuja esquemática (cabecera con nombre, sin campos) y las relaciones son líneas rectas sin marcadores ni animación; por encima, el dibujo de R-008. Variantes nuevas: `xyflow-detalle` (nodos con contenido condicional a `useViewport().current.zoom` mediante un booleano derivado, y aristas de tipo `straight` bajo el umbral), `xyflow-detalle-visibles` (lo anterior con `onlyRenderVisibleElements`), `konva-detalle` (sin eventos, campos ocultos y relaciones rectas bajo el umbral, sin recorte) y `konva-detalle-recorte` (lo anterior con recorte propio). En konva se mantuvieron `listening: false` y `perfectDrawEnabled(false)` (recomendados por la documentación); no se probó `cache()`.

**Condiciones.** Edge 156 con ventana (Playwright, `channel: "msedge"`), 1280x800, escala 1, 60 Hz, 1 s de calentamiento y 5 s medidos, 1.000 tablas y 3.000 relaciones. Tres ejecuciones completas (`resultados/fps-detalle-1..3.json`, resumen en `resultados/agregado.txt`, calculado con `agregar.mjs`). La tabla muestra la mediana de las tres y, entre paréntesis, el peor caso. «✔» = mediana y peor caso ≥ 45.

| Variante | Desplazar, escena completa (zoom 0,126) | Zoom 0,126 → 0,5 | Desplazar a zoom 1 | Zoom 0,3 → 1,5 |
|---|---|---|---|---|
| xyflow-todo (R-008) | 17,6 (17,6) | 35,2 (33,5) | 59,9 (59,7) ✔ | 55,9 (49,7) ✔ |
| xyflow-visibles | 11,2 (9,8) | 17,9 (16,7) | 58,9 (57,9) ✔ | 41,4 (37,2) |
| xyflow-recto | 16,7 (15,5) | 29,9 (28,3) | 57,5 (56,1) ✔ | 51,4 (44,8) |
| **xyflow-detalle** | 23,8 (20,5) | 16,0 (12,9) | 48,7 (39,4) | 30,3 (21,2) |
| **xyflow-detalle-visibles** | 19,1 (12,0) | 16,1 (15,5) | 58,3 (57,7) ✔ | 36,0 (34,0) |
| konva-eventos | 6,6 (6,3) | 6,7 (6,5) | 9,9 (8,3) | 8,3 (7,9) |
| konva-sin-eventos | 7,7 (7,5) | 7,8 (7,7) | 9,8 (9,1) | 8,2 (8,0) |
| konva-recorte (R-008) | 9,0 (8,5) | 22,9 (18,3) | 59,9 (59,9) ✔ | 44,4 (41,6) |
| **konva-detalle** | 16,7 (16,5) | 14,0 (13,0) | 10,3 (9,2) | 9,9 (9,0) |
| **konva-detalle-recorte** | 20,0 (17,3) | 23,9 (21,0) | 59,9 (59,7) ✔ | 34,8 (31,0) |

**Carga de la máquina durante la medida (no fue una máquina libre).** Se muestreó la CPU del sistema (`os.cpus()`) durante cada medida de 5 s. Mediana 90,2 %, mínimo 31,8 %, máximo 100 %; los máximos de cada ejecución llegaron a 100 %. Por variante la mediana fue de 84 % a 97 %. Procesos visibles al inicio de cada ejecución (`tasklist`): unos 71–77 `node`, 50 `chrome`, 20–30 `msedge`, 6 `cargo`, 6–8 `rustc` y 3–8 `link`; en la ejecución 2 también un `go`. Es decir, otras copias compilaban y probaban a la vez. Las cifras absolutas son por tanto un límite inferior pesimista y la dispersión entre ejecuciones es grande (p. ej. `xyflow-detalle` en desplazamiento: 23,8 / 43,0 / 20,5).

**Resultado.**

- Ninguna variante alcanza 45 FPS con la escena completa visible (desplazamiento ni zoom desde 0,126). La mejor mediana es 35,2 (`xyflow-todo`, zoom).
- Con zoom cercano (desplazar a zoom 1) alcanzan ≥ 45 con mediana y peor caso: `xyflow-todo`, `xyflow-visibles`, `xyflow-recto`, `xyflow-detalle-visibles`, `konva-recorte` y `konva-detalle-recorte`. En el zoom 0,3 → 1,5 solo `xyflow-todo` (55,9; peor 49,7).
- Con esta medida, los niveles de detalle no mejoraron las cifras de forma consistente: en @xyflow mejoraron algo el desplazamiento de escena completa (17,6 → 23,8) pero empeoraron el zoom (35,2 → 16,0), probablemente por el coste de rerenderizar 1.000 nodos y cambiar 3.000 aristas al cruzar el umbral. En konva con recorte el detalle mejoró el desplazamiento de escena completa (9,0 → 20,0) pero empeoró el zoom medio.
- **@xyflow con nivel de detalle no cumple la regla de D-005-2 para grafos** (no llega a 45 FPS en la escena completa). **konva con nivel de detalle no cumple la regla para secuencias** en las mismas condiciones.

**Límites.** Máquina ocupada (ver arriba); sin repetir en reposo. Una sola máquina, un solo motor (Edge 156), 60 Hz. Nivel de detalle mínimo: solo esquemático y rectas, sin los cinco niveles de RF-054 ni sus transiciones. Escena sintética en cuadrícula; no se midió el coste de cruzar el umbral por separado ni `cache()` en konva. El banco mide dibujo y navegación, no edición. Recomendación neutral para el promotor: repetir la medición con la máquina libre antes de decidir T003, o decidir la alternativa (p. ej. dibujo en canvas propio o recorte/instancias) sin que este informe elija una.

## R-010 · Decisión provisional del promotor sobre el motor de dibujo (21-12-2026)

Respuesta del promotor a la medición de [R-009](#r-009--fps-con-niveles-de-detalle), que dio 35 FPS en la mejor variante con 1.000 tablas visibles a la vez frente a los 45 exigidos, medida con la CPU al 90 % por otro proyecto. Con zoom cercano sí se llega a 60.

- **Se continúa de forma provisional** con @xyflow/svelte 2.1.0 para los grafos y konva 10.14.0 para las secuencias, **detrás de una interfaz propia de motor de dibujo** (`MotorDibujo` en `frontend/src/features/lienzo/motor.ts`) que permite cambiarlo sin tocar el resto: selección, cuadrícula, minimapa, vista estructurada, inspector y los puntos de extensión de 006 a 010 solo hablan con esa interfaz.
- **T003 sigue abierta** (reserva humana) hasta repetir la medición de FPS con el equipo libre. Esta tarea no repite la medición. De ello dependen 006, 007, 008, 009, 010 y 017.
- **Tope de 200 tablas** para la distribución automática e inteligente (D-003-1, RF-107a): por encima se devuelve `REN-TOPE-SUPERADO` y se aplica el modo de rendimiento de 017. Con 1.000 tablas la distribución tarda de 3,2 a 4,6 s y usa de 370 a 490 MB en Node.
- **Los 300 MB** del presupuesto se refieren al proceso Node del anfitrión JS; se revisan en 017.
- **Banco de FPS.** T016 conserva el banco y sus resultados en `tests/rendimiento/fps/` para repetir la medición.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-005-1 | ¿Distribución en Go con el anfitrión JS de 003? | Sí, por la equivalencia con la CLI |
| D-005-2 | Motor de dibujo | @xyflow para grafos y konva para secuencias, confirmado por el piloto de 45 FPS. **Provisional desde el 21-12-2026** ([R-010](#r-010--decisión-provisional-del-promotor-sobre-el-motor-de-dibujo-21-12-2026)): se continúa con ellos detrás de una interfaz propia hasta repetir la medición con el equipo libre (T003 abierta). |
