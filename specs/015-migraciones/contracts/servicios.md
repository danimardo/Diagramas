# Contrato · Comparación y migraciones

Versión 1 · 015 · [Modelo de datos](../data-model.md) · [Equivalencias](equivalencias.md)

## ComparacionService

| Método | Salida | Errores |
|---|---|---|
| `Comparar(origen, destino, alcance)` | `ComparacionDTO` | `CMP-MOTOR-NO-ADMITIDO` |
| `Resolver(comparacionId, conflictos[], resolucion)` | — | — |
| `CompararVistas(vistaA, vistaB)` | Diferencias estructurales e informe exportable | — |
| `Correspondencias(…)`, `Vincular(…)`, `Publicar(…)`, `Exportar(…)` e `Importar(…)` | — | `CMP-CONJUNTO-CONFLICTO` |

## MigracionesService

| Método | Salida | Errores |
|---|---|---|
| `Preparar(comparacionId, destino, version)` | `MigracionDTO` con la estrategia recomendada y su motivo | — |
| `Configurar(migracionId, cambios)` | `MigracionDTO`; puede invalidar la simulación | — |
| `Simular(migracionId)` | `{tareaId}` y evento `simulacion:progreso`; cancelable | — |
| `DescartarSimulacion(migracionId)` | Registrado en el informe | — |
| `Generar(migracionId, ruta)` | `ConjuntoGeneradoDTO` | `MIG-SIMULACION-REQUERIDA`, `MIG-SIMULACION-OBSOLETA`, `MIG-NADA-GENERABLE` (conserva los anteriores) |

Ninguna operación abre conexiones ni ejecuta SQL.
