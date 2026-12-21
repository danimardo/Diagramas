# Investigación · 013 Conectores

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes:
- [especificación](spec.md) y [ui-spec](ui-spec.md) (UI-DEC-017);
- [ADR-004](../../docs/adr/004-credenciales.md) y [ADR-009](../../docs/adr/009-conectores.md);
- [versiones](../../docs/versiones.md): controladores candidatos y go-keyring;
- [plan de 002](../002-proyectos/plan.md) (D-002-4).

## R-001 · Controladores

- **Decisión.** Los controladores Go preferentes de [versiones](../../docs/versiones.md), con ODBC como complemento:
  - **Motores.** SQL Server con go-mssqldb, PostgreSQL con pgx, MySQL y MariaDB con go-sql-driver/mysql, y SQLite con el controlador de 002.
  - **ODBC.** alexbrainman/odbc, con su pseudoversión resuelta en el arranque.
  - **Interfaz común.** Cada motor implementa `Conector` en su propio paquete.
  - **Controlador ausente (RF-122).** Un controlador que falta, o un ODBC sin gestor, se informa con el nombre del controlador y no afecta a las demás conexiones. No se redistribuyen controladores de fabricantes.

## R-002 · Solo lectura (RF-121)

- **Decisión.**
  - **Consultas fijas.** Cada motor tiene un conjunto fijo de consultas de catálogo, incrustadas en el binario y parametrizadas. Ninguna ruta de código acepta SQL de la persona ni del proyecto. Una prueba estática comprueba que el único punto de ejecución recibe identificadores de ese conjunto y no texto.
  - **Sesión de solo lectura.** Se pide cuando el motor la ofrece. El modo exacto por motor lo fija el piloto con la documentación oficial de cada controlador.
  - **Credenciales con escritura.** Se recomienda un usuario de solo lectura, pero no se impide la consulta.
  - **SQLite.** Se abre con un URI de solo lectura que no crea archivos auxiliares. El piloto comprueba que el contenido, la fecha y los auxiliares no cambian; si no se puede abrir así, no se abre.
- **Resultado del piloto (T023, R2-20, 20-12-2026).** La comprobación de solo lectura por motor queda así:
  - **PostgreSQL.** `default_transaction_read_only=on` como parámetro de arranque, aplicado después de las opciones de la persona, y transacción `READ ONLY`. Prueba en `internal/connectors/postgres` (etiqueta `bases`): la sesión rechaza `CREATE`, `INSERT` y `SET` de vuelta a escritura dentro de la transacción.
  - **MySQL y MariaDB.** Transacción `READ ONLY`; prueba de rechazo de escrituras en la sesión.
  - **SQL Server.** go-mssqldb v1.12.0 rechaza `BeginTx` con `ReadOnly` y el motor no ofrece una sesión de solo lectura para bases normales. Sin garantía de sesión: la barrera es la lista fija y el único punto de ejecución, comprobados por la prueba estática y por el monitor de sentencias.
  - **SQLite.** `mode=ro` o `immutable=1`, `query_only(1)` y transacción de lectura; ver D-EJ-03 en [ejecución](ejecucion.md).
  - **ODBC.** `SQL_ATTR_ACCESS_MODE` de solo lectura cuando el controlador lo acepta; la barrera real es usar solo funciones de catálogo.
- **Revisión (D-013-2).** El conjunto de consultas por motor se escribe en las tareas y se revisa como contrato: [consultas.md](contracts/consultas.md) recoge las vistas y tablas de catálogo admitidas.

## R-003 · Clasificación de fallos (RF-123)

- **Decisión.** Cada adaptador traduce los códigos de error de su controlador a las clases de RF-123:
  - `conectividad`
  - `tiempo-de-espera`
  - `credenciales-rechazadas`
  - `cuenta-bloqueada`
  - `tls`
  - `controlador`
  - `version-no-admitida`
  - `permisos`
  - `desconocido`

  La política de reintento depende solo de la clase. Un código sin traducción es `desconocido`, que no se reintenta y se notifica. Las tablas de traducción tienen prueba por motor.

## R-004 · Tiempos de espera (RF-122)

- **Decisión del promotor (D-013-1, 21-12-2026).** 15 s para conectar y 120 s para leer el catálogo, configurables por conexión, confirmados «si la medida cabe»: la medida de T014 (abajo) deja margen, así que quedan confirmados. Al agotarse, se cierra la conexión y se liberan los secretos.
- **Medida de T014 (20-12-2026).** `go test -tags bases -count=1 -v -timeout 40m ./tests/bases/` (`escala_test.go`), en Windows 11 con Docker Desktop 28.4.0 y bases locales en 127.0.0.1. Esquema `masivo` con 1.000 tablas de 8 columnas, clave primaria y una clave foránea encadenada:

  | Motor (imagen) | Conexión y versión | Lectura del catálogo | Objetos y columnas |
  |---|---|---|---|
  | PostgreSQL (`postgres:18-alpine`) | 13 ms | 154 ms | 1.000 y 7.999 |
  | SQL Server (`mssql/server:2022-latest`) | 30 ms | 1,217 s | 1.000 y 7.999 |
  | MySQL (`mysql:8.4`) | 14 ms | 424 ms | 1.000 y 7.999 |

  Con estas cifras, 15 s y 120 s dejan un margen de dos órdenes de magnitud en local; la prueba exige que ambas queden por debajo de un tercio del plazo. Límite: no incluye latencia de red real, VPN ni servidores cargados, que son el motivo del margen. La confirmación de D-013-1 la dio el promotor el 21-12-2026 condicionada a que la medida cupiera con margen; ver la segunda medida.
