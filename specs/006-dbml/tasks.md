---
description: "Tareas de 006 DBML y entidad-relación"
---

# Tareas · 006 DBML y entidad-relación

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-009), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-006 (US1). **Requisitos previos**: `Lenguaje` de 004 (T004), anfitrión JS de 003 (T011) y lienzo y complemento de 005 (T009 y T010).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-006.

---

## Fase 1: Preparación

- [x] T001 Añadir @dbml/core 13.1.1 al paquete del anfitrión JS, con la versión de `docs/versiones.md`.
- [x] T002 [P] Crear el corpus válido e inválido en `tests/corpus/dbml/`.
- [x] T003 Piloto de rangos: comprobar que @dbml/core devuelve los rangos de fuente que necesita la escena, y registrar el resultado en `specs/006-dbml/research.md`.

---

## Fase 2: Base de la funcionalidad

- [x] T004 Escribir en rojo en `internal/languages/dbml/modelo_test.go` las pruebas y el fuzzing de la conversión al modelo semántico:
  - `Tabla.id` con el formato `tabla:<esquema>.<nombre>`;
  - `Columna.nulable` y `Columna.pk`;
  - `Relacion.tipo` y rangos presentes;
  - topes de D-003-1.

  Según `data-model.md`.
- [x] T005 Implementar en `internal/languages/dbml/` la conversión del resultado de @dbml/core al modelo en Go, hasta pasar T004.

---

## Fase 3: Historia 1. Modelar bases de datos con niveles, relaciones y exploración (P1) 🎯 MVP

**Objetivo**: motor DBML con símbolos, reglas y correcciones; niveles de detalle; relaciones físicas, lógicas y sugeridas; exploración y vistas guardadas; matriz de edición.

**Comprobación independiente**: escenarios 1 a 7 de la [guía](quickstart.md).

- [x] T006 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el `Motor` de 003 y la interfaz `Lenguaje` de 004 (símbolos, reglas y correcciones) en `internal/languages/dbml/`, con su prueba sobre el corpus.
- [x] T007 [P] [US1] Escribir en rojo en `internal/schema/relations/relations_test.go` las pruebas de sugerencias con motivo y de exploración con el ciclo A → B → C → A: sin duplicados, y cancelar deja la vista intacta.
  - Según `data-model.md`: `Sugerencia.motivo`, `Sugerencia.estado` y `Exploracion.direccion`.
  - Sin dependencia de DBML, para que lo reutilicen 014 y 015.
