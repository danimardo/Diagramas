# Plan de implementación · 012 CLI

**Rama**: `012-cli` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 3 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato de órdenes](contracts/cli.md) y [guía de validación](quickstart.md). Nivel 0 de interfaz: sin ui-spec.

## Resumen

`diagramas-cli.exe` es un ejecutable sin Wails que reutiliza los casos de uso de 011, 003 y 007:
- lotes con continuación por defecto, recorrido, nombres, colisiones e incrementales con manifiesto;
- lectura limitada a raíces autorizadas;
- estados de resultado y códigos de salida de RF-118, con la política de 016 comprobada antes de leer entradas;
- nunca interactúa, nunca conecta con bases de datos y no lee variables de entorno.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5.

**Dependencias principales**: ninguna nueva si se elige la opción A de D-012-1. Usa el anfitrión JS de 003, 011 y la política de 016.

**Almacenamiento**: manifiesto incremental en el destino; registro de 001.

**Pruebas**: integración sin sesión gráfica, con informes JSON comparados.

**Plataforma**: Windows 11 x64, sin pantalla.

**Tipo de proyecto**: CLI.

**Objetivos de rendimiento**: el coste por diagrama de 011; arranque de la CLI sin inicializar el escritorio.

**Restricciones**: RF-066; RF-023; LOG-003.

**Escala y alcance**: 17 requisitos y sus criterios.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Temporal y renombrado; destino conservado ante fallos y conflictos. | Cumple |
| III · Contratos | Códigos y JSON versionados; casos de uso compartidos con el escritorio. | Cumple |
| IV · Seguridad | Raíces de lectura; sin conexiones; política antes de procesar. | Cumple |

## Estructura

```text
cmd/diagramas-cli/          # raíz: órdenes, salida y códigos
internal/cli/               # despachador, opciones, raíces de lectura, nombres, colisiones e incrementales
tests/cli/                  # integración sin pantalla
```

## Entregas por orden

1. Despachador, opciones y exclusiones mutuas, con prueba primero.
2. Política y órdenes siempre disponibles.
3. `export` de un documento, y después lotes, recorrido y nombres.
4. Incrementales y conflictos.
5. `convert`.
6. Validación completa.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-005 y OBJ-012 → OUT-005, OUT-006 y OUT-014. |
| Frontera | CLI → casos de uso; nunca → ventana ni Wails (ARCHITECTURE). |
| Dueño del estado | Manifiesto incremental: la carpeta de destino. Configuración administrada: la cuenta de administración. |
| Impacto | La tabla de códigos es pública: un cambio posterior rompe automatizaciones. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-012-1 (opción A) y D-012-2 (códigos 0 a 4) aprobadas. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-012-1 | Análisis de argumentos | A: `flag` de la biblioteca estándar con despachador propio |
| D-012-2 | Códigos de salida | Confirmar la tabla de RF-118: 0, 1, 2, 3 y 4 |

## Seguimiento de complejidad

Sin infracciones.
