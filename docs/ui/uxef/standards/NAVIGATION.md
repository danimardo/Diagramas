# Normas — NAVIGATION

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-NAV-001 — Arquitectura de información (MUST)

**Regla:** Organiza por objetivos del usuario y no por tablas de BD; usa nombres comprensibles.

**Motivo:** Mejora localización.

**Aceptación:** Cada sección tiene propósito y destino coherente.

**Verificación:** Escenarios de búsqueda y revisión.

**Excepción / alcance:** Ninguna unilateral.

**Base:** S07,P.

## UX-NAV-002 — Despliegue progresivo (SHOULD)

**Regla:** Mantén funciones frecuentes visibles; oculta detalles avanzados solo si no impide descubrirlos.

**Motivo:** Reduce carga cognitiva.

**Aceptación:** Lo esencial y errores se ven; avanzado se abre y conserva estado.

**Verificación:** Pruebas de descubrimiento.

**Excepción / alcance:** Expertos que comparan ajustes simultáneos.

**Base:** S11.

## UX-NAV-003 — Navegación interna (SHOULD)

**Regla:** Para grupos independientes extensos evalúa pestañas, anclas o navegación secundaria; evita esconder dependencias críticas.

**Motivo:** Reduce búsqueda y desplazamiento.

**Aceptación:** El usuario encuentra y cambia sección sin perder estado; errores fuera de vista se señalan.

**Verificación:** Prueba navegación y guardado.

**Excepción / alcance:** Una página corta o lectura continua.

**Base:** S07,S10,P.

## UX-NAV-004 — Estado y foco (MUST)

**Regla:** Las pestañas, acordeones y diálogos cumplen semántica, estados y teclado del patrón aplicable.

**Motivo:** Garantiza interacción accesible.

**Aceptación:** Foco y roles correctos, panel activo anunciado.

**Verificación:** Teclado, DOM y lector.

**Excepción / alcance:** Alternativa nativa equivalente.

**Base:** S08,S10.

## UX-NAV-005 — Contexto navegable (SHOULD)

**Regla:** Preserva selección, filtros y posición cuando se vuelve a un listado; ofrece enlaces a secciones cuando tenga sentido.

**Motivo:** Evita repetir trabajo.

**Aceptación:** Volver restaura contexto permitido.

**Verificación:** Pruebas de ida y vuelta.

**Excepción / alcance:** No persistir datos sensibles o estado obsoleto.

**Base:** P.