- [x] T008 [US1] Implementar `internal/schema/relations/` hasta pasar T007. Una sugerencia aceptada sigue siendo lógica: no genera clave foránea ni migración (RF-055).
- [x] T009 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/modelo.go` (`ModeloService`) con su prueba de superficie.
- [x] T010 [P] [US1] Implementar en `frontend/src/features/dbml/` los niveles de detalle con los umbrales de D-006-1 (`NivelDetalle.umbrales` y `NivelDetalle.porTabla` de `data-model.md`), sin que cambie una tabla fijada (RF-054).
- [x] T011 [P] [US1] Implementar en `frontend/src/features/dbml/` los indicadores de tablas ausentes, la exploración y la incorporación sin duplicar, solo con teclado (RF-055a y RF-055b).
- [x] T012 [US1] Implementar las vistas guardadas, estáticas y dinámicas (`VistaGuardada.modalidad` de `data-model.md`), con escenario 5 de la guía (RF-055c).
- [x] T013 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la matriz de edición de D-006-2 en `internal/languages/dbml/matriz.go`, con la prueba de integración que compara la fuente (escenario 7).
- [x] T014 [US1] Escribir y pasar UI-TEST-024 a UI-TEST-028 en `tests/e2e/dbml.spec.ts`.

---

## Fase 4: Cierre

- [x] T015 Ejecutar Gremlins sobre la conversión y las sugerencias (TST-003, sin bloquear) y `wails3 task verify`.

## Dependencias y orden

- **Núcleo.** T003 → T005←T004 → T006. T008←T007.
- **Servicio e interfaz.** T009 depende de T006 y T008; T010 a T012 dependen de T009.
- **Consumidores.** 011, 014 y 015 dependen de T005 (modelo) y T008 (relaciones). 010 depende de T013.

## Ejecución en paralelo

```text
T002 y T003 a la vez; T007 en paralelo con T004 a T006; T010 y T011 a la vez.
```

## Estrategia

1. **MVP.** Modelo y motor (T004 a T006).
2. **Después.** Relaciones, niveles, exploración y matriz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T016 Antes de T012: definir `contracts/modelo-proyecto.md` para relaciones lógicas, sugerencias rechazadas y vistas guardadas en `vistas/*.json` (versión, campos desconocidos conservados, topes) y probarlo primero en `internal/models/proyecto_test.go`; T012 lo implementa (R1-26).
- [x] T017 Con T006: `Tabla.id` codifica con `%XX` los caracteres `.`, `"`, `%` y espacio de esquema y nombre, y el esquema por defecto es `public`; casos en el corpus (R1-37).

## Paridad añadida por el promotor (19-12-2026)

- [x] T018 Prueba primero (TST-002). Implementar y verificar PAR-033 (grupos de tablas), PAR-034 (enumeraciones) y PAR-035 (notas) en el modelo DBML, la escena y la vista ER. El corpus de prueba debe contener un ejemplo de cada uno.

## Defectos de la edición visual (promotor, 22-12-2026)

Flujo: reproducir en rojo, corregir y repetir el caso. Evidencia en `ejecucion.md`.

- [x] T019 [US1] Cambiar la nulabilidad o la nota de una columna cuyo tipo lleva espacios entre comillas (`v."estado pedido"`) escribe el ajuste fuera del tipo; la verificación rechaza que cambie el tipo de una columna sin pedirlo.
- [x] T020 [US1] Un ajuste nunca se escribe dentro de un comentario (`x int /* [ */ [pk]`).
- [x] T021 [US1] RF-055f en Go: tablas afectadas por un `TablePartial`, confirmación obligatoria al aplicar y rechazo del borrado de su última columna (`internal/editing`, `services/edicion.go`).
- [x] T022 [US1] RF-055f en la interfaz: aviso y confirmación en el diálogo de diferencias, con UI-TEST-084.

## Edición de columnas desde la interfaz (promotor, 22-12-2026)

Numeración desde T030 para no chocar con las correcciones que se preparan en paralelo.

- [x] T030 [US1] Prueba en rojo (Vitest y Playwright) de RF-055h: selección, inspector de columna, vista estructurada y UI-TEST-085 a UI-TEST-088.
- [x] T031 [US1] RF-055h: selección de columnas en el lienzo y en la vista estructurada, sin mover ni estilar la columna (UI-DEC-022).
- [x] T032 [US1] RF-055h: operaciones de columna en el inspector (renombrar, tipo, nulabilidad, borrar), con textos en es, en, pt y fr.
- [x] T033 [US1] Extremo a extremo y accesibilidad de UI-TEST-085 a UI-TEST-088; evidencia en `ejecucion.md`.

## Renombrados y diálogo de diferencias (promotor, 22-12-2026)

- [x] T034 [US1] RF-055i: avisar de las expresiones que usan la columna renombrada y exigir confirmación (`internal/editing`, `services/edicion.go`, diálogo), con UI-TEST-090.
- [x] T035 [US1] El botón del diálogo de diferencias cuenta los cambios listados y concuerda en número (UI-TEST-091).
- [x] T036 [US1] Renombrar una tabla incluida en un `TableGroup` actualiza las entradas del grupo (RF-049).
- [x] T037 [US1] RF-055j: renombrar una tabla actualiza las cabeceras de sus bloques `records` sin tocar los datos.
- [x] T038 [US1] RF-055k: renombrar una columna actualiza las listas de columnas de sus bloques `records` sin tocar las filas.
- [x] T039 [US1] RF-055l: rechazar con un mensaje claro los borrados que dejarían filas de `records` sin tabla o sin columna, con textos en es, en, pt y fr.

## Aspecto de las tablas (promotor, 27-12-2026)

- [x] T040 [US1] Prueba primero (TST-002). RF-054c: familias de tipo en `internal/languages/dbml`.
- [x] T041 [US1] Prueba primero (TST-002). RF-054e: áreas y colores en Go y en la escena de 003.
- [x] T042 [US1] RF-054b, RF-054d y RF-054f: tarjeta de tabla, zonas de grupo y panorámica (UI-TEST-120 a UI-TEST-122).
- [x] T043 [US1] CA-054f: medida de fluidez con 1.000 tablas.

## Relaciones y enumeración (promotor, 27-12-2026)

- [x] T044 [US1] Prueba primero (TST-002). RF-054g: la enumeración es una tarjeta con sus valores (UI-TEST-140).
- [x] T045 [US1] Prueba primero (TST-002). RF-054h: líneas y etiquetas de relación con los tokens y por delante de las zonas (UI-TEST-141).
