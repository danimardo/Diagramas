# Contrato · Conectores

Versión 1 · 013 · [Modelo de datos](../data-model.md) · [Consultas admitidas](consultas.md)

Actualizado el 20-12-2026 para describir lo implementado en `services/conexiones.go` (decisiones D-EJ-09 a D-EJ-14 de [ejecución](../ejecucion.md)). Propagación delegada por el promotor, pendiente de su revisión.

## Interfaz de motor

```text
type Conector interface {
    Motor() Motor
    Probar(ctx, Conexion, *Secreto) (InfoServidor, *Fallo)
    LeerCatalogo(ctx, Conexion, *Secreto, Filtro) (Catalogo, *Fallo)   // solo consultas de consultas.md
}
```

- `Conexion` no contiene secretos; el secreto viaja aparte en `*Secreto`, que no se imprime y se borra tras usarlo.
- El único punto de ejecución es `connectors.Consultar(ctx, consultor, IDConsulta, args…)`: recibe un identificador del conjunto fijo, nunca texto SQL. Una prueba estática por AST lo comprueba.
- `Fallo` lleva la clase de RF-123, el código del controlador y parámetros sin secretos. Su código estable es `CON-<CLASE>`.

## ConexionesService

| Método | Salida | Errores |
|---|---|---|
| `Listar(ambito, proyectoId)` | `ConexionDTO[]`. `ambito`: `global`, `proyecto` (las del proyecto indicado) o vacío (todas las disponibles para el proyecto). Sin biblioteca devuelve una lista vacía | — |
| `Guardar(conexion)` | `GuardadoConexionDTO`: `conexion` y `autorizacionInvalidada` (proyectos cuya autorización invalidó un cambio sensible) | `CON-NO-VALIDA` (con `campo`), `CON-SALIDA-PRODUCCION-SIN-CONFIRMAR`, `CON-SOLO-LECTURA`, `CON-INTERNO` |
| `Borrar(id)` | Retira también el secreto de sesión y el del llavero | `CON-NO-ENCONTRADA`, `CRED-ALMACEN-NO-DISPONIBLE`, `CON-SOLO-LECTURA` |
| `Categorias()` | `CategoriaDTO[]` | — |
| `GuardarCategoria(c)` | Sin `id` crea la categoría con su clase; con `id` la personaliza | `CON-CLASE-INMUTABLE`, `CON-NO-ENCONTRADA`, `CON-NO-VALIDA` |
| `BorrarCategoria(id)` | — | `CON-NO-ENCONTRADA`, `CON-CATEGORIA-EN-USO`, `CON-ULTIMA-CATEGORIA`, `CON-SOLO-LECTURA` |
| `Probar(id)` | `InfoServidorDTO` | `CON-NO-ENCONTRADA`, `CON-PEDIR-CREDENCIALES`, `CON-DESTINO-CAMBIADO` `CON-CREDENCIALES-SUSPENDIDAS` y las clases de RF-123 como `CON-<CLASE>` |
| `ProbarReutilizando(id)` | `InfoServidorDTO`. Comprobación manual en la que la persona confirma reutilizar las credenciales rechazadas (RF-CRED-02); otro rechazo las vuelve a suspender | Los de `Probar` |
| `Credenciales(id, secreto, guardar)` | Da el secreto para la sesión y, con `guardar`, lo guarda en el llavero. Dar la credencial confirma el destino actual (CA-CONEX-08a) | `CON-NO-ENCONTRADA`, `CRED-ALMACEN-NO-DISPONIBLE` (queda solo en la sesión) |
| `Olvidar(id)` | Borra el secreto de sesión | — |
| `Autorizar(proyectoId, id, horarios, zona)` | `AutorizacionDTO` | `CON-NO-VALIDA` (`zona`, `horarios`, `proyectoId`), `CON-NO-ENCONTRADA` |
| `Autorizacion(proyectoId, id)` | `AutorizacionDTO`. Lee el estado sin crearlo: sin autorización devuelve `vigente=false` y `motivo=sin-autorizacion` | `CON-NO-ENCONTRADA` (conexión) |
| `Suspender(proyectoId, id, hasta)` | `AutorizacionDTO`. `hasta` es un instante RFC 3339. Un instante ya pasado levanta la suspensión sin perder la autorización (UI-DEC-027) | `CON-NO-VALIDA` (`hasta`), `CON-NO-ENCONTRADA` |
| `Estados(proyectoId)` | `ConexionEstadoDTO[]`: conexiones con un fallo sin recuperar (también una suspensión de una sesión anterior) o con una lectura en curso. No lee nada | — |
| `ComprobarAhora(proyectoId, id)` | `ComprobacionAhoraDTO` (`comparada`, `nuevos`, `resueltos`, `parcial`). Comprobación manual (RF-CRED-05): lee por el planificador, compara con las importaciones del proyecto si las hay (`comparada`) y no consume el turno programado | Los de `Probar`, `CON-NO-VALIDA` (`proyectoId`) |
| `Actividad(filtro)` | `LecturaCatalogoDTO[]` de la conexión de `filtro.conexionId` | `CON-INTERNO` |

### DTO

