# Investigación · 007 Secuencias de Diagrams, Mermaid y PlantUML

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-012), constitución (principios I y IV), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Modelo común y analizadores

- **Decisión propuesta. Pendiente del promotor (D-007-1).** El modelo de secuencia vive en Go (`internal/languages/sequence`) y es de 007. Tres analizadores y tres emisores propios en Go, uno por sintaxis: Diagrams, Mermaid `sequenceDiagram` y PlantUML. Todos producen el mismo modelo con rangos de fuente. La escena se calcula en Go desde el modelo, con la misma geometría para las tres sintaxis y sin Java ni motor JS.
- **Motivo.** PlantUML debe funcionar sin Java (RF-110) y la conversión necesita un modelo común con rangos (RF-108). Un analizador propio controla las directivas hostiles antes de interpretar (RF-111).
- **Alternativa.** Analizar Mermaid con mermaid 13.0.0 en el anfitrión JS: más fiel a mermaid, pero mezcla dos modelos para una misma familia y no resuelve PlantUML. Se puede usar mermaid como referencia de fidelidad en las pruebas.

## R-002 · Corpus y clasificación (RF-109)

- **Decisión.** `tests/corpus/secuencias/` con al menos un ejemplo por construcción de la tabla de RF-108 y por sintaxis. Las versiones de referencia son Diagrams v0.0.4 (093a4f9), mermaid 13.0.0 y PlantUML 1.2026.10. Antes de cerrar 007, una prueba de tabla genera la matriz de clasificación de cada construcción en cada una de las seis direcciones. Cada celda «a confirmar» se resuelve con su caso y se presenta al promotor. La sintaxis de Diagrams depende de HALL-001 (inventario de 001).

## R-003 · Conversión (RF-108, RF-108a)

- **Decisión.** `Convertir(modelo, destino)` devuelve el texto y un informe con cada construcción `degradada` o `perdida`, su línea de origen y su efecto. Las construcciones sin clasificar se tratan como perdidas y se marcan «sin clasificar todavía» (ui-spec).
  - **Escritorio.** El informe alimenta la pestaña de revisión (UI-DEC-012) y crear el documento nuevo usa `Nuevo` y `GuardarComo` de 002.
  - **CLI (012).** Usa el mismo informe para su código de salida y su JSON.

## R-004 · Directivas hostiles (RF-111, RF-112)

- **Decisión.** El analizador PlantUML reconoce y rechaza, con un diagnóstico por directiva y sin ejecutarlas:
  - `!include`, `!includeurl`, `!includesub` e `!import`;
  - `%getenv` y `%load_json`;
  - `!theme` remoto;
  - imágenes y recursos con URL;
  - cualquier directiva de preprocesador que lea archivos, el entorno o la red.

  Un `@startuml` sin secuencia recibe `SEQ-TIPO-NO-ADMITIDO`. El analizador no tiene acceso a archivos ni a red por construcción: solo recibe el texto.

## R-005 · Motor oficial opcional (RF-110)

- **Decisión.**
  - **Configuración.** Las rutas de `java.exe` y del motor se guardan en el almacén local de 001, nunca en el proyecto.
  - **Ejecución.** Proceso hijo con `os/exec` sin shell, `-DPLANTUML_SECURITY_PROFILE=SANDBOX`, `-Xmx512m`, entrada y salida estándar, sin argumentos de archivo y tiempo máximo de 30 s.
  - **Contención.** En Windows, el proceso entra en un Job Object con límite de memoria y se termina el árbol al cancelar. Requiere golang.org/x/sys, previsto en TESTING.
  - **Filtrado previo.** La fuente pasa antes por el filtro de R-004, de modo que una directiva hostil nunca llega al motor.
  - **Disponibilidad.** Si falta Java o el motor, la opción aparece no disponible con su motivo.
- **Pendiente del promotor (D-007-2).** Aprobar golang.org/x/sys para el Job Object en producción, no solo en el ayudante de pruebas.

## R-006 · Matriz de edición (RF-116)

- **Propuesta. Pendiente del promotor (D-007-3).** Común a las tres sintaxis:

