# Plan de implementación · 015 Comparación y migraciones

**Rama**: `015-migraciones` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 4 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md), [equivalencias](contracts/equivalencias.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-020).

## Resumen

015 compara y genera migraciones sin ejecutarlas:
- comparación a tres bandas, entre motores y entre vistas;
- correspondencias con biblioteca, vínculo y excepciones;
- un generador puro con orden por dependencias, ciclos, riesgo, reversibilidad y estrategia transaccional recomendada;
- simulación vigente por huella, guardada en el proyecto, con recálculo automático o manual.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: ninguna nueva. Usa `internal/schema/diff` de 014, el modelo de 006 y el DDL por dialecto de 011.

**Almacenamiento**: migraciones, correspondencias y la última simulación en el proyecto; la biblioteca en el almacén local.

**Pruebas**: Gremlins sobre el orden, los ciclos, el riesgo y la vigencia; SQL generado validado por el arnés en bases desechables.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: dominio puro y casos de uso.

**Objetivos de rendimiento**: los límites de RF-063p y el umbral de RF-063q.

**Restricciones**: nunca ejecutar SQL de migración (AGENTS y ARCHITECTURE).

**Escala y alcance**: 37 requisitos y UI-TEST-077 a UI-TEST-082.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Simulación sobre una copia; los archivos anteriores se conservan; el historial no cambia. | Cumple |
| III · Contratos | Huella de vigencia; equivalencias revisadas. | Cumple |
| IV · Seguridad | Generador sin conexiones; destructivas excluidas por defecto. | Cumple |
| V · Evidencia | Mutación en las reglas de riesgo y orden. | Cumple |

## Estructura

```text
internal/compare/          # tres bandas, entre motores, vistas y correspondencias
internal/migrations/       # operaciones, orden, ciclos, riesgo, transacciones, simulación y emisión
data/equivalencias/        # tablas revisadas
services/comparacion.go, services/migraciones.go
frontend/src/features/comparacion/   # UI-SCR-003 y UI-SCR-031
frontend/src/features/migraciones/   # UI-SCR-030
```

## Entregas por orden

1. Operaciones, orden y ciclos, con prueba primero.
2. Riesgo, reversibilidad y transacciones.
3. Simulación y vigencia.
4. Emisión por dialecto.
5. Comparaciones y correspondencias.
6. Interfaz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-010 → OUT-011. |
| Frontera | `internal/migrations` no importa `internal/connectors` (regla prohibida de ARCHITECTURE), comprobado con una prueba de dependencias. |
| Dueño del estado | Migración y simulación: el proyecto. Biblioteca: el almacén local. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-015-1 (equivalencias como contrato revisado en tareas), D-015-2 y D-015-3 aprobadas. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-015-1 | Tablas de equivalencias y capacidades | Escribirlas en las tareas con fuente oficial por fila y revisarlas como contrato |
| D-015-2 | Umbrales de confianza de las correspondencias | 0,85 y 0,60 |
| D-015-3 | Riesgo predeterminado | Tabla de R-004 |

## Seguimiento de complejidad

Sin infracciones.
