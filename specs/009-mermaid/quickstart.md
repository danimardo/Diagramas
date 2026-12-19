# Guía de validación · 009 Mermaid

Fase 1 del [plan](plan.md).

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Familias | Integración con un ejemplo por familia admitida, sin red | Todas se renderizan; zenuml recibe el diagnóstico y no cambia. | CA-114 |
| 2 | Inseguro | Integración con monitor de red | Directiva que relaja la seguridad, `click` con llamada, `<script>` e imagen remota: cuatro diagnósticos y ningún acceso. | CA-115 |
| 3 | Determinismo | Dos equipos o dos perfiles | SVG idéntico con las tablas de Inter y JetBrains Mono. | RF-103 |
| 4 | Rangos | Piloto por familia | Capacidades declaradas según R-004. | D-009-2 |
| 5 | Interfaz | Playwright | UI-TEST-048 a UI-TEST-050. | ui-spec |
