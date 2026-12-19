# Guía de validación · 003 Núcleo y motores de renderizado

Fase 1 del [plan](plan.md). Requiere 001 y la revisión de documentos de 002.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Solicitudes inválidas | `go test ./internal/rendering/...` | Sin revisión o con lenguaje no admitido: rechazo antes del motor. | CA-099 |
| 2 | Estabilidad | `go test ./internal/diagrams/...` con un motor de prueba | Dos renderizados iguales; cambiar una etiqueta conserva el identificador; rango ↔ elemento. | CA-100 |
| 3 | Vigencia | `go test -race ./internal/rendering/... -run Vigencia` con `testing/synctest` | El resultado tardío de la revisión 1 se descarta; deshacer crea la 3; un error deja la 3 obsoleta. | CA-102 |
| 4 | Diagnósticos | Unidad y Vitest del catálogo | Dos diagnósticos con clase distinta; el texto cambia con el idioma y el código no. | CA-101 |
| 5 | Piloto HALL-003 (retirado con T017 el 20-12-2026; el arnés y los datos están en el commit 5dedb95) | `wails3 task piloto:motor-js` en ese commit | Informe de fidelidad, duración, memoria y texto accesible por lenguaje, sin red. | D-003-2 |
| 6 | Escala | `go test -bench Escena -run ^$ ./internal/rendering/...` con 1.000 tablas y 3.000 relaciones | Dentro del presupuesto de D-003-1; por encima del tope, diagnóstico sin escena truncada. | CA-104 |
| 7 | Equivalencia | Prueba que compara la *server build* con un binario sin Wails sobre el corpus | Serializaciones canónicas idénticas. | CA-103 |
| 8 | Interfaz | Playwright en interfaz aislada con dobles enumerados | Progreso a partir de 500 ms, etiqueta de obsoleta, cancelado sin modal. | UI-TEST-020 a UI-TEST-023 |
