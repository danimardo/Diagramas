# Contrato · Catálogo de eventos de registro de 001

Versión 1 · LOG-001 a LOG-005 · [Modelo de datos](../data-model.md#evento-de-registro)

El catálogo es un archivo Go de `internal/logging` con una entrada por código. Cada funcionalidad añade sus códigos con su prefijo. Un código no se reutiliza con otro significado.

| Código | Nivel | Campos permitidos | Cuándo |
|---|---|---|---|
| `ARR-INICIO` | información | `version`, `depuracion` | Arranque completado. |
| `ARR-CIERRE` | información | `duracionMs` | Cierre ordenado. |
| `ARR-PROCESO` | información | `monotonicoMs` | Inicio del proceso; instante monótono de referencia (T051, R1-35). |
| `ARR-VENTANA-UTIL` | información | `desdeProcesoMs` | Primera vista interactiva, una vez por proceso; la usa 017 para el arranque en frío (T051). |
| `PRF-ILEGIBLE` | error | `motivo` (código) | La base de preferencias no abre o su esquema no es válido. |
| `PRF-RESTABLECIDA` | información | — | El usuario restablece las preferencias. |
| `PRF-VALOR-RECHAZADO` | advertencia | `clave`, `motivo` | Un valor no admitido llega a Go. |
| `INS-ARGUMENTOS-RECIBIDOS` | información | `aceptados`, `descartados` | Segunda instancia. |
| `INS-ARGUMENTO-DESCARTADO` | depuración | `motivo`, `extension` | Por cada argumento descartado. |
| `REG-SUSPENDIDO` | advertencia | `motivo` | No se puede escribir el registro. Se emite una vez. |
| `REG-RECUPERADO` | información | `duracionMs` | El registro vuelve a escribirse. |
| `REG-EVENTO-INVALIDO` | advertencia | `codigoRecibido` | Código o campos no permitidos. |
| `PAN-CONTENIDO` | error | `operacion`, `origen` | Pánico contenido (R-005). |
| `FRT-ERROR-NO-CONTROLADO` | error | `componente`, `codigo` | Error del frontend. |

Los valores de `motivo` y `origen` son códigos cerrados, nunca texto libre. `extension` es la extensión del archivo sin el nombre.

Los campos de texto que llegan de fuera, `codigoRecibido`, `clave` y `extension`, se acotan al patrón `[A-Za-z0-9._-]{1,32}`. Un valor fuera del patrón, o que no es texto, se registra como `desconocido` (T047, R1-14). Lo comprueban `TestCodigoRecibidoHostilSeAcota`, `TestCamposAcotadosHostiles` y `TestExtensionAcotada` en `internal/logging`.
