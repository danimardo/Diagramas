# Contrato UXEF — lectura obligatoria

## Lenguaje normativo
MUST / MUST NOT: obligación / prohibición; no cabe excepción unilateral. SHOULD: expectativa, desviación documentada con motivo, alternativa y evidencia; MAY: opción contextual. Los requisitos legales, de seguridad, accesibilidad y funcionales aplicables no se negocian. Un conflicto entre obligaciones se escala al responsable; no se resuelve eliminando una.

## Instrucción para agentes
- Antes de tocar UI, identifica perfil, frecuencia, tareas, dependencias, riesgo, plataforma, tamaños de ventana y restricciones. Reutiliza el diseño y los patrones existentes; consulta INDEX para cargar solo los módulos pertinentes.
- Decide la arquitectura de información antes de distribuir controles. Una sola columna es el punto de partida para entradas secuenciales; agrupa parámetros relacionados y usa paneles simultáneos solo cuando mejoren tareas concretas.
- El espacio en blanco puede ser útil: no estires campos ni añadas columnas por llenar espacio. Mantén orden visual, semántico y de teclado coherentes.
- Define estados de carga, error, vacío, éxito, permisos, cambios pendientes y guardado. Conserva datos introducidos según la política de secretos y límites transaccionales existentes.
- En web, objetivo WCAG 2.2 AA, con pruebas automatizadas y manuales; en aplicaciones nativas, adapta a la plataforma y requisitos aplicables. No declares conformidad sin evidencia suficiente.
- En cambios simples, reutiliza y actúa. En cambios complejos, compara al menos dos patrones plausibles y justifica la elección. Solicita decisión humana si hay conflicto obligatorio, cambio irreversible, impacto en negocio o ambigüedad sustancial. No preguntes por detalles triviales.
- No cierres una tarea UI sin verificar los criterios aplicables; aporta capturas, resultados y limitaciones. No alteres lógica, API, esquema, permisos o identidad visual solo por una mejora estética.
- Nunca envíes secretos, datos de clientes o personales en capturas o prompts externos sin autorización y protección apropiadas. Usa datos sintéticos.

## Prioridades
Primero satisfacer simultáneamente obligaciones de seguridad, integridad, legalidad, accesibilidad y funcionalidad. Entre alternativas válidas: usabilidad y prevención de errores > productividad y contexto > consistencia y reutilización > aprovechamiento espacial > estética. Evidencia con usuarios y tareas reales prevalece sobre preferencias no obligatorias.

## Complejidad y coste
Sencilla: patrón existente, cambio local reversible; verificación focalizada. Media: nueva composición o varios estados; comparación breve, pruebas de interacción y responsive. Alta: navegación nueva, múltiples secciones/dependencias, roles o impacto significativo; diseño explícito, revisión independiente y pruebas de regresión. Crítica: operaciones sensibles, irreversibles o reguladas; revisión humana según política del proyecto y evidencia reforzada. Selecciona el modelo por capacidad; no cargues todo el corpus en cada turno.
