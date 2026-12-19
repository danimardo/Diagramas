# Guía de validación · 004 Editor de código y previsualización

Fase 1 del [plan](plan.md). Requiere 001, 002 y 003, y al menos un adaptador real de 006 a 009 para los escenarios de extremo a extremo.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Búsqueda | `go test -race ./internal/search/...` | Agrupado por proyecto y documento; sin resultados; expresión no válida rechazada en Go; tope y cancelación. | CA-048 |
| 2 | Zod y Go | Casos compartidos de expresiones | Mismo veredicto. | VAL-001 |
| 3 | Diagnósticos | Vitest del componente editor con resultados de escena simulados | Subrayado por gravedad, retirada con revisión nueva, texto por idioma. | CA-050, CA-106 |
| 4 | Correcciones | `go test ./internal/languages/...` por adaptador | El delimitador inequívoco se corrige y se deshace; nunca se inventa una clave primaria. | CA-051 |
| 5 | Resaltado | Vitest de contraste de los tokens de resaltado | 4,5:1 en ambos temas. | CA-106 |
| 6 | Respuesta obsoleta | Playwright contra la *server build* | Editar durante un renderizado: la vista previa muestra solo la revisión vigente o la última válida marcada como obsoleta. | HU-003 y HU-004 |
| 7 | Interfaz | Playwright y recorrido con Narrador | UI-TEST-014 a UI-TEST-019. | ui-spec |
