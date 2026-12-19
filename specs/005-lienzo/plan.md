# Plan de implementación · 005 Lienzo y distribución inteligente

**Rama**: `005-lienzo` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz aprobada en [ui-spec.md](ui-spec.md).

## Resumen

005 dibuja la escena de 003 y la hace manipulable:
- paneles divisibles y entre ventanas;
- estilos con precedencia resuelta en Go y su origen visible;
- distribución manual, automática e inteligente calculada en Go con el anfitrión JS de 003;
- alineación y cuadrícula, minimapa y vista estructurada accesible.

Los cambios visuales van al complemento de 002 y nunca a la fuente.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript 7.1.2 con Svelte 5.61.1.

**Dependencias principales**: @xyflow/svelte 2.1.0 y konva 10.14.0 (D-005-2); @dagrejs/dagre 3.1.1 y elkjs 0.12.2 en el anfitrión JS (D-005-1). Licencias por verificar en el inventario de ADR-011.

**Almacenamiento**: complemento visual y vistas guardadas de 002; distribución de paneles en la sesión.

**Pruebas**: unidad de estilos y distribución en Go; banco de pruebas de dibujo en WebView2; Playwright; recorridos nativos con dos monitores y Narrador.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: funcionalidad de escritorio. La distribución también sirve a la CLI.

**Objetivos de rendimiento**: 45 FPS o más en navegación y zoom con 1.000 tablas y 3.000 relaciones (RNF-071).

**Restricciones**: lienzo opaco; tokens con 3:1; sin arrastre obligatorio; movimiento reducido.

**Escala y alcance**: 5 requisitos RF, 7 criterios ACL y UI-TEST-029 a UI-TEST-034.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Los estilos y las posiciones no tocan la fuente; la reorganización completa crea una versión. | Cumple |
| III · Contratos | Revisión visual independiente; un solo historial; distribución compartida con la CLI. | Cumple, con D-005-1 pendiente |
| V · Evidencia | Piloto de FPS antes de fijar el motor. | Cumple |
| VI · Experiencia | UI-DEC-010 y UI-DEC-011; alternativa de teclado para paneles y vínculos; señal estática con movimiento reducido. | Cumple |

## Estructura

```text
internal/styles/          # precedencia y validación de contraste
internal/layout/          # distribución, modos y minimización del desplazamiento
services/complemento.go  distribucion.go
frontend/src/features/lienzo/        # dibujo, selección, cuadrícula y minimapa
frontend/src/features/paneles/       # divisiones y ventanas
frontend/src/features/estructura/    # vista estructurada (RF-105)
frontend/src/features/inspector/     # sección Estilo (UI-DEC-010)
```

## Entregas por orden

1. `internal/styles` con prueba primero.
2. Piloto de dibujo y decisión D-005-2.
3. `internal/layout` sobre el anfitrión JS y modos de distribución.
4. Complemento visual e historial compartido.
5. Lienzo, inspector, vista estructurada y paneles.
6. Validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-004 y OBJ-007 → OUT-004 y OUT-008. |
| Dueño del estado | Geometría vigente: 003. Complemento y revisión visual: 002 a través de este servicio. Paneles: frontend y sesión. |
| Dependencias | Depende de 003 y 002. Lo consumen 006 a 010, 014 y 015. |
| Dependencias nuevas | Ninguna fuera de las aprobadas en versiones.md. |
| Impacto | 006 aporta los niveles de detalle; 010 usa los cambios visuales como operaciones del mínimo común de RF-116. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-005-1 aprobada; D-005-2 aprobada condicionada al piloto de 45 FPS. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-005-1 | Distribución en Go con el anfitrión JS | Sí |
| D-005-2 | Motor de dibujo | @xyflow para grafos y konva para secuencias, tras el piloto |

## Seguimiento de complejidad

Sin infracciones.
