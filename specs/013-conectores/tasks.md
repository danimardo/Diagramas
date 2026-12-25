---
description: "Tareas de 013 Conectores"
---

# Tareas · 013 Conectores

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-017), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md), [consultas admitidas](contracts/consultas.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). Solo bases locales desechables; nunca bases reales.

**Organización**: una historia, HU-013 (US1). **Requisitos previos**: almacén de 001 e `internal/credentials` de 002 (T038).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-013.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Añadir go-mssqldb v1.12.0, pgx v5.13.0, go-sql-driver/mysql v1.11.0 y alexbrainman/odbc a `go.mod`, con la pseudoversión de ODBC resuelta con Go y registrada en `docs/versiones.md`.
- [x] T002 Reserva humana (D-013-3): fijar en `docs/versiones.md` las versiones de servidor admitidas por motor, con la fuente del soporte del fabricante.
- [x] T003 Preparar en `tests/bases/` las bases locales desechables por motor y el monitor de sentencias.
- [x] T004 Completar [consultas.md](contracts/consultas.md) con cada consulta por motor: identificador, versiones y objetos leídos.
- [x] T005 Reserva humana (D-013-2): el promotor revisa y aprueba `contracts/consultas.md` antes de implementar los conectores.

---

## Fase 2: Base de la funcionalidad

- [x] T006 Escribir en rojo en `internal/connectors/contrato_test.go`:
  - la prueba de contrato de `Conector`;
  - la prueba estática de que el único punto de ejecución recibe identificadores del conjunto fijo y nunca texto SQL (RF-121).
- [x] T007 Definir `Conector`, el `Catalogo` común y el ejecutor de consultas incrustadas en `internal/connectors/`, hasta pasar T006.
- [x] T008 Escribir en rojo y después implementar `internal/scheduling/` (RF-CRED-01 a RF-CRED-05 y RF-ACL-063) según `data-model.md` (`CicloFallo` y `LecturaCatalogo`):
  - una sola consulta activa por conexión;
  - reintentos de 1, 5 y 15 min con reloj simulado;
  - una ordinaria que coincide sustituye al reintento;
  - una manual se atiende al instante;
  - suspensión por credenciales rechazadas;
  - agrupación sin ampliar el acceso de ningún proyecto.

---

## Fase 3: Historia 1. Leer el catálogo de forma segura y controlada (P1) 🎯 MVP

**Objetivo**: conectores por motor en solo lectura, fallos clasificados, credenciales opcionales, entornos y autorización de producción, y registro de actividad.

**Comprobación independiente**: escenarios 1 a 9 de la [guía](quickstart.md).

### Conectores (RF-121, RF-122, RF-123)

- [x] T009 [US1] Escribir en rojo y después implementar el conector SQLite en `internal/connectors/sqlite/`. Se abre en solo lectura sin auxiliares, y su contenido, fecha y auxiliares no cambian. Si no puede abrirse así, no se abre.
- [x] T010 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el conector PostgreSQL en `internal/connectors/postgres/`, con las consultas de T005, sesión de solo lectura y tabla de traducción de fallos con su prueba.
- [x] T011 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el conector SQL Server en `internal/connectors/sqlserver/` con lo mismo que T010.
- [x] T012 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el conector MySQL y MariaDB en `internal/connectors/mysql/` con lo mismo que T010.
- [x] T013 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el conector ODBC en `internal/connectors/odbc/`: solo funciones de catálogo y controlador ausente informado sin afectar a las demás conexiones.
- [x] T014 [US1] Medir los tiempos de conexión y lectura con un catálogo de 1.000 tablas y registrar la confirmación de 15 s y 120 s (D-013-1) en `specs/013-conectores/research.md`.

### Conexiones y producción (RF-124, RF-CONEX-01 a RF-CONEX-05)

- [x] T015 [P] [US1] Escribir en rojo en `internal/connections/connections_test.go` las pruebas según `data-model.md`:
  - `CategoriaEntorno.clase` no cambia al renombrar;
  - `Conexion.huellaSensible` recalculada;
  - `AutorizacionAutomatica` por proyecto y conexión, invalidada si cambia la huella;
  - sacar una conexión de producción exige confirmación.
- [x] T016 [US1] Implementar `internal/connections/` (conexiones del proyecto sin secretos, biblioteca global y categorías), hasta pasar T015.

### Credenciales y actividad (RF-CRED-06, LOG-004)

