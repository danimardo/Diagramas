# Modelo de datos · 007 Secuencias

Fase 1 del [plan](plan.md). Modelo Go de `internal/languages/sequence`; 009 lo consume para Mermaid.

| Entidad | Campos | Reglas |
|---|---|---|
| Secuencia | participantes[], pasos[], cajas[], numeracion, rangoTotal | El orden de los pasos es el de la fuente. |
| Participante | id (alias), etiqueta, tipo (`participante`, `actor`, `base-de-datos`, `cola`, …), orden, rango | `id = participante:<alias>`. |
| Mensaje | id, origen, destino, tipo (`sincrono`, `asincrono` o `respuesta`), texto, activa?, desactiva?, rango | — |
| Activacion | participante, inicio, fin | Se reconstruye desde los mensajes o las órdenes explícitas. |
| Nota | id, participantes[], posicion, texto, rango | — |
| Fragmento | id, tipo (`alt`, `else`, `loop`, `opt`, `par`, `break`, `critical`, `group` o `ref`), condicion?, pasos[], rango | — |
| Divisor y Retardo | id, texto?, rango | Solo PlantUML. |
| Clasificacion | construccion, direccion, estado (`conservada`, `degradada`, `perdida` o `sin-clasificar`), caso del corpus | Matriz de RF-109. |
| AvisoConversion | construccion, lineaOrigen, estado, efecto (código) | Forma parte del informe. |
| InformeConversion | origen, destino, avisos[], textoResultado | Lo comparten el escritorio y la CLI. |
| MotorPlantUML (local) | javaRuta?, motorRuta?, estado (`no-configurado`, `disponible` o `no-disponible`), motivo? | No viaja con el proyecto. |
