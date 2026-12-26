---
description: "Tareas de 010 Edición bidireccional"
---

# Tareas · 010 Edición bidireccional

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md) con RF-116 ajustado, [ui-spec](ui-spec.md) (UI-DEC-013), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). La integración usa los cuatro adaptadores reales y compara la fuente byte a byte.

**Organización**: una historia, HU-010 (US1). **Requisitos previos**:
- deshacer persistente de 002 (T010) y símbolos de 004 (T007);
- cambios visuales de 005 (T009);
- matrices de 006 (T013), 007 (T015), 008 (T011) y 009 (T011).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-010.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Base de la funcionalidad

- [x] T001 Escribir en rojo en `internal/editing/editor_test.go` la prueba de contrato de la interfaz `Editor` (`Capacidades`, `Proponer` y `Fragmentos`) con un adaptador de prueba, según [servicios.md](contracts/servicios.md).
- [x] T002 Definir la interfaz `Editor` y el registro de capacidades en `internal/editing/`, hasta pasar T001. Según `data-model.md`: `Capacidad.estado` y `Capacidad.motivo`.
- [x] T003 Conectar los adaptadores de 006, 007, 008 y 009 al registro de capacidades con sus matrices aprobadas.

---

## Fase 2: Historia 1. Editar en el código o en el lienzo con un solo historial (P1) 🎯 MVP

**Objetivo**: operaciones gráficas convertidas en cambios mínimos, regeneración con diferencias, historial compartido, edición parcial, renombrado multidocumento y grupos de cambios.

**Comprobación independiente**: escenarios 1 a 9 de la [guía](quickstart.md).

### Propuestas de un documento (RF-116, CA-FUENTE-01)

- [x] T004 [P] [US1] Escribir en rojo en `internal/editing/propuesta_test.go` las pruebas de las propuestas:
  - sin efectos hasta aplicar;
  - reanálisis y comprobación de la escena antes de aplicar;
  - caducidad si cambia `PropuestaEdicion.documentos.revisionBase` (`data-model.md`);
  - regeneración marcada con diferencias, y cancelar conserva los bytes.
  - `OperacionGrafica.tipo` validada contra la matriz y `OperacionGrafica.revision` (`data-model.md`).
- [x] T005 [US1] Implementar `EdicionService.Proponer`, `Aplicar` y `Descartar` en `internal/editing/` y `services/edicion.go`, hasta pasar T004.

### Historial compartido (RF-011, RF-012)

- [x] T006 [P] [US1] Escribir en rojo en `internal/editing/historial_test.go` la prueba del historial compartido:
  - mover 20 tablas o renombrar con referencias se deshace en un paso en ambas vistas;
  - deshacer 5 de 10 y editar deja el rehacer vacío y el estado de 10 recuperable como `previo-a-operacion`;
  - `EntradaHistorial.origen` según `data-model.md`.
- [x] T007 [US1] Implementar `HistorialService.Entradas` sobre el deshacer de 002 y la pestaña Historial (UI-SCR-020) en `frontend/src/features/historial/`, hasta pasar T006.

### Edición parcial y escena obsoleta (RF-052, RF-ACL-075)

- [x] T008 [US1] Escribir en rojo y después implementar en `internal/editing/parcial.go` la edición parcial: con 200 tablas y una relación inválida, editar otra tabla sin reescribir el fragmento erróneo. Con la escena obsoleta, solo se admiten operaciones sin ambigüedad (CA-052 y CA-ACL-075).

### Renombrado multidocumento (RF-049)

- [x] T009 [P] [US1] Escribir en rojo en `internal/editing/renombrado_test.go` la prueba de clasificación de ocurrencias. Según `data-model.md`, `Ocurrencia.clase` es `inequivoca`, `ambigua` o `texto-libre`. Las ambiguas no se pueden seleccionar, y comentarios y homónimos no cambian.
- [x] T010 [US1] Implementar `EdicionService.Renombrar` como operación multidocumento de 002, con diario y un deshacer conjunto, hasta pasar T009.

### Grupos de cambios (RF-089)

