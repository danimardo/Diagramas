# Plan de implementación · 007 Secuencias de Diagrams, Mermaid y PlantUML

**Rama**: `007-secuencias` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-012).

## Resumen

007 es dueño del modelo de secuencia:
- tres analizadores y emisores propios en Go, con escena calculada en Go y sin Java;
- conversión entre las seis direcciones con informe de degradaciones y pérdidas, compartido con la CLI;
- corpus que resuelve la clasificación;
- rechazo de directivas hostiles;
- motor oficial de PlantUML opcional y contenido.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5.

**Dependencias principales**: ninguna de terceros en el núcleo; golangci-lint y Gremlins de 001. golang.org/x/sys para el Job Object (D-007-2). PlantUML 1.2026.10 y Java son opcionales y los aporta la persona.

**Almacenamiento**: configuración del motor en el almacén local de 001.

**Pruebas**: prueba primero en los analizadores (TST-002); fuzzing; corpus de seis direcciones; Gremlins; monitor de accesos para CA-111.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: adaptadores de lenguaje y conversión.

**Objetivos de rendimiento**: 500 mensajes en menos de 1 s, a medir.

**Restricciones**: la conversión siempre crea un documento nuevo; directivas hostiles nunca ejecutadas; motor en SANDBOX (principio IV).

**Escala y alcance**: 6 requisitos y UI-TEST-035 a UI-TEST-039.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Conversión con pérdidas solo tras mostrar la lista; la fuente nunca se sobrescribe; la CLI se detiene sin `--aceptar-perdidas`. | Cumple |
| I · DEC-021 | Tres sintaxis sin Java; participantes y orden conservados. | Cumple |
| IV · Seguridad | Directivas filtradas antes del motor; SANDBOX; Job Object; sin red. | Cumple, con D-007-2 pendiente |
| V · Evidencia | Corpus y monitor de accesos. | Cumple |

## Estructura

```text
internal/languages/sequence/          # modelo, escena y matriz de edición
internal/languages/sequence/diagrams/ # analizador y emisor
internal/languages/sequence/mermaid/
internal/languages/sequence/plantuml/ # incluido el filtro de directivas
internal/convert/sequence/            # conversión e informe
internal/platform/windows/jobs/       # Job Object (D-007-2)
services/conversion.go  motorplantuml.go
frontend/src/features/conversion/     # UI-SCR-019
tests/corpus/secuencias/
```

## Entregas por orden

1. Modelo y analizador PlantUML con filtro, con prueba primero.
2. Analizadores Mermaid y Diagrams; este último depende del inventario de HALL-001.
3. Escena de secuencia.
4. Emisores, conversión, informe y corpus de clasificación.
5. Motor oficial opcional.
6. Interfaz y validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-003 y OBJ-011 → OUT-003 y OUT-012; DEC-021. |
| Dueño del estado | Modelo de secuencia: 007. 009 lo consume, 008 no. |
| Seguridad | Analizador sin acceso a recursos; proceso externo sin shell y contenido. |
| Dependencias nuevas | golang.org/x/sys (D-007-2). |
| Impacto | 009 delega `sequenceDiagram` en este adaptador; 012 usa el informe. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-007-1 a D-007-3 aprobadas con la recomendación. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-007-1 | Analizadores y emisores propios en Go | Sí |
| D-007-2 | golang.org/x/sys para el Job Object | Sí, solo en el adaptador de Windows |
| D-007-3 | Matriz de edición de secuencias | Tabla de R-006 de la investigación |

## Seguimiento de complejidad

Sin infracciones.
