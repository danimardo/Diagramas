# Investigación · 006 DBML y entidad-relación

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-009), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Analizador y modelo

- **Decisión.**
  - **Análisis.** @dbml/core 13.1.1 se ejecuta en el anfitrión JS de 003 y devuelve su estructura en JSON. Go la valida y la convierte al modelo semántico propio (`internal/languages/dbml`), que es el que consumen 011, 014 y 015.
  - **Topes previos (VAL-003).** Se aplican en Go antes de invocar el analizador: fuente de hasta 16 MiB, 25.000 elementos (D-003-1), 5.000 tablas y 100.000 columnas.
  - **Piloto.** Comprueba que @dbml/core da el rango de cada tabla, columna y relación. Sin rangos no hay edición mínima de la fuente (RF-116), así que el resultado decide la matriz.
- **Cobertura de dialectos.** versiones.md pide verificar MariaDB y SQLite. Se prueba con el corpus y las carencias se anotan en el inventario.

## R-002 · Niveles de detalle (RF-054)

- **Propuesta. Pendiente del promotor (D-006-1).** Umbrales de zoom:

| Zoom | Nivel |
|---|---|
| Menos del 25 % | Esquemático |
| 25 % a 40 % | Relaciones (PK y FK) |
| 40 % a 60 % | Compacto |
| 60 % o más | Completo |
| — | Detallado: solo por tabla o global, nunca por zoom |

  Una tabla fijada en un nivel no cambia con el zoom. La exportación elige su nivel sin cambiar la vista.

## R-003 · Relaciones y sugerencias (RF-055)

- **Decisión.**
  - **Física.** Declarada en la fuente; trazo continuo.
  - **Lógica.** Sugerencia aceptada, guardada en el proyecto y no en la fuente; trazo discontinuo.
  - **Sugerida.** Trazo punteado.
  - **Heurísticas deterministas.** Nombre `<tabla>_id` o `id_<tabla>`, tipos compatibles con la clave primaria del destino, y convenciones de prefijo y sufijo. Cada sugerencia lleva su motivo.
  - **Decisiones guardadas en el proyecto.** Las rechazadas y ocultas también se guardan, para no repetirlas.
  - **Exclusiones.** Ni 011 ni 015 convierten una relación lógica en clave foránea sin acción explícita.

## R-004 · Exploración y vistas guardadas (RF-055a a RF-055c)

- **Decisión.**
  - **Recorrido.** Recorrido en anchura con conjunto de visitados, de modo que un ciclo no duplica tablas, con profundidad, dirección, tipos y esquemas.
  - **Previsualización.** No toca la vista hasta confirmar.
  - **Vistas guardadas.** Archivos `vistas/*.json` del manifiesto de 002, con la tabla de origen, los parámetros, la distribución y las personalizaciones.
  - **Estática.** Guarda la lista de identificadores capturada.
  - **Dinámica.** Recalcula y muestra las diferencias antes de incorporar.

## R-005 · Matriz de edición gráfica (RF-116)

- **Propuesta. Pendiente del promotor (D-006-2).**

| Operación | Estado | Efecto |
|---|---|---|
| Mover, redimensionar y estilos | Admitida | Solo en el complemento visual |
| Cambiar el nombre de tabla o columna | Admitida | Edición mínima en su rango, conservando comentarios; renombrado con referencias según 010 |
| Cambiar tipo, nulabilidad o nota de columna | Admitida | Edición mínima |
| Crear tabla o columna | Admitida | Inserción al final del bloque correspondiente, con formato del entorno |
| Crear relación entre columnas | Admitida | Inserción de `Ref` |
| Borrar tabla, columna o relación | Admitida con diferencias | Muestra las diferencias y pide confirmación (CA-FUENTE-01) |
| Mover columnas entre tablas | No admitida | Ambigua; motivo visible |

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-006-1 | Umbrales de zoom del detalle | Tabla de R-002 |
| D-006-2 | Matriz de edición gráfica de DBML | Tabla de R-005, condicionada a los rangos del piloto |
