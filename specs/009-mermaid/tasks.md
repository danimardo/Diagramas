---
description: "Tareas de 009 Mermaid"
---

# Tareas · 009 Mermaid

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [contrato del adaptador](contracts/adaptador.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002).

**Organización**: una historia, HU-009 (US1). **Requisitos previos**: `Lenguaje` de 004 (T004), anfitrión JS de 003 (T011) y analizador Mermaid de secuencias de 007 (T009 y T011).

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-009.

---

## Fase 1: Preparación

- [x] T001 Añadir mermaid 13.0.0 y sus paquetes de diagrama de primera parte al paquete del anfitrión JS, sin los complementos de interacciones ni de etiquetas HTML.
- [x] T002 Generar con `mermaid font-table` las tablas de métricas de Inter y JetBrains Mono, y guardarlas en `internal/languages/mermaid/fuentes/` con la orden y la versión usadas.
- [x] T003 [P] Crear en `tests/corpus/mermaid/` un ejemplo por cada una de las 33 familias admitidas, uno de zenuml y los casos inseguros de CA-115.

---

## Fase 2: Base de la funcionalidad

- [x] T004 Escribir en rojo en `internal/languages/mermaid/familia_test.go` las pruebas de detección de familia e inventario (D-009-1). Según `data-model.md`:
  - `Familia.estado`: 32 admitidas, sequence delegada y zenuml excluida;
  - el diagnóstico `MMD-FAMILIA-NO-ADMITIDA` con su motivo.
  - `DocumentoMermaid.familia` detectada por la palabra clave de cabecera.
- [x] T005 Implementar la detección y el inventario en `internal/languages/mermaid/familia.go` hasta pasar T004.

---

## Fase 3: Historia 1. Renderizar Mermaid de forma segura y determinista (P1) 🎯 MVP

**Objetivo**: instancia segura por operación, avisos convertidos en diagnósticos, SVG determinista, escena por familia y edición de estilos y etiquetas (D-009-2).

**Comprobación independiente**: escenarios 1 a 5 de la [guía](quickstart.md).

- [x] T006 [P] [US1] Escribir en rojo en `internal/languages/mermaid/seguridad_test.go`, con monitor de red, la prueba de los cuatro casos de CA-115: directiva que relaja la seguridad, `click` con llamada, `<script>` e imagen remota. Cada uno produce su diagnóstico `MMD-` y ningún acceso. Cada `AvisoBiblioteca.codigo` (`data-model.md`) se traduce a un diagnóstico `MMD-`.
- [x] T007 [US1] Implementar en `internal/languages/mermaid/` la `ConfiguracionSegura` de `data-model.md` y la conversión de los avisos de la biblioteca en diagnósticos, hasta pasar T006:
  - `createMermaid()` por operación, con `securityLevel: 'stricter'`, `deterministic: true`, `linkSchemes` vacío, `limits` de D-003-1 y `fontTables`.
- [x] T008 [P] [US1] Escribir y pasar en `internal/languages/mermaid/determinismo_test.go` la prueba de SVG idéntico con dos perfiles (RF-103).
- [x] T009 [US1] Piloto por familia de rangos y escena (R-004): rangos de los analizadores, geometría del SVG y `idPrefix` fijo. Registrar en `research.md` las familias de solo visualización. *Informe en R-006 de `research.md`.*
- [x] T010 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar el `Motor` de 003 y la interfaz `Lenguaje` de 004, con la delegación de `sequenceDiagram` en 007 y las capacidades por familia según T009.
- [x] T011 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar la matriz de D-009-2 en `internal/languages/mermaid/matriz.go`: estilos y etiquetas admitidos; mover y redimensionar deshabilitados con el motivo «Mermaid calcula la distribución». (Mover se admite desde el 26-12-2026: [010](../010-edicion-bidireccional/tasks.md) T024.)
- [x] T012 [US1] Mostrar la etiqueta de familia en la barra del documento y escribir y pasar UI-TEST-048 a UI-TEST-050 en `tests/e2e/mermaid.spec.ts`. *Hecha (21-12-2026): la familia sale de la matriz de capacidades de `EdicionService.Capacidades` (sin método nuevo) y de los diagnósticos MMD-FAMILIA-*; UI-TEST-048 a 050 pasan en navegador contra la server build.*

---

## Fase 4: Cierre

- [x] T013 Ejecutar los 34 ejemplos del corpus sin red (CA-114) y `wails3 task verify`. *Cerrada el 21-12-2026 con `wails3 task verify` (antes, tras T012: los 34 ejemplos se abren en UI-TEST-048 y UI-TEST-049 sin ninguna petición externa; falta `wails3 task verify`, que ejecuta el coordinador). Nota del 20-12-2026: el corpus completo (33 familias, zenuml y los inseguros) pasa en `go test` con el anfitrión sin API de red y un monitor local sin accesos, pero no con el equipo desconectado; `wails3 task verify` no puede pasar entero en esta copia (5 fallos conocidos de `tests/watchers/exclusiones.test.ts` y UI-TEST-009, que también falla en la base d8526aa). Repetir tras T012 en la integración.*

## Dependencias y orden

- **Núcleo.** T005←T004. T007←T006. T010 depende de T005, T007 y T009.
- **Matriz.** T011 alimenta el registro de capacidades de 010.

## Ejecución en paralelo

```text
T002 y T003 a la vez; T006 y T008 a la vez.
```

## Estrategia

1. **MVP.** Inventario, seguridad y determinismo (T004 a T008).
2. **Después.** Escena por familia, matriz e interfaz.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T014 En T001: comprobar con `npm view mermaid dist-tags` que 13.0.0 es estable. Si no lo es, elegir la estable más reciente, revisar con Context7 la configuración (`createMermaid`, `deterministic`, `fontTables`) y registrarlo en `docs/versiones.md`. Recontar las familias contra el paquete real (R1-08, R1-32).
- [x] T015 En T002: las tablas de métricas se generan en desarrollo y se fijan con su hash; dependen de 001 T002 y T031. Configurar `htmlLabels: false` para que el SVG no use `foreignObject` (R1-25, R2-29). *Hecha (20-12-2026): mermaid 13 retiró `htmlLabels` (aviso `CONFIG_REMOVED_KEY`); sin el complemento de etiquetas HTML el núcleo solo dibuja texto SVG, así que la clave no se pasa y la ausencia de `foreignObject` se comprueba en las pruebas (ver `ejecucion.md`).*

## Aspecto por tipo de diagrama (promotor, 27-12-2026)

- [x] T032 Prueba primero (TST-002). RF-115a a e: aspecto de flujo, clases, entidad-relación y estados.
