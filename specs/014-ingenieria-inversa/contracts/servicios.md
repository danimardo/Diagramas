# Contrato · Ingeniería inversa

Versión 4 · 014 · [Modelo de datos](../data-model.md)

## IngenieriaInversaService

| Método | Salida | Errores |
|---|---|---|
| `Explorar(conexionId)` | Árbol de esquemas y objetos | Clases de 013 |
| `Proponer(conexionId, perfil)` | `ImportacionPropuestaDTO`: objetos, dependencias añadidas y partes no leídas | `RI-SELECCION-VACIA` |
| `Confirmar(propuestaId, conservarDefiniciones)` | Documentos y vistas creados | `RI-PROPUESTA-CADUCADA` |
| `Comparar(documentoId)` | `DiferenciaDTO[]` con renombrados propuestos | — |
| `AplicarDiferencias(documentoId, seleccion, renombrados)` | Revisión nueva y punto previo | `DOC-CONFLICTO` |
| `Linaje(objetoId, sentido, profundidad)` | Grafo de linaje | — |
| `VistasBase(documentoId)` (versión 4) | Vistas y vistas materializadas de la importación: `id`, `esquema`, `nombre`, `materializada`, `columnas` (`id`, `nombre`, `tipo`) y `dependeDe` (identificadores de tablas y vistas), sin definiciones y sin consultar la base. Sin importación, lista vacía | — |
| `Definiciones(documentoId)` (versión 3) | `{conservadas, cantidad}`, sin texto y sin consultar la base | `RI-SIN-IMPORTACION` |
| `RetirarDefiniciones(documentoId)` (versión 3) | El mismo estado tras retirarlas; conserva estructura y linaje; repetirlo no cambia nada | `RI-SIN-IMPORTACION`, `RI-SOLO-LECTURA` (la referencia está en un proyecto que no admite escritura) |
| `Programar(…)`, `Pausar(…)` y `Reanudar(…)` | Próximas ejecuciones en hora local, con fecha y zona | `PRG-INTERVALO-NO-VALIDO`, `PRG-ZONA-NO-VALIDA`, `PRG-SIN-CALENDARIO` |

`AplicarDiferencias` admite `simular` (lista lo afectado sin cambiar nada) y `bajasConfirmadas`: la baja de un objeto no leído (esquema sin permiso, categoría sin soporte) solo se aplica si la persona la confirma (D-EJ-03). `Comparar` devuelve `noLeidas` y `pendientes`. Sin importación del documento, `RI-SIN-IMPORTACION`; sin bases configuradas, `RI-NO-DISPONIBLE`.

## AvisosService

| Método | Salida |
|---|---|
| `Listar(filtro)` | Avisos pendientes e historial |
| `Resolver(id, motivo)` y `Descartar(id, modo, hasta?)` | — |
| `Reglas(proyecto)`, `GuardarRegla(r)`, `BorrarRegla(id)` (añadido en la versión 2), `Exclusiones(proyecto)` y `BorrarExclusion(id)` | — |
| `ConfiguracionRecordatorios()` (versión 3) | Las cuatro importancias con sus horas; `0` es sin recordatorio, el valor inicial |
| `ConfigurarRecordatorio({importancia, horas})` (versión 3) | — ; de `0` a `8760` horas, para todos los proyectos de la cuenta; fuera de rango, `AVI-RESOLUCION-NO-VALIDA` |

Las notificaciones del sistema por importancia son preferencias de [001](../../001-infraestructura/contracts/servicios.md): `notificarAlta`, `notificarMedia`, `notificarBaja` (inicial `activado`) y `notificarInformativa` (inicial `desactivado`).

Eventos: `avisos:cambio` (contadores por proyecto), `comprobacion:estado` y `aviso:abrir-comparacion` (`proyectoId`, `avisoId`), que se emite al pulsar la notificación del sistema.

## Referencia de la importación (decisión del 21-12-2026)

La referencia de cada documento importado se guarda en el proyecto, en `ingenieria/<documentoId>.json`, para que otra persona pueda comparar. Contiene nombres, estructura y, si se pidió, definiciones; nunca credenciales, cadena de conexión, servidor ni usuario. Se escribe con escritura atómica dentro de la raíz del proyecto y, en un paquete, se reempaqueta como el resto de operaciones de 002. Las programaciones y los ajustes locales siguen en la cuenta. Códigos de la referencia: `RI-REFERENCIA-NO-VALIDA` (identificador de documento que no sirve como nombre de archivo), `RI-REFERENCIA-ILEGIBLE` y `RI-REFERENCIA-POSTERIOR` (formato más nuevo: se informa y no se reescribe). Sin proyecto abierto, en solo lectura o en una copia duplicada, la referencia queda en la cuenta y el proyecto no se modifica (D-EJ-16).
