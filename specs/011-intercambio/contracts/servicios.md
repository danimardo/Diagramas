# Contrato · Intercambio y exportación

Versión 1 · 011 · [Modelo de datos](../data-model.md). Los casos de uso los comparte la CLI de 012.

## ExportacionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Planificar(solicitud)` | documentos o perfil, formatos y opciones | `PlanExportacionDTO`: páginas, avisos de legibilidad y memoria, y destinos | `EXP-COMBINACION-INVALIDA`, `EXP-PERFIL-EXCLUYE`, `EXP-TOPE-SUPERADO` |
| `Exportar(planId, confirmaciones)` | autorización de resultados parciales | `{tareaId}` y eventos `exportacion:progreso` | `EXP-PLAN-CADUCADO` |
| `Previsualizar(documentoId, opciones, pagina)` | — | imagen de la página | — |
| `Perfiles()`, `GuardarPerfil(perfil)` y `BorrarPerfil(nombre)` | — | — | `EXP-PERFIL-NO-VALIDO` |
| `Plantillas()` | — | `PlantillaDTO[]` | — |

Estados de resultado de RF-118. Con `strict`, cada salida afectada conserva su destino anterior: escritura en temporal y renombrado.

## ImportacionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Analizar(ruta, dialecto?)` | `.drawio`, `.xml` o `.sql` | `ImportacionPropuestaDTO` | `IMP-DIALECTO-AMBIGUO` (con candidatos), `IMP-XML-NO-VALIDO`, `IMP-TOPE-SUPERADO` |
| `Confirmar(propuestaId, seleccion, destino)` | objetos elegidos | documentos nuevos en el proyecto | `IMP-PROPUESTA-CADUCADA` |
| `ExportarDDL(documentoId, dialecto, ruta)` | — | avisos de construcciones sin equivalente | `DDL-DIALECTO-NO-ADMITIDO` |
| `ExportarDrawio(documentoId, ruta)` | — | pérdidas declaradas | — |

Ninguna operación ejecuta SQL ni abre conexiones.
