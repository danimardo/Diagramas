---
description: "Tareas de 007 Secuencias"
---

# Tareas · 007 Secuencias

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-007 (US1). **Requisitos previos**: `Lenguaje` de 004 (T004), contrato de 003 (T007) y lienzo de 005 con konva (T010).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-007.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Añadir golang.org/x/sys a `go.mod` para el Job Object (D-007-2), usado solo en el adaptador de Windows. Ya estaba en `go.mod` (v0.51.0) y aprobado para 007 en `docs/versiones.md`; no hubo que añadir nada.
- [x] T002 [P] Crear el corpus de las tres sintaxis y las directivas hostiles en `tests/corpus/secuencias/`.
- [x] T003 Reserva humana (HALL-001): confirmar el inventario de la sintaxis de secuencias de Diagrams v0.0.4 antes de T010. Confirmado por delegación del promotor (19-12-2026) en [R-007](research.md); pendiente de revisión independiente.

---

## Fase 2: Base de la funcionalidad

- [x] T004 Escribir en rojo en `internal/languages/sequence/modelo_test.go` las pruebas del modelo según `data-model.md`:
  - orden de `Secuencia.pasos`;
  - `Participante.tipo`, `Mensaje.tipo` y `Fragmento.tipo`;
  - `Activacion` reconstruida desde los mensajes.
  - `Nota.participantes` y `Nota.posicion`.
- [x] T005 Implementar el modelo en `internal/languages/sequence/` hasta pasar T004.

---

## Fase 3: Historia 1. Editar y convertir secuencias en tres sintaxis sin Java (P1) 🎯 MVP

**Objetivo**: analizadores y emisores propios en Go (D-007-1), filtro de directivas hostiles, escena, conversión con informe, matriz de edición (D-007-3) y motor PlantUML opcional contenido.

**Comprobación independiente**: escenarios 1 a 9 de la [guía](quickstart.md).

### Analizadores

- [x] T006 [P] [US1] Escribir en rojo en `internal/languages/sequence/plantuml/` las pruebas y el fuzzing del analizador PlantUML y del filtro de directivas (RF-111):
  - un diagnóstico por directiva hostil;
  - ningún acceso a archivos, entorno ni red;
  - diagramas de clases y de actividad rechazados con la fuente intacta (CA-112).
- [x] T007 [US1] Implementar el analizador PlantUML y el filtro hasta pasar T006.
- [x] T008 [P] [US1] Escribir en rojo las pruebas y el fuzzing del analizador Mermaid en `internal/languages/sequence/mermaid/`.
- [x] T009 [US1] Implementar el analizador Mermaid hasta pasar T008.
- [x] T010 [US1] Escribir en rojo y después implementar el analizador de la sintaxis de Diagrams en `internal/languages/sequence/diagrams/`, según el inventario de T003.

### Escena, conversión y edición

- [x] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la escena de secuencia en Go, el `Motor` de 003 y la interfaz `Lenguaje` de 004 en `internal/languages/sequence/`.
- [x] T012 [P] [US1] Escribir en rojo en `internal/convert/sequence/conversion_test.go` la prueba de tabla de las seis direcciones de conversión (RF-108a). Coinciden participantes, orden y construcciones conservadas, y cada degradación o pérdida figura en el informe (`Clasificacion.estado` y `AvisoConversion.efecto` de `data-model.md`).
- [x] T013 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar los tres emisores, la conversión y el `InformeConversion` en `internal/convert/sequence/`, hasta pasar T012.
- [x] T014 [US1] Generar la matriz de clasificación sin celdas «a confirmar», cada una enlazada a su caso (CA-109), en `tests/corpus/secuencias/clasificacion.md`.
- [x] T015 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la matriz de edición de D-007-3 en `internal/languages/sequence/matriz.go`, con la prueba que compara la fuente.
- [x] T016 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/conversion.go` (`Previsualizar` y `Crear`): cancelar deja la fuente idéntica byte a byte (CA-108).

### Motor PlantUML opcional (RF-110)

- [x] T017 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/motorplantuml.go` y `internal/platform/windows/jobs/`:
  - `os/exec` sin shell, `SANDBOX`, `-Xmx512m` y 30 s;
  - Job Object con límite de memoria;
  - las rutas de Java y del motor guardadas solo en el almacén local;
  - no disponible con su motivo si falta Java.

### Interfaz

- [x] T018 [US1] Implementar la revisión de conversión (UI-SCR-019) en `frontend/src/features/conversion/`, y escribir y pasar UI-TEST-035 a UI-TEST-039 en `tests/e2e/secuencias.spec.ts`.

---

## Fase 4: Cierre

- [ ] T019 Reserva humana: recorrido del escenario 5 con Process Monitor en Windows y del escenario 7 en un equipo sin Java, con evidencia.
- [x] T020 Ejecutar Gremlins sobre los emisores y el clasificador (TST-003) y `wails3 task verify`.

## Dependencias y orden

- **Analizadores.** T005 → T007, T009 y T010. T010 depende de T003.
- **Escena y conversión.** T011 depende de los tres analizadores. T013←T012.
- **Servicios.** T016 depende de T013, y T017 de T001.
- **Consumidores.** 009 delega `sequenceDiagram` en T009 y T011. 012 usa el informe de T013.

## Ejecución en paralelo

```text
T006 y T008 a la vez; T012 en paralelo con T011; T017 en paralelo con T013 a T016.
```

## Estrategia

1. **MVP.** PlantUML y Mermaid con su escena (T006 a T009 y T011).
2. **Después.** Diagrams, conversión, matriz, motor opcional e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T021 Con T017: lista blanca de directivas de PlantUML (todo `!` o `%` rechazado salvo los admitidos) y proceso Java con entorno vacío salvo `SystemRoot` y `TEMP`. `Configurar` solo acepta un `java.exe` que el usuario elija. Prueba real contra el motor de la propiedad de seguridad, cuyo nombre se contrasta al instalar (R1-12).
- [x] T022 Con T013: `ConversionService.Crear` recibe la huella del informe aceptado; Go rechaza con `CNV-PERDIDAS-SIN-CONFIRMAR` si hay avisos y la huella no coincide; prueba primero y contrato actualizado (R1-13). Hecho en `internal/convert/sequence` y `services/conversion.go`; la actualización de `contracts/servicios.md` queda para el coordinador (fuera de la zona de escritura).

## Paridad añadida por el promotor (19-12-2026)

- [x] T023 Prueba primero (TST-002). Verificar PAR-032: los fragmentos `opt` y `par` se distinguen en la escena y se conservan al reabrir, con un caso en el corpus de secuencias de cada sintaxis que los admita (RF-108, RF-109).

## Aspecto por tipo de diagrama (promotor, 27-12-2026)

- [x] T024 Prueba primero (TST-002). RF-112a: color por participante, icono según su clase y fondo suave en bloques y notas.
- [x] T025 Prueba primero (TST-002). RF-112b: palabra del bloque en su pestaña de esquina y condición aparte en tono suave, en pantalla y exportada.
