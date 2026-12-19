# Modelo de datos · 004 Editor de código y previsualización

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| ConsultaBusqueda | texto, modo (`texto`, `definicion` o `referencias`), ambito (`documento`, `abiertos` o `proyecto`), exacta, mayusculas, regex, tipos[] | Go valida la expresión y los topes. Texto de hasta 1.024 caracteres. |
| ResultadoBusqueda | operacionId, estado (`completo`, `parcial` o `cancelado`), grupos[{proyecto, documentoId, coincidencias[{rango, contexto, elementoId?}]}] | `elementoId` permite resaltar en el lienzo (CA-048). El contexto se recorta a 160 caracteres. |
| Simbolo | documentoId, nombre, tipo, rango, definicion (booleano) | Lo publica cada adaptador de 006 a 009. |
| ReglaCalidad | lenguaje, codigo, gravedadPorDefecto, desactivable | La lista la publica el adaptador; la activación es una preferencia. |
| Correccion | id, diagnosticoCodigo, documentoId, revisionBase, cambios[{desde, hasta, texto}] | Solo deterministas. Aplicar crea un grupo de deshacer. |
| VistaGuardadaBusqueda | — | No existe en 004. UI-DEC-007 se limita a la actividad Buscar. |
