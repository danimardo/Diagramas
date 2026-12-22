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
| `VistasGuardadas(documentoId)` | — | `{id, nombre, modalidad}[]` de las vistas legibles del documento, para el explorador (002 T044). No analiza la fuente ni exige revisión; sirve también para un documento sin abrir | — |
| `RenombrarVista(documentoId, vistaId, nombre)` | Nombre recortado, no vacío, hasta 256 bytes; puede repetirse ([RF-061c](../../014-ingenieria-inversa/spec.md), aprobado el 22-12-2026). Sin revisión: vale con el documento sin abrir | — | `DBML-VISTA-NOMBRE-VACIO`, `DBML-VISTA-DESCONOCIDA`, `DBML-VISTA-SIN-PROYECTO`, `DOC-SOLO-LECTURA`, `POL-*`, `PRY-*` |
| `BorrarVista(documentoId, vistaId)` | Quita la entrada del manifiesto y `vistas/<id>.json`; si falla, no cambia nada. Sin revisión ([RF-061c](../../014-ingenieria-inversa/spec.md)) | — | `DBML-VISTA-DESCONOCIDA`, `DBML-VISTA-SIN-PROYECTO`, `DOC-SOLO-LECTURA`, `POL-*`, `PRY-*` |
| `DiferenciasVista(vistaId)` | — | Altas y bajas propuestas para una vista dinámica | — |
| `NivelDetalle(documentoId, vistaId?, cambio)` | global o por tabla | `NivelDetalleDTO` | — |
