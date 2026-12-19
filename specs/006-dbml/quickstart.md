# Guía de validación · 006 DBML y entidad-relación

Fase 1 del [plan](plan.md).

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Analizador | `go test ./internal/languages/dbml/...` y fuzzing de la conversión | Corpus válido e inválido; topes; rangos presentes. | CA-BASE-006, VAL-003 |
| 2 | Niveles | Unidad y Playwright | Los umbrales de D-006-1; la tabla fijada no cambia; la exportación elige su nivel. | CA-054, CA-054a |
| 3 | Relación lógica | Integración con 011 y 015 simulados | La sugerencia aceptada no genera clave foránea ni migración y sigue siendo lógica al reabrir. | CA-055 |
| 4 | Exploración | Unidad con ciclo A → B → C → A | Sin duplicados; cancelar deja la vista intacta. | CA-055c |
| 5 | Vistas guardadas | Integración | La dinámica anticipa solo lo que entra en el filtro; la estática se conserva. | CA-055e |
| 6 | Indicadores | Playwright solo con teclado | Consultar, navegar e incorporar sin duplicar la tabla. | CA-055a, CA-055b |
| 7 | Matriz | Integración con la fuente comparada | Las operaciones admitidas cambian solo su rango; las no admitidas aparecen deshabilitadas. | CA-116 |
| 8 | Mutación | Gremlins sobre la conversión y las sugerencias | Informe sin bloquear. | TST-003 |
