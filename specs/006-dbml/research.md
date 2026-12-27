# Investigación · 006 DBML y entidad-relación

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-009), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Analizador y modelo

- **Decisión.**
  - **Análisis.** @dbml/core 13.1.1 se ejecuta en el anfitrión JS de 003 y devuelve su estructura en JSON. Go la valida y la convierte al modelo semántico propio (`internal/languages/dbml`), que es el que consumen 011, 014 y 015.
  - **Topes previos (VAL-003).** Se aplican en Go antes de invocar el analizador: fuente de hasta 16 MiB, 25.000 elementos (D-003-1), 5.000 tablas y 100.000 columnas.
  - **Piloto.** Comprueba que @dbml/core da el rango de cada tabla, columna y relación. Sin rangos no hay edición mínima de la fuente (RF-116), así que el resultado decide la matriz.
- **Cobertura de dialectos.** versiones.md pide verificar MariaDB y SQLite. Se prueba con el corpus y las carencias se anotan en el inventario.

## R-002 · Niveles de detalle (RF-054)

- **Propuesta. Pendiente del promotor (D-006-1).** Umbrales de zoom:

| Zoom | Nivel |
|---|---|
| Menos del 25 % | Esquemático |
| 25 % a 40 % | Relaciones (PK y FK) |
| 40 % a 60 % | Compacto |
| 60 % o más | Completo |
| — | Detallado: solo por tabla o global, nunca por zoom |

  Una tabla fijada en un nivel no cambia con el zoom. La exportación elige su nivel sin cambiar la vista.

  **Revisión del 27-12-2026 (sin aprobar; modifica D-006-1).** «Completo» desde el 45 % y «Compacto» del 40 % al 45 %. Con código y diagrama al 50 % (RF-150 de 005), un modelo pequeño encaja hacia el 46 % y el automático dejaba de mostrar los tipos; a ese zoom el texto del tipo se ve casi al mismo tamaño que el del nombre.

## R-003 · Relaciones y sugerencias (RF-055)

- **Decisión.**
  - **Física.** Declarada en la fuente; trazo continuo.
  - **Lógica.** Sugerencia aceptada, guardada en el proyecto y no en la fuente; trazo discontinuo.
  - **Sugerida.** Trazo punteado.
  - **Heurísticas deterministas.** Nombre `<tabla>_id` o `id_<tabla>`, tipos compatibles con la clave primaria del destino, y convenciones de prefijo y sufijo. Cada sugerencia lleva su motivo.
  - **Decisiones guardadas en el proyecto.** Las rechazadas y ocultas también se guardan, para no repetirlas.
  - **Exclusiones.** Ni 011 ni 015 convierten una relación lógica en clave foránea sin acción explícita.

## R-004 · Exploración y vistas guardadas (RF-055a a RF-055c)

- **Decisión.**
  - **Recorrido.** Recorrido en anchura con conjunto de visitados, de modo que un ciclo no duplica tablas, con profundidad, dirección, tipos y esquemas.
  - **Previsualización.** No toca la vista hasta confirmar.
  - **Vistas guardadas.** Archivos `vistas/*.json` del manifiesto de 002, con la tabla de origen, los parámetros, la distribución y las personalizaciones.
  - **Estática.** Guarda la lista de identificadores capturada.
  - **Dinámica.** Recalcula y muestra las diferencias antes de incorporar.

## R-005 · Matriz de edición gráfica (RF-116)

- **Propuesta. Pendiente del promotor (D-006-2).**

| Operación | Estado | Efecto |
|---|---|---|
| Mover, redimensionar y estilos | Admitida | Solo en el complemento visual |
| Cambiar el nombre de tabla o columna | Admitida | Edición mínima en su rango, conservando comentarios; renombrado con referencias según 010 |
| Cambiar tipo, nulabilidad o nota de columna | Admitida | Edición mínima |
| Crear tabla o columna | Admitida | Inserción al final del bloque correspondiente, con formato del entorno |
| Crear relación entre columnas | Admitida | Inserción de `Ref` |
| Borrar tabla, columna o relación | Admitida con diferencias | Muestra las diferencias y pide confirmación (CA-FUENTE-01) |
| Mover columnas entre tablas | No admitida | Ambigua; motivo visible |

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-006-1 | Umbrales de zoom del detalle | Tabla de R-002 |
| D-006-2 | Matriz de edición gráfica de DBML | Tabla de R-005, condicionada a los rangos del piloto |

## R-006 · Paquetes JS de producción (decidido por delegación, 19-12-2026)

