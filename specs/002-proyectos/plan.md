# Plan de implementación · 002 Persistencia, proyectos e historial

**Rama**: `002-proyectos` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 1 de planes

Documentos de la fase: [investigación](research.md), [modelo de datos](data-model.md), [manifiesto](contracts/manifiesto.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md). Diseño de interfaz aprobado en [ui-spec.md](ui-spec.md) (UI-DEC-005 y UI-DEC-006).

## Resumen

002 hace que el trabajo no se pierda:
- **Proyectos.** Carpeta y paquete `.diagramas` con el mismo manifiesto. Documentos independientes y espacio multiproyecto en varias ventanas, con una fuente en memoria por documento.
- **Guardado.** Manual y automático, conflictos al guardar y guardado múltiple con resultado por documento.
- **Historial y sesión.** Borradores, puntos, deshacer persistente y restauración de sesión.
- **Recuperación y copias.** Recuperación de operaciones interrumpidas, copias verificadas y cifradas, confianza local, vínculos, recientes y almacenamiento.

Resuelve HALL-005 (contraste de PRO-001 y PRO-002), M-2 (deshacer persistente) y L-2 (esquema criptográfico) con propuestas pendientes de aprobación.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5, TypeScript 7.1.2 y Svelte 5.61.1 (heredados de 001).

**Dependencias principales**: base interna de 001 con modernc.org/sqlite v1.64.0 (D-001-1); `archive/zip`, `crypto/sha256` y `crypto/aes` de la biblioteca estándar; golang.org/x/crypto/argon2 (D-002-3) y github.com/zalando/go-keyring v0.2.9 (D-002-4), ambos pendientes.

**Almacenamiento**: archivos del proyecto como fuente de verdad (ADR-002). La base interna, esquema 2, guarda sesión, historial, deshacer, operaciones, recientes, confianza, vínculos y copias.

**Pruebas**:
- `go test -race` con reloj inyectado y sistema de archivos temporal;
- fuzzing del lector de paquetes y del manifiesto;
- integración con fallos de disco y de SQLite simulados;
- Playwright contra la *server build*;
- recorridos nativos de varias ventanas y monitores;
- Gremlins sobre la detección de conflictos y el validador de paquetes (TST-003).

**Plataforma**: Windows 11 x64. Rutas, llavero y monitores en adaptadores etiquetados.

**Tipo de proyecto**: escritorio con núcleo reutilizable por la CLI (012 abre y guarda con los mismos casos de uso).

**Objetivos de rendimiento**: guardar un documento de 1 MiB sin bloquear la edición; borrador cada 5 s sin afectar a la escritura continua. Presupuestos exactos tras la primera medición con los datos de RNF-071.

**Restricciones**:
- Ninguna sobrescritura silenciosa (principio I).
- Sin atomicidad prometida entre archivos (ARCHITECTURE).
- Confianza, vínculos y credenciales nunca viajan.
- Sin vigilancia permanente de archivos (RF-005).

**Escala y alcance**: hasta los topes de D-002-2; 31 requisitos RF y 9 criterios ACL; 8 pantallas propias del ui-spec.

## Comprobación constitucional

