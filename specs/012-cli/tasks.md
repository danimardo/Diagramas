---
description: "Tareas de 012 CLI"
---

# Tareas · 012 CLI

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contrato de órdenes](contracts/cli.md) y [guía de validación](quickstart.md). Nivel 0 de interfaz.

**Pruebas**: obligatorias, con prueba primero (TST-002). Todas sin sesión gráfica.

**Organización**: una historia, HU-012 (US1). **Requisitos previos**:
- `logging` y `validation` de 001;
- contrato y anfitrión JS de 003;
- informe de conversión de 007 (T013);
- exportación y DDL de 011 (T014, T020 y T026);
- política de 016 (T004, T005, T015 y T029).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-012.

---

## Fase 1: Base de la funcionalidad

- [x] T001 Crear `cmd/diagramas-cli/main.go` sin importar Wails, con una prueba de dependencias que falle si lo importa.
- [x] T002 Escribir en rojo en `internal/cli/opciones_test.go` las pruebas del despachador y de las exclusiones mutuas (D-012-1, `flag` de la biblioteca estándar). Combinaciones incompatibles que deben dar el código 2 antes de leer entradas:
  - `--fit` con `--tile` o `--scale`;
  - `--strict` con `--allow-partial`;
  - más de una política de destino;
  - `--on-conflict` sin `--update`;
  - el tema `actual`.
- [x] T003 Implementar en `internal/cli/` el despachador y las opciones de [cli.md](contracts/cli.md), con la ayuda generada desde la tabla de órdenes, hasta pasar T002.
- [x] T004 Escribir en rojo y después implementar en `internal/cli/configuracion.go` el orden de precedencia de RF-047 (`Invocacion.origenOpcion` de `data-model.md`). Las seis fuentes se retiran una a una y las variables de entorno no influyen.

---

## Fase 2: Historia 1. Automatizar conversiones sin intervención humana (P1) 🎯 MVP

**Objetivo**: órdenes `export`, `convert`, `policy`, `version`, `help` y `diagnostico`, con lotes, permisos, incrementales y códigos de salida.

**Comprobación independiente**: escenarios 1 a 12 de la [guía](quickstart.md).

### Política y frontera (RF-066, RF-075, RF-120)

- [x] T005 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `policy check`, `policy refresh` y `policy import` sobre la guarda de 016, y `version`, `help` y `diagnostico` siempre disponibles. Por debajo de la mínima, el código 4 llega antes de leer entradas.
- [x] T006 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el rechazo de `db`, `compare` y `migrate` con el código 2, sin abrir conexiones (CA-066).

### Permisos de lectura (RF-023, RF-028)

- [x] T007 [P] [US1] Escribir en rojo en `internal/cli/raices_test.go` las pruebas de raíces de lectura y recorrido:
  - un enlace a otra carpeta no se sigue;
  - `--allow-read` amplía las raíces;
  - `ConfiguracionAdministrada.raicesLectura` (`data-model.md`) solo se lee de `%ProgramData%\Diagramas\cli.json`;
  - carpetas homónimas, un borrador excluido y `--max-depth`.
- [x] T008 [US1] Implementar las raíces y el recorrido hasta pasar T007.

### Lotes, nombres y colisiones (RF-024, RF-025, RF-029 a RF-031)

- [x] T009 [P] [US1] Escribir en rojo en `internal/cli/nombres_test.go` las pruebas de plantillas de nombre y colisiones:
  - tres `modelo.dbml` con `--flatten`, resueltos con `number`, `folder` y `hash`;
  - nombres deterministas;
  - ningún destino compartido;
  - rechazo de un destino que escape de la carpeta de salida.
