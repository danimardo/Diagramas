# Auditoría y puerta de calidad

## Flujo
1. Inventario de rutas, estados, roles, datos de prueba, tamaños, temas y criterios aplicables. Priorizar pantallas modificadas y dependencias.
2. Lint y tests existentes; inspección DOM de etiquetas, roles, overflow y elementos fuera del contenedor. Marcar señales geométricas como sospechas, no fallos automáticos universales.
3. Playwright (o equivalente): tareas reales con fixtures sintéticos, guardado éxito/fallo, navegación, teclado, permisos, carga/vacío/error. Capturas del viewport y página cuando aporte valor.
4. Accesibilidad: axe y revisión manual (teclado, foco, lector, contraste complejo, zoom, reflow, criterios WCAG no automatizados).
5. Auditoría visual: comparar con patrón y capturas previas; jerarquía, proporción, agrupación, espacio útil, consistencia, legibilidad; evaluar claro/oscuro si existe.
6. Corregir, repetir pruebas afectadas y revisar regresiones. No aceptar automáticamente nuevas referencias visuales; revisión de cambios intencionales.
7. Registrar PASS, FAIL, NOT_TESTED, NA o DEVIATION con evidencia. NA requiere motivo. DEVIATION solo para SHOULD y aprobación según política. Si no hay evidencia, NOT_TESTED.

## Quality gate
Bloquear ante incumplimiento confirmado de MUST/MUST NOT, regresión funcional, fallo de seguridad/accesibilidad aplicable o evidencia obligatoria pendiente para alcance de entrega. Una señal visual heurística requiere confirmación, no bloqueo automático. Para migración, acordar línea base y deuda aprobada con responsable sin afirmar cumplimiento; no aumentar deuda ni introducir nuevos incumplimientos. Para una excepción permitida por el propio criterio, demostrar que aplica. No dispensar normativa legal. Pendientes de revisión humana impiden declarar cumplimiento completo.

## Puntuación diagnóstica opcional
Pesos propuestos: arquitectura 15, espacio 15, interacción 15, jerarquía 10, formularios 10, accesibilidad 10, responsive 10, sistema de diseño 10, estados 5. Pondera áreas aplicables, excluye NA y reporta cobertura NOT_TESTED por separado. Sin umbral universal; nunca compensar fallo obligatorio con puntuación alta.

## Checklist de cierre
- [ ] Perfil y tarea definidos; patrones existentes consultados.
- [ ] Orden, agrupación, ancho de campos y estados revisados.
- [ ] Guardado, cambios pendientes, permisos y errores probados.
- [ ] Viewports representativos, zoom, texto largo y temas relevantes revisados.
- [ ] Pruebas automáticas y manuales de accesibilidad registradas.
- [ ] Capturas y comparación visual con datos sintéticos.
- [ ] Correcciones verificadas y excepciones justificadas.
- [ ] Informe, rutas, versiones, resultados y alcance pendientes registrados.

## CI/CD
Ejecutar validaciones deterministas rápidas en cambios UI; suites completas según riesgo. Capturas y revisión multimodal selectivas, con presupuesto y autorización para datos. Usar ambiente estable (navegador, OS, fuentes, fixtures, fecha, animaciones); no comparar snapshots entre entornos incompatibles. Validar informe antes de publicar; no introducir dependencias o bloquear pipelines existentes sin aprobación.
