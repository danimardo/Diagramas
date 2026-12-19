# Guía de validación · 014 Ingeniería inversa

Fase 1 del [plan](plan.md). Bases locales desechables y reloj simulado.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Importación | Catálogo con todos los tipos de objeto y permisos parciales | Categorías visibles u ocultas; partes no leídas identificadas. | CA-056, CA-ACL-064 |
| 2 | Linaje | Vistas con agregación, unión y conversión | Referencias y tipos de transformación; sin texto guardado. | CA-057, CA-058 |
| 3 | Comparación | Alta, cambio, baja y renombrado | Renombrado confirmado; punto previo; personalizaciones listadas. | CA-059 |
| 4 | Selección | Dependencias con profundidad | Exclusiones aplicadas. | CA-061 |
| 5 | Vistas | Vista general, por esquema y agrupaciones | Sin duplicar entidades; agrupación determinista. | CA-061a, CA-061b |
| 6 | Programación | Intervalos, cambio de hora y reapertura | Una ejecución por hora repetida; vencidas agrupadas. | CA-059a a CA-059d, CA-ACL-061, CA-ACL-062 |
| 7 | Avisos | Repeticiones, reglas, resolución, 30 días y exclusiones | Agrupados; precedencia; limpieza; la comparación manual sin ocultar. | CA-059e a CA-059m, CA-ACL-065 |
| 8 | Interfaz | Playwright | UI-TEST-071 a UI-TEST-076. | ui-spec |
