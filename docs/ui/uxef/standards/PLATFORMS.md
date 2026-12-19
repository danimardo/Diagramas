# Normas — PLATFORMS

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-PLAT-001 — Escritorio profesional (SHOULD)

**Regla:** Considera ventanas pequeñas, ultrawide, DPI, atajos, foco y menús nativos cuando proceda.

**Motivo:** El viewport real difiere del monitor.

**Aceptación:** Prueba resize y escalado del sistema en plataformas objetivo.

**Verificación:** Prueba nativa y webview.

**Excepción / alcance:** Limitaciones de plataforma documentadas.

**Base:** S05,S06,P.

## UX-PLAT-002 — Móvil (SHOULD)

**Regla:** Prioriza tareas esenciales, controles táctiles, teclado virtual, áreas seguras y navegación de plataforma.

**Motivo:** Evita recorte e interacciones incómodas.

**Aceptación:** Prueba orientación, teclado y tamaño objetivo.

**Verificación:** Dispositivo o emulador.

**Excepción / alcance:** Plataforma sin soporte de orientación justificada.

**Base:** S06,S08,P.

## UX-PLAT-003 — Adaptación tecnológica (MUST)

**Regla:** No asumas que una prueba de navegador valida integración nativa, permisos o empaquetado.

**Motivo:** Evita falsa cobertura.

**Aceptación:** Pruebas específicas de plataforma donde apliquen.

**Verificación:** Ejecutar build objetivo y flujos.

**Excepción / alcance:** Sin acceso: registrar no verificado.

**Base:** P.
