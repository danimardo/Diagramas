# Contrato · Servicios de proyectos y documentos

Versión 1 · 002 · [Modelo de datos](../data-model.md) · Errores estables y política de campos desconocidos según el [contrato de 001](../../001-infraestructura/contracts/servicios.md).

## DocumentosService

Dueño de la fuente en memoria y de su revisión (R-006). Consumido por 004, 005, 007 a 010.

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Abrir(ref)` | `{proyectoId?, documentoId?, rutaLocal?}` | `DocumentoDTO{id, nombre, tipo, revision, texto, estado, soloLectura?}` | `DOC-NO-ENCONTRADO`, `DOC-SIN-PERMISO`, `VAL-TOPE-SUPERADO` |
| `Nuevo(tipo, ejemplo)` | `{tipo, ejemplo?}`; `ejemplo` es el idioma del ejemplo (`es`, `en`, `pt` o `fr`) y sin él empieza en blanco | `DocumentoDTO` («Sin título N», `limpio`) | `DOC-TIPO-NO-ADMITIDO`, `DOC-EJEMPLO-NO-ADMITIDO` |
| `AplicarCambios(cambio)` | `{documentoId, revisionBase, cambios[{desde, hasta, texto}], grupo, origen}` | `{revision}` | `DOC-REVISION-OBSOLETA`, `DOC-SOLO-LECTURA`, `VAL-TOPE-SUPERADO` |
| `PasarAUTF8(id)` | `{documentoId}` | `{revision}` | `DOC-SOLO-LECTURA`. Cambia la declaración de un `.bpmn` de ISO-8859-1 a UTF-8 tras `DOC-CARACTER-NO-ADMITIDO` al guardar; no guarda (decisión del promotor del 21-12-2026) |
| `Deshacer(id)` y `Rehacer(id)` | `{documentoId}` | `{revision}` | `DOC-SIN-HISTORIAL` |
| `Guardar(id)` | `{documentoId}` | `ResultadoGuardadoDTO` | `DOC-CONFLICTO`, `DOC-SIN-PERMISO`, `DOC-SIN-ESPACIO` |
| `GuardarComo(id, destino)` | `{documentoId, destino}` | `ResultadoGuardadoDTO` | Los de Guardar y `DOC-RUTA-NO-VALIDA` |
| `GuardarAlcance(alcance)` | `{alcance: todo, proyecto o ventana, id?}` | `ResultadoGuardadoDTO[]` por documento | Se informa por documento (RF-014) |
| `ResolverConflicto(id, accion)` | `{documentoId, accion: recargar, sobrescribir, guardar-como o mas-tarde}` | `DocumentoDTO` | `DOC-CONFLICTO` si vuelve a cambiar |
| `Cerrar(ids, decision)` | `{documentos[], decision: guardar, mantener-borradores o descartar}` | `ResultadoCierreDTO` | `DOC-PROTECCION-NO-DISPONIBLE` (RF-008) |

- **Topes.** Hasta 1.000 cambios por llamada y hasta 16 MiB de texto por documento, a confirmar con D-002-2.
- **Unidades.** `desde` y `hasta` son posiciones en unidades de código UTF-16, como en CodeMirror y en los analizadores JS. Go las convierte a bytes UTF-8 con `internal/text` y rechaza con `TXT-POSICION-NO-VALIDA` una posición fuera del texto o entre las dos mitades de un par sustituto (T031, R1-04).
- **Orden.** Los cambios se aplican en el orden de llegada sobre la revisión base. Una respuesta tardía se reconoce por la revisión.
- **Guardar** no responde hasta terminar o fallar. «Guardado» nunca se emite antes de sustituir el archivo.

## ProyectosService

| Método | Salida | Errores |
|---|---|---|
| `AbrirCarpeta(ruta)` y `AbrirPaquete(ruta)` | `ProyectoDTO` con documentos, estado de confianza y vínculos pendientes | `PRY-*` del [manifiesto](manifiesto.md), `PRY-AJENO` |
| `Convertir(id, destino, incluirDefiniciones?)` | `ProyectoDTO` | `PRY-*` |
| `Recientes()` y `QuitarReciente(clave)` | `RecienteDTO[]` con disponibilidad y motivo | — |
| `Acceso(id)` y `ConcederAcceso(id, recurso, permisos)` | `AccesoDTO` | `PRY-RECURSO-DESCONOCIDO` |
| `Relocalizar(documentoId, ruta)` | `DocumentoDTO` | `DOC-NO-ENCONTRADO` |

## HistorialService

`Puntos(documentoId)`, `CrearPunto(documentoId, etiqueta)`, `Previsualizar(puntoId)` y `Restaurar(puntoId)`. Restaurar crea antes un punto `previo-a-operacion`.

Almacenamiento (RF-088, T086): `Almacenamiento()` devuelve `{bytes, proyectos: [{id, nombre, bytes, tipos: [{tipo, bytes}]}], limites: {dias, versiones, megabytes}}`; `id` vacío reúne los archivos sueltos y lo sin proyecto conocido, y un contenido compartido cuenta una vez, en el primer tipo que lo usa (manual, emergencia, borrador, deshacer, automatico). `PrevisualizarLiberacion({proyectos})` y `Liberar({proyectos})` devuelven `{puntos, bytes}` y solo quitan puntos automáticos. `PrevisualizarLimites(limites)` devuelve lo que quitaría la retención y `GuardarLimites(limites)` los guarda, los aplica y devuelve el almacenamiento (`HIS-LIMITE-NO-VALIDO`). Intervalos: 1 a 3650 días, 10 a 1000 versiones y 100 a 102400 MB. `Liberar` y `GuardarLimites` se bloquean en modo restringido.

Cachés en memoria (T093): `Caches()` devuelve `{dibujos, indices}` (análisis de dibujo conservados y documentos indexados para la búsqueda) y `LimpiarCaches()` los descarta y devuelve cuántos eran. No tocan archivos ni la base local y no se bloquean en modo restringido.

## RecuperacionService

`Pendientes()` lista las operaciones interrumpidas con el estado verificado de cada archivo. `Resolver(operacionId, accion)` acepta `completar`, `revertir` o `manual`, y solo ofrece las verificables (RF-090).

## CopiasService

`Crear(proyectoId)`, `Listar(proyectoId)`, `Verificar(copiaId)` y `Restaurar(copiaId, destino)`. Restaurar crea un proyecto independiente. `Ajustes(proyectoId)` devuelve `{activas, carpeta, carpetaEfectiva, cifrar, claveGuardada}` y `Configurar({proyectoId, activas, carpeta, cifrar, contrasena, guardarEnLlavero})` los guarda: cifrar exige `guardarEnLlavero`; `contrasena` vacía conserva la guardada; una `carpeta` elegida ha de ser absoluta, existir y estar fuera del proyecto (`COP-DESTINO-NO-VALIDO`). El evento `copia:fallo` usa `COP-ORIGEN-NO-DISPONIBLE` cuando falta la carpeta del proyecto.

## Eventos

| Evento | Carga | Uso |
|---|---|---|
| `documento:revision` | `{documentoId, revision, origen}` | Las vistas piden el texto si no originaron el cambio. |
| `documento:estado` | `{documentoId, estado, soloLectura, motivo?}` | Pestañas, explorador y banda de avisos. |
| `almacen:estado` | `{estado: normal, degradado o recuperado}` | RF-008. |
| `recuperacion:pendiente` | `{proyectos[]}` | UI-DEC-005. |
| `historial:limite` | `{soloProtegidos}` | RF-009, CA-009: banda de avisos mientras solo queden versiones protegidas por encima de un límite. Se repite cada 5 s mientras dure. |
| `copia:fallo` | `{proyectoId, nombre, codigo}` | RF-081: la copia automática falla. Se repite cada 5 s mientras dure; `codigo` vacío retira el aviso. |

Los eventos son avisos y el estado se consulta después (contrato de 001).

## Notas de implementación (T022, decididas por delegación)

- `GuardarAlcance` con `alcance: ventana` recibe `documentos[]`, porque la ventana es un concepto de la interfaz. Los documentos internos de un proyecto se escriben como una operación con diario; los vinculados y los sueltos, uno a uno.
- `AplicarCambios` devuelve `DOC-REVISION-OBSOLETA` sin los cambios intermedios; la vista vuelve a pedir el texto con `Abrir({documentoId})`.
- `ResolverConflicto` con `guardar-como` lleva `destino`.
- `Recientes` usa la ruta local como `clave`; la ruta no sale de la base local salvo hacia la propia interfaz.
- Códigos añadidos: `PRY-NO-ABIERTO` (proyecto no abierto en esta sesión), `DOC-ALCANCE-NO-VALIDO`, `DOC-DECISION-NO-VALIDA` y `REC-ACCION-NO-VALIDA` (opción no ofrecida por la verificación).
- Evento añadido `aplicacion:abrir` `{documentos[], proyectos[], fallidas}`: la composición lo emite con las rutas que reenvía otra instancia (T039).
- **SesionService** (añadido por delegación para PAR-028 y UI-TEST-013): `Guardar(SesionDTO)`, `Cargar() → SesionDTO` y `RecuperarBorrador(BorradorDTO) → DocumentoDTO`. `SesionDTO` tiene `pestanas[]` con `documentoId`, `activa` y `vista`: un objeto JSON opaco de hasta 64 KiB que la interfaz usa para reabrir la pestaña (referencia y selección). Solo existe la ventana `principal` mientras no haya varias ventanas; la reubicación por monitores de T017 queda sin conectar. `RecuperarBorrador` reabre un «Sin título» con su borrador más reciente y el mismo identificador, con cambios sin guardar; sin borrador devuelve `DOC-NO-ENCONTRADO`. Desde T084, con un documento ya abierto desde su archivo y sin cambios aplica encima su borrador más reciente sin escribir el archivo (queda `modificado`, o `en-conflicto` si el archivo se modificó después del borrador); sin borrador o sin diferencias lo devuelve igual. La `vista` puede llevar además `lienzo` (`{x, y, zoom}`) y `borrador` (la pestaña tenía cambios sin guardar).
- **Arranque y cierre silencioso (RF-006, RF-007, T084).** Con `inicio = bienvenida` solo se reabren las pestañas con `borrador` y los «Sin título», sin activarlas. Con `cierre = silencioso`, al recibir `ventana:cerrar` la interfaz cierra con `mantener-borradores` sin diálogo y llama a `PermitirCierre()`; si el almacén está degradado o algo no se puede cerrar, abre el diálogo. `Cerrar` con `mantener-borradores` devuelve `DOC-PROTECCION-NO-DISPONIBLE` cuando la base interna es temporal (RF-008).
- **Cierre de la ventana con cambios** (RF-007, por delegación): el gancho de cierre de la ventana cancela el cierre si hay documentos modificados, con fallo al guardar o en conflicto, y emite `ventana:cerrar` (`{documentos[]}`). La interfaz abre el diálogo de cierre agrupado con todos los documentos, guarda la sesión sin los descartados y llama a `SesionService.PermitirCierre()`, que autoriza y vuelve a cerrar la ventana. Si se cancela el diálogo, la ventana sigue abierta.
- **Versiones (RF-010, T045).** `Guardar`, `GuardarComo`, `GuardarAlcance`, `Cerrar` con `guardar` y `ResolverConflicto` con `sobrescribir` o `guardar-como` crean, si había cambios sin guardar, un punto `automatico` con etiqueta `guardado`. El guardado automático no. `ResolverConflicto` con `recargar` crea antes un punto `manual` `previo-a-operacion` con el texto local y no recarga si falla.
- **Proyecto duplicado (RF-015a, decidido por delegación, T042).** `AbrirCarpeta` y `AbrirPaquete` responden `PRY-DUPLICADO` (`parametros.ruta` y `parametros.nombre` de la copia ya abierta) si el identificador ya está abierto desde otra ruta que sigue existiendo; no se abre nada. `RutaDTO.copiaSoloLectura` confirma abrirlo como copia: `ProyectoDTO.copia` es verdadero, el proyecto y sus documentos tienen identificadores propios derivados de forma estable del original y de la ruta, los documentos llevan `soloLectura` con motivo `copia-duplicada` y `Convertir` y `Relocalizar` se rechazan. La sesión guarda `copia` en la referencia del proyecto para reabrirla sin aviso.
- **Preferencias de guardado (RF-002, RF-004, decidido por delegación, T041).** `PreferenciasDTO` añade `autoguardado` (`desactivado` o `activado`) e `intervaloGuardado` (`5`, `10`, `30`, `60` o `120`, en segundos).
- **Convertir (RF-096, T064).** Rechaza con `PRY-CON-CAMBIOS` si algún documento del proyecto abierto no está limpio; no crea nada. Si convierte, cierra los documentos del proyecto y la interfaz los reabre en la forma nueva. El original se conserva en su sitio. De carpeta a paquete, sin `incluirDefiniciones` las referencias `ingenieria/*.json` viajan sin definiciones SQL completas (014 RF-058) y una referencia que no se puede interpretar impide convertir (`RI-REFERENCIA-ILEGIBLE`).
- **Copias (RF-082, RF-083, T065).** `Crear` admite `cifrar`, `contrasena` (8 caracteres como mínimo) e `incluirVinculados`, desactivado por omisión. Solo entran los vinculados con ruta local y permiso de lectura (RF-022); `CopiaDTO.dependencias` cuenta los que quedan fuera (CA-082) y solo viene en la respuesta de `Crear`. La contraseña no se guarda ni se registra.

## ProyectosService: crear y ampliar proyectos (24-12-2026, RF-020a a RF-020c)

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `CrearProyecto` | `{ruta, nombre}` | `ProyectoDTO` | `PRY-RUTA-NO-VALIDA`, `PRY-CARPETA-NO-VACIA`, `PRY-NOMBRE-NO-VALIDO` |
| `ExplorarCarpeta` | `{ruta}` | `InventarioDTO{nombre, documentos[{ruta, tipo}], omitidos[{ruta, motivo}]}`. No escribe. | `PRY-RUTA-NO-VALIDA`, `PRY-YA-ES-PROYECTO`, `PRY-TOPE-SUPERADO` |
| `CrearDesdeCarpeta` | `{ruta, nombre, documentos[rutas]}` (las que se mostraron) | `ProyectoDTO` sin permisos concedidos (RF-022) | Los anteriores; una ruta que ya no está en el inventario responde `PRY-RUTA-NO-VALIDA` (`motivo: cambiado`) |
| `IncorporarDocumentos` | `{proyectoId, documentos[{documentoId, ruta, sobrescribir?}]}` | `IncorporacionDTO{proyecto, documentos[{anterior, documento}]}` | `PRY-DESTINO-EXISTE` (`parametros.rutas`, separadas por `\|`), `PRY-DUPLICADO`, `PRY-RUTA-NO-VALIDA`, `PRY-CON-CAMBIOS`, `DOC-SOLO-LECTURA` |

- Todo se valida en Go antes de escribir. Archivos y manifiesto se escriben con temporal y renombrado; si falla un paso, se deshacen los anteriores.
- Los documentos incorporados reciben identificador nuevo; el suelto se cierra y su archivo original no se modifica.
- El menú añade `nuevo-proyecto` y `anadir-a-proyecto` (condicional).
- **Copias automáticas (RF-081, T091).** Se revisa cada proyecto abierto al abrirlo y después cada minuto, en segundo plano. Se copia si están activadas, el contenido cambió desde la última copia automática (o desde la primera observación) y la última copia, manual o automática, tiene al menos 24 h. Tras un fallo se reintenta a los 10 min. No se copian los duplicados de solo lectura ni los proyectos en recuperación. Los ajustes viven en `preferencia_proyecto` y no viajan con el proyecto. La retención solo borra un archivo registrado cuya huella sigue siendo la que se escribió.

## Decisiones del 26-12-2026 (RF-020b, RF-081, RF-082)

- `CrearDesdeCarpeta` admite `concederLectura` y `concederEscritura`, desactivados por omisión. Escritura sin lectura se rechaza con `PRY-PERMISO-NO-VALIDO` antes de escribir nada.
- `AjustesCopiaDTO` añade `incluirDefiniciones` y `enOneDrive` (sobre la carpeta efectiva).
- `CopiasService.FijarDefiniciones({proyectoId, incluir})` guarda la elección en este equipo. Sin marcar, `Crear` y la copia automática quitan las definiciones SQL completas de `ingenieria/*.json`; una referencia ilegible queda fuera de la copia (informe: excluidos, motivo `referencia-ilegible`; sin permiso de lectura, inaccesibles, `sin-acceso`).
- `CopiaDTO.omitidos` (solo en la respuesta de `Crear`): `[{ruta, motivo}]` de las referencias que no han entrado. La copia automática emite `copia:omitidos {proyectoId, nombre, archivos[{ruta, motivo}]}`, que se repite como `copia:fallo`; `archivos` vacío retira el aviso.
- Evento `copia:nube {proyectoId, nombre}`: copias automáticas activadas con destino en OneDrive y aviso sin atender. Se repite como `copia:fallo`. `CopiasService.AtenderAvisoNube({proyectoId})` lo retira para siempre.

## HistorialService: cambios apartados (26-12-2026, RF-014)

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `CambiosApartados` | — | `{carpetas: [{nombre, proyecto, fecha, bytes, ruta}], puedeAbrir}`, la más reciente primero. Solo carpetas reales directamente dentro de `<datos>/pendientes`. `proyecto` y `fecha` pueden venir vacíos. | `ALM-APARTADO-FALLO` |
| `AbrirApartado` | `{nombre}` | — | `ALM-APARTADO-NO-VALIDO`, `ALM-ABRIR-NO-DISPONIBLE` |
| `EliminarApartado` | `{nombre}` | — | `ALM-APARTADO-NO-VALIDO`, `ALM-APARTADO-EN-USO` (abierto como proyecto o documento), `ALM-APARTADO-FALLO`; restringido en modo restringido |

`nombre` es un solo componente, nunca una ruta. No se siguen enlaces ni uniones. La confirmación es de la interfaz. Nada se borra automáticamente.

## Inicio y cierre (27-12-2026)

- `Proyectos.CerrarProyecto({proyectoId})` retira el proyecto abierto (RF-007b). Con documentos suyos abiertos responde `PRY-CON-DOCUMENTOS` y no cambia nada; uno que no está abierto responde `PRY-NO-ABIERTO`. Se permite en modo restringido. No escribe en la carpeta ni en el paquete, y retira el aviso de copia fallida.
- El menú añade `cerrar` y `cerrar-todo` (condicionales) e `inicio`.
- Un «Sin título» sin cambios no tiene borrador: al restaurar la sesión, la interfaz lo vuelve a crear con `Nuevo`, con el ejemplo si lo tenía.
