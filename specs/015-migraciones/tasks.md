---
description: "Tareas de 015 Comparación y migraciones"
---

# Tareas · 015 Comparación y migraciones

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-020), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md), [equivalencias](contracts/equivalencias.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). La aplicación nunca ejecuta SQL de migración. Solo el arnés de pruebas valida la sintaxis del SQL generado, y siempre en bases locales desechables.

**Organización**: una historia, HU-015 (US1). **Requisitos previos**: diff de 014 (T003), modelo de 006 (T005) y DDL por dialecto de 011 (T020).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-015.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Completar [equivalencias.md](contracts/equivalencias.md) y `data/equivalencias/` con los tipos por par de motores y la capacidad de DDL transaccional por motor y versión. Cada fila cita su fuente oficial; las versiones son las de D-013-3.
- [x] T002 Reserva humana (D-015-1): el promotor revisa y aprueba las tablas de T001 antes de implementar. Aprobada el 21-12-2026 («Aprobar mis propuestas»); ver [revision-equivalencias.md](revision-equivalencias.md).

---

## Fase 2: Base de la funcionalidad

- [x] T003 Escribir una prueba de dependencias que falle si `internal/migrations` importa `internal/connectors`, en `internal/migrations/frontera_test.go`.
- [x] T004 Escribir en rojo en `internal/migrations/orden_test.go` las pruebas de orden y ciclos:
  - orden topológico estable;
  - ciclos de claves foráneas resueltos añadiendo la clave después;
  - ciclos entre vistas, funciones y triggers, y dependencias desconocidas, en revisión manual (RF-063g).

  Con `Operacion.dependencias` de `data-model.md`.
- [x] T005 Implementar las operaciones, el orden y los ciclos en `internal/migrations/`, hasta pasar T003 y T004.

---

## Fase 3: Historia 1. Comparar esquemas y generar migraciones sin ejecutarlas (P1) 🎯 MVP

**Objetivo**: comparación a tres bandas, entre motores y entre vistas; correspondencias; riesgo, reversibilidad y transacciones; simulación con vigencia; generación de archivos.

**Comprobación independiente**: escenarios 1 a 11 de la [guía](quickstart.md).

### Riesgo, reversibilidad y transacciones (RF-063b a RF-063f, RF-064, RF-065)

- [x] T006 [P] [US1] Escribir en rojo en `internal/migrations/riesgo_test.go` las pruebas de la tabla de D-015-3 (`Operacion.riesgo` y `Operacion.reversibilidad` de `data-model.md`):
  - destructivas excluidas por defecto con autorización selectiva registrada;
  - riesgo o reversibilidad indeterminados en el archivo de revisión manual;
  - árbol de dependencias al excluir.
- [x] T007 [US1] Implementar el riesgo, la reversibilidad y la recomendación de estrategia transaccional con su motivo, según la tabla de capacidades de T001, hasta pasar T006.

### Simulación y vigencia (RF-063h a RF-063q, RF-127, RF-127a, RF-128, RF-ACL-066)

- [x] T008 [P] [US1] Escribir en rojo en `internal/migrations/simulacion_test.go` las pruebas según `data-model.md` (`Simulacion.huella` y `Simulacion.vigente`):
  - un cambio visual no invalida la simulación;
  - un cambio de estrategia, destino o correspondencias sí la invalida;
  - una operación destructiva exige simulación vigente;
  - los errores bloquean las operaciones dependientes;
  - modo manual por encima de 1.000 tablas, 10.000 columnas o 3.000 relaciones;
  - umbral de tiempo de 10 s, elegible entre 3 y 60.
- [x] T009 [US1] Implementar la simulación sobre una copia en memoria, la huella de vigencia, el guardado de la última simulación en el proyecto y el recálculo automático o manual cancelable, hasta pasar T008.

### Generación (RF-063, RF-063a, RF-065a, RF-065b, RF-ACL-067)

- [x] T010 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la emisión por dialecto sobre el DDL de 011:
  - un archivo o varios agrupados, con su orden;
  - bloques destructivos identificados;
  - scripts de reversión;
  - informe de riesgos y reversibilidad;
  - cabecera con la instantánea y la generación en UTC (RFC 3339);
  - los archivos anteriores se conservan si no hay nada generable. Citas de `data-model.md`: `ConjuntoGenerado.archivos.tipo` (`principal`, `reversion` o `revision-manual`), `Migracion.estrategia` y `Migracion.modalidad`.
- [x] T011 [US1] Validar la sintaxis del SQL generado con el arnés en bases desechables de `tests/bases/`, sin que la aplicación ejecute nada.

### Comparación y correspondencias (RF-060, RF-062, RF-062a a RF-062g, RF-ACL-068)

- [x] T012 [P] [US1] Escribir en rojo en `internal/compare/compare_test.go` las pruebas según `data-model.md`:
  - tres bandas con `Conflicto.resolucion`;
  - comparación entre motores con las equivalencias;
  - comparación de vistas limitada a la estructura (RF-062b);
  - `Correspondencia.confianza` con los umbrales 0,85 y 0,60 (D-015-2);
  - `ConjuntoCorrespondencias.modo` vinculado, con excepciones y conflicto mostrado.
  - `Comparacion.alcance` y `Comparacion.conflictos`.
