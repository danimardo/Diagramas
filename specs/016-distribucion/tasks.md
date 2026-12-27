---
description: "Tareas de 016 Distribución y mantenimiento"
---

# Tareas · 016 Distribución y mantenimiento

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-016), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md), [guía de validación](quickstart.md) y [seguridad y mantenimiento](../../docs/governance/security-maintenance.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). La instalación y la actualización se prueban en Windows real con una cuenta estándar; las pruebas de navegador no las sustituyen.

**Organización**:
- **US1 = HU-016-A:** conocer e instalar una versión fiable.
- **US2 = HU-016-B:** «Acerca de» sin red.

La política y la guarda son la base común: las consultan 012 y las demás funcionalidades.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1] y [US2]**: historias.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [ ] T001 Reserva humana: generar el par de claves Ed25519 de la política y del actualizador fuera del repositorio. Solo las claves públicas entran en el producto; la privada nunca va a Git (CON-013).
- [x] T002 Reserva humana (D-016-2): elegir la herramienta de licencias de terceros y fijar su versión en `docs/versiones.md`.

---

## Fase 2: Base común. Política y guarda (RF-074, RF-120, RF-130, RF-131, RF-ACL-073)

- [x] T003 Escribir en rojo en `internal/policy/policy_test.go` las pruebas de la política según `data-model.md`:
  - `Politica.emitida` anterior a la última válida, ignorada;
  - firma con la clave vigente o la anterior, aceptada; con una clave desconocida, rechazada;
  - campos nuevos ignorados;
  - más de 256 KB, rechazada;
  - `Politica.min_version` comparada según SemVer: `1.2.0-beta` es inferior a `1.2.0`;
  - la mínima nunca baja.
- [x] T004 Implementar `internal/policy/` con `crypto/ed25519`, la copia local en el almacén de 001 (`EstadoPolitica.origen`) y `GuardaPolitica`, hasta pasar T003.
- [x] T005 Escribir en rojo y después implementar en `internal/policy/guarda_test.go` el modo restringido de RF-130:
  - **Permitidas:** solo lectura, exportar una copia, diagnóstico, actualizar y salir.
  - **Bloqueadas con motivo:** editar, importar, conectar, comparar, migrar y convertir.
  - **Trabajo en curso:** termina sin interrupción y el siguiente queda bloqueado (RF-ACL-073).
- [x] T006 Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/politica.go` (`PoliticaService`) y el evento `politica:estado`, y conectar la guarda a las acciones del escritorio.

---

## Fase 3: Historia 1. Conocer e instalar una versión fiable (P1) 🎯 MVP

**Objetivo**: archivos en uso, instalador por usuario, actualizador con firma y diferimiento, y registros y diagnóstico.

**Comprobación independiente**: escenarios 1, 2, 4 a 8, 10 y 11 de la [guía](quickstart.md).

### Archivos en uso (RF-073, D-016-1)

- [x] T007 [P] [US1] Escribir en rojo en `internal/inuse/inuse_test.go` las pruebas de archivos en uso:
  - un archivo bloqueado indica un proceso vivo;
  - uno sin bloqueo es un resto y se borra (`ProcesoEnUso` en `data-model.md`).
- [x] T008 [US1] Implementar `internal/inuse/` y el bloqueo de archivos en `internal/platform/windows/`, y registrar los procesos del escritorio y de la CLI al arrancar, hasta pasar T007.

### Actualizador (HU-016-A)

- [x] T009 [P] [US1] Escribir en rojo en `internal/update/update_test.go` las pruebas de la máquina de estados con un servidor local de pruebas y reloj simulado, según `EstadoActualizacion.estado` de `data-model.md`:
  - 30 s hasta el primer byte y 30 s sin datos;
  - dos intentos separados 60 s;
  - espacio del paquete más 50 MB;
  - firma errónea rechazada;
  - diferimiento ante trabajo activo;
  - progreso como máximo cada 250 ms.
- [x] T010 [US1] Implementar `internal/update/` sobre `app.Updater` de Wails v3 con el proveedor `endpoint`, la clave pública incrustada y los canales estable y preliminar (`PreferenciasActualizacion.canal` en `data-model.md`), hasta pasar T009.
- [x] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/actualizacion.go` (`ActualizacionService`, evento `actualizacion:estado`), el indicador de la barra de estado y el panel de actualización en `frontend/src/features/actualizacion/`, sin diálogos que interrumpan (UI-DEC-016).

### Instalador (RF-079, RF-131)

