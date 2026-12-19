# Plan de implementación · 017 Rendimiento, accesibilidad y validación integral

**Rama**: `017-validacion` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 5 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/rendimiento.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md).

## Resumen

017 integra y demuestra la calidad del producto:
- **Rendimiento.** Escenarios de referencia deterministas por lenguaje y un arnés de 20 ejecuciones por indicador con percentiles.
- **Modo de rendimiento.** Regla pura en Go, con histéresis.
- **Accesibilidad.** Lista completa de criterios WCAG 2.2 AA con comprobación automática y manual, y recorridos con Narrador y NVDA.
- **Validación integral.** Sobre el paquete instalado en Windows x64.
- **Paridad.** Cierre del inventario.

Cada funcionalidad mide desde su primera entrega; 017 consolida e integra.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y TypeScript con Svelte.

**Dependencias principales**: la herramienta automática de accesibilidad (D-017-5), solo en pruebas. Ninguna nueva en el producto.

**Almacenamiento**: resultados de las series en `tests/rendimiento/resultados/`.

**Pruebas**: unidad de la regla del modo; arnés de rendimiento; Playwright con comprobación automática; recorridos manuales y nativos.

**Plataforma**: Windows 11 x64 (TST-005).

**Tipo de proyecto**: validación transversal y una regla de producto.

**Objetivos de rendimiento**: los de RNF-071, sin cambiar los objetivos sin evidencia.

**Restricciones**: el prototipo de navegador no cuenta como evidencia; una prueba de navegador no acredita la ventana nativa.

**Escala y alcance**: 5 requisitos (RNF-070 a RNF-072, RF-133 y RF-134), los criterios de recálculo y de accesibilidad de la especificación, y UI-TEST-051 y UI-TEST-052.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| V · Evidencia | Series reproducibles; recorridos nativos aparte de Playwright; paquete instalado. | Cumple |
| VI · Experiencia | WCAG 2.2 AA con WCAG2ICT; Narrador y NVDA; movimiento y transparencia reducidos. | Cumple |
| II · CON-008 | PAR-031 en el paquete instalado. | Cumple |

## Estructura

```text
internal/performance/        # regla del modo (sin Wails)
services/rendimiento.go
frontend/src/features/rendimiento/   # muestras de FPS e indicador UI-REG-010
tests/rendimiento/           # generador, arnés y resultados
tests/accesibilidad/         # comprobación automática por criterio
tests/paquete/               # guiones de los recorridos sobre el paquete instalado
```

## Entregas por orden

1. Generador de escenarios y arnés, con D-017-1.
2. Regla del modo con prueba primero, servicio e indicador.
3. Comprobación automática de accesibilidad y matriz de criterios.
4. Integración de los criterios de recálculo y preferencias.
5. Recorridos manuales, paquete instalado y equipo de referencia.
6. Cierre de la paridad.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-001, OBJ-004, OBJ-013 y OBJ-014 → OUT-001, OUT-004, OUT-015 y OUT-016. |
| Dueño del estado | Modo de rendimiento: `internal/performance`, sin persistencia. Series: los resultados de la entrega. |
| Dependencias | 017 depende de 010, 012, 015 y 016 (mapa), y de las mediciones de cada funcionalidad. |
| Impacto | Un objetivo incumplido abre un defecto en la funcionalidad responsable; 017 no cambia objetivos sin evidencia. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-017-1 a D-017-5 aprobadas con la recomendación; D-017-5 fija su versión en el arranque acompañado. Queda la revisión independiente de solo lectura.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-017-1 | Escenarios equivalentes | Secuencias: 100 participantes, 2.000 mensajes y 200 fragmentos. BPMN: 20 carriles, 1.000 elementos y 1.500 flujos. Mermaid: 1.000 nodos y 3.000 aristas |
| D-017-2 | Ventana del modo de rendimiento | Activar con el percentil 5 por debajo de 45 FPS durante 3 s; desactivar con 50 FPS o más durante 10 s |
| D-017-3 | Equipo de referencia | 4 núcleos, 16 GB y SSD con Windows 11 x64, registrado con cada serie |
| D-017-4 | Criterios WCAG añadidos | 1.3.2, 1.4.4, 2.2.2, 2.4.6, 3.2.1, 3.2.2 y 4.1.3 |
| D-017-5 | Herramienta automática de accesibilidad | axe-core integrado en Playwright, solo en pruebas, con la versión fijada en el arranque |

## Seguimiento de complejidad

Sin infracciones.
