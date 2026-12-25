# Contrato · Edición bidireccional

Versión 2 · 010 (21-12-2026: `DeshacerOperacion`, `noLeidos` y pasos en `Previsualizar` y `Restaurar`) · [Modelo de datos](../data-model.md)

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
| `DeshacerOperacion(operacionId)` | la `operacionId` de `Aplicar` | `{revisiones{}, operacionId}` | `HIS-GRUPO-DIVERGENTE` con `documentoId`, `DOC-SIN-HISTORIAL`, `DOC-SOLO-LECTURA`, `POL-RESTRINGIDO` |

- **Geometría en la fuente (T023).** `mover` y `redimensionar` admiten `geometrias[]` con varios elementos a la vez: exigen la revisión vigente y producen un solo grupo de cambios y de deshacer. La respuesta indica en `sinForma` los elementos que la fuente no puede guardar (sin BPMN DI o sintaxis textual) y que van al complemento; `soloComplemento` si no se escribe nada.
- **Aplicación inmediata.** Una propuesta de un solo documento, sin regeneración ni ambigüedad, se aplica sin diálogo y se puede deshacer.
- **Revisión previa.** Las demás pasan por UI-SCR-008.
- **Deshacer conjunto.** Decisión del promotor del 21-12-2026 (T010). `DeshacerOperacion` revierte la operación en todos sus documentos, también si se aplicó en varios grupos, o en ninguno. Si un documento cambió después, informa de cuál y no toca nada.
- **Ámbito `proyecto`.** Carga en memoria los documentos del proyecto que no estaban abiertos. Los que no se pueden leer salen en `noLeidos[{documentoId, motivo}]` y la propuesta pasa por revisión.
- **Tablas afectadas (RF-055f de [006](../../006-dbml/spec.md), 22-12-2026).** `PropuestaEdicionDTO` incluye `tablasAfectadas[]`; si no está vacía, `Aplicar` exige `confirmarAfectadas: true` en su entrada y sin él devuelve `EDI-REQUIERE-CONFIRMACION` sin cambios.
- **Punto recuperable.** Aplicar un renombrado crea antes un punto `previo-a-operacion` en cada documento (RF-049).
- **Caducidad.** Una propuesta caduca si cambia la revisión de alguno de sus documentos.

## HistorialService

Se amplía el de 002 con `Entradas(documentoId)`, que devuelve `EntradaHistorialDTO[]` (`puntoId?`, `grupo`, `origen`, `ambito`, `descripcion?`, `instante?`, `actual`, `deshecha`, `disponible`), del paso más reciente al más antiguo. `Previsualizar` y `Restaurar` siguen siendo los de 002 y aceptan también el `puntoId` de una entrada; un paso retirado por retención devuelve `DOC-SIN-HISTORIAL`. Los pasos del complemento visual no llevan `puntoId`.
