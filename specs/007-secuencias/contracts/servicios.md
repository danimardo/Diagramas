# Contrato · Secuencias, conversión y motor PlantUML

Versión 1 · 007 · [Modelo de datos](../data-model.md)

## Adaptadores

Los tres implementan `Motor` (003) y `Lenguaje` (004) y publican su matriz de edición para 010. Códigos con prefijo `SEQ-`, incluidos `SEQ-DIRECTIVA-RECHAZADA` (con el nombre de la directiva como parámetro) y `SEQ-TIPO-NO-ADMITIDO`.

## ConversionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Previsualizar(documentoId, revision, destino)` | `diagrams`, `mermaid` o `plantuml` | `InformeConversionDTO` | `SEQ-ORIGEN-CON-ERRORES`, `DOC-REVISION-OBSOLETA` |
| `Crear(documentoId, revision, destino)` | — | `DocumentoDTO` nuevo de 002; nunca modifica la fuente | `DOC-REVISION-OBSOLETA` |

Sin avisos, la interfaz llama directamente a `Crear` (ui-spec). La CLI (012) usa `Previsualizar` para decidir el código de salida.

## MotorPlantUMLService

| Método | Salida | Errores |
|---|---|---|
| `Estado()` | `MotorPlantUMLDTO` | — |
| `Configurar(javaRuta, motorRuta)` | `MotorPlantUMLDTO` | `SEQ-RUTA-NO-VALIDA` |

Las rutas se validan en Go: existen, son archivos y tienen la extensión esperada. No se ejecuta nada al configurar, salvo `java -version` con tiempo máximo.
