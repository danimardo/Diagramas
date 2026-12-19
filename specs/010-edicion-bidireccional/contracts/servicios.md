# Contrato · Edición bidireccional

Versión 1 · 010 · [Modelo de datos](../data-model.md)

## Interfaz que implementan los adaptadores

```text
type Editor interface {
    Capacidades() []Capacidad
    Proponer(ctx, fuente, escena, OperacionGrafica) (CambiosDocumento, error)
    Fragmentos(fuente) []Fragmento   // aislables y válidos (RF-052)
}
```

## EdicionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Capacidades(documentoId)` | — | `CapacidadDTO[]` | — |
| `Proponer(op)` | `OperacionGraficaDTO` | `PropuestaEdicionDTO`, sin efectos | `EDI-NO-ADMITIDA`, `EDI-ESCENA-OBSOLETA`, `EDI-AMBIGUA`, `DOC-REVISION-OBSOLETA` |
| `Renombrar(documentoId, elementoId, nombre, ambito)` | `documento` o `proyecto` | `PropuestaEdicionDTO` con ocurrencias | `EDI-NOMBRE-DUPLICADO` |
| `Aplicar(propuestaId, seleccion)` | ocurrencias o grupos elegidos | `{revisiones{}, operacionId?}` | `EDI-PROPUESTA-CADUCADA`, `DOC-CONFLICTO`, `DOC-SIN-PERMISO` |
| `Descartar(propuestaId)` | — | — | — |

- **Aplicación inmediata.** Una propuesta de un solo documento, sin regeneración ni ambigüedad, se aplica sin diálogo y se puede deshacer.
- **Revisión previa.** Las demás pasan por UI-SCR-008.
- **Caducidad.** Una propuesta caduca si cambia la revisión de alguno de sus documentos.

## HistorialService

Se amplía el de 002 con `Entradas(documentoId)`, que devuelve `EntradaHistorialDTO[]` con la posición actual. `Restaurar` sigue siendo el de 002.
