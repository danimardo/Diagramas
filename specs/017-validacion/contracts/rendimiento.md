# Contrato · Modo de rendimiento y registro de medidas

Versión 1 · 017 · [Modelo de datos](../data-model.md)

## RendimientoService

| Método | Entrada | Salida |
|---|---|---|
| `Estado(documentoId)` | — | `ModoRendimientoDTO` |
| `Muestras(documentoId, muestras[])` | `MuestraFps[]`, a lo sumo una vez por segundo | `ModoRendimientoDTO` |

Evento `rendimiento:modo` al cambiar el estado, con el motivo. Los topes de las entradas cumplen VAL-003: como máximo 120 muestras por llamada.

## Registro de medidas

Archivo JSON por serie en `tests/rendimiento/resultados/`, con el esquema de `SerieMedida` y un campo `version` del esquema. Los resultados se guardan sin redondear. Las series de cada versión del producto se conservan como evidencia de la entrega.
