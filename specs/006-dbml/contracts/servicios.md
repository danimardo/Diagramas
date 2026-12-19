# Contrato · Adaptador DBML, sugerencias y exploración

Versión 1 · 006 · [Modelo de datos](../data-model.md)

## Adaptador

Implementa `Motor` de [003](../../003-renderizado/contracts/escena.md) y `Lenguaje` de [004](../../004-editor/contracts/servicios.md). Publica su matriz de edición (D-006-2) para 010. Códigos con prefijo `DBML-`.

## ModeloService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Sugerencias(documentoId, revision)` | — | `SugerenciaDTO[]` | `DOC-REVISION-OBSOLETA` |
| `DecidirSugerencia(id, decision)` | `aceptar`, `rechazar` u `ocultar` | `SugerenciaDTO` | `DBML-SUGERENCIA-DESCONOCIDA` |
| `Explorar(e)` | `ExploracionDTO` | `{tablas[], relaciones[]}` como previsualización, sin efectos | `VAL-TOPE-SUPERADO` |
| `GuardarVista(v)` | `VistaGuardadaDTO` | `{vistaId}` | `PRY-*` |
| `DiferenciasVista(vistaId)` | — | Altas y bajas propuestas para una vista dinámica | — |
| `NivelDetalle(documentoId, vistaId?, cambio)` | global o por tabla | `NivelDetalleDTO` | — |
