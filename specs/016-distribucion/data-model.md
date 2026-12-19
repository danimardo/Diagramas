# Modelo de datos · 016 Distribución y mantenimiento

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Politica | formato, emitida (UTC), min_version (SemVer), avisos[{tipo, texto, versiones}], claveUsada | Solo se acepta firmada y no anterior a la última válida. |
| EstadoPolitica | ultimaValida, origen (`instalador`, `red` o `importada`), modo (`normal` o `restringido`) | Persistido en el almacén de 001. |
| EstadoActualizacion | estado (de R-003), version?, canal, progreso, intentos, ultimoError?, bloqueos[] | Solo en memoria; los bloqueos son los trabajos que la difieren. |
| PreferenciasActualizacion | canal (`estable` o `preliminar`), automatica (booleano) | En las preferencias de 001. |
| ProcesoEnUso | pid, tipo (`escritorio` o `cli`), archivo bloqueado | R-002. |
| PaqueteDiagnostico | versiones, sistema, arquitectura, errores sanitizados[], vistaPrevia | Generado solo a petición. |
