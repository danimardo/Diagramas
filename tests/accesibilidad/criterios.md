# Matriz de criterios de accesibilidad · 017 T015

Cumple `ComprobacionAccesibilidad` de [data-model.md](../../specs/017-validacion/data-model.md): una fila por criterio WCAG 2.2 AA de RF-134 (15) y de D-017-4 (7), con su tipo de comprobación, el recorrido, el lector y el resultado. Es la base de CA-134 y de T016 y T017.

**Estado de esta versión (21-12-2026): ningún criterio está superado.** T001 y T016 están hechas: axe-core 4.14.1 se ejecuta con `wails3 task test:accesibilidad` sobre Inicio (antes Bienvenida), Preferencias, documento (editor, lienzo, inspector), Buscar y Exportar, en los dos temas, sin violaciones. Eso cubre solo la parte automática. Un criterio pasa a `Superado` cuando también consten los recorridos con Narrador y NVDA (T017, reserva humana), con la evidencia enlazada en su fila.

## Cómo se completa

- **Tipo** (`ComprobacionAccesibilidad.tipo`): `automatica`, `manual` o `ambas`. Es una propuesta; cambia solo con evidencia de que la herramienta no cubre el criterio o lo cubre del todo.
- **Regla automática**: regla de axe-core que cubre el criterio. Las reglas marcadas «confirmada» se comprobaron el 21-12-2026 en la documentación de axe-core (Context7, `rule-descriptions.md`); el resto está **por confirmar** contra la lista de reglas de la versión que se fije en T001.
- **Automática no es suficiente**: ninguna herramienta automática acredita por sí sola un criterio; las filas `ambas` exigen también el recorrido manual.
- **Lector**: `Narrador` o `NVDA`; cada recorrido manual se repite con los dos (CA-134). VoiceOver y Orca llegarán con macOS y Linux (A-13, DEC-022).
- **Resultado**: `No ejecutado`, `Superado`, `Incumplido` o `No aplicable` (con motivo aprobado). **Evidencia**: enlace a la salida de Playwright o al registro del recorrido.
- Un `Incumplido` abre un defecto en la funcionalidad responsable (017 no cambia criterios para aprobar).

## Propuesta para T001 (reserva humana, D-017-5)

Herramienta: **axe-core** integrado con `@axe-core/playwright`, solo en pruebas. Datos comprobados el 21-12-2026 con `npm view` y Context7:

| Paquete | Versión | Licencia | Fuente |
|---|---|---|---|
| `@axe-core/playwright` | 4.14.1 | MPL-2.0 | registro npm; depende de `axe-core ~4.14.1` |
| `axe-core` | 4.14.1 | MPL-2.0 | registro npm; reglas en <https://github.com/dequelabs/axe-core/blob/develop/doc/rule-descriptions.md> |

Consideraciones para quien decida: MPL-2.0 es compatible con Apache-2.0 para una dependencia solo de pruebas que no se distribuye (CON-015; registrar en `docs/versiones.md` y en el inventario de licencias); `@playwright/test` ya está fijado en 1.66.0 (`frontend/package.json`) y habría que comprobar su compatibilidad con `@axe-core/playwright`; la regla `target-size` (2.5.8) está **desactivada por defecto** y debe habilitarse con la etiqueta `wcag22aa`. No se ha instalado nada.

## Resultado automático (T016, 21-12-2026)

Comando: `wails3 task test:accesibilidad`. Base: server build en Microsoft Edge. Seis casos (tres recorridos por dos temas), 0 violaciones.

| Criterio | Reglas de axe-core evaluadas sin violaciones | Límite |
|---|---|---|
| 1.1.1 | Ninguna aplicable en estas pantallas (`image-alt` no encontró imágenes) | Nombre del lienzo: manual |
| 1.3.1 | `aria-required-children`, `aria-required-parent`, `list`, `listitem` | |
| 1.4.3 | `color-contrast` | Algunos nodos quedaron «incompletos» (la herramienta no pudo decidir): revisión manual |
| 1.4.4 | `meta-viewport` | Poco representativa en escritorio |
| 2.1.1 | `scrollable-region-focusable` | |
| 2.4.3, 2.4.7 | Ninguna con las etiquetas WCAG usadas | Manual |
| 2.4.6 | `label`, `form-field-multiple-labels` | |
| 2.5.8 | `target-size` (habilitada) | |
| 4.1.2 | `button-name`, `select-name`, `aria-roles`, `aria-allowed-attr`, `aria-valid-attr`, `aria-valid-attr-value`, `nested-interactive` | Algunos nodos «incompletos» |

Defectos encontrados y corregidos: la lista de pestañas contenía los botones de cerrar (1.3.1) y el botón «Palabra completa» del buscador no incluía en su nombre el texto visible (2.5.3).

Pantallas sin cubrir: conexiones, comparación, migraciones, historial, conversión y centro de avisos; se añaden cuando se monten.

## Criterios de RF-134