| Operación | Estado |
|---|---|
| Mover y redimensionar (separación y anchura) y estilos | Admitida, en el complemento sin tocar la fuente |
| Reordenar participantes | Admitida, con edición mínima de las declaraciones; no toca los mensajes |
| Cambiar etiqueta de participante, mensaje o nota | Admitida, con edición mínima |
| Cambiar el tipo de mensaje | Admitida, con edición de la flecha |
| Crear participante, mensaje o nota | Admitida, con inserción en la posición elegida |
| Borrar | Admitida con diferencias |
| Mover mensajes entre fragmentos | No admitida; motivo: «Cambia la estructura: edítalo en el código» |

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-007-1 | Analizadores y emisores propios en Go para las tres sintaxis | Sí |
| D-007-2 | golang.org/x/sys para contener el motor PlantUML | Sí, solo en el adaptador de Windows |
| D-007-3 | Matriz de edición de secuencias | Tabla de R-006 |

## R-007 · Inventario de la sintaxis de secuencias de Diagrams v0.0.4 (HALL-001, T003)

**Confirmado por delegación del promotor (19-12-2026); pendiente de revisión independiente.** Fuente: clon de solo lectura de `dquinteros/diagrams`, etiqueta `v0.0.4`, commit `093a4f9`. Solo se leyó el código; no se ejecutó nada. Las líneas citadas son de ese commit.

### Documento

| Construcción | Comportamiento en v0.0.4 | Cita |
|---|---|---|
| Extensión | `.seq`. Sin extensión, se detecta por una línea `sequenceDiagram` en cualquier posición. | `src/lib/diagramTypes.ts:91`, `:111`, `:190-203` |
| Cabecera | `sequenceDiagram` es opcional y se ignora en cualquier línea (sin distinguir mayúsculas). | `src/lib/sequence/parse.ts:46` |
| Líneas | Una construcción por línea; se recortan espacios; las líneas vacías se ignoran. | `parse.ts:41-45` |
| Comentarios | Línea que empieza por `//` o por `#`. No hay comentarios al final de línea. | `parse.ts:45`; `src/components/Editor/sequenceLanguage.ts:35-38`, `:72` |
| Mayúsculas | Todas las palabras clave sin distinguir mayúsculas. | `parse.ts:49`, `:66`, `:79`, `:92`, `:102`, `:107` |

### Participantes

| Construcción | Comportamiento | Cita |
|---|---|---|
| `participant X` y `actor X` | Declaran en orden; solo hay dos tipos (`isActor`). | `parse.ts:49-57`; `src/lib/sequence/types.ts:10-14` |
| `participant X as Etiqueta` | El alias va antes de `as` y la etiqueta después, como en Mermaid. | `parse.ts:53-55` |
| Declaración implícita | Un mensaje, una nota o una activación crean el participante al vuelo, en orden de aparición. | `parse.ts:28-39`, `:69`, `:86`, `:117-118` |
| Redeclaración | No duplica; si trae etiqueta, la sustituye. | `parse.ts:31-35` |
| Orden de dibujo | Columnas en orden de declaración (170 px). | `src/lib/sequence/layout.ts:76-81` |

### Mensajes

| Flecha | Clase en v0.0.4 | Dibujo | Cita |
|---|---|---|---|
| `->>` | `solid-arrow` | Línea continua, punta llena | `parse.ts:10-17`; `types.ts:3-8` |
| `-->>` | `dashed-arrow` | Discontinua, punta llena | ídem |
| `->` | `solid-open` | Continua, punta abierta | `src/components/Sequence/SequenceGlyphs.tsx:241-247` |
| `-->` | `dashed-open` | Discontinua, punta abierta | ídem |
| `-x` y `--x` | `cross` (las dos) | Continua con cruz: `--x` pierde el trazo discontinuo | `parse.ts:12`, `:15`; `SequenceCanvas.tsx:111`; `SequenceGlyphs.tsx:233-239` |

