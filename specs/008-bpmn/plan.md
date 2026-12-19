# Plan de implementación · 008 BPMN

**Rama**: `008-bpmn` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/adaptador.md) y [guía de validación](quickstart.md). Interfaz de nivel 1 en [ui-spec.md](ui-spec.md).

## Resumen

Adaptador BPMN:
- XML revisado en Go antes de bpmn-moddle, sin entidades externas y con topes;
- extensiones conservadas y geometría de BPMN DI o de elkjs;
- contenido ejecutable conservado como texto y marcado;
- sintaxis textual de Diagrams si HALL-001 la confirma;
- matriz de edición para 010.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5.

**Dependencias principales**: bpmn-moddle 10.4.0, ya aprobado, en el anfitrión JS de 003; `encoding/xml`; el `Distribuidor` de 005.

**Almacenamiento**: ninguno propio.

**Pruebas**: prueba primero (TST-002), fuzzing de XML, corpus y monitor de red.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: adaptador de lenguaje.

**Objetivos de rendimiento**: dentro de D-003-1.

**Restricciones**: RF-113; principio IV.

**Escala y alcance**: RF-113 y UI-TEST-045 a UI-TEST-047.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Elementos no admitidos y extensiones conservados; borrar con diferencias. | Cumple |
| IV · Seguridad | Sin DTD ni entidades; nada ejecutable; sin red. | Cumple |
| V · Evidencia | Fuzzing y monitor de red. | Cumple |

## Estructura

```text
internal/languages/bpmn/     # revisión XML, modelo, escena, símbolos y matriz
tests/corpus/bpmn/
```

## Entregas por orden

1. Revisión XML con prueba primero.
2. Piloto de ida y vuelta con bpmn-moddle.
3. Modelo, escena y diagnósticos.
4. Sintaxis textual según HALL-001.
5. Matriz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-003 → OUT-003. |
| Seguridad | XML revisado en Go antes del motor JS. |
| Impacto | 011 importa y exporta BPMN de Draw.io a través de este modelo. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-008-1 aprobada con la recomendación. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-008-1 | Matriz de edición de BPMN | Tabla de R-005 |

## Seguimiento de complejidad

Sin infracciones.
