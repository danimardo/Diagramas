# Modelo de datos · 005 Lienzo y distribución inteligente

Fase 1 del [plan](plan.md). Se guarda en el complemento visual de 002 (RF-045) o en las vistas guardadas del proyecto.

| Entidad | Campos | Reglas |
|---|---|---|
| ComplementoVisual | formato, revisionVisual, elementos{id: {x, y, ancho?, alto?, fijado, estilo?}}, reglas[], estilos{} | Desconocidos conservados. Identificadores de RF-100. |
| AjusteEstilo | propiedad, valor (token o color validado) | Un color libre exige 3:1 sobre el lienzo en ambos temas. |
| ReglaCondicional | orden, condicion (tipo, esquema, etiqueta o propiedad), estilo | Se evalúan en orden; gana la primera. |
| EstiloReutilizable | id, nombre, propiedades{} | Referenciado por los elementos. |
| ValorResuelto | propiedad, valor, origen (`vista`, `manual`, `regla`, `estilo`, `tipo` o `tema`), referencia? | Lo produce `internal/styles`. |
| SolicitudDistribucion | documentoId, revision, modo (`automatica` o `inteligente`), alcance (`todo` o `seleccion`), seleccion[], fijados[] | Solo cambian los elementos del alcance. |
| Distribucion de paneles | arbol de divisiones, pestañas por panel y ventana, maximizado | Se guarda en la sesión de 002; no viaja. |
