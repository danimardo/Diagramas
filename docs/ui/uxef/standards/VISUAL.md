# Normas — VISUAL

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-VIS-001 — Identidad visual (MUST)

**Regla:** Reutiliza tokens y componentes del sistema de diseño; no introduzcas estilos paralelos sin aprobación.

**Motivo:** Consistencia y mantenimiento.

**Aceptación:** Sin nuevos valores arbitrarios donde existan tokens equivalentes.

**Verificación:** Lint y diff.

**Excepción / alcance:** Nuevo token aprobado y documentado.

**Base:** S05,P.

## UX-VIS-002 — Jerarquía (SHOULD)

**Regla:** Utiliza escala tipográfica, proximidad y alineación para destacar propósito y acciones primarias.

**Motivo:** Facilita escaneo.

**Aceptación:** Título y acción principal reconocibles, grupos claros.

**Verificación:** Captura y revisión de tareas.

**Excepción / alcance:** Vistas deliberadamente densas con jerarquía equivalente.

**Base:** S05,P.

## UX-VIS-003 — Sobriedad (SHOULD)

**Regla:** Evita tarjetas anidadas, separadores, iconos, sombras y glassmorphism sin función.

**Motivo:** Reduce ruido.

**Aceptación:** Cada recurso visual tiene propósito; transparencia conserva contraste.

**Verificación:** Revisión visual claro/oscuro.

**Excepción / alcance:** Identidad o función justificada.

**Base:** P.

## UX-VIS-004 — Ritmo y proporción (SHOULD)

**Regla:** Alinea elementos relacionados, aplica espaciado por tokens y evita botones primarios desproporcionados.

**Motivo:** Refinamiento y legibilidad.

**Aceptación:** Sin saltos arbitrarios de alineación o escala.

**Verificación:** Captura y revisión CSS.

**Excepción / alcance:** Necesidad táctil o llamada a acción particular.

**Base:** S05,P.
