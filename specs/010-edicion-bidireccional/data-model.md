# Modelo de datos · 010 Edición bidireccional

Fase 1 del [plan](plan.md). El historial persistente es el de 002 ([modelo](../002-proyectos/data-model.md)).

| Entidad | Campos | Reglas |
|---|---|---|
| OperacionGrafica | tipo, documentoId, revision, elementoId, parametros{} | Validada contra la matriz del lenguaje. |
| Capacidad | lenguaje, familia?, operacion, estado (`admitida`, `con-diferencias` o `no-admitida`), motivo? | Registro de RF-116. |
| PropuestaEdicion | id, documentos[{documentoId, revisionBase, cambios[], regeneracion}], ocurrencias[], grupos[] | No se aplica hasta confirmar si hay regeneración, varios documentos o ambigüedad. |
| Ocurrencia | documentoId, rango, clase (`inequivoca`, `ambigua` o `texto-libre`), seleccionada, motivo? | Las ambiguas no se pueden seleccionar. |
| GrupoCambios | id, documentos[], estado (`aplicable`, `bloqueado` o `independiente`), motivo? | Se aplica como operación de 002. |
| EntradaHistorial | grupo, origen (`codigo` o `lienzo`), descripcion, instante, disponible | Vista de la tabla `deshacer` de 002. |
