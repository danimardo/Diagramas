# Orquestación de agentes y modelos

Integra estas capacidades en el selector existente, sin crear otro router ni fijar marcas/versiones.

| Perfil | Función | Selección |
|---|---|---|
| UX_DETERMINISTIC | lint, geometría, tests, axe, diffs | Sin LLM |
| UI_FAST_FIX | correcciones locales CSS | Modelo económico con programación suficiente |
| UI_IMPLEMENTATION | componentes, estados, pruebas | Modelo de código equilibrado |
| UX_REASONING | arquitectura, conflictos y patrones nuevos | Modelo de razonamiento avanzado si complejidad lo requiere |
| UX_VISION | capturas, jerarquía, densidad y comparación | Multimodal validado para visión |
| UX_INDEPENDENT_REVIEW | revisión de interfaces de alto impacto | Contexto separado y capacidad suficiente |

Secuencia: evaluar complejidad; reutilizar patrón y contexto mínimo; planificar; implementar; ejecutar checks baratos; capturar solo pantallas/estados necesarios; analizar visualmente; corregir y verificar. Escalar si dos intentos focalizados fallan, si hay conflicto obligatorio, si hay impacto transversal o si falta capacidad de visión. El número de intentos es una política sugerida, no garantía. Si no hay modelo visual, registrar revisión pendiente y solicitar revisión humana; nunca simularla.

Pasa al auditor objetivo, contexto, reglas aplicables, captura con tamaño/tema/estado y datos sintéticos. No pasar repositorio completo. Guarda por tarea modelo/perfil, tokens cuando disponibles, coste real o estimado etiquetado, resultados y reintentos. No confundir tarifa API con consumo efectivo de suscripción. No bloquear exclusivamente por una puntuación subjetiva del modelo.
