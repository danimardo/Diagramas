# Modelo de datos · 008 BPMN

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Proceso | id, nombre?, carriles[], elementos[], flujos[] | `id` del atributo BPMN. |
| Carril | id, nombre, elementos[] | Contenedor en la escena. |
| ElementoBPMN | id, tipo (evento, tarea, compuerta, subproceso…), nombre?, ejecutable (booleano), rango | Tipo distinguible por forma y nombre accesible. |
| Flujo | id, origen, destino, condicion?, rango | Una rama sin destino produce un error con rango. |
| Extension | contenido conservado | No se interpreta. |
| DI | posiciones y tamaños por id | Opcional. |
