# Contrato · Ingeniería inversa

Versión 2 · 014 · [Modelo de datos](../data-model.md)

## IngenieriaInversaService

| Método | Salida | Errores |
|---|---|---|
| `Explorar(conexionId)` | Árbol de esquemas y objetos | Clases de 013 |
| `Proponer(conexionId, perfil)` | `ImportacionPropuestaDTO`: objetos, dependencias añadidas y partes no leídas | `RI-SELECCION-VACIA` |
| `Confirmar(propuestaId, conservarDefiniciones)` | Documentos y vistas creados | `RI-PROPUESTA-CADUCADA` |
| `Comparar(documentoId)` | `DiferenciaDTO[]` con renombrados propuestos | — |
| `AplicarDiferencias(documentoId, seleccion, renombrados)` | Revisión nueva y punto previo | `DOC-CONFLICTO` |
| `Linaje(objetoId, sentido, profundidad)` | Grafo de linaje | — |
| `Programar(…)`, `Pausar(…)` y `Reanudar(…)` | Próximas ejecuciones en hora local, con fecha y zona | `PRG-INTERVALO-NO-VALIDO`, `PRG-ZONA-NO-VALIDA`, `PRG-SIN-CALENDARIO` |

`AplicarDiferencias` admite `simular` (lista lo afectado sin cambiar nada) y `bajasConfirmadas`: la baja de un objeto no leído (esquema sin permiso, categoría sin soporte) solo se aplica si la persona la confirma (D-EJ-03). `Comparar` devuelve `noLeidas` y `pendientes`. Sin importación del documento, `RI-SIN-IMPORTACION`; sin bases configuradas, `RI-NO-DISPONIBLE`.

## AvisosService

| Método | Salida |
|---|---|
| `Listar(filtro)` | Avisos pendientes e historial |
| `Resolver(id, motivo)` y `Descartar(id, modo, hasta?)` | — |
| `Reglas(proyecto)`, `GuardarRegla(r)`, `BorrarRegla(id)` (añadido en la versión 2), `Exclusiones(proyecto)` y `BorrarExclusion(id)` | — |

Eventos: `avisos:cambio` (contadores por proyecto) y `comprobacion:estado`.
