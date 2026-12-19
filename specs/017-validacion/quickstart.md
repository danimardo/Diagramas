# Guía de validación · 017 Rendimiento, accesibilidad y validación integral

Fase 1 del [plan](plan.md). Los recorridos sobre el paquete instalado y el equipo de referencia son reservas humanas.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Rendimiento | `wails3 task rendimiento` en el equipo de referencia | Siete indicadores por escenario, 20 ejecuciones, percentiles y registro completo. | CA-071 |
| 2 | Estrés | Modelo de 5.000 tablas y 15.000 relaciones | Modo de rendimiento; búsqueda de una tabla oculta; cancelar sin perder el modelo. | CA-072, UI-TEST-051, UI-TEST-052 |
| 3 | Regla del modo | `go test ./internal/performance/...` | Activación por tamaño y por fluidez; sin oscilaciones. | RNF-072 |
| 4 | Recálculo | Integración sobre 015 | Ambos lados del límite; cada factor; cada valor del umbral de tiempo. | 017 · CA-035c, CA-036b, CA-037c |
| 5 | Preferencias | Dos equipos y dos usuarios | Simulación vigente; archivo portable sin cambios; preferencias propias. | 017 · CA-038b |
| 6 | Accesibilidad automática | Playwright con la herramienta de D-017-5 | Un resultado por criterio automatizable. | CA-134 |
| 7 | Accesibilidad manual | Narrador y NVDA sin ratón | Vista estructurada, propiedades, relaciones, avisos y entorno activo con alto contraste. | CA-070, CA-070a, CA-070b, CA-134 |
| 8 | Paquete instalado | Monitor de red y Process Monitor | Sin telemetría; registros sanitizados; PlantUML contenido; tipos no admitidos. | PAR-031, CA-077, CA-111, CA-112 |
| 9 | Paridad | Revisión del inventario de 001 | Ninguna fila «Propuesta» ni «Contrastada». | CA-133 |
