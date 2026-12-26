# Contrato · Comparación y migraciones

Versión 1 · 015 · [Modelo de datos](../data-model.md) · [Equivalencias](equivalencias.md)

## ComparacionService

| Método | Salida | Errores |
|---|---|---|
| `Comparar(origen, destino, alcance)` | `ComparacionDTO` | `CMP-MOTOR-NO-ADMITIDO`, `CMP-MODELO-CON-ERRORES` |
| `Resolver(comparacionId, conflictos[], resolucion)` | — | — |
| `CompararVistas(documentoId, vistaA, vistaB, ruta?)` | Diferencias estructurales, `fueraDeVista`, `sinConfirmar` e informe; con `ruta` absoluta lo escribe | `CMP-NO-ENCONTRADA`, `MIG-RUTA-NO-VALIDA` |
| `Correspondencias(…)`, `Vincular(…)`, `Publicar(…)`, `Exportar(…)` e `Importar(…)` | — | `CMP-CONJUNTO-CONFLICTO`, `CMP-CONJUNTO-NO-VALIDO` |

### Comparaciones guardadas (RF-062j)

| Método | Salida | Errores |
|---|---|---|
| `Guardar(proyectoId, comparacionId, nombre)` | `{id, nombre, creada}` | `CMP-NOMBRE-NO-VALIDO` (vacío o de más de 120 caracteres), `CMP-NO-ENCONTRADA` |
| `Guardadas(proyectoId)` | Lista, la más reciente primero | — |
| `Abrir(proyectoId, id)` | `{id, nombre, creada, comparacion}` sin leer ninguna fuente | `CMP-NO-ENCONTRADA` |

Se guardan en `comparaciones/<id>.json` del proyecto. La comparación reabierta no está viva: `Resolver`, `Correspondencias` y `Preparar` responden `CMP-NO-ENCONTRADA`. Las partes de `estructura` llevan además `atributos` con las propiedades comparadas (tipo, nulo, predeterminado, columnas, referencia o definición).

### Estructura para el gráfico (RF-062i)

`ComparacionDTO.estructura` lleva `antes` y `despues`: objetos `{id, tipo, nombre, partes[{id, tipo, nombre, detalle?, referencia?}]}`, ordenados por nombre, con las columnas en su orden. En dos lados son el destino (estado actual) y el origen (modelo), completados como en la comparación; a tres versiones, la base de datos y el modelo. `DiferenciaCmpDTO.antesId` es el identificador en el estado actual cuando no coincide con `objeto`.

### Tres versiones (RF-060)

`Comparar` admite `base = {tipo: "importacion", documentoId}`: la importación original de 014 del mismo documento que `origen`, con `destino` en la conexión de la que salió. Si no hay importación o la conexión es otra, `CMP-SIN-IMPORTACION`; si `origen` o `destino` no son de esos tipos, `CMP-ORIGEN-NO-ADMITIDO`.

- **Local.** Solo lo que cambió entre la importación leída como modelo y el modelo actual, llevado sobre la importación. Lo que el DBML comparado no expresa (vistas, rutinas, índices, únicas, nulos, predeterminados) no figura como cambio local.
- **Remoto.** El catálogo actual filtrado con el perfil de la importación; las partes no leídas no infieren bajas.
- **Resumen.** `ComparacionDTO.resumenMigracion` lista cada cambio y conflicto con `consecuencia` (`operacion`, `solo-modelo`, `pendiente` o `sin-operacion`) y, si no genera operación, `motivo` (`ya-coincide`, `indice-o-unica-no-escrita`, `renombrado-sin-confirmar`, `tabla-no-esta-en-la-base` o `manual-no-aplicable`). Se recalcula al resolver.
- **Valor manual.** Solo se aplica a `tipo`, `nula` (`true` o `false`) y `predeterminado` (sin `;`, comentarios ni saltos de línea). En otro caso el conflicto queda `sin-operacion` con `manual-no-aplicable`.
- **Migración.** `Preparar` construye las operaciones del estado de la base de datos (remoto) al estado resuelto (remoto más los cambios locales y los conflictos `local` o `manual`). Los renombrados locales quedan fuera (`pendiente`, `renombrado-sin-confirmar`): a tres versiones no hay dónde confirmarlos (propuesta sin aprobar). El objetivo conserva los índices y únicas de la base de datos que el modelo no escribe. Si después cambia el modelo, la migración queda desfasada y hay que volver a comparar.

### Actualizar el modelo (RF-060b)

