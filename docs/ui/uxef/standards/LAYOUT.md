# Normas — LAYOUT

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-LAYOUT-001 — Reflow (MUST)

**Regla:** Permite reorganización sin pérdida de contenido o función; en web cumple WCAG 1.4.10, incluido ancho equivalente a 320 CSS px para scroll vertical.

**Motivo:** Acceso con zoom y ventanas pequeñas.

**Aceptación:** Sin scroll bidimensional de página salvo contenido que lo requiere por naturaleza.

**Verificación:** Viewport y zoom manual.

**Excepción / alcance:** Tablas, mapas y otros casos que requieren dos dimensiones; scroll localizado.

**Base:** S08.

## UX-LAYOUT-002 — Adaptación al contenedor (SHOULD)

**Regla:** Decide columnas según ancho útil del contenedor, etiquetas, textos largos y zoom, no únicamente ancho de monitor.

**Motivo:** Evita diseños rígidos.

**Aceptación:** Los grupos se recomponen sin recorte y mantienen orden.

**Verificación:** Viewports y ventana redimensionada.

**Excepción / alcance:** Plataformas sin soporte: alternativa equivalente.

**Base:** S05,S06,P.

## UX-LAYOUT-003 — Longitud de lectura (SHOULD)

**Regla:** Limita líneas de texto explicativo y campos largos cuando mejora lectura; permite ancho suficiente para editar.

**Motivo:** Evita rastreo visual excesivo.

**Aceptación:** Texto legible sin líneas interminables ni truncar contenido importante.

**Verificación:** Captura con cadenas reales largas.

**Excepción / alcance:** Tablas, logs y código requieren otros patrones.

**Base:** S05,P.

## UX-LAYOUT-004 — Densidad contextual (SHOULD)

**Regla:** Selecciona espaciado compacto, normal o amplio según tareas; opción de densidad solo si aporta valor.

**Motivo:** Equilibra lectura y productividad.

**Aceptación:** Sin saturación ni espacios arbitrarios; controles utilizables a cada densidad.

**Verificación:** Capturas, tareas y teclado.

**Excepción / alcance:** Espacio vacío intencional para lectura o foco.

**Base:** S04,S05,P.

## UX-LAYOUT-005 — Orden y no superposición (MUST)

**Regla:** Mantén orden de lectura y foco coherentes con distribución; evita que elementos fijos tapen contenido o foco.

**Motivo:** Evita navegación confusa.

**Aceptación:** Tabulación lógica; contenido y foco alcanzables.

**Verificación:** Teclado, zoom, captura.

**Excepción / alcance:** Superposición deliberada de diálogos con manejo de foco.

**Base:** S08,S10.

## UX-LAYOUT-006 — Paneles simultáneos (SHOULD)

**Regla:** Usa lista-detalle o panel de apoyo cuando reduce cambios de contexto; colapsa en ventanas pequeñas.

**Motivo:** Aprovecha pantallas amplias para tareas relacionadas.

**Aceptación:** Selección y contexto preservados al cambiar de tamaño.

**Verificación:** Prueba de resize y navegación.

**Excepción / alcance:** No añadir panel sin utilidad.

**Base:** S06.

## UX-LAYOUT-007 — Espacio útil (SHOULD)

**Regla:** Examina espacio infrautilizado y scroll evitable; compara distribución alternativa antes de extender controles.

**Motivo:** Mejora eficiencia sin sacrificar comprensión.

**Aceptación:** Justificación de área libre y estructura en pantallas complejas.

**Verificación:** Capturas a 1280, 1920 y ultrawide si aplica.

**Excepción / alcance:** Lectura enfocada, flujos secuenciales o baja cantidad de datos.

**Base:** P.
