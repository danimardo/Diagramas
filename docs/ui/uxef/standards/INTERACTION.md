# Normas — INTERACTION

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-INT-001 — Límites de guardado (MUST)

**Regla:** El guardado refleja la unidad transaccional real; muestra pendiente, guardando, éxito o fallo.

**Motivo:** Evita falso éxito e inconsistencias.

**Aceptación:** No hay confirmación antes de respuesta; errores conservan datos y permiten reintento seguro.

**Verificación:** Prueba éxito/fallo/red y concurrencia.

**Excepción / alcance:** Ninguna.

**Base:** P.

## UX-INT-002 — Cambios sin guardar (MUST)

**Regla:** Evita pérdida silenciosa al cambiar sección, cerrar o navegar.

**Motivo:** Protege trabajo del usuario.

**Aceptación:** Se conserva borrador o hay confirmación útil antes de descartar.

**Verificación:** Prueba de navegación interna y cierre.

**Excepción / alcance:** Autoguardado fiable y reversible con estado visible.

**Base:** P.

## UX-INT-003 — Operaciones de riesgo (MUST)

**Regla:** Diferencia acciones destructivas; confirma según impacto, ofrece deshacer si viable y exige autorización real en backend.

**Motivo:** Previene pérdidas y abuso.

**Aceptación:** Prueba permiso denegado, confirmación y cancelación.

**Verificación:** Funcional y seguridad.

**Excepción / alcance:** Operaciones reversibles de bajo riesgo pueden usar deshacer.

**Base:** S08,P.

## UX-INT-004 — Estados completos (MUST)

**Regla:** Diseña carga, vacío, error, sin permiso, éxito y progreso cuando apliquen.

**Motivo:** Evita pantallas ambiguas.

**Aceptación:** Estados visibles y accesibles, acciones de recuperación apropiadas.

**Verificación:** Pruebas con fixtures y fallos.

**Excepción / alcance:** Marca N/A con motivo si no existe el estado.

**Base:** S08,P.

## UX-INT-005 — Modal y panel (SHOULD)

**Regla:** Elige edición en línea para cambios simples, panel lateral para conservar contexto y página completa para edición compleja.

**Motivo:** Evita interrupciones innecesarias.

**Aceptación:** El flujo de edición preserva selección y foco.

**Verificación:** Prueba apertura, cierre y error.

**Excepción / alcance:** Modal requerido para decisión breve y bloqueante.

**Base:** S06,S10,P.

## UX-INT-006 — Productividad (SHOULD)

**Regla:** Ofrece atajos descubribles, acciones masivas y persistencia de preferencias si tareas repetitivas lo justifican.

**Motivo:** Reduce clics y tiempo.

**Aceptación:** Atajos no interfieren con teclado nativo ni accesibilidad; operaciones masivas reportan fallos parciales.

**Verificación:** Pruebas con roles y teclado.

**Excepción / alcance:** No añadir automatización peligrosa o inútil.

**Base:** P.

## UX-INT-007 — Interacciones engañosas (MUST NOT)

**Regla:** No ocultes errores, cambies contexto inesperadamente, ni simules éxito o progreso no confirmado.

**Motivo:** Mantiene control y confianza.

**Aceptación:** Los estados reflejan resultados reales.

**Verificación:** Pruebas de fallo, latencia y cambios de foco.

**Excepción / alcance:** Ninguna.

**Base:** S08,P.
