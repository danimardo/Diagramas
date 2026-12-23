# Contrato · Búsqueda, reglas y correcciones

Versión 1 · 004 · [Modelo de datos](../data-model.md). Reglas comunes del [contrato de 001](../../001-infraestructura/contracts/servicios.md).

## BusquedaService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Buscar(c)` | `ConsultaBusquedaDTO` | `{operacionId}` | `BUS-REGEX-NO-VALIDA`, `VAL-TOPE-SUPERADO` |
| `Resultado(operacionId)` | — | `ResultadoBusquedaDTO` | `BUS-OPERACION-DESCONOCIDA` |
| `Cancelar(operacionId)` | — | — | — |

Evento `busqueda:progreso` con `{operacionId, encontrados}`, solo como aviso. Una búsqueda nueva desde la misma actividad cancela la anterior.

## Diagnósticos y reglas

| Método | Salida |
|---|---|
| `ReglasService.Listar(lenguaje)` | `ReglaCalidadDTO[]` con su estado de activación |
| `ReglasService.Activar(lenguaje, codigo, activa)` | `ReglaCalidadDTO`; `REGLA-NO-DESACTIVABLE` si la regla no se puede desactivar |

La activación se guarda en el almacén de preferencias de 001 (004 T062) y sobrevive al reinicio. `Activar` devuelve `PRF-SOLO-LECTURA` o `PRF-ALMACEN-NO-DISPONIBLE` si no se puede guardar, y no cambia nada. La interfaz oculta los diagnósticos de una regla desactivada en el editor y en Problemas.

Los diagnósticos viajan en `ResultadoEscenaDTO` de 003; 004 no añade otro canal.

## CorreccionesService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Proponer(documentoId, revision, codigos[])` | — | `CorreccionDTO[]` con la diferencia de cada una | `DOC-REVISION-OBSOLETA` |
| `Aplicar(documentoId, revision, correcciones[])` | identificadores elegidos | `{revision}` | `DOC-REVISION-OBSOLETA`, `COR-YA-NO-APLICABLE` |

## Interfaz que implementan 006 a 009

```text
type Lenguaje interface {
    Simbolos(fuente) []Simbolo
    Reglas() []ReglaCalidad
    Correcciones(fuente, diagnosticos) []Correccion
}
```
