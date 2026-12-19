# Contrato · Ingeniería inversa

Versión 1 · 014 · [Modelo de datos](../data-model.md)

## IngenieriaInversaService

| Método | Salida | Errores |
|---|---|---|
| `Explorar(conexionId)` | Árbol de esquemas y objetos | Clases de 013 |
| `Proponer(conexionId, perfil)` | `ImportacionPropuestaDTO`: objetos, dependencias añadidas y partes no leídas | `RI-SELECCION-VACIA` |
| `Confirmar(propuestaId, conservarDefiniciones)` | Documentos y vistas creados | `RI-PROPUESTA-CADUCADA` |
| `Comparar(documentoId)` | `DiferenciaDTO[]` con renombrados propuestos | — |
| `AplicarDiferencias(documentoId, seleccion, renombrados)` | Revisión nueva y punto previo | `DOC-CONFLICTO` |
| `Linaje(objetoId, sentido, profundidad)` | Grafo de linaje | — |
| `Programar(…)`, `Pausar(…)` y `Reanudar(…)` | Próximas ejecuciones en hora local | — |

## AvisosService

| Método | Salida |
|---|---|
| `Listar(filtro)` | Avisos pendientes e historial |
| `Resolver(id, motivo)` y `Descartar(id, modo, hasta?)` | — |
| `Reglas()`, `GuardarRegla(r)`, `Exclusiones()` y `BorrarExclusion(id)` | — |

Eventos: `avisos:cambio` (contadores por proyecto) y `comprobacion:estado`.
