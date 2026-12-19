# Plan de implementación · 004 Editor de código y previsualización

**Rama**: `004-editor` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz aprobada en [ui-spec.md](ui-spec.md).

## Resumen

004 integra el editor de código y la vista previa:
- CodeMirror 6 como vista de la fuente de 002, con resaltado por lenguaje desde tokens;
- diagnósticos de 003 en su rango y reglas de calidad configurables;
- correcciones deterministas con diferencias y un solo deshacer;
- búsqueda de texto y estructura en Go con RE2, topes y cancelación.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript 7.1.2 con Svelte 5.61.1.

**Dependencias principales**: codemirror 6.0.2 y sus extensiones (versiones exactas según D-004-1). Paquetes de lenguaje de mermaid 13.0.0 solo para el resaltado. `regexp` de la biblioteca estándar.

**Almacenamiento**: activación de reglas en el almacén de preferencias de 001. Nada más.

**Pruebas**: `go test -race` de búsqueda y correcciones; casos compartidos Zod y Go; Vitest del editor con resultados simulados; Playwright contra la *server build*; Narrador.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: funcionalidad de escritorio. La búsqueda y las correcciones quedan disponibles para la CLI.

**Objetivos de rendimiento**: respuesta del editor de 100 ms o menos y búsqueda local de 1 s o menos con el modelo de RNF-071.

**Restricciones**: validación en Go; resaltado y gravedad sin depender solo del color (DS-002); sin IA (RF-048).

**Escala y alcance**: 4 requisitos RF y 6 criterios UI-TEST.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Un error del motor conserva el texto; las correcciones muestran diferencias y se deshacen en un paso. | Cumple |
| III · Contratos | Un único canal de diagnósticos (003); la búsqueda se valida en Go; respuestas tardías por revisión y operación. | Cumple |
| IV · Seguridad | RE2 evita expresiones de coste exponencial; la búsqueda no sale del proyecto abierto. | Cumple |
| V · Evidencia | Prueba primero en `internal/search` y en el contrato de correcciones. | Cumple |
| VI · Experiencia | UI-DEC-007 y UI-DEC-008; contraste medido de los tokens de resaltado. | Cumple |

## Estructura

```text
internal/search/          # consulta, índice de símbolos, topes y cancelación
internal/corrections/     # composición de correcciones de los adaptadores
services/busqueda.go  reglas.go  correcciones.go
frontend/src/features/editor/      # CodeMirror, resaltado, diagnósticos y correcciones
frontend/src/features/buscar/      # actividad Buscar (UI-DEC-007)
```

## Entregas por orden

1. Contrato `Lenguaje` y búsqueda en Go, con prueba primero.
2. Editor enlazado a `AplicarCambios` y sincronización por revisión.
3. Resaltado y diagnósticos.
4. Reglas y correcciones.
5. Actividad Buscar y resaltado cruzado con el lienzo de 005.
6. Validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente (análisis global). Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-001 y OBJ-013 → OUT-001 y OUT-015. |
| Dueño del estado | Fuente: 002. Diagnósticos: 003. Búsqueda: una operación por actividad. |
| Dependencias | Depende de 002 y 003. La interfaz `Lenguaje` la implementan 006 a 009. |
| Seguridad | Expresiones en RE2, topes y ámbito del proyecto abierto. |
| Dependencias nuevas | Extensiones de CodeMirror pendientes de fijar (D-004-1). |
| Impacto | 010 usa `Simbolos` para renombrar. 015 puede reutilizar la búsqueda estructural. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-004-2 aprobada con la recomendación; D-004-1 se fija en el arranque acompañado. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-004-1 | Versiones de las extensiones de CodeMirror y de los paquetes de lenguaje | Fijarlas en el arranque acompañado |
| D-004-2 | Topes de búsqueda | 10.000 resultados y 2 s |

## Seguimiento de complejidad

Sin infracciones.