- Forma: `Origen <flecha>[+|-] Destino : texto`. El texto es opcional. Gana la flecha que aparece antes en la línea y, a igualdad, la más larga (`parse.ts:130-160`).
- `+` activa el destino tras el mensaje; `-` desactiva el origen (`parse.ts:144-152`; `types.ts:23-24`; `layout.ts:113`, `:124`).
- Mensaje a sí mismo cuando origen y destino coinciden (`layout.ts:112`).
- Una línea con flecha es un mensaje aunque empiece por una palabra clave (`parse.ts:59-63`).

### Activaciones, notas y fragmentos

| Construcción | Comportamiento | Cita |
|---|---|---|
| `activate X`, `deactivate X` | Apilan activaciones anidadas por participante; las abiertas se cierran al final. `deactivate` sin activación se ignora. | `parse.ts:65-76`; `layout.ts:92-104`, `:199-206` |
| `note over A[,B]: texto` | Sobre uno o varios participantes; sin destino abarca a todos. | `parse.ts:79-89`; `layout.ts:140-156` |
| `note left of A: texto`, `note right of A: texto` | Al lado del primer participante citado. | `parse.ts:82`; `layout.ts:157-161` |
| `\n` en el texto de la nota | Salto de línea. | `layout.ts:135` |
| Fragmentos | `loop`, `alt`, `opt`, `par`, `critical` y `break`, con etiqueta opcional tras la palabra clave; anidables. | `parse.ts:19`, `:91-101`; `sequenceLanguage.ts:16-21` |
| `else [etiqueta]` | Separa ramas en cualquier fragmento (también `par` y `critical`). No existen `and` ni `option`. | `parse.ts:102-106`; `layout.ts:170-175` |
| `end` | Cierra el fragmento abierto; sin fragmento abierto se ignora. | `parse.ts:107-113` |
| Fragmento sin `end` | No se dibuja (solo se dibuja al cerrarse). | `layout.ts:176-194` |

### Errores

- Una línea que no encaja con nada produce un único error con el texto de la línea y su número; solo se informa el primero y el resto se sigue interpretando (`parse.ts:123`).

### Lo que no existe en v0.0.4

Numeración automática, cajas, título, tipos de participante distintos de actor, `-)` asíncrono, flechas bidireccionales, `rect`, `group`, `ref`, divisores, retardos, estilos y colores en línea, `create` y `destroy`.

### Discrepancias con la especificación y decisiones

| # | Discrepancia | Tratamiento en 007 |
|---|---|---|
| H-1 | La sintaxis de Diagrams es un subconjunto de Mermaid sin la cabecera obligatoria, con comentarios `//` y `#`. El contenido no basta para distinguirla de Mermaid. | El analizador de Diagrams acepta la cabecera opcional. La sintaxis se decide por el tipo del documento. 002 tiene desde el 21-12-2026 el tipo `diagrams` para `.seq` (decisión del promotor): `diagrams` y `plantuml` dibujan con el lenguaje «secuencias» y **la sintaxis la fija el tipo**, no el contenido: `SolicitudEscena.Sintaxis` (y `languages.Fuente.Sintaxis`) la transmite en el dibujo, la edición, las correcciones, la búsqueda, la exportación y la CLI, y entra en la huella de la exportación incremental. Un `.puml` sin `@startuml` conserva el tratamiento del analizador de PlantUML (diagnóstico, sin inventar) y un `.seq` que empiece por `@start` se lee como Diagrams. `adaptador.Detectar` queda solo para cuando no hay tipo (llamadas sin documento, como una fuente suelta); Mermaid sigue su propio lenguaje. |
| H-2 | `->` es punta abierta en v0.0.4 y línea sin punta en Mermaid. | El modelo distingue la punta; la conversión clasifica según el destino. |
| H-3 | `--x` pierde el trazo discontinuo al dibujar. | El modelo conserva el trazo de la fuente; la escena de 007 lo dibuja discontinuo. Diferencia de dibujo, no de fuente. |
| H-4 | `par` y `critical` separan ramas con `else`, no con `and` ni `option`. | El modelo normaliza las ramas; cada emisor escribe su separador. |
| H-5 | `end` suelto y `deactivate` sin activación se ignoran en silencio. | Se conserva el comportamiento y se añade una advertencia semántica. |
| H-6 | Solo se informa el primer error. | 007 informa cada línea no reconocida (RF-101), sin cambiar qué se acepta. |
