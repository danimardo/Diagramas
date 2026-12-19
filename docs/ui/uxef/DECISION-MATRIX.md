# Motor de decisiones UX

1. Identifica tarea, roles, frecuencia, riesgo, dependencias y ancho útil real.
2. Descarta opciones que incumplen obligaciones; comprueba el contexto de la evidencia.
3. ¿Entrada secuencial? P01, con P02 para datos de una misma entidad. ¿Dependencias entre etapas? P07. ¿Edición de objeto complejo? P14.
4. ¿Grupos independientes y extensos? P04 si son pocas categorías equivalentes; P05 si requieren orientación, enlaces o muchas categorías. ¿Detalles secundarios? P06. Si hay necesidad de comparación simultánea, no ocultar datos en pestañas.
5. ¿Selección y edición repetida? P08/P09. ¿Cambio reversible pequeño? P13. ¿Confirmación breve y bloqueante? P10.
6. ¿Comparación estructurada? P11. ¿Seguimiento de decisiones? P12.
7. ¿Pantalla amplia y grupos independientes? Evalúa P03; en estrecho mantén secuencia y estado. No crear columnas por estética.
8. Verifica transacciones, accesibilidad, traducciones, zoom y datos extremos. Documenta por qué se eligió el patrón; en complejas compara al menos dos opciones.

## Matriz de comparación (propuesta local)
Puntúa cada alternativa 0–3 en facilidad de completar tarea, prevención de errores, eficiencia, consistencia y adaptación. No uses suma para compensar obligaciones; descarta alternativas inválidas. Estima esfuerzo y coste aparte. Si hay empate, prioriza patrón existente y menor complejidad. Usa pruebas con usuarios para decisiones de alto impacto.

## Ejemplo
Edición de producto: A) una página con anclas y grupos; B) pestañas temáticas con guardado por unidad transaccional; C) navegación secundaria. Si hay dependencias frecuentes entre valores por defecto y niveles, mantenerlos juntos o accesibles simultáneamente. Elegir B/C si reduce búsqueda y preserva estado; A si la comparación global es dominante. No inferir independencia de APIs a partir de la presentación.
