# Plan de implementación · 009 Mermaid

**Rama**: `009-mermaid` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 2 de planes

Documentos: [investigación](research.md) con el inventario de familias, [modelo de datos](data-model.md), [contrato](contracts/adaptador.md) y [guía de validación](quickstart.md). Interfaz de nivel 1 en [ui-spec.md](ui-spec.md).

## Resumen

Adaptador Mermaid sobre mermaid 13.0.0:
- **Inventario.** 33 familias admitidas, una de ellas, sequence, delegada en 007. zenuml queda excluida.
- **Ejecución.** Instancia por operación con `securityLevel: 'stricter'`, determinista y sin complementos. Los avisos de la biblioteca se convierten en diagnósticos.
- **Fuentes.** Tablas de métricas de Inter y JetBrains Mono para un SVG idéntico sin pantalla.
- **Escena.** Se construye a partir de los rangos de los analizadores y del SVG.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5 y JavaScript en el anfitrión de 003.

**Dependencias principales**: mermaid 13.0.0, ya aprobado, y sus paquetes de diagrama incluidos en la aplicación.

**Almacenamiento**: ninguno.

**Pruebas**: corpus por familia, monitor de red y determinismo.

**Plataforma**: Windows 11 x64.

**Tipo de proyecto**: adaptador de lenguaje.

**Objetivos de rendimiento**: dentro de D-003-1.

**Restricciones**: RF-115; carga solo desde el paquete.

**Escala y alcance**: RF-114, RF-115 y UI-TEST-048 a UI-TEST-050.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | La familia excluida o desconocida conserva la fuente. | Cumple |
| II · CON-008 | Sin red; todo se incluye en el paquete. | Cumple |
| IV · Seguridad | `stricter`, claves solo del integrador, sin `click` ni HTML. | Cumple |
| V · Evidencia | Monitor de red y SVG determinista. | Cumple |

## Estructura

```text
internal/languages/mermaid/    # detección de familia, configuración, escena y avisos
frontend/                      # nada propio salvo la etiqueta de familia
tests/corpus/mermaid/
```

## Entregas por orden

1. Detección de familia e inventario, con prueba primero.
2. Configuración segura y conversión de avisos.
3. Tablas de métricas y determinismo.
4. Piloto de rangos y escena por familia.
5. Validación.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Fuentes | Documentación de mermaid 13.0.0 por Context7: paquetes, `securityLevel`, claves seguras y `fontTables`. |
| Trazabilidad | OBJ-003 y OBJ-011 → OUT-003 y OUT-012. |
| Impacto | D-009-2 aprobada: RF-116 y CA-116 de 010 ajustados el 19-12-2026. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-009-1 y D-009-2 (opción A) aprobadas; RF-116 y CA-116 de 010 ajustados. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-009-1 | Inventario de familias | 33 admitidas, una de ellas delegada en 007; zenuml excluida |
| D-009-2 | Edición gráfica en Mermaid | Opción A: solo estilos y etiquetas, salvo sequence; ajustar RF-116 (el 26-12-2026 el promotor admite además mover, al complemento) |

## Seguimiento de complejidad

Sin infracciones.
