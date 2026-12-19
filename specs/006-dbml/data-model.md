# Modelo de datos · 006 DBML y entidad-relación

Fase 1 del [plan](plan.md). Modelo semántico Go de `internal/languages/dbml`, compartido con 011, 014 y 015.

| Entidad | Campos | Reglas |
|---|---|---|
| Modelo | esquemas[], tablas[], relaciones[], enumeraciones[], notas | Identificadores de RF-100. |
| Tabla | id, esquema, nombre, columnas[], indices[], nota?, rango | `id = tabla:<esquema>.<nombre>`. |
| Columna | id, nombre, tipo, nulable, pk, unica, predeterminado?, nota?, rango | — |
| Relacion | id, tipo (`fisica`, `logica` o `sugerida`), origen{tabla, columnas}, destino, cardinalidad, rango? | Las lógicas y sugeridas no tienen rango en la fuente; viven en el proyecto. |
| Sugerencia | id, relacion, motivo (código), estado (`propuesta`, `aceptada`, `rechazada` u `oculta`) | Se guarda en el proyecto. |
| NivelDetalle | global, porTabla{}, umbrales | Umbrales según D-006-1. |
| Exploracion | origen, profundidad, direccion, tipos[], esquemas[] | Recorrido sin duplicados. |
| VistaGuardada | id, modalidad (`estatica` o `dinamica`), exploracion, tablas[]?, distribucion, personalizaciones | Archivo `vistas/*.json` del manifiesto de 002. |
