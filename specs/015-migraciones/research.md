# Investigación · 015 Comparación y migraciones

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-020), [plan de 014](../014-ingenieria-inversa/plan.md) (`internal/schema/diff`), [plan de 011](../011-intercambio/plan.md) (DDL por dialecto) y [ARCHITECTURE](../../ARCHITECTURE.md) (el generador nunca accede a una conexión ejecutora).

## R-001 · Comparación a tres bandas (RF-060)

- **Decisión.** Las tres partes son la importación original como base, el modelo local y el catálogo actual. Cada objeto se clasifica según cómo cambió:
  - **Sin conflicto:** solo cambió una parte, o las dos cambiaron igual.
  - **Conflicto:** las dos partes cambiaron de forma distinta.

  Cada conflicto se resuelve como local, remoto, manual o pendiente, uno a uno o en selección múltiple. Los cambios compatibles e independientes se aplican aunque queden conflictos pendientes.

## R-002 · Comparación entre motores (RF-062)

- **Decisión.** La comparación se hace sobre el modelo común de 006, con una tabla de equivalencias de tipos por par de motores para los cinco motores de 013:
  - **Formato.** Las tablas son datos versionados que se revisan como contrato ([equivalencias.md](contracts/equivalencias.md)).
  - **Clasificación.** Cada tipo es equivalente, equivalente con pérdida (precisión, longitud o zona) o sin correspondencia.
- **Pendiente del promotor (D-015-1).** Las tablas iniciales se escriben en las tareas a partir de la documentación oficial de cada motor y se revisan antes de implementarlas.

## R-003 · Correspondencias (RF-062c a RF-062g y RF-ACL-068)

- **Decisión.**
  - **Reconocimiento.** Primero por identificadores persistentes comparables. Si faltan, por similitud estructural (nombre, tipos, columnas y relaciones) con el grado de confianza.
  - **Conjuntos.** Pueden estar en el proyecto o en una biblioteca local (UI-SCR-031). Cada extremo es un nombre calificado con una huella estructural.
  - **Copia o vínculo.** Un conjunto vinculado guarda en el proyecto la última combinación aceptada y muestra los cambios de la biblioteca para aceptarlos uno a uno.
  - **Excepciones.** Viven en el proyecto. Publicar una excepción en la biblioteca es una acción separada.
- **Pendiente del promotor (D-015-2) · umbrales de confianza.**
  - **Desde 0,85:** se propone marcada.
  - **De 0,60 a 0,85:** se propone y requiere confirmación.
  - **Por debajo de 0,60:** no se propone.

## R-004 · Generador de migraciones (RF-063 a RF-065b)

- **Decisión.** `internal/migrations` es un paquete puro que no importa ningún conector (ARCHITECTURE).
  - **Orden.** Las operaciones se ordenan por dependencias con un orden topológico estable.
  - **Ciclos.** Los ciclos de claves foráneas se detectan como componentes fuertemente conexos y se resuelven añadiendo la clave después. Los ciclos entre vistas, funciones y triggers, y las operaciones cuyas dependencias se desconocen, van siempre al archivo de revisión manual (RF-063g).
  - **Riesgo y reversibilidad.** Cada operación tiene un riesgo (bajo, medio, alto, crítico o indeterminado) y una reversibilidad (estructural, condicionada, dependiente de copia o indeterminada). Las destructivas se excluyen por defecto. Cuando el riesgo o la reversibilidad son indeterminados, la operación va al archivo de revisión manual (RF-063e).
  - **Transacciones.** El generador recomienda una estrategia transaccional según la capacidad de DDL transaccional de cada motor y versión, declarada en una tabla revisada como las equivalencias. El motivo de la recomendación se explica.
  - **Salida.** Un archivo o varios agrupados, con su orden. Cada archivo lleva una cabecera con la fecha de la instantánea en UTC (RFC 3339) y la de generación. Se generan también los scripts de reversión de las operaciones compatibles y el informe de riesgos y reversibilidad.
  - **Archivos anteriores.** Se conservan si no hay nada generable (RF-ACL-067).
  - **Ejecución.** La aplicación nunca ejecuta los scripts.
- **Pendiente del promotor (D-015-3) · riesgo predeterminado.**

| Riesgo | Operaciones |
|---|---|
| Bajo | Crear una tabla, una columna que admite nulos o un índice no único |
| Medio | Crear un índice único o una clave foránea; ampliar un tipo |
| Alto | Hacer obligatoria una columna; reducir un tipo; renombrar |
| Crítico | Borrar una tabla o columna; cambiar un tipo con pérdida |
| Indeterminado | Rutinas, triggers, vistas con dependencias desconocidas y cualquier operación sin regla |

## R-005 · Simulación (RF-063h a RF-063q, RF-127 y RF-128)

- **Decisión.**
  - **Cálculo.** La simulación aplica las operaciones del SQL principal, en su orden, a una copia del modelo en memoria. Compara el estado inicial con el resultado y bloquea las operaciones con errores y sus dependientes.
  - **Vigencia.** Huella de la estructura del modelo y de la configuración de la migración (destino, versión, operaciones, correspondencias y estrategia). Los cambios visuales no la alteran.
  - **Guardado.** Solo la última simulación, en el proyecto. Al abrir el proyecto en cualquier equipo se recalcula la huella.
  - **Recálculo.** Automático por debajo de 1.000 tablas, 10.000 columnas y 3.000 relaciones; manual por encima. Umbral de tiempo de 10 s, elegible entre 3 y 60 s; superarlo ofrece pasar al modo manual.
  - **Instantánea posterior.** Si 014 detecta cambios después de la instantánea usada, la migración se marca como basada en una instantánea anterior.
  - **Interfaz.** La migración se prepara en una pestaña por secciones con estado (UI-SCR-030, UI-DEC-020).

## R-006 · Comparación de vistas (RF-062a y RF-062b)

- **Decisión.** El mismo motor de diferencias, limitado a la estructura de tablas, columnas, claves, índices y relaciones. Lista textual y presentación superpuesta o en paralelo con zoom sincronizado (UI-SCR-003). El alcance es el mismo en la lista, los gráficos, los recuentos y el informe.
