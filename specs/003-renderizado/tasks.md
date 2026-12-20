---
description: "Tareas de 003 Contrato de renderizado"
---

# Tareas · 003 Contrato de renderizado

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contrato de escena](contracts/escena.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-003 (US1). **Requisitos previos**: fase 2 de [001](../001-infraestructura/tasks.md) y T009 de [002](../002-proyectos/tasks.md), porque la escena se pide por revisión.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-003.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 [P] Crear la estructura `tests/corpus/` con una carpeta por lenguaje (dbml, secuencias, bpmn y mermaid), compartida con 006 a 009 y 012.
- [x] T002 Preparar el piloto HALL-003 en `tests/piloto-motor-js/`, desechable, con la tarea `piloto:motor-js` en `Taskfile.yml`. Debe medir fidelidad, duración, memoria y texto accesible por lenguaje, sin red.
- [x] T003 Ejecutar el piloto y escribir el informe en `specs/003-renderizado/research.md` (HALL-003).
- [x] T004 Reserva humana (D-003-2): el promotor elige el motor JS a partir del informe de T003. Registrar la decisión y la versión en `docs/versiones.md`.

---

## Fase 2: Base de la funcionalidad

- [x] T005 [P] Escribir en rojo en `internal/diagrams/contrato_test.go` las pruebas de los tipos del contrato:
  - `SolicitudEscena` con revisión, lenguaje, fuente, opciones y operación (RF-099);
  - identificadores estables con prefijo de tipo (RF-100), como `tabla:ventas.pedidos`;
  - diagnósticos con código, gravedad, rango, parámetros y documento (RF-101).
  - Citas de `data-model.md`: `Opciones.tema` (solo tokens), `Elemento.id` y `Elemento.rango`, `Relacion.origen` y `Relacion.destino` (existen en la escena), `Diagnostico.codigo` y `Diagnostico.clase` (sin texto libre).

  Según [escena.md](contracts/escena.md) y `data-model.md`.
- [x] T006 [P] Escribir en rojo la prueba de serialización canónica en `internal/diagrams/canonico/canonico_test.go`: dos renderizados iguales dan bytes idénticos.
- [x] T007 Implementar los tipos, las capacidades y la interfaz `Motor` (`Capacidades` y `Renderizar(ctx, SolicitudEscena)`) en `internal/diagrams/`, y la serialización en `internal/diagrams/canonico/`, hasta pasar T005 y T006.

---

## Fase 3: Historia 1. Producir una escena sin sesión gráfica y cancelarla (P1) 🎯 MVP

**Objetivo**: planificador con vigencia, cancelación y topes; anfitrión JS; servicio y estados del lienzo.

**Comprobación independiente**: CA-BASE-003.

- [x] T008 [P] [US1] Escribir en rojo en `internal/rendering/rendering_test.go` las pruebas de rechazo antes del motor (sin revisión o con lenguaje no admitido) (CA-099).
- [x] T009 [P] [US1] Escribir en rojo en `internal/rendering/vigencia_test.go`, con `testing/synctest` y un motor de prueba, las pruebas de vigencia y cancelación (RF-102):
  - el resultado tardío de la revisión 1 se descarta;
  - cancelar libera los temporales;
  - la última escena válida queda como obsoleta.
  - `ResultadoEscena.estado` según `data-model.md`: `terminada`, `cancelada` o `fallida`.

  Según `data-model.md` (estados de la escena de un documento).
- [x] T010 [US1] Implementar en `internal/rendering/` el planificador, la selección de motor, la vigencia y los topes de D-003-1 (25.000 elementos y 16 MiB), con los códigos `REN-*`, hasta pasar T008 y T009.
- [x] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar en `internal/engines/js/` el anfitrión del motor elegido en T004, sin acceso a red ni a archivos, con cancelación por contexto.
- [x] T012 [P] [US1] Escribir y pasar en Vitest la prueba del catálogo de diagnósticos en `frontend/src/shared/diagnosticos/`: el texto cambia con el idioma y el código no (CA-101).
- [x] T013 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/renderizado.go` (`Solicitar`, `Resultado` y `Cancelar`, y el evento `escena:lista`) con su prueba de superficie, y regenerar los bindings.
- [x] T014 [US1] Implementar en `frontend/src/features/escena/` los estados de progreso desde 500 ms, escena obsoleta y cancelada sin modal, y pasar UI-TEST-020 a UI-TEST-023 en `tests/e2e/escena.spec.ts`.
- [x] T015 [US1] Escribir el banco de escala con 1.000 tablas y 3.000 relaciones en `internal/rendering/escala_bench_test.go`, comprobar el presupuesto de D-003-1 (p95 de 2 s y 300 MB) y registrar el resultado (RF-104). Registrado el 20-12-2026 en [ejecucion.md](ejecucion.md): cumple con 200 tablas (tope de RF-104a) y no con 1.000; queda pendiente del promotor.
- [x] T016 [US1] Escribir la prueba de equivalencia entre la *server build* y un binario sin Wails sobre el corpus, en `tests/equivalencia/` (RF-103).

**Punto de control**: escenarios 1 a 8 de la [guía](quickstart.md) en verde.

---

## Fase 4: Cierre

- [x] T017 Retirar `tests/piloto-motor-js/` una vez registrada la decisión D-003-2.
- [x] T018 Ejecutar `wails3 task verify` y registrar base, comando, sistema, resultado, evidencia y límites.

---

## Dependencias y orden

- **Motor JS.** T002 → T003 → T004 → T011.
- **Contrato.** T005 y T006 → T007 → T010.
- **Servicio e interfaz.** T013 depende de T010 y T011, y T014 de T013.
- **Consumidores.** 004 a 012 dependen de T007 (contrato) y de T011 (anfitrión JS).

## Ejecución en paralelo

```text
T001 y T002 a la vez.
T005 y T006 a la vez; después, T008, T009 y T012 a la vez.
```

## Estrategia

1. **MVP.** Contrato y planificador con un motor de prueba (T005 a T010).
2. **Después.** Anfitrión JS tras la decisión humana, servicio, escala y equivalencia.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T019 Con el piloto HALL-003: medir también dagre y elkjs con 1.000 tablas, y Mermaid con `deterministic`, `fontTables` y SVG sin DOM en el motor JS. Si el motor no cumple, revisar 009 antes de implementarla (R1-08, R1-24).
- [x] T020 Con T012: el catálogo de textos de diagnóstico vive en `frontend/src/shared/i18n/diagnosticos/`; prueba de que cada código que emite un motor tiene texto en los cuatro idiomas (R1-34).
