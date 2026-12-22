# Contrato · Secuencias, conversión y motor PlantUML

Versión 2 · 007 · [Modelo de datos](../data-model.md)

Cambios de la versión 2 (20-12-2026): describe lo implementado en `services/conversion.go`, `services/motorplantuml.go`, `internal/convert/sequence` y `internal/languages/sequence/plantuml/oficial`. Añade la huella en `Crear` (T022, R1-13), los DTO y los códigos de error. Sin cambio de comportamiento.

## Adaptadores

Los tres implementan `Motor` (003) y `Lenguaje` (004) y publican su matriz de edición para 010. Códigos con prefijo `SEQ-`, incluidos `SEQ-DIRECTIVA-RECHAZADA` (con el nombre de la directiva como parámetro) y `SEQ-TIPO-NO-ADMITIDO`.

## ConversionService

Convierte una secuencia entre sintaxis a través del modelo común y crea siempre un documento nuevo; la fuente no se modifica (RF-108). Los DTO de entrada rechazan campos desconocidos (VAL-002).

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Previsualizar` | `ConversionDTO` | `InformeConversionDTO`; no crea nada | `DOC-NO-ENCONTRADO`, `DOC-REVISION-OBSOLETA`, `SEQ-ORIGEN-NO-SECUENCIA`, `SEQ-DESTINO-NO-VALIDO`, `SEQ-ORIGEN-CON-ERRORES`, `SEQ-EMISION-NO-VALIDA` |
| `Crear` | `CrearConversionDTO` | `DocumentoDTO` de 002: documento nuevo sin ruta con el texto convertido | Los de `Previsualizar`, más `CNV-PERDIDAS-SIN-CONFIRMAR`, `DOC-TIPO-NO-ADMITIDO` y los de `DocumentosService.Nuevo` y `AplicarCambios` de 002 |

`Crear` recalcula el informe sobre la revisión indicada. Si el informe tiene avisos, exige que `huella` coincida con la del informe que la persona aceptó; si no coincide o falta, rechaza con `CNV-PERDIDAS-SIN-CONFIRMAR` (parámetro `avisos`, el número de avisos). Sin avisos no hace falta la huella: la interfaz llama directamente a `Crear` (ui-spec). La CLI (012) usa `Previsualizar` para decidir el código de salida. Si falla la escritura del texto en el documento nuevo, ese documento se cierra.

### DTO

| DTO | Campos | Reglas |
|---|---|---|
| `ConversionDTO` | `documentoId`, `revision` (entero, obligatorio), `destino` | `revision` debe ser la actual del documento abierto. `destino`: `diagrams`, `mermaid` o `plantuml`, distinto del origen. |
| `CrearConversionDTO` | `documentoId`, `revision`, `destino`, `huella?` | Como `ConversionDTO`; `huella` es la de `InformeConversionDTO`. |
| `InformeConversionDTO` | `origen`, `destino`, `avisos[]`, `textoResultado`, `huella` | Lo comparten la revisión de conversión y la CLI. `avisos` es una lista vacía si no hay pérdidas ni degradaciones. |
| `AvisoConversionDTO` | `construccion`, `lineaOrigen`, `estado` (`degradada` o `perdida`), `efecto` (código `SEQ-CNV-*`) | En orden de origen. |

La huella es un SHA-256 en hexadecimal de origen, destino, fuente, texto resultante y avisos. Identifica exactamente el informe aceptado: cualquier cambio en la fuente o en la conversión la cambia.

### Origen y destino

El origen sale del tipo del documento de 002: `plantuml`, `mermaid` o `diagrams`. Otro tipo devuelve `SEQ-ORIGEN-NO-SECUENCIA`. La sintaxis de Diagrams tiene tipo de documento `diagrams` en 002 (extensión `.seq`, decisión del promotor del 21-12-2026): puede ser origen y destino, y `Crear` produce un documento `diagrams` sin ruta. El destino sigue siendo distinto del origen.

### Códigos

| Código | Cuándo | Parámetros |
|---|---|---|
| `SEQ-ORIGEN-NO-SECUENCIA` | El documento no es de una sintaxis de secuencia. | — |
| `SEQ-DESTINO-NO-VALIDO` | Destino desconocido o igual al origen. | `destino` (recortado) |
| `SEQ-ORIGEN-CON-ERRORES` | La fuente tiene errores, incluidas directivas rechazadas; no se convierte. | — |
| `SEQ-EMISION-NO-VALIDA` | Defensa: el texto emitido no se analiza sin errores en el destino. | `destino` |
| `CNV-PERDIDAS-SIN-CONFIRMAR` | `Crear` con avisos y sin la huella aceptada. | `avisos` |

## MotorPlantUMLService

Configura el motor PlantUML oficial opcional. La selección se guarda en `<datos>/motor-plantuml.json` con la escritura segura de 002: es local del equipo y no viaja con el proyecto (RF-110).

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Estado()` | — | `MotorPlantUMLDTO` | — |
| `Configurar` | `ConfigurarMotorDTO` | `MotorPlantUMLDTO` tras guardar | `SEQ-RUTA-NO-VALIDA` |