- **Segunda medida de T014 (21-12-2026), con la ampliación de 013** (rutinas, triggers, secuencias, dependencias y definiciones leídas además de lo anterior). Mismo comando y mismo esquema, `wails3` sin cambios, Docker Desktop 28.4.0 y los mismos contenedores desechables (retirados al terminar). **Carga del equipo:** CPU al 34 % antes de la prueba y al 88 % justo después, con otros procesos ajenos activos, y 20 GB libres; la medida es por tanto pesimista.

  | Motor | Conexión y versión | Lectura del catálogo | Objetos y columnas | Margen frente a 15 s / 120 s |
  |---|---|---|---|---|
  | PostgreSQL 18 | 22 ms | 149 ms | 1.000 y 7.999 | ×680 / ×800 |
  | SQL Server 2022 | 16 ms | 830 ms | 1.000 y 7.999 | ×940 / ×145 |
  | MySQL 8.4 | 11 ms | 294 ms | 1.000 y 7.999 | ×1.360 / ×410 |

  MariaDB comparte conector y consultas con MySQL y SQLite es local: no se midieron aparte. ODBC no se mide en escala (depende del controlador instalado). La latencia de red real no está incluida. **Resultado: la medida cabe con margen de dos a tres órdenes de magnitud; D-013-1 queda confirmada en 15 s y 120 s.**

## R-005 · Credenciales (ADR-004 y RF-CRED-06)

- **Decisión.**
  - **Almacén.** `internal/credentials` (D-002-4) con go-keyring v0.2.9. La configuración solo guarda una referencia opaca.
  - **Sin almacén o sin consentimiento.** La contraseña vive solo en la memoria de la sesión y se borra al cerrar la conexión o la sesión.
  - **Diálogo.** Las credenciales solo se piden desde una acción de la persona (UI-SCR-027). Una comprobación automática sin credenciales se omite y deja un aviso, sin diálogo ni robo del foco.
  - **Fugas.** Los secretos nunca aparecen en errores, registros, argumentos de proceso ni archivos compartidos; la sanitización de 001 se prueba con secretos sembrados.

## R-006 · Conexiones, entornos y autorización de producción

- **Decisión.**
  - **Dónde se guardan.** Las conexiones de un proyecto se guardan en el proyecto, sin secretos. La biblioteca global está en el almacén local de 001.
  - **Categorías de entorno.** Tienen una clase fija `produccion` o `no-produccion`, independiente del nombre, el color y el icono (RF-124).
  - **Autorización de comprobaciones automáticas en producción.** Vale por par proyecto y conexión, con sus horarios, y se guarda localmente con la huella de los campos sensibles de RF-CONEX-04. Si cambia la huella, la autorización se invalida y hay que volver a aceptar en UI-SCR-026, que muestra las tres próximas ejecuciones (UI-DEC-017).
  - **Zona del equipo.** Un cambio de la zona del equipo en una conexión que la usa cuenta como cambio sensible (RF-ACL-061a, en 014).

## R-007 · Planificador compartido con 014

- **Decisión.** `internal/scheduling` es el único dueño de las lecturas de catálogo:
  - **Una consulta por conexión.** Cola con exclusión por conexión, para que nunca haya dos consultas a la vez sobre la misma.
  - **Reintentos (RF-CRED-01 a RF-CRED-05).** Por defecto, 1, 5 y 15 minutos. Una comprobación ordinaria que coincide con un reintento lo sustituye y cuenta en el ciclo. Una manual se atiende al instante si no hay otra activa.
  - **Suspensión.** Credenciales rechazadas o cuenta bloqueada suspenden los intentos automáticos hasta que cambien las credenciales.
  - **Agrupación (RF-CONEX-05 y RF-ACL-063).** Una lectura atiende a varios proyectos solo si coinciden el destino, la identidad y los permisos efectivos. Antes de entregar el resultado, se vuelve a comprobar la elegibilidad de cada proyecto.
  - **Comprobación previa a cada intento.** Horario, pausa, autorización y ausencia de otra consulta activa.

## R-008 · Registro de actividad (LOG-004)

- **Decisión.** Tabla propia en el almacén de 001 con una entrada por lectura:
  - **Campos.** Instante UTC, conexión por identificador, origen (`manual`, `programada` o `al-abrir`), resultado, clase de fallo y duración.
  - **Excluido.** Credenciales, cadenas de conexión y datos.
  - **Retención y consulta.** 90 días, consultable desde el panel Datos.

## R-009 · Versiones de servidor admitidas (RF-123)

- **Pendiente del promotor (D-013-3).** Admitir las versiones de cada motor con soporte del fabricante en la fecha de publicación, fijadas en el arranque con su fuente. Las demás reciben la clase `version-no-admitida`.
