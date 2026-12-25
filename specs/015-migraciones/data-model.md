# Modelo de datos · 015 Comparación y migraciones

Fase 1 del [plan](plan.md). Las diferencias son las de [014](../014-ingenieria-inversa/data-model.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Comparacion | origen, destino (documento, revisión, conexión o SQL), alcance, diferencias[], conflictos[] | RF-062b para vistas. |
| Conflicto | objeto, base, local, remoto, resolucion (`local`, `remoto`, `manual` o `pendiente`) | Los compatibles se aplican aparte. |
| Correspondencia | origen {nombre, huella}, destino {nombre, huella}, confianza, estado (`confirmada`, `propuesta` o `pendiente`) | — |
| ConjuntoCorrespondencias | id, nombre, ubicacion (`proyecto` o `biblioteca`), modo (`copia` o `vinculo`), version, correspondencias[], excepciones[] | Sin credenciales ni datos de conexión. |
| ComparacionGuardada | id, nombre, creada (UTC), comparacion (diferencias, conflictos y estructura de los dos lados) | Guardada en el proyecto; solo lectura y sin credenciales (RF-062j). |
| Migracion | id, comparacion, motorDestino, versionDestino, operaciones[], correspondencias, estrategia (`global`, `bloques` o `ninguna`), modalidad (`unico` o `varios`), ultimaSimulacion?, ultimoConjunto?, instantanea (UTC) | Guardada en el proyecto (RF-127). |
| Operacion | id, tipo, objeto, riesgo, reversibilidad, destructiva, incluida, dependencias[], bloqueada?, motivo? | Las destructivas están excluidas por defecto. |
| Simulacion | huella, resultado, errores[], completadaEn, vigente | Solo la última. |
| ConjuntoGenerado | id, archivos[{nombre, orden, tipo (`principal`, `reversion` o `revision-manual`)}], informe, generadoEn | Nunca se ejecuta. |
