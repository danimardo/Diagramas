---
description: "Tareas de 017 Rendimiento, accesibilidad y validación integral"
---

# Tareas · 017 Rendimiento, accesibilidad y validación integral

**Entrada**: [plan](plan.md), [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/rendimiento.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero en el núcleo Go y en el contrato del servicio (TST-002).

**Organización**: una historia, HU-017 (US1). **Requisitos previos**: 010, 012, 015 y 016 cerradas (mapa), y el paquete instalable de 016.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-017.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Reserva humana (D-017-5): fijar en `docs/versiones.md` la versión de la herramienta automática de accesibilidad, con su fuente.
- [x] T002 Reserva humana (D-017-3): preparar el equipo de referencia y registrar sus datos según `data-model.md` (`EquipoMedida`).
- [x] T003 Escribir en rojo en `tests/rendimiento/generador/generador_test.go` la prueba de determinismo del generador: la misma semilla produce los mismos modelos. Debe cubrir los tamaños de `EscenarioReferencia.tamaños` de `data-model.md` para DBML, secuencias, BPMN y Mermaid (D-017-1).
- [x] T004 Implementar el generador en `tests/rendimiento/generador/` hasta pasar T003.

---

## Fase 2: Base de la funcionalidad

- [x] T005 Escribir en rojo en `internal/performance/performance_test.go` las pruebas de la regla del modo según `data-model.md` (`ModoRendimiento.motivo` y `MuestraFps`):
  - activación por tamaño de RNF-071;
  - activación con el percentil 5 por debajo de 45 FPS durante 3 s;
  - desactivación con 50 FPS o más durante 10 s;
  - sin oscilaciones;
  - independencia de RF-063p.
- [x] T006 Implementar `internal/performance/` hasta pasar T005.
- [x] T007 Escribir en rojo la prueba de contrato de [rendimiento.md](contracts/rendimiento.md) en `services/rendimiento_test.go`, incluido el tope de 120 muestras por llamada.
- [x] T008 Implementar `services/rendimiento.go` (`RendimientoService` y el evento `rendimiento:modo`) hasta pasar T007.

---

## Fase 3: Historia 1. Trabajar con modelos grandes por teclado sin perder la respuesta (P1) 🎯 MVP

**Objetivo**: modo de rendimiento operativo, arnés de medida, accesibilidad verificada, validación del paquete y paridad cerrada.

**Comprobación independiente**: CA-BASE-017.

### Modo de rendimiento (RNF-072)

- [x] T009 [US1] Implementar en `frontend/src/features/rendimiento/`:
  - el envío de muestras de FPS como máximo una vez por segundo;
  - el indicador UI-REG-010 con su motivo, anunciado una sola vez;
  - paneles opacos;
  - carga progresiva con patrón y texto.
- [x] T010 [US1] Escribir y pasar UI-TEST-051 y UI-TEST-052 en `tests/e2e/rendimiento.spec.ts`, incluido CA-072 con 5.000 tablas y 15.000 relaciones.

### Arnés de medida (RNF-071)

- [x] T011 [US1] Implementar en `tests/rendimiento/` el arnés con la compilación de medida (contadores fuera del paquete normal) y la tarea `rendimiento` en `Taskfile.yml`. Debe ejecutar 20 veces cada indicador de R-002 y guardar `SerieMedida` sin redondear en `tests/rendimiento/resultados/`.
- [x] T012 [US1] Reserva humana: ejecutar el arnés en el equipo de referencia con los cuatro escenarios. Los incumplimientos se registran como defectos en la funcionalidad responsable, sin cambiar los objetivos.

### Recálculo y preferencias (017 · CA-035c, CA-036b, CA-037c, CA-038b)

- [x] T013 [P] [US1] Escribir y pasar en `tests/integracion/recalculo_test.go` las pruebas de recálculo de 015:
  - ambos lados del límite;
  - variación por separado de la complejidad y de la duración previa (esta última solo ofrece pasar a manual, nunca cambia el modo);
  - cada valor de RF-063q justo antes, en y por encima del umbral;
  - posibilidad de seguir trabajando y cancelar.
- [x] T014 [P] [US1] Escribir y pasar en `tests/integracion/preferencias_rendimiento_test.go` la prueba de aislamiento con dos equipos y dos usuarios (RF-018a). La simulación sigue vigente y el archivo portable no cambia.

### Accesibilidad (RNF-070, RF-134)

- [x] T015 [US1] Crear la matriz de criterios en `tests/accesibilidad/criterios.md`, según `data-model.md` (`ComprobacionAccesibilidad.tipo`): la lista de RF-134 más los de D-017-4, cada uno con su comprobación automática o manual.
- [x] T016 [US1] Integrar la herramienta de T001 en Playwright en `tests/accesibilidad/` y registrar el resultado por criterio automatizable.
- [ ] T017 [US1] Reserva humana: recorridos con Narrador y NVDA sin ratón. Cubren la vista estructurada, las propiedades y relaciones, el centro de avisos (CA-070a) y el entorno activo con alto contraste (CA-070b). El resultado se anota en `tests/accesibilidad/criterios.md`.

### Paquete instalado y paridad

- [ ] T018 [US1] Reserva humana: sobre el paquete instalado en Windows x64, sin consola de desarrollo, ejecutar con su evidencia:
  - PAR-031 con monitor de red;
  - CA-077;
  - CA-111 y CA-112 con Process Monitor;
  - los cinco motores de 013.
- [ ] T019 [US1] Revisar el inventario PAR de `specs/001-infraestructura/spec.md`: cada «Verificada» enlaza su ejecución y cada «Excluida» tiene aprobación. Comprobar que HALL-001 está resuelto (RF-133).
- [ ] T020 [US1] Reserva humana: el promotor confirma el cierre del inventario (CA-133).

---

## Fase 4: Cierre

- [x] T021 Ejecutar `wails3 task verify` y registrar base, comando, sistema, resultado, evidencia y límites.

## Dependencias y orden

- **Generador y núcleo.** T004←T003, T006←T005, T008←T007 y T009←T008.
- **Medida.** T011 depende de T004. T012 depende de T002 y T011.
- **Accesibilidad.** T016 depende de T001 y T015.
- **Paquete y paridad.** T018 depende del instalador de 016. T020 depende de T019.

## Ejecución en paralelo

```text
T003 y T005 a la vez; T013, T014 y T015 a la vez.
```

## Estrategia

1. **Primero.** Regla y modo de rendimiento (T005 a T010).
2. **Después.** Medida, accesibilidad, paquete y paridad.

## Correcciones de la revisión de lo implementado (23-12-2026)

- [x] T022 [US1] Prueba primero (TST-002): superar el tope de distribución de 200 tablas o nodos activa el modo de rendimiento, con aviso (RNF-072a), en `internal/performance/` y `services/rendimiento.go`.
