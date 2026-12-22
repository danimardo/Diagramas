# Modelo de datos · 014 Ingeniería inversa

Fase 1 del [plan](plan.md). Las entidades de tablas, columnas y relaciones son las de [006](../006-dbml/data-model.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Importacion | id, conexionId, instante (UTC), perfil, objetos[], partesNoLeidas[], definicionesConservadas (booleano) | Es la referencia de la siguiente comparación. Se guarda **en el proyecto** (carpeta o paquete `.diagramas`) en `ingenieria/<documentoId>.json` (formato `diagramas.importacion`, versión 1), con nombres, estructura y, si se pidió, definiciones. Nunca guarda credenciales, cadena de conexión, servidor ni usuario: de la conexión solo el `conexionId` local. Sin proyecto abierto, en solo lectura o en una copia duplicada, queda en la cuenta (D-EJ-16). |
| PerfilImportacion | esquemas, nombres, tipos, dependencias {sentido, profundidad}, exclusiones | En el proyecto; sin credenciales. |
| Linaje | origen (columna u objeto), destino, transformacion (`proyeccion`, `agregacion`, `conversion`, `filtro`, `union` o `indeterminado`) | Sin texto de expresiones. |
| Diferencia | id, objeto, tipo (`alta`, `cambio`, `baja` o `renombrado`), antes?, despues?, confianza? | Resultado de `internal/schema/diff`. |
| Programacion | conexionId, proyectoId, intervalo o ventanas, zona IANA, pausada | Solo con el proyecto abierto. |
| Aviso | id, huella, importancia, reglas[], primera, ultima, repeticiones, estado (`pendiente` o `resuelto`), resolucion?, resueltoEn? | Local, por usuario del sistema; los resueltos se borran a los 30 días. |
| ReglaImportancia | ambito (`proyecto`, `esquema` o `tabla`), objetivo, tipoCambio?, importancia, prioridad? | Precedencia de RF-059g. |
| Exclusion | huella o regla, modo (`plazo`, `identica` o `permanente`), hasta? | Local; no oculta la comparación manual. |
