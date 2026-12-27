# Inventario de `@diagramas/design-system` 0.1.0

Sistema de diseño de Diagramas (RF-091, DS-001 a DS-003, D-001-3). Se deriva del sistema de diseño propio del autor, `@becall/design-system` 1.14.0, que se apoya en Graphite Glass 0.16.0. La copia de origen estaba en `F:\Apps\desigm-systems\becall-design-system` y se tomó el 19-12-2026.

## Autorización de redistribución (ASM-002, T045, R1-07)

El paquete de origen es privado (`"private": true`) y no incluye archivo de licencia. Es obra del promotor (PREF-001). El 19-12-2026 el promotor delegó en el agente todas las decisiones, incluida la redistribución, con la opción «Decisiones: Todas». En virtud de esa delegación queda registrado:

- **Decidido por delegación.** Los componentes derivados que se listan abajo se redistribuyen con Diagramas bajo la licencia del código propio (Apache-2.0, T045).
- **Pendiente de confirmar.** El promotor debe confirmar esta decisión por escrito antes de publicar cualquier versión. Publicar es una reserva humana.

## Exclusiones de marca

No se copió nada de lo siguiente. La prueba `tests/marca.test.ts` lo comprueba en `src` y `dist`.

| Excluido | Motivo |
|---|---|
| Libro de marca, logotipos, `BrandLogo` y `src/lib/brand/` | Activos de marca de BeCall. |
| Tipografía Poppins y su carpeta `fonts/` | Se sustituye por Inter y JetBrains Mono (DS-003). |
| Colores corporativos (azul `#008AAB`, naranja `#E99B35`, gris `#3D3D3D`), alias `--bc-*` y degradado de marca | Se sustituyen por la paleta D «Pizarra y teja» (DS-002). |
| Familia de iconos en relieve («clay») y su generador | Diseño gráfico propio de la marca. Se conserva solo la familia lineal de Lucide. |
| Fondo ambiental animado, paletas ambientales y `AnimatedBackground` | Fuera del contrato visual: el vidrio se aplica a paneles, no a un fondo decorativo. |
| Componentes de Tauri, Laravel, React, ausencias, licencias y gráficos | No los usa 001. Se incorporarán con justificación cuando una funcionalidad los necesite. |
| Prefijo de clases `bc-` | Renombrado a `ds-`. Se conserva el prefijo `gg-` de la base de componentes. |

## Archivos

Leyenda: **copiado** sin cambios; **modificado** a partir del archivo de origen; **nuevo**, escrito para Diagramas.

| Archivo | Estado | Cambio |
|---|---|---|
| `buttons/Button.svelte`, `buttons/IconButton.svelte` | modificado | Prefijo `ds-`. |
| `buttons/types.ts`, `forms/types.ts` | modificado | Sin referencias a la marca en los comentarios. |
| `buttons/index.ts`, `icons/index.ts` | modificado | Solo exporta lo incluido. |
| `core/focusTrap.ts`, `feedback/portal.ts`, `feedback/types.ts`, `feedback/EmptyState.svelte` | copiado | — |
| `feedback/focusTrap.ts` | modificado | Ruta relativa a `core/`. |
| `feedback/Alert.svelte`, `feedback/Dialog.svelte` | modificado | Prefijo `ds-`, icono lineal y `closeLabel` traducible. |
| `forms/Input.svelte` | modificado | Prop `ref` enlazable para enfocar el campo. |
| `forms/Checkbox.svelte`, `Radio`, `Switch`, `FormField`, `FormLabel`, `FormDescription`, `FormError`, `RequiredIndicator` | copiado | — |
| `forms/Select.svelte` | modificado | Icono lineal. |
| `navigation/Tabs.svelte`, `navigation/SegmentedControl.svelte` | modificado | Prefijo `ds-`. |
| `navigation/TabPanel.svelte` | copiado | — |
| `glass/GlassPanel.svelte`, `glass/GlassSurface.svelte` | copiado | — |
| `primitives/Surface.svelte` | modificado | Prefijo `ds-`. |
| `primitives/Flex.svelte`, `Stack.svelte`, `HStack.svelte`, `types.ts` | copiado | — |
| `typography/Heading.svelte`, `Text.svelte`, `types.ts` | copiado | — |
| `icons/Icon.svelte` | modificado | Reescrito: solo trazo lineal, sin familias ni contexto. |
| `icons/catalog.ts` | nuevo | Trazos de Lucide extraídos del catálogo de origen. |
| `tokens/tokens.css` | nuevo | Mismos nombres de token; valores de la paleta D, Inter y JetBrains Mono. |
| `tokens/appearance.css` | modificado | Material de vidrio y movimiento sin fondo ambiental ni degradado de marca; `data-motion="off"`. |
| `index.ts` | nuevo | Punto de entrada, nombre y versión. |
| `workbench/workbench.css` | nuevo | Extensión justificada (carencias previstas del ui-spec de 001): rejilla de regiones, barra de actividades, pestañas de documento, barra de estado y estado vacío. Sin división redimensionable todavía. |
| `feedback/Tooltip.svelte`, `feedback/Toggletip.svelte`, `feedback/flotante.ts`, `feedback/ayudas.ts` | nuevo | RF-151, RF-153 y RF-154 de 005: globos de ayuda, interrogación desplegable y colocación dentro de la ventana. `IconButton` usa `Tooltip` en lugar de `title`. RF-155: el `Toggletip` anuncia con `aria-live` sin rol `status`, no hereda el formato del título vecino y `flotante` solo recorta el ancho de lo que no cabe; las explicaciones se componen en `features/ayuda/Explica.svelte`. |
| `tests/*.test.ts` | nuevo | T030: marca, contraste (UI-TEST-006) y literales. |

## Terceros incluidos

| Componente | Versión | Licencia | Uso |
|---|---|---|---|
| Lucide (trazos de 93 iconos) | 70 del catálogo de origen, 7 de @lucide/svelte 1.49.0 y 16 de lucide-static 1.49.0 | ISC | `icons/catalog.ts` |
| Inter | `@fontsource/inter` 5.3.2 | SIL OFL 1.1 | Interfaz |
| JetBrains Mono | `@fontsource/jetbrains-mono` 5.3.1 | SIL OFL 1.1 | Código y nombres técnicos |

Los avisos de licencia de terceros se recogen en `NOTICE` (T045).

## Confirmación de redistribución (ASM-002, T045)

19-12-2026. En el chat de la sesión, ante la pregunta «¿Confirmas que tienes derecho a redistribuir los componentes derivados de @becall/design-system 1.14.0?», el promotor respondió: «Sí, tengo el derecho».