- [x] T012 [US1] Configurar en `build/windows/nsis/` el instalador NSIS por usuario:
  - componentes completo y solo CLI;
  - la política firmada vigente incluida;
  - rutas con espacios;
  - desinstalación selectiva confirmada, con la exportación previa de borradores, sin borrar nunca proyectos, originales ni exportaciones.
- [x] T013 [US1] Añadir a `Taskfile.yml` (ejecutar `version:set` y publicar son reservas humanas, CON-014) las tareas `version:check`, `version:set` e `instalador`, y la preparación de manifiestos con `wails3 updater manifest` y `verify` en `.local/publicacion/`, fuera de Git.

### Registros y diagnóstico (RF-077, RNF-078)

- [x] T014 [P] [US1] Escribir en rojo en `services/diagnostico_test.go` la prueba con secretos sintéticos sembrados: no aparecen en los registros ni en el paquete, y no hay envío (CA-077).
- [x] T015 [US1] Implementar `services/diagnostico.go` (`DiagnosticoService`), el visor de registros (UI-SCR-023) y el paquete de diagnóstico con vista previa (UI-SCR-024) en `frontend/src/features/diagnostico/`, hasta pasar T014. `PaqueteDiagnostico.vistaPrevia` y `PaqueteDiagnostico.errores` (`data-model.md`), generado solo a petición.

---

## Fase 4: Historia 2. Consultar versión, licencias y novedades sin red (P2)

**Objetivo**: «Acerca de» (UI-SCR-005) y Novedades y licencias (UI-SCR-025).

**Comprobación independiente**: escenario 9 de la guía (CA-016-B).

- [x] T016 [US2] Generar durante la compilación las licencias de terceros con la herramienta de T002 desde `go.mod` y el archivo de bloqueo del frontend, e incluir `CHANGELOG.md` en el paquete. Antes, con prueba primero, escribir en rojo `tests/licencias/compatibilidad_test.go`: falla si alguna licencia generada no es compatible con distribuir el producto bajo Apache-2.0 o le falta su aviso (ASM-008, CON-015). Integrar la comprobación en `verify` para que bloquee el paquete.
- [x] T017 [US2] Implementar `DiagnosticoService.AcercaDe` y las pantallas UI-SCR-005 y UI-SCR-025 en `frontend/src/features/diagnostico/`, con las novedades hasta la versión instalada.
- [x] T018 [US2] Escribir y pasar UI-TEST-059 a UI-TEST-064 en `tests/e2e/distribucion.spec.ts`.
  - **Cerrada (decisión del promotor, 26-12-2026)** con UI-TEST-059 a 063; 059 y 060 van con servicios simulados. UI-TEST-064 (desinstalador NSIS, sin interfaz web) pasa a la prueba manual de T019.

---

## Fase 5: Cierre

- [ ] T019 Reserva humana: prueba real en Windows 11 con una cuenta estándar. Cubre:
  - instalación completa y solo CLI;
  - actualización con una conversión larga de la CLI en curso;
  - restauración del ejecutable anterior;
  - desinstalación con borradores;
  - reinstalación conservando los datos;
  - UI-TEST-064 (RF-079), desde T018: desinstalar sin marcar nada conserva los datos;
  - UI-TEST-064 (RF-079), desde T018: marcar la casilla muestra la lista de datos que se borran, sin proyectos ni exportaciones.

  Evidencia en `specs/016-distribucion/quickstart.md`.
- [x] T020 Reserva humana (documento de gobierno): proponer al promotor el texto para `docs/governance/security-maintenance.md` que documente la vigilancia de RNF-086 sin activarla. El control de ausencia (D-016-3) se decide en el paso 8.
- [x] T021 Documentar en `docs/publicacion.md` la ventana de soporte de RNF-076 (12 meses desde la sucesora para seguridad y defectos críticos) y escribir la prueba de fechas de CA-076 en `internal/policy/soporte_test.go`: el fin de soporte no bloquea por sí solo. Plataformas: RNF-084 y RNF-085 se acreditan con T019 solo en Windows x64.
- [x] T022 Ejecutar `wails3 task verify` y registrar el resultado.

## Dependencias y orden

- **Base común.** T004←T003, T005 depende de T004 y T006 de T005. 012 (T005) y las acciones bloqueables de 002 a 015 dependen de T004 y T005.
- **Historia 1.** T008←T007, T010←T009 y T015←T014. T011 depende de T008 y T010. T012 depende de T001.
- **Historia 2.** Es independiente de la historia 1, salvo T016, que depende de T002.

