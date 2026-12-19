# Modelo de datos · 012 CLI

Fase 1 del [plan](plan.md). Los resultados de exportación son los de [011](../011-intercambio/data-model.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Invocacion | orden, entradas[], opciones{}, perfil?, origenOpcion por clave | Orden de configuración de RF-047. |
| ConfiguracionAdministrada | formato, raicesLectura[] | `%ProgramData%\Diagramas\cli.json`; campos desconocidos rechazados. |
| ManifiestoIncremental | formato, salidas[{ruta, huellas {fuente, recursos, estilos, configuracion, motor}, huellaSalida, instante}] | `.diagramas-export.json` del destino; sin secretos ni contenido. |
| InformeLote | version, inicio, fin (UTC), resultados[{entrada, formato, destino?, estado, duracion, motivo?, perdidas[]}], codigo | Estados de RF-118. |
