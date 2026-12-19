# Normas — FORMS

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-FORM-001 — Etiquetas y unidades (MUST)

**Regla:** Cada control tiene nombre accesible y etiqueta visible cuando proceda; explicita unidades, obligatoriedad y formato no evidente.

**Motivo:** Evita errores y facilita tecnologías de asistencia.

**Aceptación:** Etiqueta asociada, unidad comprensible y estado requerido coherente.

**Verificación:** DOM/axe y teclado; revisión humana.

**Excepción / alcance:** Solo etiqueta visual oculta si el contexto es inequívoco y se conserva el nombre accesible.

**Base:** S03,S04,S08,S09.

## UX-FORM-002 — Recorrido secuencial (SHOULD)

**Regla:** Usa una columna principal para entrada secuencial; no alternes recorrido por filas y columnas sin necesidad.

**Motivo:** Evita ambigüedad en lectura y edición.

**Aceptación:** Orden visual y tabulación previsibles; campos relacionados son una excepción localizada.

**Verificación:** Captura y teclado.

**Excepción / alcance:** Configuración profesional con grupos independientes y evidencia de beneficio.

**Base:** S01,S02.

## UX-FORM-003 — Agrupación semántica (MUST)

**Regla:** Agrupa por objetivos y dependencias, con títulos y fieldset/legend cuando corresponda.

**Motivo:** Comunica relaciones y límites.

**Aceptación:** Cada grupo tiene propósito reconocible; las opciones relacionadas se leen juntas.

**Verificación:** DOM y revisión de tareas.

**Excepción / alcance:** No crear grupos artificiales para formularios triviales.

**Base:** S01,S04,S09.

## UX-FORM-004 — Anchura proporcional (SHOULD)

**Regla:** Dimensiona según contenido esperado y edición, sin imponer ancho completo a puertos, duraciones o códigos cortos.

**Motivo:** La proporción orienta al usuario.

**Aceptación:** Valores válidos, etiquetas y errores legibles; anchura limitada cuando sea útil y fluida en estrecho.

**Verificación:** DOM y captura; no bloquear por anchura sin contexto.

**Excepción / alcance:** Móvil, ampliación, traducciones largas o limitaciones justificadas.

**Base:** S02,S03,S09.

## UX-FORM-005 — Validación recuperable (MUST)

**Regla:** Valida sin borrar entradas; identifica campo, causa y acción; conserva valores no sensibles al fallar.

**Motivo:** Reduce reintroducción y frustración.

**Aceptación:** Error asociado al campo, resumen si hay múltiples errores, foco razonable y datos conservados.

**Verificación:** Prueba con datos inválidos y fallo servidor.

**Excepción / alcance:** Secretos pueden requerir reentrada por política de seguridad.

**Base:** S08,S09.

## UX-FORM-006 — Ayuda contextual (SHOULD)

**Regla:** Explica efectos, formatos y valores predeterminados cerca del control; no dependas de placeholder.

**Motivo:** Evita adivinar.

**Aceptación:** Ayuda visible o descubrible por teclado; mensaje no desaparece al escribir.

**Verificación:** Revisión visual y teclado.

**Excepción / alcance:** No repetir información evidente.

**Base:** S01,S03.

## UX-FORM-007 — Solicitar datos redundantes (MUST NOT)

**Regla:** No obligues a repetir información ya disponible en el mismo proceso salvo excepción justificada de seguridad o validez.

**Motivo:** Reduce errores y carga.

**Aceptación:** Datos previos seleccionables o rellenados cuando corresponda.

**Verificación:** Prueba de flujo.

**Excepción / alcance:** Excepciones WCAG 3.3.7 y restricciones legítimas.

**Base:** S08.

## UX-FORM-008 — Control adecuado (SHOULD)

**Regla:** Usa el tipo de control que representa el dato, unidades, rango y cardinalidad; evita selector enorme sin búsqueda.

**Motivo:** Reduce esfuerzo y errores.

**Aceptación:** Control probado con valores extremos, pegado y teclado.

**Verificación:** Pruebas funcionales.

**Excepción / alcance:** Restricciones de plataforma justificadas.

**Base:** S03,S04.
