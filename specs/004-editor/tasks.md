---
description: "Tareas de 004 Editor de código"
---

# Tareas · 004 Editor de código

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-004 (US1). **Requisitos previos**: fase 2 de 001, T009 de [002](../002-proyectos/tasks.md) (`AplicarCambios`) y T007 de [003](../003-renderizado/tasks.md) (contrato de escena).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-004.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Reserva humana (D-004-1): fijar en `docs/versiones.md` las versiones de las extensiones de CodeMirror 6 que se van a usar, con su fuente, antes de instalarlas.
- [x] T002 Añadir CodeMirror 6.0.2 y las extensiones de T001 a `frontend/package.json`.

---

## Fase 2: Base de la funcionalidad

- [x] T003 Escribir en rojo la prueba de contrato de la interfaz `Lenguaje` (`Simbolos`, `Reglas` y `Correcciones`) con un lenguaje de prueba en `internal/languages/contrato_test.go`, según [servicios.md](contracts/servicios.md).
- [x] T004 Definir la interfaz `Lenguaje` y su registro en `internal/languages/lenguaje.go`, hasta pasar T003. La implementan 006 a 009.

---

## Fase 3: Historia 1. Editar el código con búsqueda, diagnósticos y correcciones (P1) 🎯 MVP

**Objetivo**: un editor enlazado a la fuente única de 002, con resaltado, diagnósticos por revisión, búsqueda en Go, reglas configurables y correcciones deterministas.

**Comprobación independiente**: escenarios 1 a 7 de la [guía](quickstart.md).

### Búsqueda (RF-048)

- [x] T005 [P] [US1] Escribir en rojo en `internal/search/search_test.go`, con `-race`, las pruebas de búsqueda:
  - agrupación por proyecto y documento;
  - expresión RE2 no válida rechazada en Go;
  - tope de 10.000 resultados y 2 s con estado `parcial` (D-004-2);
  - cancelación.

  Según `data-model.md`: `ConsultaBusqueda.modo`, `ConsultaBusqueda.ambito` y `ResultadoBusqueda.estado`.
- [x] T006 [P] [US1] Crear los casos compartidos de expresiones para Zod y Go en `tests/validation/casos-004.json` (VAL-001).
- [x] T007 [US1] Implementar en `internal/search/` la consulta, el índice de símbolos alimentado por `Lenguaje.Simbolos`, los topes y la cancelación, hasta pasar T005 y T006. Cada `Simbolo.definicion` y `Simbolo.rango` (`data-model.md`) procede del adaptador.
- [x] T008 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/busqueda.go` (`BusquedaService`) con su prueba de superficie.

### Editor y sincronización (RF-106)

- [x] T009 [US1] Implementar en `frontend/src/features/editor/` el editor CodeMirror enlazado a `AplicarCambios`, con sincronización por revisión y descarte de respuestas obsoletas.
- [x] T010 [P] [US1] Implementar el resaltado por lenguaje: XML, gramáticas generadas de mermaid 13 y tokenizador propio de DBML y PlantUML, en `frontend/src/features/editor/resaltado/`. Pasar la prueba de contraste de 4,5:1 en ambos temas (CA-106).

### Diagnósticos y reglas (RF-050)

- [x] T011 [P] [US1] Escribir y pasar en Vitest la prueba del componente de diagnósticos con escenas simuladas, en `frontend/src/features/editor/diagnosticos.test.ts`: subrayado por gravedad, retirada con una revisión nueva y texto por idioma.
- [x] T012 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/reglas.go` (`ReglasService`) con la activación y desactivación por lenguaje según `data-model.md` (`ReglaCalidad.gravedadPorDefecto` y `ReglaCalidad.desactivable`).

### Correcciones (RF-051)

- [x] T013 [P] [US1] Escribir en rojo en `internal/corrections/corrections_test.go` las pruebas de composición. Solo se ofrece una corrección con una única solución, y caduca si cambia `Correccion.revisionBase` (`data-model.md`).
- [x] T014 [US1] Implementar `internal/corrections/` y `services/correcciones.go` (`CorreccionesService`), con aplicación individual o colectiva, diferencias y un deshacer en un paso, hasta pasar T013.

### Interfaz

- [x] T015 [US1] Implementar la actividad Buscar (UI-DEC-007) en `frontend/src/features/buscar/`, con el resaltado cruzado con el lienzo cuando 005 esté disponible.
- [x] T016 [US1] Escribir y pasar UI-TEST-014 a UI-TEST-019 y el escenario 6 de respuesta obsoleta en `tests/e2e/editor.spec.ts`.

---

## Fase 4: Cierre

- [ ] T017 Reserva humana: recorrido con Narrador del editor y de Buscar, y registro de la evidencia.
- [x] T018 Ejecutar `wails3 task verify` y registrar el resultado.

## Dependencias y orden

- **Contrato.** T004 bloquea a 006, 007, 008 y 009.
- **Búsqueda.** T007←T005 y T006; T008←T007.
- **Editor y correcciones.** T009 depende de 002 (T009 de esa funcionalidad). T014←T013.
- **Interfaz.** T015 depende de T008 y T009.

## Ejecución en paralelo

```text
T005, T006, T010, T011 y T013 a la vez.
```

## Estrategia

1. **MVP.** Editor enlazado y diagnósticos (T009 a T011).
2. **Después.** Búsqueda, correcciones y Buscar.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T019 Antes de T009: cola por documento con una sola petición `AplicarCambios` en vuelo; ante `DOC-REVISION-OBSOLETA`, rebasar los cambios pendientes con `ChangeSet.map` de `@codemirror/state` sobre los recibidos (002 T032) y reintentar; prueba Vitest y e2e con dos vistas (R1-03).
- [x] T020 Antes de T014: prueba en rojo de superficie y contrato de `CorreccionesService` en `services/correcciones_test.go` (R1-20).
- [x] T021 Antes de T010: comprobar si `mermaid` publica gramáticas de resaltado para CodeMirror; si no, escribir un tokenizador propio en `frontend/src/features/editor/lenguajes/mermaid.ts` con su prueba (R1-31).

## Paridad añadida por el promotor (19-12-2026)

- [x] T022 Prueba primero (TST-002). Implementar y verificar PAR-036 (búsqueda de tablas por nombre que lleva la tabla a la vista; usa `BusquedaService` en modo definición), PAR-037 (autocompletado DBML de palabras clave, tablas y columnas, con `@codemirror/autocomplete` y los símbolos de `Lenguaje.Simbolos`) y PAR-038 (plegado de bloques DBML de tablas, enumeraciones y grupos). Pruebas en Vitest y e2e.

## Huecos de RF-050 (revisión del 23-12-2026)

- [x] T062 Prueba primero (TST-002). Activar y desactivar las reglas de calidad desde Preferencias › Editor (UI-DEC-004), guardar la activación en el almacén de 001 por lenguaje y regla, y ocultar sus diagnósticos también en Problemas. Textos en los cuatro idiomas. Pruebas en Go, Vitest y e2e.

## Decisiones del promotor (26-12-2026)

- [x] T063 Prueba primero (TST-002). RF-106 y CA-106a (PAR-009): resaltar la notación textual de BPMN y distinguirla del XML.
