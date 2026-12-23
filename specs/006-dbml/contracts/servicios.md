# Contrato · Adaptador DBML, sugerencias y exploración

Versión 1 · 006 · [Modelo de datos](../data-model.md)

## Adaptador

Implementa `Motor` de [003](../../003-renderizado/contracts/escena.md) y `Lenguaje` de [004](../../004-editor/contracts/servicios.md). Publica su matriz de edición (D-006-2) para 010. Códigos con prefijo `DBML-`.

### Columnas compartidas por `TablePartial` (RF-055f)

`editing.EditorDBML.Proponer` compara el modelo anterior y el propuesto. Si cambian las columnas de una tabla distinta de la editada, o desaparecen relaciones distintas de la borrada, devuelve sus nombres (`esquema.nombre` fuera de `public`) en `CambiosDocumento.TablasAfectadas`, en el orden de la fuente. La `PropuestaEdicionDTO` los publica en `tablasAfectadas[]` con `requiereRevision: true`. `Aplicar` exige `confirmarAfectadas: true` cuando la lista no está vacía; sin él devuelve `EDI-REQUIERE-CONFIRMACION`, no cambia la fuente y conserva la propuesta. Borrar la última columna de un `TablePartial` devuelve `EDI-NO-ADMITIDA` con motivo `parcial-sin-columnas`.

### Borrados (RF-055g)

Borrar una columna incluye en los cambios los índices que la nombran, y borrar una tabla, sus entradas de `TableGroup`. La pérdida de índices de otra tabla también cuenta para `tablasAfectadas[]`. Borrar la única columna de una tabla devuelve `EDI-NO-ADMITIDA` con motivo `tabla-sin-columnas`.

### Operaciones sobre columnas desde la interfaz (RF-055h)

La interfaz usa `EdicionService.Proponer` con `elementoId` de la columna de la escena y `tipo`: `renombrar-columna` (`parametros.nombre`), `cambiar-tipo` (`parametros.tipo`), `cambiar-nulabilidad` (`parametros.nulable`, `"true"` o `"false"`) o `borrar-columna`. El tipo y la nulabilidad vigentes se leen de `ModeloService.DetalleTablas`. No hay métodos ni DTO nuevos.

### Expresiones que usan una columna renombrada (RF-055i)

En `renombrar-columna`, `editing.EditorDBML.Proponer` busca el nombre anterior en las expresiones entre acentos graves y las devuelve en `CambiosDocumento.ExpresionesAfectadas`, en el orden de la fuente y sin reescribirlas. La `PropuestaEdicionDTO` las publica en `expresionesAfectadas[]` (`origen`: tabla o `~parcial`; `expresion`: texto en una línea, sin los acentos graves) con `requiereRevision: true`, aunque solo cambie la definición. `Aplicar` exige `confirmarAfectadas: true` si `tablasAfectadas[]` o `expresionesAfectadas[]` no están vacías; sin él devuelve `EDI-REQUIERE-CONFIRMACION`, no cambia la fuente y conserva la propuesta.

### Renombrado de tablas incluidas en un `TableGroup` (RF-049)

Las entradas de `TableGroup` que nombran la tabla son ocurrencias inequívocas de `EdicionService.Renombrar`. Las escritas con el alias no cambian.

### Renombrado de tablas nombradas en `records` (RF-055j)

El nombre de la tabla en la cabecera de un bloque `records [esquema.]tabla(columnas)` de primer nivel es una ocurrencia inequívoca de `EdicionService.Renombrar`. Las cabeceras escritas con el alias, los datos y las columnas no cambian. No hay métodos, DTO ni códigos nuevos.

## ModeloService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Sugerencias(documentoId, revision)` | — | `SugerenciaDTO[]` | `DOC-REVISION-OBSOLETA` |
| `DecidirSugerencia(id, decision)` | `aceptar`, `rechazar` u `ocultar` | `SugerenciaDTO` | `DBML-SUGERENCIA-DESCONOCIDA` |
| `Explorar(e)` | `ExploracionDTO` | `{tablas[], relaciones[]}` como previsualización, sin efectos | `VAL-TOPE-SUPERADO` |
| `GuardarVista(v)` | `VistaGuardadaDTO`. Al tener éxito emite `modelo:vista` ([contrato de 005](../../005-lienzo/contracts/servicios.md)) | `{vistaId}` | `PRY-*` |
| `VistasGuardadas(documentoId)` | — | `{id, nombre, modalidad}[]` de las vistas legibles del documento, para el explorador (002 T044). No analiza la fuente ni exige revisión; sirve también para un documento sin abrir | — |
| `RenombrarVista(documentoId, vistaId, nombre)` | Nombre recortado, no vacío, hasta 256 bytes; puede repetirse ([RF-061c](../../014-ingenieria-inversa/spec.md), aprobado el 22-12-2026). Sin revisión: vale con el documento sin abrir | — | `DBML-VISTA-NOMBRE-VACIO`, `DBML-VISTA-DESCONOCIDA`, `DBML-VISTA-SIN-PROYECTO`, `DOC-SOLO-LECTURA`, `POL-*`, `PRY-*` |
| `BorrarVista(documentoId, vistaId)` | Quita la entrada del manifiesto y `vistas/<id>.json`; si falla, no cambia nada. Sin revisión ([RF-061c](../../014-ingenieria-inversa/spec.md)). Como `RenombrarVista`, al tener éxito emite `modelo:vista` ([contrato de 005](../../005-lienzo/contracts/servicios.md)) | — | `DBML-VISTA-DESCONOCIDA`, `DBML-VISTA-SIN-PROYECTO`, `DOC-SOLO-LECTURA`, `POL-*`, `PRY-*` |
| `DiferenciasVista(vistaId)` | — | Altas y bajas propuestas para una vista dinámica | — |
| `NivelDetalle(documentoId, vistaId?, cambio)` | global o por tabla | `NivelDetalleDTO` | — |
