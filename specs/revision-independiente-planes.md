# Revisión independiente de planes y tareas · 19 de diciembre de 2026

[Revisión de especificaciones](revision-independiente.md) · [Intención](../.specify/memory/product-intent.md) · [Historias](../Historias.md) · [Constitución](../.specify/memory/constitution.md) · [Arquitectura](../ARCHITECTURE.md)

## Alcance, método y límites

- Revisión de solo lectura de `plan.md`, `research.md`, `data-model.md`, `contracts/`, `quickstart.md` y `tasks.md` de las 17 funcionalidades, aprobados el 19-12-2026, contrastados con la constitución 2.1.0, PI-001, ARCHITECTURE, los ADR, `docs/versiones.md` e `Historias.md`.
- Dos revisores de otro modelo (Sonnet) en paralelo: R1 con 001 a 010 y 017; R2 con 011 a 016. El coordinador (Opus) comprobó en el texto el hallazgo bloqueante y los altos antes de corregir.
- Es una segunda opinión de otro modelo, no una auditoría humana. No se ejecutó nada. Los hechos marcados «a contrastar» se comprueban al instalar o en los pilotos.
- El análisis de cobertura mecánica ya estaba hecho y no se repitió.

## Resultado

| Revisor | Hallazgos | Bloqueantes | Altos | Medios | Bajos |
|---|---|---|---|---|---|
| R1 (001–010, 017) | 38 | 1 | 8 | 20 | 9 |
| R2 (011–016) | 40 | 0 | 9 | 24 | 7 |

Las referencias entre tareas de distintas funcionalidades se comprobaron una a una. Existen y hacen lo dicho, salvo las dependencias corregidas abajo.

## Resolución

El promotor delegó el 19-12-2026 todas las decisiones técnicas, incluidas las exclusiones de paridad y la redistribución. Cada corrección queda como tarea nueva al final de la funcionalidad, en la sección «Correcciones de la revisión independiente de planes», sin renumerar las anteriores. El hallazgo citado figura entre paréntesis en cada tarea.

### Decidido por el promotor

| Hallazgo | Decisión |
|---|---|
| R1-06 · CA-072 imposible con los topes de 003 y 006 | CA-072 pasa a 5.000 tablas y 15.000 relaciones. Registrado como PLN-002 en CAMBIO-008 de Historias. |

### Ediciones directas

| Hallazgo | Cambio |
|---|---|
| R1-01 · la fase 2 de 001 no podía cerrarse | El punto de control de la fase 2 exige `verify:quick` y bindings generados; la superficie igual al contrato se cierra con T035. Las demás funcionalidades esperan a la fase 2 y a T035. |
| R1-07 · redistribución después de copiar | T031 de 001 requiere antes la confirmación de T045. |
| R1-24 · banco de FPS retirado | 005 T016 lo convierte en `tests/rendimiento/fps/`. |
| R1-33 · prefijo `REG-` reutilizado | `REGLA-NO-DESACTIVABLE` en el contrato de 004. |
| R2-19, R2-23 · dependencias mal citadas | 012 depende de 016 T004, T005, T015 y T029 y de 011 T026; 013 depende de 002 T038 para `internal/credentials`. |
| R1-21, R2-33, R1-38 · plantilla de prueba primero sin concreción | Convención común al principio de cada sección de correcciones: archivo `_test.go` homónimo, casos de los criterios citados y registro del rojo en `ejecucion.md`. |

### Tareas nuevas por funcionalidad

| Funcionalidad | Tareas | Hallazgos |
|---|---|---|
| 001 | T047–T052 | R1-14, R1-28, R1-29, R1-30, R1-35, R1-05 |
| 002 | T030–T040 | R1-02, R1-04, R1-03, R1-10, R1-11, R1-15, R1-16, R1-17, R1-18, R2-23, R1-22 |
| 003 | T019–T020 | R1-08, R1-24, R1-34 |
| 004 | T019–T021 | R1-03, R1-20, R1-31 |
| 005 | T017–T018 | R1-23, R1-20 |
| 006 | T016–T017 | R1-26, R1-37 |
| 007 | T021–T022 | R1-12, R1-13 |
| 008 | T015–T016 | R1-09, R2-36, R1-36 |
| 009 | T014–T015 | R1-08, R1-32, R1-25, R2-29 |
| 010 | T018–T019 | R1-20, R1-27 |
| 011 | T026–T031 | R2-02, R2-07, R2-09, R2-29, R2-28, R2-40 |
| 012 | T018–T021 | R2-06, R2-18, R2-34, R2-24 |
| 013 | T023–T027 | R2-20, R2-21, R2-22, R2-32, R2-39 |
| 014 | T020–T022 | R2-30, R2-31, R2-37 |
| 015 | T018–T021 | R2-08, R2-09, R2-25, R2-38 |
| 016 | T023–T037 | R2-01, R2-03, R2-04, R2-05, R2-12, R2-13, R2-14, R2-15, R2-16, R2-17, R2-10, R2-11, R2-26, R2-27, R2-35 |

R1-19 (versiones de `golang.org/x/crypto` y `golang.org/x/sys` sin registrar) se resuelve al instalar: se registran en `docs/versiones.md` con su licencia antes de añadirlas a `go.mod`.

### Decisiones técnicas por delegación que conviene revisar

| Hallazgo | Decisión tomada |
|---|---|
| R1-04 | Los rangos de todos los contratos se expresan en unidades de código UTF-16, como CodeMirror y los analizadores JS; Go convierte en la frontera. |
| R1-05 | Preferencias en `preferencias.db` e historial en `historial.db`, separados. |
| R1-11 | Se conservan los 20 borradores más recientes por documento y el deshacer cuenta en el tope de 1 GB. |
| R2-07 | tdewolff/canvas sustituye al auxiliar Rust aprobado si supera el piloto; Rust queda como alternativa. |
| R2-12 | Claves Ed25519 separadas para la política y el actualizador; la rotación con dos claves aplica solo a la política. |
| R2-17 | Cómo se actualiza la CLI, también sin escritorio, se decide en el piloto del actualizador. |
| R2-18 | Por debajo de la versión mínima, la CLI permite `help`, `version`, `diagnostico`, `policy check` y `policy refresh`. Es una interpretación de RF-120 que conviene confirmar. |

### Pendiente del promotor

| Hallazgo | Motivo |
|---|---|
| R2-26 | CA-086 y CA-VIGILANCIA-01 no son verificables mientras el control de ausencia siga aplazado (D-016-3). Decidir si se marcan como no verificables en esta fase o se añade una simulación. |