| Criterio | Nombre | Tipo | Regla automática (axe-core) | Recorrido manual | Lector | Resultado | Evidencia |
|---|---|---|---|---|---|---|---|
| 1.1.1 | Contenido no textual | ambas | `image-alt` (confirmada); `svg-img-alt`, `role-img-alt` (por confirmar) | Nombre accesible de iconos y del lienzo; alternativa textual de la escena | Narrador, NVDA | No ejecutado | — |
| 1.3.1 | Información y relaciones | ambas | `aria-required-children`, `aria-required-parent`, `list`, `th-has-data-cells` (por confirmar) | Vista estructurada de RF-105: jerarquía, propiedades y relaciones | Narrador, NVDA | No ejecutado | — |
| 1.4.1 | Uso del color | manual | Ninguna fiable (`link-in-text-block` cubre solo enlaces; por confirmar) | Entorno activo y avisos con alto contraste y sin distinguir colores (CA-070a, CA-070b) | Narrador, NVDA | No ejecutado | — |
| 1.4.3 | Contraste mínimo | ambas | `color-contrast` (por confirmar) | Contraste en los dos temas, en diagramas y en exportaciones (Constitución VI) | — | No ejecutado | — |
| 1.4.11 | Contraste de elementos no textuales | manual | Ninguna | Controles, foco y elementos gráficos a 3:1 en los dos temas y en alto contraste | — | No ejecutado | — |
| 2.1.1 | Teclado | ambas | `scrollable-region-focusable` (por confirmar) | Recorrer sin ratón la vista estructurada, propiedades y relaciones (CA-070) | Narrador, NVDA | No ejecutado | — |
| 2.1.2 | Sin trampas de teclado | manual | Ninguna | Entrar y salir con teclado de editor, lienzo, paneles y diálogos | Narrador, NVDA | No ejecutado | — |
| 2.3.3 | Animación a partir de interacciones | manual | Ninguna | Con movimiento reducido del sistema (RNF-070); AAA, se aplica según RF-134 | — | No ejecutado | — |
| 2.4.3 | Orden del foco | ambas | `tabindex` (mejor práctica; por confirmar) | Orden lógico entre regiones y recuperación del foco tras cerrar diálogos y cancelar | Narrador, NVDA | No ejecutado | — |
| 2.4.7 | Foco visible | ambas | Ninguna de axe-core; comprobación propia en Playwright del estilo del foco | Foco visible en todos los controles y en los dos temas | — | No ejecutado | — |
| 2.4.11 | Foco no oculto (mínimo) | manual | Ninguna | Paneles y barras no cubren el control enfocado | — | No ejecutado | — |
| 2.5.7 | Movimientos de arrastre | manual | Ninguna | Alternativa sin arrastre para mover, conectar y redimensionar (RNF-070) | Narrador, NVDA | No ejecutado | — |
| 2.5.8 | Tamaño del objetivo (mínimo) | ambas | `target-size` (confirmada; desactivada por defecto, etiqueta `wcag22aa`) | Controles del lienzo con escala del sistema | — | No ejecutado | — |
| 3.3.1 | Identificación de errores | manual | Ninguna | Errores de formularios y de importación identificados en texto, no solo por color | Narrador, NVDA | No ejecutado | — |
| 4.1.2 | Nombre, función, valor | ambas | `aria-valid-attr` (confirmada); `button-name`, `aria-roles`, `aria-allowed-attr` (por confirmar) | Nombre, rol y estado de controles personalizados y del lienzo | Narrador, NVDA | No ejecutado | — |

## Criterios añadidos por D-017-4

| Criterio | Nombre | Tipo | Regla automática (axe-core) | Recorrido manual | Lector | Resultado | Evidencia |
|---|---|---|---|---|---|---|---|
| 1.3.2 | Secuencia significativa | manual | Ninguna | El orden de lectura de la vista estructurada coincide con el visual | Narrador, NVDA | No ejecutado | — |
| 1.4.4 | Cambio de tamaño del texto | ambas | `meta-viewport` (por confirmar; poco aplicable a escritorio) | Texto al 200 % (escalado de RNF-070) sin pérdida de contenido ni de función | — | No ejecutado | — |
| 2.2.2 | Poner en pausa, detener, ocultar | manual | Ninguna | Indicadores de progreso y avisos que se mueven o se actualizan solos | Narrador, NVDA | No ejecutado | — |
| 2.4.6 | Encabezados y etiquetas | ambas | `label`, `heading-order` (mejor práctica; por confirmar) | Encabezados y etiquetas describen su propósito | Narrador, NVDA | No ejecutado | — |
| 3.2.1 | Al recibir el foco | manual | Ninguna | El foco no provoca cambios de contexto | Narrador, NVDA | No ejecutado | — |
| 3.2.2 | Al recibir entradas | manual | Ninguna | Cambiar un valor no dispara acciones sin aviso | Narrador, NVDA | No ejecutado | — |
| 4.1.3 | Mensajes de estado | manual | Ninguna | Avisos de estado, modo de rendimiento (UI-TEST-051) y centro de avisos (CA-070a) anunciados sin mover el foco | Narrador, NVDA | No ejecutado | — |

## Recorridos de CA-070 (T017, reserva humana)

| Recorrido | Cubre | Lector | Resultado |
|---|---|---|---|
| Vista estructurada, propiedades y relaciones sin ratón (CA-070) | 1.3.1, 1.3.2, 2.1.1, 2.1.2, 2.4.3, 4.1.2 | Narrador y NVDA | No ejecutado |
| Indicador de proyecto, centro de avisos y comparación (CA-070a) | 1.4.1, 2.1.1, 4.1.3 | Narrador y NVDA | No ejecutado |
| Cambio de conexión y entorno activo con alto contraste (CA-070b) | 1.4.1, 1.4.11, 4.1.2 | Narrador y NVDA | No ejecutado |
| Aviso del modo de rendimiento (UI-TEST-051) | 4.1.3 | Narrador y NVDA | No ejecutado |

## Recuento

22 criterios: 10 `ambas`, 12 `manual`, 0 `automatica`. Ninguno superado. T017 (recorridos) sigue abierta.
