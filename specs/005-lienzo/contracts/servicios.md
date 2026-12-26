# Contrato · Complemento visual, estilos y distribución

Versión 1 · 005 · [Modelo de datos](../data-model.md)

## ComplementoService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Obtener(documentoId, vistaId?)` | — | `ComplementoDTO` | `CMP-ILEGIBLE` |
| `AplicarCambiosVisuales(c)` | `{documentoId, vistaId?, revisionVisualBase, cambios[], grupo}` | `{revisionVisual}` | `CMP-REVISION-OBSOLETA`, `CMP-COLOR-SIN-CONTRASTE`, `CMP-ELEMENTO-DESCONOCIDO` |
| `ResolverEstilo(documentoId, vistaId?, elementoId)` | — | `ValorResueltoDTO[]` con su origen | — |
| `QuitarAjuste(documentoId, vistaId?, elementoId, propiedad)` | — | `{revisionVisual}` | — |

Añadidos por delegación el 21-12-2026 (T008, T009):

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Deshacer(documentoId)` y `Rehacer(documentoId)` | — | `{revisionVisual}` | `HIS-SIN-HISTORIAL` |

Los métodos reciben un único DTO con los campos indicados (convención de `services/`). `vistaId` selecciona la capa de una vista guardada para `ajuste` y `quitar-ajuste`. Los cambios son `posicion`, `tamano`, `fijado`, `ajuste`, `quitar-ajuste`, `restablecer`, `quitar-geometria` (retira posición y tamaño guardados de un elemento cuya geometría pasa a la fuente, 010 T023), `asignar-estilo`, `definir-estilo`, `quitar-estilo`, `definir-regla` y `quitar-regla`. Errores nuevos: `CMP-SOLICITUD-NO-VALIDA`, `CMP-SOLO-LECTURA` y `CMP-ESCRITURA`. `CMP-ELEMENTO-DESCONOCIDO` se devuelve cuando el identificador no tiene la forma de RF-100; la existencia en la escena no se comprueba (el complemento conserva identificadores de elementos que ya no existen). El deshacer del complemento tiene su propio ámbito en el historial de 002 (`ambito = complemento`, `origen = lienzo`): el orden cronológico común con el código queda como propuesta para 002.

Añadidos el 26-12-2026 (RF-043a, RF-044a):

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Estilos(documentoId)` | — | `{ambito, huella, soloLectura, estilos[], reglas[]}`; `ambito` es `proyecto` o `documento` | `CMP-ILEGIBLE` |
| `GuardarEstilos(e)` | `{documentoId, huella, estilos[{id,nombre,propiedades}], reglas[{campo,valor,estilo}]}`: el conjunto entero | el mismo `EstilosDTO` | `CMP-REVISION-OBSOLETA`, `CMP-SOLICITUD-NO-VALIDA`, `CMP-SOLO-LECTURA`, `CMP-COLOR-SIN-CONTRASTE`, `CMP-ESCRITURA` |

`Obtener` sigue devolviendo solo el complemento del documento; `asignar-estilo` admite también los estilos del proyecto y `ResolverEstilo` combina ambos. Un valor de `relleno`, `borde`, `texto` o `grosor` que no sea un token, un color `#RGB`/`#RRGGBB` o un número de 0 a 16 se ignora al resolver.

**Persistencia.** El complemento se escribe junto a la fuente (`nombre.ext.diagramas.json`, RF-045) con reemplazo atómico. Posiciones en `posiciones`; tamaño, fijado, estilo asignado y ajustes manuales en `estilos[id]`; reglas, estilos reutilizables y ajustes de vista en la entrada reservada `estilos["$visual"]`. Lo desconocido se conserva. Un complemento ilegible o de formato posterior no se sobrescribe.

Los cambios visuales nunca modifican la fuente y se registran en el historial de 002 con `origen = lienzo`.

## DistribucionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Distribuir(s)` | `SolicitudDistribucionDTO` (`documentoId`, `revision`, `vistaId?`, `modo`, `alcance`, `seleccion[]`, `fijados[]`) | `{operacionId}` | `DIS-REVISION-OBSOLETA`, `REN-TOPE-SUPERADO` (más de 200 elementos en el alcance, RF-107a), `DIS-SOLICITUD-NO-VALIDA` |
| `Resultado(operacionId)` | — | `{terminada, estado, codigo?, posiciones{}, desplazamientoMedio, cruces, crucesAntes}`; `estado` es `terminada`, `cancelada` o `fallida` | `REN-OPERACION-DESCONOCIDA` |
| `Aplicar(operacionId)` | — | `{revisionVisual}`, un único grupo de deshacer; en la reorganización completa, con versión previa (etiqueta `antes-de-reorganizar`) | `DIS-YA-NO-APLICABLE` (cambió el texto o el complemento, ya aplicada, cancelada o fallida) |
| `Cancelar(operacionId)` | — | — | — |

## VentanaLienzoService (T012, 21-12-2026)

Hay una sola ventana de lienzo y sigue al documento activo de la principal. Go guarda el estado compartido; no se persiste.

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Estado()` | — | `{disponible, abierta, documentoId, lenguaje, soloLectura, seleccion[], origen}` | — |
| `Abrir(a)` | `{titulo}` ya traducido | — | `VEN-NO-DISPONIBLE`, `VEN-SOLICITUD-NO-VALIDA` |
| `Cerrar()` | — | — | — |
| `FijarDocumento(documentoId)` | vacío si no hay documento activo | — | `DOC-NO-ENCONTRADO` |
| `FijarSeleccion(s)` | `{documentoId, elementos[], origen}`; `origen` es `principal` o `lienzo` | — | `VEN-SOLICITUD-NO-VALIDA` |
| `Escena(documentoId)` | — | `ResultadoEscenaDTO` con la última escena, sin pedir otra | `DOC-NO-ENCONTRADO` |

Eventos: `lienzo:ventana` lleva el estado completo y `lienzo:complemento` lleva `{documentoId, revisionVisual}` tras cada cambio del complemento. `modelo:vista` lleva `{documentoId, vistaId, borrada}` tras guardar, renombrar o borrar una vista ([RF-061c](../../014-ingenieria-inversa/spec.md)): la ventana del lienzo relee su selector y, si la borrada era la abierta, la deja como vista de trabajo sin guardar; la principal relee además las vistas del explorador, también las creadas en la ventana del lienzo.

## Motor de distribución (Go, interno)

```text
type Distribuidor interface {
    Distribuir(ctx, Escena, SolicitudDistribucion) (Resultado, error)
}
```

Implementado sobre el anfitrión JS de 003 (D-005-1) en `internal/layout`; `Resultado` lleva `Posiciones`, `DesplazamientoMedio`, `Cruces` y `CrucesAntes`. Los elementos con padre (carriles, contenedores) no se distribuyen: viajan con su ancestro. Lo usan el escritorio y la CLI (012).
