# Plan de implementación · 010 Edición bidireccional

**Rama**: `010-edicion-bidireccional` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-013).

## Resumen

010 une el código y el lienzo:
- las operaciones gráficas se convierten en cambios mínimos de la fuente mediante cada adaptador, con diferencias y confirmación cuando hay que regenerar;
- un único historial persistente de 002, con origen y rama abandonada recuperable;
- edición parcial con errores y bloqueo sobre la escena obsoleta;
- renombrado multidocumento con ocurrencias clasificadas;
- grupos de cambios seguros y registro de capacidades de RF-116.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: ninguna nueva. Usa 002, 003, 004 (símbolos), 005 (cambios visuales) y los adaptadores de 006 a 009.

**Almacenamiento**: el historial y el diario de 002.

**Pruebas**: integración por lenguaje con la fuente comparada byte a byte; Gremlins sobre la clasificación de ocurrencias y los grupos.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: orquestación de casos de uso.

**Objetivos de rendimiento**: calcular los cambios de una operación simple en 100 ms o menos (respuesta del editor de RNF-071). Los 100 ms cubren solo ese cálculo; la revalidación completa de la fuente sigue el presupuesto de RNF-071 (T019, R1-27).

**Restricciones**: principio I (diferencias y confirmación antes de regenerar); RF-ACL-075.

**Escala y alcance**: 7 requisitos y UI-TEST-040 a UI-TEST-044.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Regeneración con diferencias; cancelación con bytes intactos; grupos que se revierten. | Cumple |
| III · Contratos | Propuestas sin efectos; caducidad por revisión; operaciones de 002 con diario. | Cumple |
| V · Evidencia | Corpus por lenguaje y comparación byte a byte. | Cumple |
| VI · Experiencia | UI-DEC-013; operaciones deshabilitadas con motivo. | Cumple |

## Estructura

```text
internal/editing/            # propuestas, ocurrencias, grupos y registro de capacidades
services/edicion.go
frontend/src/features/historial/   # UI-SCR-020
frontend/src/features/edicion/     # renombrado en línea y estado de las operaciones
```

## Entregas por orden

1. Interfaz `Editor` y registro de capacidades.
2. Propuestas de un documento y su verificación.
3. Historial compartido y rama abandonada.
4. Renombrado multidocumento.
5. Grupos de cambios.
6. Interfaz y validación con los cuatro adaptadores.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-002 → OUT-002. |
| Dueño del estado | Fuente, revisión e historial: 002. Propuestas: `internal/editing`, sin persistencia. |
| Dependencias | 010 depende de 004 a 009. Ningún adaptador depende de 010: solo implementan su interfaz. |
| Impacto | D-009-2 aprobada: RF-116 y CA-116 de esta especificación ajustados el 19-12-2026 (R-006) y de nuevo el 26-12-2026 (mover admitido). |

**Dictamen**: aprobado por el promotor el 19-12-2026. Matrices de 006 a 009 aprobadas y RF-116 ajustado. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

Ninguna propia. Depende de las matrices de D-006-2, D-007-3, D-008-1 y D-009-2.

## Seguimiento de complejidad

Sin infracciones.