Las rutas se validan en Go. `javaRuta` debe ser absoluta, llamarse `java.exe` y ser un archivo. `motorRuta` debe ser absoluta, terminar en `.jar` y ser un archivo. No se ejecuta nada al configurar salvo `java -version`, sin shell, con entorno vacío salvo `SystemRoot` y un tiempo máximo de 10 s. Un rechazo no cambia la selección guardada.

### DTO

| DTO | Campos | Reglas |
|---|---|---|
| `ConfigurarMotorDTO` | `javaRuta`, `motorRuta` | Rechaza campos desconocidos (VAL-002). |
| `MotorPlantUMLDTO` | `javaRuta?`, `motorRuta?`, `estado`, `motivo?` | `estado`: `no-configurado`, `disponible` o `no-disponible`. `motivo` con `no-disponible`: `configuracion-ilegible`, `java-ausente` o `motor-ausente`. |

`Estado` no falla: una selección ilegible es el estado `no-disponible` con motivo `configuracion-ilegible`.

### Códigos

| Código | Cuándo | Parámetros |
|---|---|---|
| `SEQ-RUTA-NO-VALIDA` | Ruta rechazada por `Configurar`. | `campo` (`javaRuta` o `motorRuta`); `motivo`: `no-es-java`, `no-es-jar`, `no-existe` o `no-responde` |

## Ejecución del motor oficial

`internal/languages/sequence/plantuml/oficial` ejecuta el motor configurado: filtro previo del analizador Go (una directiva rechazada o un tipo no admitido no llegan al motor y devuelven `SEQ-DIRECTIVA-RECHAZADA` o `SEQ-TIPO-NO-ADMITIDO`), perfil SANDBOX, `-Xmx512m`, entrada y salida estándar, 30 s, salida máxima de 32 MiB y, en Windows, un Job Object de 768 MiB. Ningún servicio lo expone todavía (pendiente en [ejecución](../ejecucion.md)); cuando se conecte al renderizado, sus códigos llegarán por los errores de 003.

| Código | Cuándo | Parámetros |
|---|---|---|
| `SEQ-MOTOR-NO-DISPONIBLE` | Sin configurar, sin Java o el proceso no arranca. | `motivo`: `no-configurado`, `java-ausente` o `no-arranca` |
| `SEQ-MOTOR-TIEMPO` | Se superan los 30 s o se cancela el contexto de la llamada. | `maximoMs` |
| `SEQ-MOTOR-FALLO` | Salida con error o el proceso no entra en el Job Object. | `salida` (código de salida) o `motivo` (`contencion`) |
| `REN-TOPE-SUPERADO` (003) | La salida supera 32 MiB. | `campo` (`salida`), `maximo` |
