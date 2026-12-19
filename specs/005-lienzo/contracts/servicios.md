# Contrato · Complemento visual, estilos y distribución

Versión 1 · 005 · [Modelo de datos](../data-model.md)

## ComplementoService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Obtener(documentoId, vistaId?)` | — | `ComplementoDTO` | `CMP-ILEGIBLE` |
| `AplicarCambiosVisuales(c)` | `{documentoId, vistaId?, revisionVisualBase, cambios[], grupo}` | `{revisionVisual}` | `CMP-REVISION-OBSOLETA`, `CMP-COLOR-SIN-CONTRASTE`, `CMP-ELEMENTO-DESCONOCIDO` |
| `ResolverEstilo(documentoId, vistaId?, elementoId)` | — | `ValorResueltoDTO[]` con su origen | — |
| `QuitarAjuste(documentoId, vistaId?, elementoId, propiedad)` | — | `{revisionVisual}` | — |

Los cambios visuales nunca modifican la fuente y se registran en el historial de 002 con `origen = lienzo`.

## DistribucionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Distribuir(s)` | `SolicitudDistribucionDTO` | `{operacionId}` | `DIS-REVISION-OBSOLETA`, `REN-TOPE-SUPERADO` |
| `Resultado(operacionId)` | — | `{posiciones{}, desplazamientoMedio, cruces}` | — |
| `Aplicar(operacionId)` | — | `{revisionVisual}`, un único grupo de deshacer; en la reorganización completa, con versión previa | `DIS-YA-NO-APLICABLE` |
| `Cancelar(operacionId)` | — | — | — |

## Motor de distribución (Go, interno)

```text
type Distribuidor interface {
    Distribuir(ctx, escena, SolicitudDistribucion) (Posiciones, error)
}
```

Implementado sobre el anfitrión JS de 003 (D-005-1). Lo usan el escritorio y la CLI (012).
