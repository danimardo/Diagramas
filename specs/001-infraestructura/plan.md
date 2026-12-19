# Plan de implementación · 001 Infraestructura, Wails y sistema de diseño

**Rama**: `001-infraestructura` (sin crear; la preparación trabaja en `main` sin commits) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 1 de planes

Documentos de la fase: [investigación](research.md), [modelo de datos](data-model.md), [contratos](contracts/servicios.md), [catálogo de eventos](contracts/catalogo-de-eventos.md) y [guía de validación](quickstart.md). Diseño de interfaz aprobado en [ui-spec.md](ui-spec.md).

## Resumen

001 construye la base que usan las otras 16 funcionalidades:
- ventana Wails 3.1.0 con las regiones del [contrato visual](../../docs/ui/arquitectura-visual.md), Preferencias (UI-DEC-004), idioma, apariencia, efectos y foco;
- `@diagramas/design-system`, derivado sin marca de BeCall 1.14.0;
- servicios transversales en Go: preferencias, registro con catálogo y rotación, validación en frontera, utilidades de fecha y hora, e instancia única;
- *server build* para pruebas de extremo a extremo, herramientas de calidad y prueba de exclusiones de watchers;
- contraste del inventario de paridad con Diagrams v0.0.4.

No incluye documentos, proyectos ni exportación.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 (CON-002); TypeScript 7.1.2 estricto; Svelte 5.61.1 con runes. Equipo actual con Go 1.25.3: instalar requiere autorización (D-001-5).

**Dependencias principales**:
- Escritorio y frontend: Wails 3.1.0 y wails3 3.1.0, Vite 8.4.4, Tailwind CSS 4.3.5, @sveltejs/vite-plugin-svelte 7.3.3 y svelte-check 4.8.1.
- Persistencia: modernc.org/sqlite v1.64.0, si se aprueba D-001-1.
- Calidad y validación: Zod, golangci-lint v2, ESLint, Vitest, Testing Library, Playwright, Gremlins y StrykerJS, con versiones a fijar según D-001-4.
- Fuentes Inter y JetBrains Mono (OFL).

**Almacenamiento**: base interna SQLite por usuario con esquema versionado; en 001, solo preferencias (D-001-1). Registro en archivos rotados en la carpeta de registros del usuario.

**Pruebas**: `go test` con tablas, `-race` y fuzzing de los validadores; Vitest y Testing Library; Playwright contra la *server build* (TST-001); recorridos manuales guiados en Windows; Gremlins y StrykerJS en piloto no bloqueante (TST-003).

**Plataforma**: Windows 11 x64 (DEC-022). El código es portable y lo específico del sistema va en adaptadores con etiquetas de compilación.

**Tipo de proyecto**: aplicación de escritorio con CLI. En 001 no se crea la CLI, pero el dominio no importa Wails para que 012 la añada.

**Objetivos de rendimiento**: registrar la primera medición de escucha, primera petición, compilación y ventana útil. Investigar si la escucha supera 10 s. Medir el coste del vidrio cuando 005 aporte escenas grandes (DS-004). No se fijan presupuestos inventados.

**Restricciones**:
- Sin red ni telemetría (CON-008, CON-010).
- Validación decisiva en Go (VAL-001).
- Campos desconocidos y topes por frontera (VAL-002, VAL-003).
- Solo tokens y componentes del sistema de diseño (principio VI).

**Escala y alcance**: una ventana, ocho regiones activas del contrato, una pestaña de Preferencias, tres servicios, cuatro idiomas y 31 filas de paridad.

## Comprobación constitucional

*Puerta antes de la fase 0 y repetida tras la fase 1.*