| Principio | Comprobación | Antes | Después |
|---|---|---|---|
| I · Integridad | Original preservado ante conflicto e interrupción. Diferencias y confirmación antes de sobrescribir, recargar o restaurar. | Cumple | Cumple: [estados](data-model.md#estados-del-documento) y [operación multidocumento](data-model.md#estados-de-una-operación-multidocumento-rf-090). |
| II · Restricciones | CON-008 local; CON-010 sin nube propia de copias; CON-011 y CON-012 no aplican. | Cumple | Cumple |
| III · Contratos | Go dueño de la fuente y la revisión; validación de paquetes en Go; desconocidos conservados; topes. Instantes UTC. | Cumple | Cumple: [servicios](contracts/servicios.md) y [manifiesto](contracts/manifiesto.md). |
| IV · Seguridad | Paquetes hostiles rechazados; confianza local; contraseña de copias solo en el llavero con consentimiento; nada en claro si falla el cifrado. | Cumple, con D-002-3 y D-002-4 pendientes | Cumple |
| V · Evidencia | Prueba primero en `internal/`; recuperación y fallos simulados; recorridos nativos aparte. | Cumple | Cumple |
| VI · Experiencia | UI-DEC-005 y UI-DEC-006; estados con prioridad; sin confirmar «Guardado» antes de tiempo. | Cumple | Cumple |

## Estructura del proyecto

### Documentación

```text
specs/002-proyectos/
├── plan.md  research.md  data-model.md  quickstart.md
├── contracts/manifiesto.md
└── contracts/servicios.md
```

### Código fuente previsto

```text
services/documentos.go  proyectos.go  historial.go  recuperacion.go  copias.go
internal/
├── documents/          # fuente en memoria, revisiones, cambios y guardado
├── history/            # puntos, deshacer persistente y retención
├── projects/           # manifiesto, carpeta, paquete, validación y conversión
├── recovery/           # diario de operaciones y verificación al arrancar
├── backups/            # copias, verificación y cifrado
├── session/            # ventanas, pestañas y monitores
├── trust/              # confianza, vínculos y recientes
├── storage/            # migración del esquema interno 1 → 2
├── credentials/        # adaptador mínimo del llavero (D-002-4)
└── platform/windows/   # rutas de datos y monitores
frontend/src/features/
├── proyectos/          # Bienvenida, explorador, Nuevo documento, Acceso, Propiedades
├── guardado/           # marcas, cierre con cambios y banda de conflicto
└── recuperacion/       # pestaña Recuperación
tests/e2e/proyectos/
tests/fixtures/proyectos/   # proyectos sintéticos y paquetes hostiles
```

**Decisión de estructura.** PRO-002 aplicado: un paquete por responsabilidad, con el sistema de archivos y el llavero detrás de interfaces del consumidor para probar sin disco real cuando haga falta.

## Entregas por orden

1. Migración del esquema interno y `history` con contenidos deduplicados.
2. `documents`: fuente en memoria, `AplicarCambios`, guardado seguro y conflicto.
3. `projects`: manifiesto, carpeta, paquete, validación hostil y conversión.
4. `recovery`: diario, verificación al arrancar y resolución.
5. `session`, `trust`, recientes y vínculos.
6. `backups` y cifrado, condicionados a D-002-3 y D-002-4.
7. Servicios, bindings e interfaz del ui-spec.
8. Validación según la [guía](quickstart.md) y filas PAR-024 a PAR-028.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente (análisis global del paso 7). Base documental: `main` sobre 0c0c731, 19-12-2026.

| Punto | Evidencia o motivo |
|---|---|
| Fuentes | PI-001, constitución 2.1.0, ADR-002 a ADR-005 y ADR-008, PRO-001, PRO-002, HALL-005, M-2 y L-2. |
| Trazabilidad | OBJ-008 y OBJ-011 → OUT-009 y OUT-012. Sin ampliaciones: cifrado y copias ya están en RF-081 a RF-083. |
| Usuario y datos | Tareas del ui-spec. Unidad de guardado: el documento (RF-013). Recuperación: borradores, puntos y diario. |
| Dueño del estado | Fuente y revisión: `documents`, con escritor único por documento. Historial: `history`. Diario: `recovery`. Aceptación ≠ finalización: `Guardar` responde al terminar. |
| Dependencias | Servicios → casos de uso → interfaces de archivos y llavero. `documents` no depende de `projects`; `projects` usa `documents`. Sin ciclos. |
| Contratos | `AplicarCambios` es compartido con 004, 005 y 010: cambios de versión con aviso a sus planes. Respuesta tardía por revisión; cancelación de copias y conversiones; fallos parciales por documento. |
| Seguridad | Paquetes hostiles, rutas, confianza, contraseña, registro sin rutas personales (LOG-005). |
| Dependencias nuevas | x/crypto y go-keyring pendientes de aprobación con alternativa sin dependencia descrita. |
| Grafo de entregas | Depende de 001. Consumidores: 003 (revisión), 004, 005, 010 (cambios), 011 (proyecto para publicar), 012 (abrir y guardar sin ventana), 015 (simulación en el proyecto), 016 (datos en desinstalación). |
| Controles | Todos se crean en 002 sobre la base de 001. |
| Umbrales | RF-004, RF-009, RF-081 y RF-088 de la especificación; topes de D-002-2 pendientes de medida. |
| Impacto | 010 hereda el deshacer persistente (M-2) y debe usar `deshacer.origen`. 014 y 015 guardan su estado en el proyecto por el manifiesto; su plan lo concretará. |
| Intención | Revisión en solo lectura en el análisis global. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-002-1 a D-002-4 aprobadas con la recomendación; D-002-2 se confirma con la medición antes de cerrar 002. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-002-1 | Modelo y retención del deshacer persistente | 500 grupos y 90 días sin uso, sobre contenidos deduplicados |
| D-002-2 | Topes de apertura de proyectos | Tabla de R-004, confirmada tras medir |
| D-002-3 | Esquema criptográfico de copias | Argon2id y AES-256-GCM por fragmentos |
| D-002-4 | `internal/credentials` con go-keyring en 002 | Sí, adaptador mínimo |

## Seguimiento de complejidad

Sin infracciones constitucionales que justificar.