- [x] T017 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar las credenciales de sesión en memoria, borradas al cerrar, y en el llavero solo con consentimiento. Una comprobación automática sin credenciales deja un aviso sin diálogo. Prueba con secretos sembrados en registros, errores, argumentos y proyecto. `CredencialSesion` (`data-model.md`) se borra al cerrar.
- [x] T018 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el registro de actividad en el almacén de 001, con una entrada por lectura, sin secretos ni datos y con 90 días de retención.
- [x] T019 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/conexiones.go` (`ConexionesService`), con los eventos `conexion:estado` y `conexion:aviso`.

### Interfaz

- [x] T020 [US1] Implementar en `frontend/src/features/conexiones/`:
  - la autorización de producción (UI-SCR-026) con las tres próximas ejecuciones y la casilla obligatoria;
  - las credenciales (UI-SCR-027), solo por acción de la persona;
  - el panel Datos con la actividad.
- [x] T021 [US1] Escribir y pasar UI-TEST-065 a UI-TEST-070 en `tests/e2e/conexiones.spec.ts`. UI-TEST-065, 066, 067, 069 (conectividad) y 070 van contra el Go real; UI-TEST-068 y las clases de fallo restantes de UI-TEST-069 van en `tests/aislado/conexiones.spec.ts` con puertos falsos (D-EJ-15).

---

## Fase 4: Cierre

- [x] T022 Ejecutar los escenarios 1 a 8 con el monitor de sentencias por motor, registrar la evidencia y ejecutar `wails3 task verify`.

## Dependencias y orden

- **Preparación.** T005 bloquea T009 a T013.
- **Base.** T007←T006. T008 es independiente de los conectores.
- **Historia.** T016←T015. T019 depende de T008, T016, T017 y T018.
- **Consumidores.** 014 depende de T007 (`Catalogo`) y T008 (planificador).

## Ejecución en paralelo

```text
T010, T011, T012 y T013 a la vez, tras T009; T015 en paralelo con los conectores.
```

## Estrategia

1. **MVP.** Conector SQLite con el planificador (T006 a T009).
2. **Después.** Resto de motores, producción, credenciales e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T023 Antes de T009: en `plan.md`, la comprobación de solo lectura queda pendiente del piloto; pruebas de que la sesión rechaza escrituras donde el motor lo permite (pgx con `default_transaction_read_only`) y documentación de los motores sin garantía, donde la barrera es la lista fija de consultas (R2-20).
- [x] T024 Con T007: lista blanca de parámetros por motor; rechazar `PWD`, `Password` y opciones de sesión; aplicar la sesión de solo lectura después de los parámetros del usuario; pruebas con cadenas hostiles (R2-21).
- [x] T025 Con T009: piloto de SQLite en solo lectura con WAL, diario en caliente e `immutable`; documentar el comportamiento y el mensaje de «no se puede leer» (R2-22).
- [x] T026 Con T015: la huella sensible incluye la zona horaria del equipo en producción; 013 es su único dueño y 014 la consume (R2-32).
- [x] T027 T001 se ejecuta como piloto: versiones de pgx, go-mssqldb, go-sql-driver/mysql y odbc contrastadas, `govulncheck` y revisión de licencias antes de fijar el archivo de bloqueo (R2-39).

## Composición del planificador en la aplicación (22-12-2026)

Una revisión encontró que el planificador de T008 no se ejecutaba en la aplicación. No se renumera ninguna tarea anterior. Prueba primero (TST-002).

- [x] T028 [US1] Las lecturas de catálogo de la aplicación pasan por el planificador, los reintentos se procesan cada 5 s y se cancelan al cerrar; cada lectura queda en la actividad y emite `conexion:estado` (`services/conexiones_planificador.go`, `main.go`).
- [x] T029 [US1] Credenciales rechazadas: no se reenvían solas, tampoco tras reabrir; se levantan al dar credenciales o al confirmar expresamente su reutilización (`ProbarReutilizando` y diálogo) (RF-CRED-02).
- [x] T030 [US1] Política de reintentos por conexión en `ConexionDTO.reintentos`, conservada al editar (RF-CRED-03).
- [x] T031 [US1] Con 014: el turno ordinario se consume también al fallar y un reintento con éxito se compara sin volver a leer y sin desplazar el turno (RF-CRED-04, RF-ACL-063).
- [x] T032 [US1] Interfaz pendiente de `ui-spec.md`: «reintento 2 de 3 a las 10:42», configurar los reintentos en el diálogo, mostrar la suspensión al reabrir y «Comprobar ahora» (T5, RF-CRED-03 y 05).
- [x] T033 [US1] Aviso antes de abrir una conexión manual a producción (probar, comprobar ahora, importar y comparar con una conexión), que identifica conexión y entorno, y su desactivación (RF-CONEX-02, CA-CONEX-04 y 05). El aviso y el control que lo desactiva no están descritos en `ui-spec.md`: ver las propuestas sin aprobar en [ejecución](ejecucion.md).
- [x] T034 [US1] Decisión del promotor (24-12-2026): al desmarcar el aviso de una categoría de producción, confirmar mostrando la lista de conexiones afectadas; «Probar» y «Guardar» no cambian la categoría sin confirmar (PR-013-2).

## Categorías de entorno en la interfaz (26-12-2026)

- [x] T036 [US1] Crear, personalizar y borrar categorías de entorno desde la actividad Conexiones; una en uso o la única no se borra; la clase es fija (RF-CONEX-02a, RF-124, CA-CONEX-04, UI-DEC-026). `BorrarCategoria` en la biblioteca y en la frontera.
- [x] T035 [US1] Suspender temporalmente la autorización de comprobaciones automáticas y reanudarla sin volver a autorizar (RF-CONEX-03, CA-CONEX-07, UI-DEC-017 T3, UI-DEC-027).
