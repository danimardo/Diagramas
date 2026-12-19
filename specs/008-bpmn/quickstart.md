# Guía de validación · 008 BPMN

Fase 1 del [plan](plan.md).

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | XML hostil | `go test ./internal/languages/bpmn/...` y fuzzing | DTD, entidades, profundidad y tamaño rechazados con su código. | VAL-002, VAL-003 |
| 2 | Ida y vuelta | Integración con el corpus | Carriles, eventos y compuertas al reabrir; extensiones conservadas. | CA-BASE-008 |
| 3 | Ejecutable | Integración con monitor de red | `scriptTask`, condición de script e importación remota: nada se ejecuta ni se carga y el contenido se conserva al guardar. | CA-113 |
| 4 | Rama sin destino | Unidad | Error en su rango. | UI-TEST-046 |
| 5 | Matriz | Integración | Las operaciones de D-008-1 cambian solo lo previsto. | CA-116 |
| 6 | Interfaz | Playwright y Narrador | UI-TEST-045 a UI-TEST-047. | ui-spec |
