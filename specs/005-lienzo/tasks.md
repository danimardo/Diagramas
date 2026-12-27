---
description: "Tareas de 005 Lienzo, estilos y distribución"
---

# Tareas · 005 Lienzo, estilos y distribución

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-010), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-005 (US1). **Requisitos previos**: fase 2 de 001, T009 y T010 de 002 (revisiones y deshacer), y T007 y T011 de 003 (contrato y anfitrión JS).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-005.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Añadir @xyflow/svelte 2.1.0, konva 10.14.0, dagre 3.1.1 y elkjs 0.12.2, con las versiones de `docs/versiones.md`.
- [x] T002 Preparar en `tests/piloto-dibujo/` el banco de pruebas en WebView2 con 1.000 tablas y 3.000 relaciones, para medir los FPS de navegación y zoom con @xyflow y con konva.
- [ ] T003 Reserva humana (D-005-2): con el informe de T002, confirmar @xyflow para grafos y konva para secuencias si alcanzan 45 FPS o más. Si no los alcanzan, decidir la alternativa.
  - **Bloqueada para el promotor (19-12-2026).** El piloto ([R-008](research.md#r-008--informe-del-piloto-hall-005-t002)) no alcanza 45 FPS con la escena completa a la vista: @xyflow 18,6 y 29,6; konva 6,8 a 9,3 (13,6 y 24,1 con recorte propio). Hay que decidir la alternativa o aceptar niveles de detalle.

---

## Fase 2: Base de la funcionalidad

- [x] T004 [P] Escribir en rojo en `internal/styles/styles_test.go` las pruebas de precedencia (vista manual > manual > regla > estilo > tipo > tema) y del origen de cada valor:
  - `ValorResuelto.origen` según `data-model.md`;
  - un color libre exige contraste validado (`AjusteEstilo.valor`).
  - `ReglaCondicional.orden` (gana la primera) y `EstiloReutilizable.propiedades` según `data-model.md`.
- [x] T005 Implementar `internal/styles/` hasta pasar T004.

---

## Fase 3: Historia 1. Organizar el lienzo con estilos y distribución sin tocar la fuente (P1) 🎯 MVP

**Objetivo**: estilos con su origen, distribución manual, automática e inteligente, complemento visual con historial compartido, paneles y vista estructurada.

**Comprobación independiente**: escenarios 1 a 9 de la [guía](quickstart.md).

### Distribución (RF-107)

- [x] T006 [P] [US1] Escribir en rojo en `internal/layout/layout_test.go` las pruebas de distribución con una escena de cruces conocida:
  - en modo inteligente, los elementos fijados no se mueven y el desplazamiento medio es menor;
  - las coordenadas externas a la selección no cambian (CA-LIENZO-01);
  - `SolicitudDistribucion.modo` según `data-model.md`.
- [x] T007 [US1] Implementar `internal/layout/` con dagre y elkjs en el anfitrión JS de 003 (D-005-1) y los modos manual, automático e inteligente, hasta pasar T006.

### Complemento visual (RF-043, RF-044)

- [x] T008 [P] [US1] Escribir en rojo en `services/complemento_test.go` la prueba de integración que aplica estilos y posiciones y compara la fuente byte a byte (CA-043). Debe incluir `ComplementoVisual.revisionVisual` con el historial compartido y `origen=lienzo`.
- [x] T009 [US1] Implementar `services/complemento.go` (`AplicarCambiosVisuales`) y `services/distribucion.go` (`DistribucionService`). La reorganización completa crea una versión y se deshace en un paso (CA-107). Deben pasar T008.

### Lienzo e interfaz (RF-017, RF-105)

- [x] T010 [US1] Implementar en `frontend/src/features/lienzo/` el dibujo con el motor de T003, la selección, la cuadrícula, el minimapa y la señal estática con movimiento reducido (PAR-018).
- [x] T011 [P] [US1] Implementar la sección Estilo del inspector (UI-DEC-010), con el origen de cada valor y la acción de quitar el ajuste, en `frontend/src/features/inspector/`.
- [x] T012 [P] [US1] Implementar en `frontend/src/features/paneles/` las divisiones, el movimiento de pestañas entre paneles y ventanas, maximizar y restaurar, y las distribuciones guardadas.
- [x] T013 [P] [US1] Implementar la vista estructurada en `frontend/src/features/estructura/`, operable por teclado y con extremos y cardinalidad legibles por Narrador (RF-105).
- [x] T014 [US1] Escribir y pasar UI-TEST-029 a UI-TEST-034 y el escenario 5 en `tests/e2e/lienzo.spec.ts`.

---

## Fase 4: Cierre

- [ ] T015 Reserva humana: recorridos nativos de los escenarios 7 (dos monitores, solo teclado), 8 (Narrador con 50 tablas) y 9 (sin efectos), con evidencia.
- [x] T016 Convertir `tests/piloto-dibujo/` en el banco reutilizable `tests/rendimiento/fps/` tras registrar D-005-2 (R1-24) y ejecutar `wails3 task verify`.

## Dependencias y orden

- **Piloto de dibujo.** T002 → T003 → T010.
- **Núcleo.** T005←T004 y T007←T006. T009 depende de T005 y T007.
- **Interfaz.** T011 a T013 dependen de T009.
- **Consumidores.** 006 a 010 usan el lienzo, el complemento y la distribución.

## Ejecución en paralelo

```text
T002 y T004 a la vez; T006 y T008 a la vez; T011, T012 y T013 a la vez.
```

## Estrategia

1. **MVP.** Estilos y complemento sin tocar la fuente (T004, T005, T008 y T009) con el lienzo (T010).
2. **Después.** Distribución, paneles y vista estructurada.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T017 Antes de T004: generar `frontend/src/design-system/tokens.json` con los colores de lienzo de cada tema desde los tokens CSS y embeberlo en `internal/styles`; prueba de coincidencia en `tests/tokens/` (R1-23).
- [x] T018 Antes de T009: prueba en rojo de superficie y contrato de `DistribucionService` en `services/distribucion_test.go` (R1-20).

## Barra del área sobre el lienzo (25-12-2026)

- [x] T019 Prueba primero (TST-002). UI-SPEC T4: al dividir a la derecha, el botón «Distribución» no tapa los controles del lienzo; con el lienzo en la esquina superior derecha la barra del área ocupa su propia fila (propuesta sin aprobar).

## Estilos del proyecto y reglas (26-12-2026)

- [x] T020 Prueba primero (TST-002). RF-043a: estilos con nombre del proyecto (`internal/styles/proyecto.go`, `ComplementoService.Estilos` y `GuardarEstilos`, diálogo de gestión).
- [x] T021 Prueba primero (TST-002). RF-044a: reglas ordenadas por tipo o «nombre contiene» y su edición en el diálogo.

## Vista del lienzo (26-12-2026)

- [x] T022 Prueba primero (TST-002). RF-135: primera apertura entera y centrada, y vista repuesta que no muestra nada se centra, en grafos y secuencias (UI-TEST-096).
- [x] T023 Prueba primero (TST-002). RF-136: conmutador «Mano» y Espacio temporal en ambos motores (UI-TEST-097).
- [x] T024 Prueba primero (TST-002). RF-137: «Ajustar a la ventana» y Ctrl+0 (UI-TEST-098).

## Decisiones del promotor (26-12-2026)

- [x] T025 Prueba primero (TST-002). RF-135: centrar la vista repuesta que muestra menos del 10 % de los elementos, en grafos y secuencias (UI-TEST-096).
- [x] T026 Prueba primero (TST-002). RF-138 (PAR-016): destacar al pasar el puntero las relaciones y sus extremos, en grafos y secuencias (UI-TEST-099).

## Cinta, división y ayuda (promotor, 27-12-2026)

- [x] T040 Prueba primero (TST-002). RF-150: división inicial al 50 %, pestañas en ventana estrecha y distribución elegida recordada (UI-TEST-150).
- [x] T041 Prueba primero (TST-002). RF-136 modificado: mano inteligente por defecto en ambos motores, recordada, y RF-138 con ella (UI-TEST-097 y UI-TEST-099).
- [x] T042 Prueba primero (TST-002). RF-151: menús y globos siempre dentro de la ventana (UI-TEST-151).
- [x] T043 Prueba primero (TST-002). RF-153 y RF-154: Tooltip y Toggletip del sistema de diseño, con escenario aislado, y Tooltip en los botones de icono (UI-TEST-153 y UI-TEST-154).
- [x] T044 Prueba primero (TST-002). RF-152: cinta del documento, también en la ventana aparte del lienzo, y UI-REG-005 del contrato visual (UI-TEST-152).

## Estructura agrupada (promotor, 27-12-2026)

- [x] T045 RF-105a: agrupación por grupo o área, campos con icono y marcas, y filtro (UI-TEST-123 y UI-TEST-124).

## Aspecto por tipo de diagrama (promotor, 27-12-2026)

- [x] T046 Prueba primero (TST-002). RF-154a: texto, iconos y marcas legibles sobre un fondo propio, en pantalla y exportado.
- [x] T047 Prueba primero (TST-002). RF-154b: las relaciones paralelas entre dos nodos se separan, con sus etiquetas, en pantalla y exportadas.

## Interrogaciones explicativas (promotor, 27-12-2026)

- [x] T048 Prueba primero (TST-002). RF-155: interrogaciones en la cinta, los paneles, conexiones y migraciones, preferencias y exportación, en es, en, pt y fr, y globos en los botones de icono que faltaban (UI-TEST-155).
