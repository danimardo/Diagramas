---
description: "Tareas de 001 Infraestructura"
---

# Tareas · 001 Infraestructura

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contratos](contracts/servicios.md), [catálogo de eventos](contracts/catalogo-de-eventos.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias. TST-002 exige prueba primero en el núcleo Go y en los contratos de servicios y bindings. Cada tarea de prueba registra el fallo previo esperado antes de su implementación.

**Organización**: 001 tiene una historia, HU-001 (US1). Sus requisitos se entregan en bloques que se pueden probar por separado. Las fases 1 y 2 son la base de las 16 funcionalidades restantes.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo: archivos distintos y sin dependencias pendientes.
- **[US1]**: HU-001.
- **Reserva humana**: la tarea necesita una autorización expresa del promotor antes de ejecutarse ([orquestación](../../docs/governance/agent-orchestration.md)).

---

## Fase 1: Preparación

**Propósito**: herramientas, versiones y pilotos que condicionan los contratos.

- [x] T001 Reserva humana (D-001-5): instalar Go 1.27.5 y wails3 3.1.0 en el arranque acompañado y registrar `go version` y `wails3 version` en `docs/versiones.md`. *Hecha por delegación del promotor (19-12-2026, «Instalar: Todo»).*
- [x] T002 Reserva humana (D-001-4): fijar en `docs/versiones.md` las versiones de Zod, golangci-lint v2, ESLint, Vitest, Testing Library, Playwright, Gremlins, StrykerJS, Inter y JetBrains Mono, con su fuente, antes de instalarlas. *Hecha por delegación del promotor (19-12-2026, «Decisiones: Todas»).*
- [x] T003 Crear el módulo Go en `go.mod` con la directiva `go 1.27.5` y la estructura de carpetas del plan: `services/`, `internal/{preferences,storage,logging,validation,clock,instance,platform/windows}/`, `frontend/src/{adapters,design-system,shared,features}/` y `tests/{e2e,validation,watchers}/`.
- [x] T004 Crear el proyecto Wails 3.1.0 con Svelte 5.61.1, TypeScript 7.1.2 estricto, Vite 8.4.4 y Tailwind CSS 4.3.5 en `frontend/package.json` y `frontend/vite.config.ts`, con las versiones de `docs/versiones.md`.
- [x] T005 [P] Piloto R-002 en un módulo desechable fuera del árbol del producto: cómo decodifica Wails 3.1.0 los campos desconocidos. Registrar el resultado en `specs/001-infraestructura/research.md` (R-002) y ajustar `contracts/servicios.md` si cambia el contrato.
- [x] T006 [P] Piloto R-003: instancia única con `SingleInstanceOptions` y `OnSecondInstanceLaunch`. Registrar el resultado en `research.md` (R-003).
- [x] T007 [P] Piloto R-004: *server build* con `-tags server` y comprobación de que el binario de escritorio no contiene el modo servidor. Registrar el resultado en `research.md` (R-004).
- [x] T008 [P] Piloto R-005: pánicos en servicios con `PanicHandler`. Registrar el resultado en `research.md` (R-005).

**Punto de control**: pilotos registrados y contratos ajustados antes de la fase 2.

---

## Fase 2: Base común (bloquea todo lo demás)

**Propósito**: núcleo Go transversal, servicios, bindings y controles de calidad que usan las 17 funcionalidades.

### Pruebas primero

- [x] T009 [P] Escribir pruebas en rojo de reloj y zona inyectados, con cambio de hora y entradas ambiguas (VAL-004), en `internal/clock/clock_test.go`.
- [x] T010 [P] Escribir pruebas en rojo y fuzzing de topes y errores estables (VAL-002, VAL-003) en `internal/validation/validation_test.go`, según `data-model.md` (Error estable: `codigo`, `parametros` y `operacion`).
- [x] T011 [P] Escribir pruebas en rojo del envoltorio de registro en `internal/logging/logging_test.go`:
  - límites de 10 MB por archivo, 200 MB en total y 14 días según `data-model.md` (Archivo de registro);
  - disco lleno simulado sin que falle la operación;
  - rutas sembradas normalizadas (LOG-005);
  - código o campo no permitido sustituido por `REG-EVENTO-INVALIDO` según `data-model.md` (Evento de registro: `codigo`, `nivel` y `campos`).
- [x] T012 [P] Escribir pruebas en rojo del esquema interno en `internal/storage/storage_test.go`: versión 1; una versión mayor que la conocida abre en solo lectura y avisa (`data-model.md`, Esquema interno).
- [x] T013 [P] Escribir pruebas en rojo y fuzzing del validador de argumentos de otra instancia en `internal/instance/instance_test.go`: hasta 64 argumentos de hasta 32 KiB cada uno; lista de tipos admitidos vacía (`data-model.md`, Argumentos de otra instancia).
- [x] T014 Escribir una prueba de dependencias que falle si un paquete de `internal/` importa Wails, en `internal/arquitectura_test.go`.

### Implementación

- [x] T015 [P] Implementar el reloj y la zona inyectados en `internal/clock/clock.go` hasta pasar T009.
- [x] T016 [P] Implementar topes, decodificación con la política de campos desconocidos de R-002 y errores estables en `internal/validation/validation.go` hasta pasar T010.
- [x] T017 Implementar en `internal/logging/` el envoltorio de `slog`, el catálogo de [catalogo-de-eventos.md](contracts/catalogo-de-eventos.md), la rotación propia (D-001-2), los estados *Activo*, *Suspendido* y *Recuperado* y la normalización de rutas, hasta pasar T011.
- [x] T018 Implementar la base interna SQLite con modernc.org/sqlite v1.64.0 (D-001-1) y el esquema versionado en `internal/storage/storage.go`, hasta pasar T012.
- [x] T019 [P] Implementar el validador de argumentos en `internal/instance/instance.go` hasta pasar T013.
- [x] T020 [P] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar en `internal/platform/windows/` (`//go:build windows`) la lectura del idioma, el tema, la transparencia y las rutas de datos de Windows.
- [x] T021 Escribir en rojo una prueba de superficie que compare los métodos registrados con [servicios.md](contracts/servicios.md), en `services/superficie_test.go`.
- [x] T022 Componer la aplicación en `main.go` y `main_desktop.go` (`//go:build !server`): ventana, CSP restrictiva, instancia única según T006, `PanicHandler` según T008 y los eventos `ARR-INICIO` y `ARR-CIERRE`.
- [x] T023 Generar los bindings y crear el adaptador único en `frontend/src/adapters/`, con la prueba de regeneración sin cambios (escenario 2 de la guía).

### Calidad y arranque

- [x] T024 [P] Crear `docs/go-buenas-practicas.md` (copia ajustada de la guía de Go) y `.golangci.yml` de partida con golangci-lint v2.
- [x] T025 [P] Configurar ESLint, Vitest y Testing Library en `frontend/eslint.config.js` y `frontend/vitest.config.ts`.
- [x] T026 Crear `Taskfile.yml` con `verify:quick`, `verify:impact`, `verify`, `test:e2e`, `verify:paquete` y `build:server`, y `scripts/arrancar.mjs`.
- [x] T027 Escribir la prueba de exclusiones de watchers en `tests/watchers/`. Debe rechazar una copia anidada y una salida generada, y detectar que se ha retirado una exclusión (ARCHITECTURE).
- [x] T028 [P] Configurar Playwright contra la *server build* en `tests/e2e/playwright.config.ts` (TST-001).
- [x] T029 [P] Configurar Gremlins y StrykerJS en piloto no bloqueante (TST-003) y registrar la primera medición de tiempo y ruido en `docs/mediciones/calidad.md`, fuera de `docs/governance/`.

**Punto de control**: `wails3 task verify:quick` en verde y bindings generados. La superficie igual al contrato (T021) se cierra con T035 (R1-01).

---

## Fase 3: Historia 1. Abrir la aplicación en mi idioma y con mi tema (P1) 🎯 MVP

**Objetivo**: ventana sin marca, con idioma, apariencia, efectos y foco, y Preferencias (UI-SCR-004, UI-DEC-004).

**Comprobación independiente**: CA-BASE-001. Arrancar la ventana con un enlace Go y comprobar el teclado y los temas sin activos corporativos.

### Sistema de diseño (RF-091, DS-001 a DS-003)

- [x] T030 [P] [US1] Escribir pruebas en rojo en `frontend/src/design-system/tests/`:
  - ningún recurso de BeCall;
  - contraste de 4,5:1 o 3:1 en todos los pares de tokens;
  - ningún literal de color fuera de los tokens.
- [x] T031 [US1] Requiere antes la confirmación de redistribución de T045 (ASM-002, R1-07). Derivar `@diagramas/design-system` 0.1.0 (D-001-3) desde `@becall/design-system` 1.14.0 en `frontend/src/design-system/`, con `INVENTARIO.md`, las exclusiones de marca, la paleta D e Inter y JetBrains Mono incrustadas (OFL), hasta pasar T030. *Derivación hecha; sigue pendiente la confirmación escrita de redistribución de T045 (ASM-002).*

### Preferencias (RF-069, RF-092, RF-093)

- [x] T032 [P] [US1] Escribir pruebas en rojo del caso de uso `ActualizarPreferencia` en `internal/preferences/preferences_test.go` según `data-model.md`:
  - valores admitidos de `Preferencias.idioma`, `Preferencias.apariencia` y `Preferencias.efectos`;
  - rechazo con `PRF-VALOR-NO-ADMITIDO`;
  - claves desconocidas conservadas;
  - clave de hasta 64 caracteres y valor de hasta 4 KiB;
  - estado *Ilegible* sin escritura.
- [x] T033 [P] [US1] Crear los casos compartidos de Zod y Go en `tests/validation/casos-001.json` (VAL-001).
- [x] T034 [US1] Implementar `internal/preferences/` (reglas, resolución de `sistema` e *Ilegible* con restablecimiento y `.ilegible-<instante UTC>`) hasta pasar T032 y T033.
- [x] T035 [US1] Implementar los servicios en `services/aplicacion.go`, `services/preferencias.go` y `services/registro.go`:
  - `AplicacionService.Estado`;
  - `PreferenciasService.Obtener`, `Actualizar` y `Restablecer`;
  - `RegistroService.Registrar`;
  - los eventos `sistema:apariencia` y `registro:estado`.

  Deben pasar T021 y la prueba de contrato de `contracts/servicios.md`.

### Ventana, idioma, apariencia y foco (RF-069, RF-092, RF-093, RF-094)

- [x] T036 [P] [US1] Implementar la i18n con es, en, pt y fr y la detección inicial en `frontend/src/shared/i18n/`, con los catálogos en `frontend/src/shared/i18n/locales/`.
- [x] T037 [P] [US1] Implementar el estado de foco y F6 entre regiones en `frontend/src/shared/focus/`, según `data-model.md` (Estado de foco de la ventana).
- [x] T038 [US1] Implementar en `frontend/src/features/ventana/` la estructura de regiones del [contrato visual](../../docs/ui/arquitectura-visual.md), el estado vacío, la banda de avisos y el indicador de depuración de la barra de estado.
- [x] T039 [US1] Implementar Preferencias (UI-SCR-004) en `frontend/src/features/preferencias/`, con idioma, apariencia, efectos y los estados del ui-spec. El vidrio solo va en los paneles; lienzo, editor y tablas son opacos.
- [x] T040 [US1] Escribir y pasar UI-TEST-001 a UI-TEST-006 en `tests/e2e/preferencias.spec.ts` contra la *server build*.

**Punto de control**: escenarios 1 a 8 de la [guía](quickstart.md) en verde.

---

## Fase 4: Cierre y comprobaciones transversales

- [ ] T041 Reserva humana: recorridos manuales guiados en Windows 11 de los escenarios 9 a 13 de la guía (ventana nativa, tema del sistema, transparencia, instancia única y preferencias ilegibles), con Narrador. Registrar la evidencia en `specs/001-infraestructura/quickstart.md`.
- [x] T042 Registrar la primera medición de escucha, primera petición, compilación y ventana útil (escenario 14 de la guía) en `docs/mediciones/arranque.md`, fuera de `docs/governance/`.
- [x] T043 Contrastar las 31 filas PAR de `specs/001-infraestructura/spec.md` con Diagrams v0.0.4 (093a4f9), con resultado, evidencia y estado por fila (RF-001, RF-001a).
- [x] T044 Reserva humana: el promotor aprueba las exclusiones de paridad propuestas en T043. Ninguna fila sigue en *Propuesta* (CA-001a).
- [x] T045 Crear `LICENSE` (Apache-2.0) y `NOTICE` en la raíz para el código propio (CON-015). Reserva humana: el promotor confirma por escrito su derecho a redistribuir los componentes derivados de `@becall/design-system` incluidos en T031 (ASM-002), y se registra en `frontend/src/design-system/INVENTARIO.md`. *Avance (19-12-2026): `LICENSE` y `NOTICE` creados; falta la confirmación escrita del promotor.*
- [x] T046 Ejecutar `wails3 task verify` y registrar base, comando, sistema, resultado, evidencia y límites según [TESTING](../../TESTING.md).

---

## Dependencias y orden

- **Fase 1.** T001 y T002 son reservas humanas que van primero. Los pilotos T005 a T008 son independientes entre sí.
- **Fase 2.** Depende de la fase 1. Cada implementación depende de su prueba: T015←T009, T016←T010, T017←T011, T018←T012 y T019←T013. T022 depende de T016 a T020. T023 depende de T022.
- **Fase 3.** Depende de la fase 2. T031←T030, T034←T032 y T033, T035←T034. T038 depende de T031, T036 y T037. T040 depende de T039.
- **Fase 4.** Depende de la fase 3. T043 puede hacerse en paralelo desde la fase 1, porque no depende del código.
- **Otras funcionalidades.** Ninguna puede implementarse hasta cerrar la fase 2 de 001 y T035, que hace pasar T021 (R1-01).

## Ejecución en paralelo

```text
Fase 1: T005, T006, T007 y T008 a la vez.
Fase 2: T009 a T013 a la vez; después T015, T016 y T019 a la vez.
Fase 3: T030, T032, T033, T036 y T037 a la vez.
```

Cada escritor trabaja en una copia aislada. El coordinador integra y ejecuta una sola validación pesada a la vez (AGENTS).

## Estrategia

1. **MVP.** Fases 1 a 3: ventana con idioma, tema, efectos y foco sobre la base común.
2. **Cierre.** Fase 4: recorridos nativos, medición y paridad.
3. **Base para las demás.** Al terminar la fase 2, 002 y 003 pueden empezar.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T047 Antes de T013: acotar los campos de texto del catálogo de eventos (`codigoRecibido`, `clave`, `extension`) al patrón `[A-Za-z0-9._-]{1,32}` y sustituir lo demás por `desconocido`; prueba primero con valores hostiles en `internal/logging/`; actualizar `contracts/catalogo-de-eventos.md` (R1-14).
- [x] T048 Con T005 y antes de T035: el contrato de `contracts/servicios.md` queda «a confirmar por T005» en campos desconocidos. Si Wails 3.1.0 los ignora, documentar la excepción y rechazarlos en Go con `json.Decoder.DisallowUnknownFields` sobre `json.RawMessage` en los métodos que escriben preferencias; prueba primero en `services/preferencias_test.go` (R1-28).
- [x] T049 Con T007 y T028: la *server build* de pruebas mantiene `WebSocketAllowAllOrigins` en falso, admite solo el origen de la prueba, exige un secreto aleatorio por ejecución y usa datos en un directorio temporal; prueba de que una conexión sin secreto u otro origen es rechazada. Los nombres de opción se contrastan con la documentación de Wails al implementar (R1-29).
- [x] T050 En T004: prueba de humo de `svelte-check`, ESLint y Vitest sobre un componente Svelte 5 estricto con TypeScript 7.1.2. Si falla, fijar la versión compatible anterior y registrarla en `docs/versiones.md` (R1-30).
- [x] T051 Antes de T013: añadir al catálogo `ARR-PROCESO` (inicio del proceso, instante monótono) y `ARR-VENTANA-UTIL` (primera vista interactiva) y emitirlos; prueba primero. Los usa 017 para el arranque en frío (R1-35).
- [x] T052 Antes de T014: guardar las preferencias en `preferencias.db`, separado del historial de 002 (`historial.db`). Restablecer unas preferencias ilegibles solo renombra `preferencias.db`; prueba primero de «preferencias ilegibles, historial intacto»; actualizar `data-model.md` (R1-05).
- [x] T053 Decidido por el promotor el 19-12-2026. Prueba primero (TST-002).
  - Crear la barra de menú nativa de la ventana con lo que ya existe:
    - Archivo: nuevo, abrir, guardar y salir;
    - Ayuda: Preferencias (la entrada que pide el ui-spec, T2) y Acerca de.
  - Las entradas se traducen a los cuatro idiomas y llaman a las mismas acciones que los atajos.
  - Las funcionalidades posteriores añaden sus propias entradas.
  - La comprobación en la ventana real forma parte del recorrido manual (T041).
- [x] T054 Decidido por el promotor el 21-12-2026. Prueba primero (TST-002). Completar la barra de menú nativa de T053:
  - Editar › Renombrar (F2), Ver › Historial, Ver › Comparar y migrar y Ayuda › Diagnóstico, traducidos a es, en, fr y pt.
  - Renombrar, Historial y Comparar y migrar se habilitan solo cuando procede (`FijarMenuHabilitado`): elemento único seleccionado, documento activo y proyecto con modelos DBML.
  - Los atajos del menú son solo texto: la entrada no registra aceleradores, así que F2 no se ejecuta dos veces (menú y ventana), y la ventana no atiende F2 dentro de un campo de texto.
  - La comprobación en la ventana nativa forma parte del recorrido humano (T041): la server build no tiene menú nativo y se prueba en Go y en Vitest.
