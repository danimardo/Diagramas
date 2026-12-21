# Contrato · Comparación y migraciones

Versión 1 · 015 · [Modelo de datos](../data-model.md) · [Equivalencias](equivalencias.md)

## ComparacionService

| Método | Salida | Errores |
|---|---|---|
| `Comparar(origen, destino, alcance)` | `ComparacionDTO` | `CMP-MOTOR-NO-ADMITIDO`, `CMP-MODELO-CON-ERRORES` |
| `Resolver(comparacionId, conflictos[], resolucion)` | — | — |
| `CompararVistas(vistaA, vistaB)` | Diferencias estructurales e informe exportable | — |
| `Correspondencias(…)`, `Vincular(…)`, `Publicar(…)`, `Exportar(…)` e `Importar(…)` | — | `CMP-CONJUNTO-CONFLICTO`, `CMP-CONJUNTO-NO-VALIDO` |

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
