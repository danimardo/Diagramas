# Plan de implementación · 014 Ingeniería inversa

**Rama**: `014-ingenieria-inversa` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 4 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-018 y UI-DEC-019).

## Resumen

014 convierte el catálogo de 013 en el modelo de 006:
- selección jerárquica con dependencias y exclusiones;
- linaje sin guardar texto;
- comparación con la importación anterior, con renombrados confirmados y sin bajas inventadas en las partes no leídas;
- vistas y agrupaciones deterministas;
- comprobaciones programadas con zona horaria;
- avisos locales agrupados, con reglas de importancia y exclusiones.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: ninguna nueva; `time/tzdata` de la biblioteca estándar. Usa 013, 006 y 005.

**Almacenamiento**: el modelo y los perfiles en el proyecto; avisos, reglas personales, exclusiones y programación en el almacén local.

**Pruebas**: catálogos sintéticos; reloj simulado con cambios de hora; Gremlins sobre la precedencia de reglas y el diff.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: casos de uso y modelo.

**Objetivos de rendimiento**: importar y comparar 1.000 tablas dentro de D-003-1.

**Restricciones**: RF-058 (definiciones solo con permiso); RF-059c (sin bandeja ni inicio automático).

**Escala y alcance**: 25 requisitos y UI-TEST-071 a UI-TEST-076.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Aplicar diferencias con punto previo; sin bajas en partes desconocidas. | Cumple |
| IV · Seguridad | Sin texto de definiciones salvo permiso; avisos locales. | Cumple |
| VI · Experiencia | Avisos en el centro integrado sin interrumpir (UI-DEC-019). | Cumple |

## Estructura

```text
internal/reverse/          # catálogo → modelo, selección y linaje
internal/schema/diff/      # diferencias estructurales (compartido con 015)
internal/notices/          # avisos, reglas, exclusiones y limpieza
services/ingenieria_inversa.go, services/avisos.go
frontend/src/features/ingenieria-inversa/   # UI-SCR-028
frontend/src/features/avisos/               # centro de avisos y UI-SCR-029
```

## Entregas por orden

1. Catálogo → modelo y selección.
2. `internal/schema/diff` con prueba primero.
3. Comparación y aplicación.
4. Linaje según D-014-1.
5. Vistas y agrupaciones.
6. Programación.
7. Avisos, interfaz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-009 → OUT-010; OBJ-004 → OUT-004. |
| Dueño del estado | Modelo: el proyecto. Avisos y exclusiones: la cuenta del sistema (RF-059l). |
| Dependencias | 014 → 013 (catálogo y planificador) y → 006 (modelo). 015 reutiliza el diff. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-014-1 a D-014-3 aprobadas con la recomendación. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-014-1 | Alcance del linaje | Columnas en vistas y vistas materializadas; rutinas y triggers solo a nivel de objeto |
| D-014-2 | Agrupación automática | Componentes conexos y propagación de etiquetas determinista por encima de 50 tablas |
| D-014-3 | Importancia predeterminada de los avisos | Tabla de R-006 |

## Seguimiento de complejidad

Sin infracciones.
