# Plan de implementación · 006 DBML y entidad-relación

**Rama**: `006-dbml` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-009).

## Resumen

006 implementa DBML y entidad-relación:
- @dbml/core en el anfitrión JS y un modelo semántico propio en Go, compartido con 011, 014 y 015;
- niveles de detalle por zoom y por tabla;
- relaciones físicas, lógicas y sugeridas;
- exploración de dependencias con vistas guardadas estáticas y dinámicas;
- matriz de edición gráfica para 010.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: @dbml/core 13.1.1, ya aprobado, en el anfitrión JS de 003.

**Almacenamiento**: sugerencias decididas, relaciones lógicas y vistas en el proyecto (002).

**Pruebas**: prueba primero en la conversión (TST-002); fuzzing; Gremlins (TST-003); Playwright con teclado.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: adaptador de lenguaje.

**Objetivos de rendimiento**: escena dentro de D-003-1 con 1.000 tablas y 10.000 columnas.

**Restricciones**: los tres tipos de relación se distinguen por el trazo, no solo por el color; las relaciones lógicas no son claves foráneas.

**Escala y alcance**: 5 requisitos RF y UI-TEST-024 a UI-TEST-028.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Borrar desde el lienzo muestra diferencias; edición mínima de la fuente. | Cumple |
| III · Contratos | Modelo Go validado; topes antes del analizador; previsualización sin efectos. | Cumple |
| IV · Seguridad | El analizador JS no tiene red ni archivos (003). | Cumple |
| VI · Experiencia | UI-DEC-009 y trazos distinguibles. | Cumple |

## Estructura

```text
internal/languages/dbml/      # conversión, modelo, símbolos, reglas, correcciones y matriz
internal/schema/relations/    # sugerencias y exploración, reutilizables por 014 y 015
services/modelo.go
frontend/src/features/dbml/   # niveles, indicadores y exploración
tests/corpus/dbml/
```

## Entregas por orden

1. Piloto de rangos con @dbml/core.
2. Conversión al modelo con prueba primero.
3. Motor, símbolos, reglas y correcciones.
4. Sugerencias y exploración.
5. Niveles y vistas guardadas.
6. Matriz de edición y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-003 → OUT-003. |
| Dueño del estado | Modelo: el adaptador por revisión. Decisiones de sugerencia y vistas: el proyecto. |
| Dependencias | Depende de 003 y del anfitrión JS. `internal/schema/relations` no depende de DBML para que 014 lo reutilice. |
| Impacto | 011 exporta DDL desde este modelo; 015 compara sus instantáneas. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-006-1 y D-006-2 aprobadas con la recomendación. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-006-1 | Umbrales de zoom | Menos del 25 %, 25–40 %, 40–45 % y 45 % o más (el promotor cambió el 60 % el 27-12-2026) |
| D-006-2 | Matriz de edición de DBML | Tabla de R-005 |

## Seguimiento de complejidad

Sin infracciones.