| Método | Salida | Errores |
|---|---|---|
| `ProponerModelo({comparacionId})` | `{propuestaId, cambios[{id, objeto, aspecto, antes, despues}], manuales[{id, objeto, aspecto, motivo}]}` sin escribir nada; `propuestaId` vacío si no hay nada que escribir | `CMP-NO-ENCONTRADA`, `CMP-ORIGEN-NO-ADMITIDO` (no es a tres versiones), `CMP-MODELO-CERRADO`, `CMP-MODELO-CAMBIADO`, `CMP-MODELO-CON-ERRORES`, `DOC-SOLO-LECTURA`, `DOC-CONFLICTO` |
| `AplicarModelo({propuestaId})` | `{operacionId}`; una sola operación que se puede deshacer | `EDI-PROPUESTA-DESCONOCIDA`, `EDI-PROPUESTA-CADUCADA`, `DOC-SOLO-LECTURA`, `DOC-CONFLICTO` |
| `DeshacerModelo({operacionId})` | — | `HIS-GRUPO-DIVERGENTE` si el documento cambió después |
| `DescartarModelo({propuestaId})` | — | — |

`ProponerModelo` y `AplicarModelo` exigen el permiso de editar (modo restringido). `motivo` es uno de `renombrado`, `clave-primaria`, `no-se-escribe`, `no-esta-en-el-modelo`, `ya-existe`, `tabla-parcial`, `enumeracion`, `comentarios`, `ajustes-en-varias-lineas`, `en-uso`, `cambios-locales`, `con-filas`, `tabla-sin-columnas`, `valor-no-escribible`, `ambiguo` y `no-verificado`. Las reglas están en `internal/editing`. Ningún método conecta ni ejecuta SQL.

### Vistas guardadas (RF-062a, RF-062b)

Se comparan las tablas que están en las dos vistas. Las que un filtro deja fuera de una van en `fueraDeVista` y las que una vista nombra y el modelo ya no tiene en `sinConfirmar`; ninguna de las dos es una baja (CA-062b).

Si un origen es un modelo DBML, `ComparacionDTO.noComparados` lleva los códigos `vistas`, `accionesForaneas`, `indicesNoEscritos`, `unicasNoEscritas`, `nulosNoEscritos` y `predeterminadosNoEscritos` (RF-062h).

`Correspondencias` recibe una `accion`:

| Acción | Efecto |
|---|---|
| `listar` | Devuelve las propuestas de la comparación y los conjuntos del proyecto y de la biblioteca. |
| `confirmar`, `pendiente` | Decide una propuesta por `diferenciaId`. `pendiente` deshace un vínculo manual. |
| `enlazar` | Vincula `origen` (elemento actual) con `destino` (elemento del modelo) del mismo tipo y vuelve a comparar sus partes. |
| `guardar` | Crea un conjunto (`nombre`, `ubicacion`) con las correspondencias confirmadas. |
| `aplicar` | Aplica `conjuntoId`. Con `simular`, solo muestra el efecto. Devuelve `aplicadas`, `conflictos` y `pendientes`. Un conflicto solo cambia si su origen está en `origenes`. |
| `excepcionar` | Cambia una correspondencia de un conjunto del proyecto sin tocar la biblioteca. |
| `eliminar` | Borra el conjunto elegido. La interfaz pide confirmación. |

## MigracionesService

| Método | Salida | Errores |
|---|---|---|
| `Preparar(comparacionId, destino, version)` | `MigracionDTO` con la estrategia recomendada y su motivo | — |
| `Configurar(migracionId, cambios)` | `MigracionDTO`; puede invalidar la simulación y recalcularla en segundo plano. `recalculoManual` y `umbralSegundos` son excepciones locales y no cambian el proyecto; `restablecerModo` y `restablecerUmbral` las quitan y vuelve el ajuste general de Preferencias (RF-018a). `MigracionDTO` indica `origenModo` y `origenUmbral` (proyecto, general o predeterminado) y `ofertaManual` (la simulación anterior superó el umbral: solo se ofrece pasar a manual, nunca cambia el modo, RF-063q) | — |
| `Simular(migracionId)` | `{tareaId}` y evento `simulacion:progreso` (`en-curso`, `lenta`, `completada` o `cancelada`); cancelable | `MIG-ORIGEN-CAMBIADO` |
| `DescartarSimulacion(migracionId)` | Registrado en el informe | — |
| `Generar(migracionId, ruta)` | `ConjuntoGeneradoDTO` | `MIG-SIMULACION-REQUERIDA`, `MIG-SIMULACION-OBSOLETA`, `MIG-NADA-GENERABLE` (conserva los anteriores) |

Ninguna operación abre conexiones ni ejecuta SQL.

> D-EJ-11: sin SQL principal generable, `Generar` devuelve `ConjuntoGeneradoDTO` con `nadaGenerable=true` y `codigo=MIG-NADA-GENERABLE` (con el informe y la revisión manual) en vez de un error sin cuerpo. Con ruta, escribe esos dos archivos en `migracion-<id>/informe-sin-sql/` y conserva los archivos anteriores.
