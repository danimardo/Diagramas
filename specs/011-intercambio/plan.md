# Plan de implementación · 011 Intercambio y exportación

**Rama**: `011-intercambio` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 3 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-014 y UI-DEC-015).

## Resumen

011 exporta e importa:
- un pintor único y propio en Go (sobre `golang.org/x/image`, sin tdewolff/canvas ni auxiliar Rust) dibuja PDF, PNG, JPEG, WebP y SVG desde la escena, igual en el escritorio y en la CLI;
- consolidados, plantillas, paginación con umbral de legibilidad y perfiles con exclusiones prioritarias;
- importación y exportación de Draw.io con revisión de pérdidas;
- importación de SQL por sentencias sin ejecutar nada y exportación de DDL por dialecto.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: `golang.org/x/image` (BSD-3, ya en `go.mod`) para el pintor propio (D-011-1, decisión del promotor del 21-12-2026); @dbml/core 13.1.1, ya aprobado; la revisión XML de 008; el modelo de 006.

**Almacenamiento**: perfiles en el proyecto; salidas con escritura en temporal y renombrado.

**Pruebas**: comparación visual, corpus de Draw.io y SQL, y fuzzing del divisor de sentencias.

**Plataforma**: Windows 11 x64; sin pantalla en la CLI.

**Tipo de proyecto**: casos de uso compartidos por el escritorio y la CLI.

**Objetivos de rendimiento**: dentro de D-003-1 por diagrama; aviso de memoria antes de imágenes grandes.

**Restricciones**: RF-087; nada de SQL ejecutado; sin recursos remotos en HTML.

**Escala y alcance**: 16 requisitos y los UI-TEST de exportación, publicación e importación.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Importar no toca el original; `strict` conserva el destino. | Cumple |
| II · CON-008 | HTML autónomo; sin red. | Cumple |
| IV · Seguridad | XML revisado; SQL nunca ejecutado; exclusiones prioritarias. | Cumple |
| V · Evidencia | Comparación visual y reimportación del DDL. | Cumple |

## Estructura

```text
internal/export/        # pintor, paginación, plantillas, consolidados y formatos
internal/profiles/      # perfiles y exclusiones
internal/interchange/   # drawio, sql (divisor y dialectos) y ddl
services/exportacion.go
services/importacion.go
frontend/src/features/exportacion/   # UI-SCR-006 y UI-SCR-021
frontend/src/features/importacion/   # UI-SCR-022
```

## Entregas por orden

1. Piloto del pintor (D-011-1), comparado con el lienzo.
2. Formatos de imagen y PDF, y WebP según D-011-2.
3. Paginación y umbral de legibilidad.
4. Perfiles, plantillas y consolidados.
5. Draw.io.
6. SQL y DDL según D-011-3.
7. Interfaz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-006 → OUT-007; OBJ-005 → OUT-005. |
| Fuentes | Context7: @dbml/core (formatos de importación y exportación) y x/image (`vector`, `font/sfnt`); tdewolff/canvas descartado el 21-12-2026 (R-007, R-008). |
| Dueño del estado | Perfiles: el proyecto. Plan de exportación: en memoria, caduca si cambia una revisión. |
| Dependencias nuevas | Ninguna: `golang.org/x/image` ya estaba en `go.mod` (D-011-1 resuelta el 21-12-2026 con el pintor propio; D-011-2 opción A). |
| Impacto | 012 llama a los mismos casos de uso. 014 y 015 reutilizan el divisor de sentencias y el DDL. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-011-1 (tras piloto), D-011-2 (opción A) y D-011-3 aprobadas con la recomendación. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-011-1 | Pintor propio en Go sobre `golang.org/x/image` | **Resuelta el 21-12-2026:** sin tdewolff/canvas por sus licencias transitivas (R-007, R-008) |
| D-011-2 | WebP sin pérdida | A: codificador propio limitado al modo sin pérdida |
| D-011-3 | Dialectos de DDL | PostgreSQL, SQL Server y MySQL con @dbml/core; MariaDB como MySQL; SQLite con analizador y emisor propios y limitados |

## Seguimiento de complejidad

| Elemento | Motivo | Alternativa más simple descartada |
|---|---|---|
| Codificador WebP propio | Ninguna biblioteca aprobada lo escribe | Aplazar WebP exige modificar RF-041 y RF-119 |