- [x] T011 [P] [US1] Escribir en rojo en `internal/editing/grupos_test.go` la prueba con 50 documentos, dos conflictos y uno de solo lectura. Ningún grupo deja referencias rotas, los bloqueados se informan y un grupo que falla se revierte. `GrupoCambios.estado` según `data-model.md`.
- [x] T012 [US1] Implementar los grupos de cambios en `internal/editing/grupos.go` hasta pasar T011.

### Interfaz y matrices

- [x] T013 [US1] Implementar en `frontend/src/features/edicion/` el renombrado en línea, el estado de las operaciones deshabilitadas con su motivo y la revisión de UI-SCR-008.
- [x] T014 [US1] Escribir y pasar por lenguaje la prueba de las matrices: el mínimo común (con la excepción de Mermaid de RF-116) y las operaciones no admitidas deshabilitadas (CA-116). Ubicación: `tests/integracion/matrices_test.go`.
- [x] T015 [US1] Escribir y pasar UI-TEST-040 a UI-TEST-044 en `tests/e2e/edicion.spec.ts`.

---

## Fase 3: Cierre

- [ ] T016 Reserva humana: recorrido con Narrador del renombrado y del historial, con evidencia.
- [x] T017 Ejecutar Gremlins sobre la clasificación de ocurrencias y los grupos (TST-003) y `wails3 task verify`.

## Redimensionar en el lienzo (RF-116, CA-116)

Las matrices de DBML y BPMN declaraban `redimensionar` y el lienzo no lo ofrecía (24-12-2026).

- [x] T020 [US1] Escribir en rojo las pruebas de redimensionado: `frontend/src/features/lienzo/lienzo.test.ts` y `tests/e2e/redimensionar.spec.ts`.
- [x] T021 [US1] Redimensionar con asas y con Alt+flechas en DBML y BPMN: tamaño en el complemento, deshacer y rehacer, elementos fijados y proyectos de solo lectura sin cambios; en Mermaid, deshabilitado con su motivo.
- [x] T022 [US1] Decisión del promotor (24-12-2026): en secuencias, ajustar separación y anchura de participantes (arrastre y Alt+flechas), sin reordenar, en el complemento, con deshacer y sin cambios en solo lectura. Aclaración (26-12-2026): con el teclado, las flechas separan participantes y Alt+flechas cambian la anchura (confirmado por el promotor; sin cambio de código).
- [x] T023 [US1] Decisión del promotor (24-12-2026): con BPMN DI, mover y redimensionar escriben la geometría en el archivo, confirmando la primera vez por documento y mostrando el cambio antes; fuente nunca dañada y deshacer.
- [x] T024 [US1] Decisión del promotor (26-12-2026, RF-116 y CA-116): en Mermaid, salvo secuencias, arrastrar y las flechas mueven los nodos (posiciones en el complemento, fuente sin cambios); redimensionar sigue deshabilitado. Fijarlo con prueba.
- [x] T025 [US1] Decisión del promotor (24-12-2026): redimensionado aprobado, y eventos y compuertas de BPMN mantienen la proporción con asas y teclado.

## Dependencias y orden

- **Base.** T002←T001; T003 depende de las matrices de 006 a 009.
- **Historia.** Cada implementación depende de su prueba: T005←T004, T007←T006, T010←T009 y T012←T011.
- **Matrices.** T014 depende de T003.
- **Cierre de los lenguajes.** 010 es la última de las funcionalidades de lenguaje en integrarse.

## Ejecución en paralelo

```text
T004, T006, T009 y T011: pruebas en rojo a la vez.
```

## Estrategia

1. **MVP.** Propuestas de un documento con historial compartido (T004 a T007).
2. **Después.** Edición parcial, renombrado, grupos e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T018 Antes de T005: prueba en rojo de superficie y contrato de `EdicionService` en `services/edicion_test.go` (R1-20).
- [x] T019 En el plan: los 100 ms cubren solo el cálculo de cambios; la revalidación completa sigue el presupuesto de RNF-071. Actualizar `plan.md` y la prueba de T006 (R1-27).
