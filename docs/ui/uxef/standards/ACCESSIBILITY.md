# Normas — ACCESSIBILITY

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-A11Y-001 — Objetivo WCAG (MUST)

**Regla:** Para web, verifica criterios aplicables WCAG 2.2 A y AA; registra alcance y evidencias manuales.

**Motivo:** Acceso equitativo.

**Aceptación:** Matriz de criterios; no declarar conformidad si hay incumplimientos o pruebas pendientes.

**Verificación:** axe + revisión humana/tecnologías de asistencia.

**Excepción / alcance:** Nativa: adaptación de plataforma y normativa aplicable.

**Base:** S08,S12.

## UX-A11Y-002 — Teclado y foco (MUST)

**Regla:** Operación por teclado sin trampas; foco visible, lógico y no totalmente oculto.

**Motivo:** Accesibilidad y productividad.

**Aceptación:** Completar tareas sin ratón; foco restaurado al cerrar diálogos.

**Verificación:** Teclado manual, DOM.

**Excepción / alcance:** Excepciones normativas específicas, no preferencias.

**Base:** S08,S10.

## UX-A11Y-003 — Contraste y señal (MUST)

**Regla:** Cumple contraste aplicable; no uses solo color para comunicar estado.

**Motivo:** Lectura y percepción.

**Aceptación:** Texto normal 4.5:1, grande 3:1, elementos no textuales aplicables 3:1; respeta excepciones WCAG.

**Verificación:** axe, contraste manual en fondos complejos.

**Excepción / alcance:** Solo excepciones normativas.

**Base:** S08.

## UX-A11Y-004 — Objetivos de puntero (MUST)

**Regla:** Cumple WCAG 2.5.8: objetivos de 24×24 CSS px o alternativa permitida (espaciado u otra excepción).

**Motivo:** Facilita interacción.

**Aceptación:** Controles y acciones evaluados con criterio completo.

**Verificación:** Geometría y revisión manual.

**Excepción / alcance:** Excepciones de 2.5.8.

**Base:** S08.

## UX-A11Y-005 — Semántica y avisos (MUST)

**Regla:** Usa HTML nativo cuando sea viable, nombres/roles/estados correctos y avisos accesibles sin exceso.

**Motivo:** Compatibilidad con asistencia.

**Aceptación:** Estado, errores y controles comprensibles con lector.

**Verificación:** axe y lector de pantalla.

**Excepción / alcance:** Controles personalizados con equivalencia comprobada.

**Base:** S08,S10.

## UX-A11Y-006 — Movimiento y ergonomía (SHOULD)

**Regla:** Respeta reduced motion cuando exista; elimina animación no esencial y verifica ampliación y temas.

**Motivo:** Reduce fatiga y distracción.

**Aceptación:** Sin información dependiente de animaciones ni cortes por escalado.

**Verificación:** Preferencias del sistema y pruebas.

**Excepción / alcance:** Movimiento esencial accesible.

**Base:** S08,P.