- [x] T013 [US1] Implementar `internal/compare/` hasta pasar T012.

### Servicios e interfaz

- [x] T014 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/comparacion.go` y `services/migraciones.go` según [servicios.md](contracts/servicios.md), con el evento `simulacion:progreso`.
- [x] T015 [US1] Implementar:
  - en `frontend/src/features/comparacion/`, la comparación (UI-SCR-003) y la biblioteca de correspondencias (UI-SCR-031);
  - en `frontend/src/features/migraciones/`, la migración por secciones con estado (UI-SCR-030).
- [x] T016 [US1] Escribir y pasar UI-TEST-077 a UI-TEST-082 en `tests/e2e/migraciones.spec.ts`.

---

## Fase 4: Cierre

- [x] T017 Ejecutar Gremlins sobre el orden, los ciclos, el riesgo y la vigencia (TST-003) y `wails3 task verify`.

## Dependencias y orden

- **Preparación.** T002 bloquea T007, T010 y T013.
- **Base.** T005←T003 y T004.
- **Historia.** T007←T006, T009←T008 y T013←T012. T010 depende de T005, T007 y T009. T014 depende de T010 y T013.

## Ejecución en paralelo

```text
T006, T008 y T012: pruebas en rojo a la vez.
```

## Estrategia

1. **MVP.** Comparación del mismo motor y generación de bajo riesgo (T003 a T007, T010 y T012 a T014).
2. **Después.** Simulación, comparación entre motores e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T018 Antes de T010: emisión de `ALTER`, `DROP`, `RENAME` y envoltorios transaccionales por dialecto en `internal/migrations/emit`, puro y sin anfitrión JS; de 011 solo se reutiliza el citado de identificadores; prueba primero (R2-08).
- [x] T019 Con la tarea anterior: prueba en rojo con identificadores hostiles por dialecto en migraciones, comentarios y cabeceras (R2-09).
- [x] T020 Con T011: el arnés solo acepta conexiones a bases creadas por él mismo (loopback y contenedor efímero) y depende de 013 T003; prueba de que rechaza cualquier otra cadena (R2-25).
- [x] T021 Requisitos previos: T001 depende de 013 T002 (D-013-3), y la comparación con una conexión depende del lector de catálogo de 013 (R2-38). Comprobado el 22-12-2026 (ver [ejecucion.md](ejecucion.md)).

## Correcciones de la revisión de lo implementado (23-12-2026)

- [x] T022 [US1] Prueba primero (TST-002): comparación a tres bandas alcanzable desde la interfaz (RF-060, CA-060). Origen `importacion` en `services/`, comparación sin cambios locales falsos, selección múltiple y «pendiente» en `frontend/src/features/comparacion/`.
- [x] T023 [US1] Prueba primero (TST-002): elegir dos vistas guardadas en la interfaz, sin presentar como baja lo que un filtro deja fuera, y exportar el informe (RF-062a, CA-062b).

## Comparación frente a un modelo DBML (24-12-2026)

- [x] T024 [US1] Prueba primero (TST-002): al comparar un modelo DBML con una conexión, no presentar como diferencias ni llevar al SQL las vistas, índices, nulos y predeterminados que no lee del modelo, e indicar en la interfaz y el informe qué no se compara (RF-062h, CA-062t).
- [x] T025 [US1] Prueba primero (TST-002): leer del DBML los índices, únicas, nulos y predeterminados escritos y compararlos, sin deducir de lo no escrito operaciones destructivas (RF-062h, CA-062t).
## Textos legibles en la preparación (25-12-2026)

- [x] T026 Prueba primero (TST-002). UI-SCR-030: mostrar operaciones, bloqueos, motivos, avisos, errores de simulación y clases de archivo con textos en es, en, pt y fr, con el código como respaldo (redacción: propuesta sin aprobar).

## Migración desde tres versiones, gráfico en paralelo y comparaciones guardadas (25-12-2026)

- [x] T027 [US1] Prueba primero (TST-002): preparar la migración desde una comparación a tres versiones con resumen previo (RF-060a, CA-060a).
- [x] T028 [US1] Prueba primero (TST-002): gráfico en paralelo con escala y desplazamiento sincronizados, marcas con símbolo, texto y color, filtro y teclado, en cuatro lenguas (RF-062i, CA-062u).
- [x] T029 [US1] Prueba primero (TST-002): guardar una comparación con su estructura y reabrirla sin las fuentes (RF-062j, CA-062v).

## Actualizar el modelo (26-12-2026)

- [x] T030 [US1] Prueba primero (TST-002): desde la comparación a tres versiones, escribir en el DBML lo resuelto con el valor de la base de datos, con diferencias previas, confirmación, deshacer, comentarios conservados y lista de lo que hay que hacer a mano, en cuatro lenguas y con teclado (RF-060b, CA-060b, UI-TEST-095).