## Ejecución en paralelo

```text
T007, T009, T014 y T021 a la vez; la historia 2 en paralelo con la historia 1.
```

## Estrategia

1. **Primero.** Política y guarda (fase 2), que desbloquea 012.
2. **MVP de la historia 1.** Instalador y actualizador.
3. **Historia 2.** Al final o en paralelo.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T023 Al cerrar 016: barrido en el que cada acción bloqueable de 002 a 015 llama a `GuardaPolitica`; prueba que enumera esos servicios y comprueba `POL-RESTRINGIDO` en modo restringido (R2-01).
- [x] T024 Antes de T010: la máquina de estados y el diferimiento viven en `internal/updates` sin Wails; un adaptador en `services/actualizador.go` envuelve `app.Updater`; alinear los nombres de ruta con ARCHITECTURE (R2-03).
- [x] T025 Con T009: pruebas de versión sin firma, solo con resumen, algoritmo inesperado y versión menor o igual a la instalada; el adaptador exige firma o rechaza (R2-04).
- [x] T026 Antes de T011: copia del ejecutable anterior, señal de arranque correcto con plazo y restauración si el nuevo no arranca, conservando los datos; prueba primero (R2-05).
- [ ] T027 Con T001: claves separadas para la política y para el actualizador; la rotación con dos claves aplica solo a la política, y lo documenta `research.md` (R2-12).
- [x] T028 Con T003: rechazar una política con igual `emitida` y distinto contenido; el estado de la política sobrevive a la desinstalación selectiva; el primer arranque verifica e importa la política del instalador (R2-13).
- [x] T029 Antes de T006: `internal/policy/fetch` (solo HTTPS, 15 s, 256 KB, redirecciones acotadas, `POL-SIN-RED`) con prueba primero, usable desde la CLI (R2-14).
- [x] T030 Con T009: pruebas con reloj simulado de la comprobación al arrancar y cada 24 h, el reintento a los 10 min, la vuelta a estable ante 404 y los canales de HU-016-A (R2-15).
- [x] T031 Con T010: usar `Check`, `DownloadAndInstall` y `Restart` con `WindowNone`, sin `CheckInterval`, y limitar el progreso a 250 ms (R2-16).
- [x] T032 En el piloto del actualizador: bloqueo exclusivo durante el intercambio y decisión de cómo se actualiza la CLI, también en equipos sin escritorio; declarar la dependencia en 001 y 012 (R2-17).
- [x] T033 Con T012: la desinstalación selectiva invoca `Diagramas.exe --desinstalar` con las opciones elegidas, que exporta borradores y borra credenciales y datos; prueba (R2-10).
- [x] T034 En T018: UI-TEST-059, 061 y 064 pasan a pruebas nativas o manuales con T019 como evidencia; Playwright cubre solo la interfaz con servicios simulados (R2-11).
- [x] T035 En T020: añadir la revisión de versiones de los lunes (05:47 y 06:47 UTC) (R2-26).
- [x] T038 PATH del usuario opcional en el instalador (RF-132): casilla sin marcar, `HKCU\Environment` con el tipo y el contenido conservados, sin duplicados, y baja que quita solo su entrada; pruebas con una clave de pruebas.
- [x] T039 Herramienta `diagramas-claves` para el promotor: genera dos pares Ed25519 fuera de Git, sin sobrescribir, con permisos restringidos y sin imprimir privadas; guarda de `-tags production` contra claves de prueba. **No sustituye a T001 ni a T027, que siguen abiertas.**
- [x] T040 Aviso único en la ventana tras restaurar el ejecutable anterior, en los cuatro idiomas y sin bloquear (extiende T026).
- [x] T036 Con T016: incluir en las licencias generadas y en la prueba de compatibilidad las fuentes OFL y, si se mantiene Rust, `Cargo.lock` (R2-27).
- [x] T037 Con T003: los avisos de la política tienen un tope de longitud y se muestran como texto plano escapado; prueba (R2-35).
- [ ] T041 Trabajo en curso (RF-073, RF-ACL-073; decisión del promotor del 26-12-2026): `GuardaPolitica.Iniciar` en exportar y publicar, convertir carpeta/paquete, importar de base de datos, crear y restaurar copias (manuales y automáticas) y simular migraciones, con liberación al terminar, fallar o cancelar. Prueba primero (TST-002) en `services/trabajo_en_curso_test.go`; UI-TEST-061 comprueba la banda durante un trabajo real.
