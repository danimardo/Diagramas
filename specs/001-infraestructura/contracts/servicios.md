# Contrato · Servicios y eventos de la ventana base

Versión 1 · 001 Infraestructura · [Modelo de datos](../data-model.md) · [Plan](../plan.md)

Servicios registrados en `application.Options.Services`. Cada método valida en Go su entrada, aplica los topes indicados y devuelve un error estable. Los bindings se generan con `wails3 generate bindings -ts` y solo `frontend/src/adapters/` los importa. Política de campos desconocidos: rechazar (VAL-002), con la verificación de [R-002](../research.md#r-002--decodificación-de-campos-desconocidos-en-los-bindings-val-002).

## AplicacionService

| Método | Entrada | Salida | Errores | Notas |
|---|---|---|---|---|
| `Estado()` | — | `EstadoAplicacionDTO` | — | Versión exacta, depuración activa, idioma de Windows resuelto, tema y transparencia del sistema, `preferenciasIlegibles`. |
| `FijarMenu(etiquetas)` | `map[string]string` con exactamente las claves de `internal/menu` (`menu.archivo`, `menu.archivo.nuevo`, `menu.archivo.abrir`, `menu.archivo.guardar`, `menu.archivo.guardarComo`, `menu.archivo.guardarProyecto`, `menu.archivo.guardarVentana`, `menu.archivo.guardarTodo`, `menu.archivo.salir`, `menu.editar`, `menu.editar.renombrar`, `menu.ver`, `menu.ver.historial`, `menu.ver.comparar`, `menu.ayuda`, `menu.ayuda.preferencias`, `menu.ayuda.diagnostico`, `menu.ayuda.acercaDe`) | — | `MEN-ETIQUETAS-INVALIDAS` | T053. La interfaz envía las etiquetas traducidas al arrancar y al cambiar de idioma; Go reconstruye la barra de menú nativa de la ventana. Cada etiqueta tiene de 1 a 64 caracteres sin caracteres de control. Sin menú nativo (server build) valida y no hace nada. |

| `Salir()` | — | — | — | Cierra la ventana como la entrada «Salir» del menú nativo (RF-007), para la paleta de órdenes (002 T048). |
| `FijarMenuHabilitado(acciones)` | `[]string` con las acciones condicionales que proceden ahora: `renombrar`, `historial`, `comparar`, `guardar-como`, `guardar-proyecto` y `guardar-ventana` (las tres últimas, 002 T046 y T047), sin repetir | — | `MEN-ACCION-INVALIDA` | T054. La interfaz envía el conjunto completo cada vez que cambia (documento activo, selección única, proyecto con modelos). Go lo conserva y reconstruye la barra con las últimas etiquetas: las entradas condicionales que no figuran quedan deshabilitadas; las demás siempre están habilitadas. Sin menú nativo valida y no hace nada. |

## PreferenciasService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Obtener()` | — | `PreferenciasDTO` | `PRF-ALMACEN-NO-DISPONIBLE` |
| `Actualizar(cambio)` | `CambioPreferenciaDTO{clave, valor}` | `PreferenciasDTO` | `PRF-CLAVE-DESCONOCIDA`, `PRF-VALOR-NO-ADMITIDO`, `PRF-SOLO-LECTURA`, `VAL-TOPE-SUPERADO` |
| `Restablecer()` | — | `PreferenciasDTO` | `PRF-ALMACEN-NO-DISPONIBLE` |

`PreferenciasDTO` incluye además, desde 002 T084, `inicio` (`restaurar` o `bienvenida`) y `cierre` (`preguntar` o `silencioso`).

Desde 014 T028 incluye `notificarAlta`, `notificarMedia`, `notificarBaja` y `notificarInformativa` (`activado` o `desactivado`): notificaciones del sistema por importancia del aviso (RF-059e). Inicialmente todas activadas salvo la informativa.

- **Topes.** Clave de hasta 64 caracteres; valor de hasta 4 KiB.
- **Orden.** Las actualizaciones se serializan en Go. La respuesta devuelve siempre el estado completo; el frontend aplica la última respuesta recibida para la última petición enviada y descarta las anteriores.
- **Fallo.** Un error no cambia el valor anterior. Con `preferenciasIlegibles`, `Actualizar` devuelve `PRF-SOLO-LECTURA` hasta `Restablecer`.

## RegistroService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Registrar(evento)` | `EventoFrontendDTO{codigo, operacion?, campos}` | — | `REG-EVENTO-INVALIDO` |

- **Topes.** Hasta 16 campos; claves de hasta 32 caracteres; valores de hasta 256 caracteres. Solo códigos con prefijo `FRT-` del [catálogo](catalogo-de-eventos.md).
- **Garantía.** Nunca falla por no poder escribir el archivo (LOG-002).

## Eventos de Go al frontend

| Evento | Carga | Productor | Consumidor |
|---|---|---|---|
| `sistema:apariencia` | `{tema, transparencia, movimientoReducido}` | Adaptador de Windows (R-009) | `frontend/src/adapters/sistema.ts` |
| `registro:estado` | `{estado: activo, suspendido o recuperado}` | `internal/logging` | Banda de avisos y barra de estado |
| `menu:accion` | `{accion: nuevo, abrir, guardar, renombrar, historial, comparar, preferencias, diagnostico o acerca-de}` | Barra de menú nativa (T053) | Ventana: ejecuta la misma acción que el atajo. «Salir» no viaja: Go cierra la ventana por su camino normal (RF-007). |

Los eventos son avisos: el frontend vuelve a pedir `Estado()` al recibirlos y no confía en su orden. Los listeners se liberan al desmontar.

## Instancia secundaria

No es un método expuesto. `OnSecondInstanceLaunch` pasa `Args` y `WorkingDir` al validador de `internal/instance` (VAL-006). En 001 no abre documentos: registra `INS-ARGUMENTOS-RECIBIDOS` con recuentos y enfoca la ventana. 002 conecta las rutas aceptadas con su flujo de apertura.

## Superficie expuesta

Una prueba compara los servicios y métodos registrados con esta lista. Un método nuevo no documentado aquí hace fallar la prueba.
