---
description: "Tareas de 008 BPMN"
---

# Tareas · 008 BPMN

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contrato del adaptador](contracts/adaptador.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002) y fuzzing del XML.

**Organización**: una historia, HU-008 (US1). **Requisitos previos**: `Lenguaje` de 004 (T004), anfitrión JS de 003 (T011) y `Distribuidor` de 005 (T007).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-008.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Añadir bpmn-moddle 10.4.0 al paquete del anfitrión JS, con la versión de `docs/versiones.md`.
- [x] T002 [P] Crear en `tests/corpus/bpmn/` el corpus con carriles, eventos, compuertas, extensiones, BPMN DI y XML hostil: DTD, entidades, profundidad y tamaño.

---

## Fase 2: Base de la funcionalidad

- [x] T003 Escribir en rojo en `internal/languages/bpmn/revision_test.go` las pruebas y el fuzzing de la revisión XML (R-001):
  - `DOCTYPE` y `ENTITY` rechazados con `BPMN-DTD-RECHAZADA`;
  - 16 MiB, 64 niveles y 25.000 elementos con `BPMN-TOPE-SUPERADO`.
- [x] T004 Implementar la revisión XML por tokens con `encoding/xml` en `internal/languages/bpmn/revision.go`, hasta pasar T003. La reutiliza 011 para Draw.io.

---

## Fase 3: Historia 1. Editar procesos BPMN de forma segura (P1) 🎯 MVP

**Objetivo**: modelo BPMN con extensiones conservadas, geometría de DI o elkjs, contenido ejecutable marcado y nunca ejecutado, y matriz de edición D-008-1.

**Comprobación independiente**: escenarios 1 a 6 de la [guía](quickstart.md).

- [x] T005 [US1] Piloto de ida y vuelta con bpmn-moddle: guardar sin cambios devuelve el mismo XML semántico y los rangos están disponibles. Registrar el resultado en `specs/008-bpmn/research.md`.
- [x] T006 [P] [US1] Escribir en rojo en `internal/languages/bpmn/modelo_test.go` las pruebas del modelo según `data-model.md`:
  - `ElementoBPMN.tipo` y `ElementoBPMN.ejecutable`;
  - `Flujo` sin destino con `BPMN-RAMA-SIN-DESTINO` en su rango;
  - `Extension` conservada.
  - `Proceso.id` del atributo BPMN y `Carril.elementos` como contenedor.
- [x] T007 [US1] Implementar en `internal/languages/bpmn/` el modelo, la escena con carriles como contenedores y la geometría de `DI` o del `Distribuidor` de 005, hasta pasar T006.
- [x] T008 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el `Motor` de 003 y la interfaz `Lenguaje` de 004, con el diagnóstico informativo `BPMN-NO-SE-EJECUTA` para el contenido ejecutable (RF-113).
- [x] T009 [US1] Escribir y pasar en `tests/integracion/bpmn_ejecutable_test.go`, con monitor de red, la prueba de que `scriptTask`, la condición de script y la importación remota no se ejecutan ni se cargan, y se conservan al guardar (CA-113).
- [x] T010 [US1] Reserva humana (HALL-001): si el inventario confirma la sintaxis textual de BPMN de Diagrams (PAR-007), escribir su analizador y emisor en `internal/languages/bpmn/textual/` con prueba primero. Si no la confirma, proponer la exclusión de PAR-007.
- [x] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la matriz de D-008-1 en `internal/languages/bpmn/matriz.go`, con la prueba que compara la fuente (CA-116).
- [x] T012 [US1] Implementar «No se ejecuta» en el inspector y la etiqueta del tipo, y escribir y pasar UI-TEST-045 a UI-TEST-047 en `tests/e2e/bpmn.spec.ts`.

---

## Fase 4: Cierre

- [ ] T013 Reserva humana: recorrido con Narrador de UI-TEST-045 a UI-TEST-047, con evidencia.
- [x] T014 Ejecutar `wails3 task verify` y registrar el resultado.

## Dependencias y orden

- **Revisión XML.** T004←T003, y va antes que todo lo demás. 011 la reutiliza.
- **Modelo y motor.** T005 → T007←T006 → T008 → T009 y T011.

## Ejecución en paralelo

```text
T002 y T003 a la vez; T006 en paralelo con T005.
```

## Estrategia

1. **MVP.** Revisión XML, modelo y motor (T003 a T008).
2. **Después.** Ejecutable, sintaxis textual y matriz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T015 Con T004 y T005: los rangos salen de la pasada de tokens de Go (`encoding/xml`, `InputOffset`), que vive en `internal/xmlsafe` para que 011 la reutilice; bpmn-moddle solo valida y modela. T005 mide también la pérdida de comentarios y formato (R1-09, R2-36).
- [x] T016 Con T006: ampliar el modelo con colaboración, participantes, flujos de mensaje y subprocesos anidados. Aceptar UTF-8 e ISO-8859-1 (conversión propia) y rechazar otras codificaciones con diagnóstico; corpus en T002 (R1-36).
- [x] T017 Prueba primero (TST-002). Vista estructurada de BPMN como árbol anidado por `padre` (UI-SPEC, UI-TEST-045): `features/estructura` con jerarquía, teclado completo, nivel, posición y estado anunciados, selección sincronizada con el lienzo y ventana de filas para miles de elementos. Pruebas Vitest, e2e en `tests/e2e/bpmn.spec.ts` y axe-core.

## Aspecto por tipo de diagrama (promotor, 27-12-2026)

- [x] T018 Prueba primero (TST-002). RF-113a: color de eventos, compuertas y tareas y un tono por carril, sin cambiar símbolos.
- [x] T019 Prueba primero (TST-002). RF-113b a RF-113e: rótulos fuera de eventos y compuertas, bandas de participante y carril, símbolos del estándar, recorridos del BPMN DI y la misma escena al exportar.
