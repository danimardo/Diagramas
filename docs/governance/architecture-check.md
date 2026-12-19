# Revisión de cada plan de Diagramas

Registrar funcionalidad, autor, revisor, revisión exacta y fecha. Para cada punto anotar evidencia o motivo concreto de no aplicación. Un control pendiente que condicione el diseño impide darlo por resuelto.

## Fuentes y comportamiento

- [ ] Identificar [intención](../../.specify/memory/product-intent.md), constitución ratificada, [Historias](../../Historias.md), especificación, ADR, contratos y diseño UX vigentes. No atribuir autoridad a documentos inexistentes.
- [ ] Enlazar cada requisito y excepción con OBJ, OUT, CON y NOBJ. Cotejar en ambos sentidos para detectar omisiones y ampliaciones. Verificar preferencias y [supuestos](risks.md).
- [ ] Identificar usuario, tarea, frecuencia, datos simultáneos, unidad de guardado y recuperación. Para interfaz, aplicar UX §33 entre aclaración y plan. Verificar versión de UXEF y programar su registro único en docs/ui. En niveles 2–3 comparar dos distribuciones y su caso de error antes de fijar foco, grupos y reorganización en ui-spec.md.

## Límites y contratos

- [ ] Identificar dueño de cada estado, escritor, invariante, garantía observable y escenario que la desafía. Distinguir aceptación, persistencia, notificación y recuperación.
- [ ] Cumplir [reglas de dependencia](../../ARCHITECTURE.md). Acreditar la necesidad de cada capa y reutilizar el código común existente. Evitar dependencias profundas, ciclos y reglas duplicadas.
- [ ] Fijar productor, consumidores y compatibilidad de cada DTO, método o evento. Cubrir duplicados, orden, respuesta tardía, cancelación, fallos parciales y limpieza.
- [ ] Revisar servicios Go expuestos, validación nativa, CSP, navegación, rutas, SQL de lectura, credenciales, logs y datos no confiables. Conservar operación local y CLI sin pantalla.
- [ ] Justificar nuevas dependencias, licencia, mantenimiento, tamaño, versiones y alternativa existente. Verificar su efecto en el paquete real de cada plataforma.

## Entregas y calidad

- [ ] Contrastar el [grafo](feature-map.md) con tareas productoras y consumidoras. Identificar llamador de toda función, recursos exclusivos, zonas de escritura y validaciones compartidas.
- [ ] Para cada control propuesto, comprobar que existe o enlazar su futura tarea de creación. Enumerar dobles E2E y verificaciones reales. Asegurar pruebas de recuperación y compatibilidad por destino.
- [ ] Definir umbrales justificados donde correspondan, datos sintéticos, evidencia y estrategia ante fallos. Revisar [calidad](quality-gates.md) y [mantenimiento](security-maintenance.md).
- [ ] Revisar impacto en las otras 16 funcionalidades. Sincronizar cambios en especificación, plan, contratos, tareas y pruebas. Comparar de nuevo tras el traspaso y conservar referencias en Historias.
- [ ] Antes de implementar, revisar alineación de intención en solo lectura junto al análisis global. Repetir tras la convergencia con el código final. Usar invocaciones verificadas de la integración instalada.

## Dictamen

Registrar aprobado, pendiente o bloqueado, con hallazgos, evidencia, responsable y condición de cierre. Ante un conflicto, proponer primero un diseño compatible. Si resulta insuficiente, detallar alternativa, impacto, ADR y eventual enmienda de gobierno. No modificar la intención para justificar una implementación.