- **`ConexionDTO`**: `id`, `nombre`, `ambito`, `proyectoId`, `motor`, `parametros` (sin secretos), `categoriaId`, `carpeta`, `etiquetas`, `favorita`, `credencialRef`, `conectarS`, `catalogoS`, `confirmarSalida` y `reintentos` (`activos`, `esperasMin`: hasta 16 esperas de 1 a 1440 minutos; ausente al guardar conserva las actuales; sin configurar se devuelven 1, 5 y 15).
  - `credencialRef` es de solo lectura: la fija `Credenciales` y `Guardar` ignora el valor recibido.
  - `confirmarSalida` lleva el identificador de la conexión para confirmar que sale de una categoría de producción (RF-124).
  - Los campos desconocidos se rechazan (VAL-002).
- **`AutorizacionDTO`**: `proyectoId`, `conexionId`, `horarios`, `zona` (IANA; vacía al autorizar significa la del equipo), `aceptadaEn` (UTC), `suspendidaHasta?`, `vigente`, `motivo?` (`sin-autorizacion`, `huella-cambiada`, `suspendida` o `no-encontrada`) y `proximas`. `proximas` va vacío hasta que el planificador de 014 aporte el cálculo de horarios (UI-DEC-017 pide las tres próximas ejecuciones).
- **`LecturaCatalogoDTO`**: `id`, `conexionId`, `proyectos`, `origen`, `inicio`, `fin`, `resultado`, `claseFallo?` y `partesNoLeidas` (LOG-004), sin credenciales, cadenas de conexión ni datos.

### Códigos

| Código | Significado |
|---|---|
| `CON-NO-VALIDA` | Entrada rechazada; `campo` indica cuál. Un parámetro con valor no válido llega como `campo=parametros` |
| `CON-PARAMETRO-PROHIBIDO` | Un parámetro de la lista de prohibidos (contraseñas, opciones de sesión…); `campo=parametros`, sin el valor |
| `CON-OPCION-NO-ADMITIDA` | Una opción fuera de la lista blanca del motor o con valor no admitido; `campo=parametros` |
| `CON-MOTOR-DESCONOCIDO` | Motor fuera de los seis admitidos; `campo=parametros` |
| `CON-NO-ENCONTRADA` | Conexión, categoría o autorización inexistente |
| `CON-SALIDA-PRODUCCION-SIN-CONFIRMAR` | Sacar una conexión de producción sin `confirmarSalida` |
| `CON-CLASE-INMUTABLE` | Intento de cambiar la clase de una categoría |
| `CON-CATEGORIA-EN-USO` | Borrar una categoría que usa alguna conexión |
| `CON-ULTIMA-CATEGORIA` | Borrar la única categoría que queda |
| `CON-PEDIR-CREDENCIALES` | Acción de la persona sin credenciales disponibles: la interfaz las pide |
| `CON-SIN-CREDENCIALES` | Comprobación automática sin credenciales: se omite y se avisa sin diálogo (RF-CRED-06) |
| `CON-DESTINO-CAMBIADO` | La credencial se consintió para otro destino (A-16): hay que volver a darla |
| `CON-CREDENCIALES-SUSPENDIDAS` | El servidor las rechazó: no se reenvían hasta dar credenciales o confirmar su reutilización |
| `CON-SIN-AUTORIZACION` | Comprobación automática en producción sin autorización vigente; lleva `motivo` |
| `CON-SOLO-LECTURA` | La biblioteca local se abrió en solo lectura |
| `CON-INTERNO` | Fallo interno sin detalle de usuario |
| `CRED-ALMACEN-NO-DISPONIBLE` | El llavero rechazó la operación |
| `CON-<CLASE>` | Fallo de RF-123 al conectar o leer (`codigo` del controlador y parámetros sin secretos) |

Código de registro: `CON-BIBLIOTECA-ILEGIBLE` (error, campo `motivo`) cuando la base de conexiones no se puede abrir; la aplicación sigue sin conexiones.

Eventos: `conexion:estado` (`ConexionEstadoDTO`: `conexionId`, `resultado` —vacío al empezar una lectura—, `claseFallo?`, `suspendida?`, `intento?`, `intentos?`, `proximo?` en RFC 3339 y `enCurso?`: ciclo de fallo, suspensión y lectura en curso) y `conexion:aviso` (`conexionId`, `proyectoId?`, `codigo`: falta de credenciales, sin diálogo).

## Composición del planificador

No son bindings. `services` crea un único planificador por proceso en el primer uso y todas las lecturas de catálogo (014 y 015) pasan por él:

- `ElegibleConexiones(d)`: autorización vigente en producción y credenciales disponibles para las automáticas; sin credenciales emite `conexion:aviso` (como mucho uno cada 15 minutos). La composición añade destino sin cambios y, para las automáticas, proyecto abierto, sin pausa y en horario.
- `EjecutorConexiones(d)`: lee el catálogo con las credenciales de la sesión o del llavero, con los plazos de la conexión.
- `RegistrarConexiones(d)`: guarda cada lectura en el registro de actividad y emite `conexion:estado`.
- `CicloReintentos(ctx, d)` y `CerrarLecturas(d)`: la aplicación procesa los reintentos vencidos cada 5 s y los detiene al cerrar.

El `Programador` de 014 decide cuándo toca un turno ordinario; el planificador de 013 lee y es el único que reintenta. Un reintento con éxito se entrega a 014 para compararlo, sin otra lectura y sin desplazar el turno ordinario.