- [x] T010 [US1] Implementar la resolución previa de nombres y colisiones hasta pasar T009.
- [ ] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `export` sobre los casos de uso de 011:
  - continuar por defecto y `--fail-fast`;
  - multiformato con un resultado por par;
  - escritura en temporal y renombrado;
  - `InformeLote` en JSON con fechas UTC (`data-model.md`).
  - **Abierta (21-12-2026).** `export` está hecho sobre el puerto `Exportador` (`internal/cli/exportador.go`) y probado con un doble, y produce de verdad `fuente` y `drawio`. Falta conectar el motor de 011 (pintor: png, svg, pdf, jpeg, webp, markdown y html; y los consolidados de `--combine`) como `Siguiente` de `cli.ExportadorBase` en `cmd/diagramas-cli/composicion.go`. Hasta entonces esos formatos devuelven `CLI-FORMATO-NO-DISPONIBLE` y `--combine` falla. Ver [ejecucion.md](ejecucion.md).

### Incrementales y conflictos (RF-026, RF-027)

- [x] T012 [P] [US1] Escribir en rojo en `internal/cli/incremental_test.go` las pruebas del manifiesto:
  - `ManifiestoIncremental.salidas.huellas` sin secretos (`data-model.md`);
  - cambiar un recurso regenera solo lo afectado;
  - un SVG editado o un manifiesto dañado producen conflicto y se conservan.
- [x] T013 [US1] Implementar `.diagramas-export.json` y `--update` con `--on-conflict`, hasta pasar T012.

### Conversión y estados (RF-118, RF-119, RF-ACL-071, RF-ACL-072)

- [x] T014 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `convert` para secuencias (`--aceptar-perdidas`) y para DDL desde DBML, con «requiere decisión» y la lista de pérdidas en el JSON.
- [ ] T015 [US1] Escribir y pasar en `tests/cli/estados_test.go` el lote con un resultado de cada estado. Debe comprobar:
  - los códigos 1, 3 y 0;
  - `--strict` con `--allow-partial` da 2;
  - las entradas SQL y Draw.io fallan con un motivo;
  - un caso de referencia por cada par de entrada y salida.
  - **Abierta (21-12-2026).** Hecho y pasado: el lote con un resultado de cada estado y los códigos 1, 3 y 0, `--strict` con `--allow-partial` (2), SQL y Draw.io de entrada, y los pares de entrada con `fuente`, `drawio`, la conversión de secuencias y el DDL, con el binario real. Los 49 pares con png, svg, pdf, jpeg, webp, markdown y html se omiten (`t.Skip`) hasta conectar el motor de 011 (T011).

---

## Fase 3: Cierre

- [ ] T016 Ejecutar los escenarios 1 a 12 de la guía en un perfil limpio sin sesión gráfica, con la comparación de reproducibilidad de CA-047, y registrar la evidencia.
- [ ] T017 Ejecutar `wails3 task verify` y registrar el resultado.

## Dependencias y orden

- **Base.** T003←T002. T004 depende de T003.
- **Historia.** T005 depende de 016 (T004, T005 y T029); `diagnostico` depende de 016 (T015). T008←T007, T010←T009 y T013←T012. T011 depende de T008 y T010. T014 depende de 007 y 011.

## Ejecución en paralelo

```text
T006, T007, T009 y T012 a la vez.
```

## Estrategia

1. **MVP.** `export` de un documento con política y códigos (T001 a T005 y T011).
2. **Después.** Lotes, incrementales y `convert`.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T018 Con T007: leer `%ProgramData%\Diagramas\cli.json` solo si su propietario es Administradores o SYSTEM y Usuarios no puede escribirlo; prueba con un archivo creado por un usuario estándar. Lo crea un administrador; el instalador no lo crea (R2-06).
- [x] T019 Con T005: tabla de órdenes por estado de política, por encima y por debajo de la mínima, con su código de salida; los argumentos se validan antes de la política (2 antes que 4). Por debajo de la mínima se permiten `help`, `version`, `diagnostico`, `policy check` y `policy refresh`; prueba primero (R2-18).
- [x] T020 Con T007: casos de uniones, puntos de montaje, rutas UNC, nombres cortos y flujos alternativos; usar `os.Root` y comprobar la ruta real tras resolver (R2-34).
- [x] T021 Con T001: prueba de fronteras con `go list -deps` que prohíbe en `diagramas-cli` Wails, `services`, `internal/connectors`, `internal/credentials`, los controladores y `database/sql` (R2-24).