- **Decisión.** Los paquetes JS que ejecuta el anfitrión de 003 viven como fuentes versionadas en `motores/js/`:
  - `package.json` y `package-lock.json` con dependencias exactas; la primera es @dbml/core 13.1.1, la de `docs/versiones.md`;
  - `entradas/<lenguaje>.js`, una entrada por paquete;
  - `construir.mjs`, que con el rolldown de `frontend/node_modules`, como el piloto de 003, genera un IIFE minificado por entrada y escapa los NUL literales.
- **Generados.** Se escriben en `internal/engines/js/paquetes/generados/` y no se versionan (`.gitignore`). El paquete Go `internal/engines/js/paquetes` los incrusta con `go:embed all:generados`; el marcador versionado `generados/.gitkeep` permite compilar y pasar `go vet` sin haberlos generado. En ese caso `paquetes.Leer` devuelve `ErrNoGenerado`, que nombra la tarea que falta.
- **Tarea.** `wails3 task motores:js` (`npm ci` y `node construir.mjs`) es dependencia de `build`, `package`, `build:server`, `verify:paquete` y de las pruebas Go de las puertas (`go:pruebas`). Necesita `frontend/node_modules`.
- **Coste.** El IIFE de DBML ocupa 15,6 MB, porque @dbml/core arrastra sus analizadores SQL heredados. Se incrusta en el binario y se envía al proceso Node en la primera petición de cada proceso.

## R-007 · Piloto de rangos de @dbml/core (T003, 19-12-2026)

- **Método.** Sonda en Node 24.22.2 con @dbml/core 13.1.1 (`new Parser().parse(fuente, "dbmlv2")`), recorriendo el objeto `Database` en lugar de la exportación JSON, que no trae rangos. La fuente lleva «ñ» y un emoji antes de la primera tabla para distinguir unidades UTF-16 de bytes y de puntos de código.
- **Resultado.**
  - Traen `token.start.offset` y `token.end.offset` en unidades UTF-16 (índices de cadena de JavaScript, las de CodeMirror y del contrato de escena): tablas, columnas, índices, referencias y cada extremo, enumeraciones y sus valores, grupos de tablas y notas adhesivas. Las notas de tabla y de columna traen además `noteToken`.
  - En una referencia en línea (`[ref: > a.id]`), el rango de la referencia es el del ajuste y el extremo propio cubre la columna entera.
  - Los esquemas y el bloque `Project` no traen rango.
  - Los errores (`CompilerDiagnostics.diags`) solo traen línea y columna de inicio y fin, en base 1 y en unidades UTF-16, y un código numérico (1000–1999 sintaxis, 3000–3999 validación, 4000–4999 enlace de nombres, 5000 en adelante interpretación). El paquete los convierte en desplazamientos y no devuelve el mensaje en inglés.
- **Consecuencia.** Hay rangos para cada tabla, columna y relación, así que la matriz de R-005 (D-006-2) es viable con edición mínima de la fuente.

## R-008 · Notas de implementación (decididas por delegación, 19-12-2026)

- **Códigos.** `DBML-SINTAXIS` y `DBML-LLAVE-SIN-CERRAR` (clase sintaxis, suspenden el guardado automático), `DBML-VALIDACION`, `DBML-REFERENCIA-DESCONOCIDA` y `DBML-SEMANTICA` (clase semántica). Todos llevan el parámetro `codigoDbml` con el código numérico de @dbml/core. Los topes usan `REN-TOPE-SUPERADO` de 003 con `campo` (`fuente`, `tablas`, `columnas` o `elementos`).
- **Identificadores.** `tabla:<esquema>.<nombre>`, `columna:<esquema>.<tabla>.<columna>`, `enum:<esquema>.<nombre>`, `valor:<esquema>.<enum>.<valor>`, `grupo:<esquema>.<nombre>`, `nota:<nombre>` y `relacion:<esquema>.<tabla>.<columnas>-><esquema>.<tabla>.<columnas>`. Además de los cuatro caracteres de T017, se codifican con `%XX` los demás espacios y caracteres de control, que el contrato de escena no admite. Un identificador de más de 256 bytes se acorta con una huella FNV-1a.
- **Clave primaria.** Una columna es `pk` si lo declara o si forma parte de un índice `[pk]` compuesto; una columna `pk` no es nulable.
- **Cardinalidad.** El extremo «muchos» es siempre el origen: `N:1`, `1:1` o `N:M`.
- **Topes previos.** Antes de invocar el analizador se comprueba el tamaño de la fuente y una cota léxica del número de tablas (líneas que empiezan por `Table`).
