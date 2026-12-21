# Contrato · Escena, diagnósticos y renderizado

Versión 1 · RF-099 a RF-104 · [Modelo de datos](../data-model.md)

## Motor (Go, interno)

```text
type Motor interface {
    Capacidades() Capacidades
    Renderizar(ctx context.Context, s SolicitudEscena) (ResultadoEscena, error)
}
```

- **Productores.** Los adaptadores de 006, 007, 008 y 009.
- **Consumidor.** `internal/rendering`, que elige el motor por lenguaje.
- **Errores.** Un error de motor se convierte en `Diagnostico` con código `REN-MOTOR-FALLO` y no borra la última escena válida.
- **Unidades.** Toda posición o rango de texto de un `Diagnostico` y de la escena se expresa en unidades de código UTF-16 sobre la revisión indicada, como en CodeMirror. La conversión desde bytes UTF-8 usa `internal/text` (002 T031, R1-04).

## RenderizadoService (escritorio)

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Solicitar(s)` | `SolicitudEscenaDTO` sin `fuente`: Go toma el texto de la revisión indicada en 002 | `{operacionId}` | `REN-REVISION-DESCONOCIDA`, `REN-LENGUAJE-NO-ADMITIDO` |
| `Resultado(operacionId)` | — | `ResultadoEscenaDTO` | `REN-OPERACION-DESCONOCIDA` |
| `Cancelar(operacionId)` | — | — | — |

- **Sintaxis por tipo (007 H-1).** La `SolicitudEscena` de Go lleva `Sintaxis` (`diagrams` o `plantuml`), que Go deriva del tipo del documento y no viaja en el DTO de la interfaz; vacía solo si no hay tipo. Cualquier otro valor se rechaza con `REN-SOLICITUD-NO-VALIDA` (campo `sintaxis`).
- **Evento `escena:lista`** con `{documentoId, revision, operacionId}`. Es un aviso; la vista llama a `Resultado`.
- **Orden y tardanza.** La vista aplica solo el resultado cuya revisión coincide con la suya. Go ya descarta los de revisiones superadas.
- **Nota de implementación (T013, decidido por delegación).**
  - `Resultado` y `Cancelar` reciben `{operacionId}` (`OperacionDTO`), como los demás servicios con DTO de entrada estricto.
  - `ResultadoEscenaDTO` añade `terminada`: una operación aceptada aún no tiene `estado` ni `escena`.
  - `revision` es obligatoria; si falta o no es la vigente, el servicio devuelve `REN-REVISION-DESCONOCIDA`, y lo mismo con un documento desconocido.
  - Un tema o detalle no válido devuelve `REN-SOLICITUD-NO-VALIDA`, definido en T005.
  - Hasta que exista T011 no hay motores registrados, así que todo lenguaje devuelve `REN-LENGUAJE-NO-ADMITIDO`.

## Serialización canónica

JSON UTF-8 con claves en orden fijo, números con un máximo de 3 decimales y sin `-0`, elementos y relaciones ordenados por `id`, y sin campos vacíos. Es la forma que compara RF-103 y la que usa la CLI con `--format scene`, si 012 la adopta.

## Códigos de 003

`REN-REVISION-DESCONOCIDA`, `REN-LENGUAJE-NO-ADMITIDO`, `REN-OPERACION-DESCONOCIDA`, `REN-MOTOR-FALLO`, `REN-TOPE-SUPERADO` y `REN-CANCELADA`. Cada lenguaje añade los suyos con su prefijo (`DBML-`, `SEQ-`, `BPMN-`, `MMD-`).

## Notas de implementación (T007, decididas por delegación)

- `REN-SOLICITUD-NO-VALIDA` (parámetro `campo`): opciones fuera del contrato, como un tema que no es un token o un detalle distinto de `completo` y `resumen`.
- Una escena o un diagnóstico que no cumplen este contrato (identificador repetido o sin prefijo, referencia inexistente, rango invertido, estilo literal) son un fallo del motor: `REN-MOTOR-FALLO` con `motivo` `escena-no-valida` o `diagnostico-no-valido` y el `campo`.
- «Sin revisión» se representa con -1, porque las revisiones de 002 empiezan en 0.
- El tope de 25.000 de D-003-1 cuenta elementos más relaciones.
- Solo un diagnóstico de clase `sintaxis` y gravedad `error` suspende el guardado automático.