| Principio | Comprobación | Antes | Después |
|---|---|---|---|
| I · Propósito e integridad | 001 no toca documentos. Unas preferencias ilegibles se conservan y no se sobrescriben. | Cumple | Cumple: estado *Ilegible* en el [modelo](data-model.md#preferencias). |
| II · Restricciones | CON-001 a CON-006 con versiones aprobadas. CON-007: solo Windows x64 con adaptadores etiquetados. CON-010: sin telemetría. CON-015 y CON-016: inventario de licencias y exclusión de marca. | Cumple, con D-001-5 pendiente | Cumple |
| III · Modularidad y contratos | Dominio en `internal/` sin Wails. Servicios finos con DTO generados. Cada frontera declara campos desconocidos y topes. | Cumple | Cumple: [contratos](contracts/servicios.md). R-002 queda como verificación previa a fijar el contrato. |
| IV · Seguridad y privacidad | Superficie mínima de tres servicios. Registro solo con catálogo y campos permitidos. Argumentos de otra instancia tratados como entrada no confiable. | Cumple | Cumple: [catálogo](contracts/catalogo-de-eventos.md). |
| V · Calidad y evidencia | Prueba primero en `internal/` y en los contratos (TST-002). Recorridos nativos aparte de Playwright. | Cumple | Cumple: [guía de validación](quickstart.md). |
| VI · Experiencia y diseño | ui-spec aprobado; tokens y componentes; Sistema, Claro y Oscuro; reducción de transparencia y movimiento; WCAG 2.2 AA medido. | Cumple | Cumple |

No hay infracciones que justificar.

## Estructura del proyecto

### Documentación (esta funcionalidad)

```text
specs/001-infraestructura/
├── intent.md
├── spec.md
├── ui-spec.md
├── design/wireframes/
├── plan.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── servicios.md
│   └── catalogo-de-eventos.md
└── tasks.md            # paso 7, /speckit-tasks
```

### Código fuente previsto (raíz del repositorio)

```text
main.go                         # composición de escritorio y servidor
main_desktop.go                 # //go:build !server: instancia única, ventana y menú
services/
├── aplicacion.go
├── preferencias.go
└── registro.go
internal/
├── preferences/                # reglas, valores admitidos y caso de uso
├── storage/                    # base interna SQLite y esquema versionado (D-001-1)
├── logging/                    # envoltorio slog, catálogo, rotación y saneamiento de rutas
├── validation/                 # topes y errores estables compartidos (VAL-002, VAL-003)
├── clock/                      # reloj y zona inyectados (VAL-004)
├── instance/                   # validador de argumentos de otra instancia (VAL-006)
└── platform/windows/           # //go:build windows: idioma, tema, transparencia y rutas de datos
frontend/
├── src/
│   ├── adapters/               # único consumidor de bindings y runtime
│   ├── design-system/          # @diagramas/design-system e INVENTARIO.md
│   ├── shared/                 # i18n, foco, regiones y banda de avisos
│   └── features/
│       ├── ventana/            # estructura de regiones y estado vacío
│       └── preferencias/       # UI-SCR-004
└── bindings/                   # generados
tests/
├── e2e/                        # Playwright contra la server build
├── validation/casos-001.json   # casos compartidos Zod y Go
└── watchers/                   # prueba de exclusiones
docs/go-buenas-practicas.md
.golangci.yml
Taskfile.yml
scripts/arrancar.mjs
```

**Decisión de estructura.** Se sigue la tabla de rutas de [ARCHITECTURE](../../ARCHITECTURE.md#dónde-colocar-cada-cambio). `internal/storage` e `internal/validation` se crean aquí porque los usan 002 y todas las fronteras posteriores; `internal/platform/windows` concentra lo exclusivo de Windows para cumplir CON-007.

## Entregas por orden

1. **Pilotos.** Comprobar en un módulo desechable fuera del árbol del producto los cuatro comportamientos de Wails 3.1.0: campos desconocidos (R-002), instancia única (R-003), marca del binario de servidor (R-004) y pánicos en servicios (R-005). Registrar el resultado y ajustar el contrato antes de seguir.
2. **Núcleo Go con prueba primero.** `clock`, `validation`, `logging`, `storage` y `preferences`, con pruebas en rojo registradas.
3. **Servicios y bindings.** Los tres servicios, la prueba de superficie y la prueba de regeneración.
4. **Sistema de diseño.** Copia, inventario, exclusiones, paleta D, fuentes y pruebas de contraste, literales y marca.
5. **Ventana y Preferencias.** Regiones, foco, F6, idiomas, apariencia, efectos, estado vacío y estados del ui-spec.
6. **Calidad y arranque.** `.golangci.yml`, ESLint, guía de Go, Taskfile con `verify:quick`, `verify:impact`, `verify`, `test:e2e` y `verify:paquete`, `scripts/arrancar.mjs` y prueba de watchers.
7. **Validación.** Escenarios de la [guía](quickstart.md), recorridos nativos y primera medición.
8. **Paridad.** Contrastar las 31 filas PAR con Diagrams v0.0.4 (093a4f9) y elevar al promotor las exclusiones (RF-001a).

## Revisión de arquitectura

Aplicación de la [lista de revisión](../../docs/governance/architecture-check.md). Autor: Claude Code (coordinador). Revisor: pendiente; la revisión independiente de solo lectura se hará en el análisis global del paso 7. Revisión documental: árbol de trabajo de `main` sobre 0c0c731, 19-12-2026.

| Punto | Evidencia o motivo |
|---|---|
| Fuentes | PI-001 1.2.0, constitución 2.1.0, Historias (VAL, LOG, TST y DS), especificación, ADR-001, ADR-002 y ADR-011, ui-spec aprobado y contrato visual. |
| Trazabilidad | FOBJ-001 y FOBJ-002 → OBJ-013 y OUT-015; FOBJ-003 → OBJ-014; FOBJ-004 → paridad. Ninguna ampliación: la base SQLite adelantada se somete a D-001-1. |
| Usuario y datos | Tareas T1 a T3 del ui-spec. Unidad de guardado: cada preferencia al cambiarla. Recuperación: estado *Ilegible*. UX §33 aplicado y UXEF 1.0.0 registrado en `docs/ui/uxef.lock.json`. |
| Dueño del estado | Preferencias: `internal/preferences` con escritor único. Registro: `internal/logging`. Foco: frontend. Aceptación y persistencia coinciden: `Actualizar` responde después de guardar. |
| Dependencias de código | Dominio sin Wails; servicios → casos de uso; adaptador TS → bindings. Ningún ciclo. Un test de imports lo comprueba. |
| Contratos | Productor y consumidores, orden, respuesta tardía y fallo en [servicios](contracts/servicios.md). |
| Seguridad | Tres servicios; topes; argumentos de otra instancia no confiables; CSP restrictiva desde la primera ventana; registro sin contenido ni rutas personales. |
| Dependencias nuevas | Todas aprobadas en versiones.md o en CAMBIO-004 y CAMBIO-005. Se resuelven sin dependencias nuevas la rotación (D-001-2), i18n y las comprobaciones de contraste y literales. |
| Grafo de entregas | 001 no depende de nadie. Consumidores: todas las demás, a través de `validation`, `logging`, `clock`, `storage`, el sistema de diseño y la ventana. |
| Controles | Cada control de la guía se crea en 001; ninguno existe hoy. Dobles: solo en pruebas de interfaz aislada. Verificaciones reales: *server build* y recorridos nativos. |
| Umbrales | Contraste WCAG 2.2 AA; registro de 10 MB, 200 MB y 14 días; topes de los contratos. Sin presupuestos de tiempo hasta la primera medición. |
| Impacto en otras funcionalidades | 002 hereda el esquema interno y la instancia única; 012 hereda `logging` y `validation` sin Wails; 016 hereda el catálogo y el visor de registros. Ningún cambio en sus especificaciones. |
| Intención | Revisión de alineación en solo lectura con `speckit.intent.review` en el análisis global del paso 7. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-001-1 a D-001-3 aprobadas con la recomendación; D-001-4 y D-001-5 se resuelven en el arranque acompañado. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

Detalle y alternativas en [investigación](research.md#decisiones-pendientes-del-promotor).

| ID | Decisión | Recomendación |
|---|---|---|
| D-001-1 | Base interna SQLite en 001 para preferencias | Sí |
| D-001-2 | Rotación del registro | Implementación propia |
| D-001-3 | Numeración de `@diagramas/design-system` | 0.1.0 |
| D-001-4 | Versiones de herramientas de calidad y fuentes | Fijar en el arranque acompañado antes de instalar |
| D-001-5 | Instalar Go 1.27.5 y wails3 3.1.0 | Autorizar en el arranque acompañado |

## Seguimiento de complejidad

Sin infracciones constitucionales que justificar.
