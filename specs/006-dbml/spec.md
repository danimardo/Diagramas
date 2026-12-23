# Especificación de HU-006 · DBML y entidad-relación

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-003 · OUT-003 · Dependencias 003

## Escenarios de usuario y verificación

### HU-006 · Prioridad P1 propuesta

Como especialista en datos, quiero distinguir claves y relaciones para interpretar un modelo.

**Comprobación independiente**. **CA-BASE-006**. Interpretar claves y relaciones y conservar la fuente al reabrir.

### Casos límite y recuperación

Abrir dos tablas con claves y una relación. Reabrir tras guardar y cotejar cardinalidad y nombres. Ante una referencia inexistente, señalar el problema y conservar el texto para corregirlo.

## Requisitos y aceptación

### DEC-075 · Detalle de tablas

- **RF-054**. Ofrecer niveles esquemático con nombre y relaciones, relaciones con PK y FK, compacto con columnas sin tipos, completo con tipos, nulabilidad, claves y restricciones, y detallado con índices, valores predeterminados y comentarios. Configurar globalmente, por tabla y por zoom.
- **CA-054 · EV-054**. Fijar una tabla en nivel completo y cambiar el zoom por los umbrales que fije el plan. Las demás pasan al nivel asociado a cada umbral y la fijada no cambia. Elegir detalle de exportación sin cambiar la vista.

### DEC-076 · Relaciones

- **RF-055**. Distinguir por trazo continuo, discontinuo y punteado, respectivamente, relaciones físicas, lógicas y sugeridas. Sugerir por nombres, tipos, claves y convenciones sobre metadatos. Permitir aceptar, rechazar u ocultar. Una sugerencia aceptada se convierte en relación lógica, guardada en el proyecto con ese tipo. Ni 011 ni 015 la tratan como clave foránea salvo conversión explícita de la persona.
- **CA-055 · EV-055**. Aceptar una sugerencia y comprobar que no genera automáticamente una clave foránea ni una migración sin autorización explícita. Reabrir el proyecto: la relación sigue siendo lógica. Exportar a SQL y generar una migración: ninguna incluye la relación.


### Campos visibles por vista · ACL-010

- **CA-054a**. Con el mismo zoom, mostrar una tabla en detalle completo en una vista y en modo compacto con un campo oculto en otra. Verificar que cambiar la presentación de la segunda conserva la primera y que la fuente mantiene todos los campos según [RF-061b](../014-ingenieria-inversa/spec.md).

### ACL-011 · Relaciones con tablas fuera de la vista

Opción C aprobada en la revisión transversal. Complementa RF-055 y ACL-010.

- **RF-055a**. Mostrar indicadores interactivos de relaciones con tablas del modelo ausentes de la vista actual. Permitir ocultar los indicadores, consultar y previsualizar las tablas relacionadas, incorporarlas a la vista o navegar a otra vista que las contenga.
- **CA-055a**. Con Pedidos visible y Clientes solo en otra vista, consultar Clientes desde Pedidos y cerrar la previsualización sin cambiar la vista. Navegar a la vista que contiene Clientes. Volver e incorporar Clientes a la primera vista. Mostrar la relación entre ambas tablas y retirar esa relación del indicador sin duplicar la tabla en el modelo.

### ACL-012 · Exploración interactiva de dependencias

Opción C aprobada en la revisión transversal. Amplía ACL-011.

- **RF-055b**. Desde una tabla seleccionada, permitir elegir profundidad, dirección ascendente, descendente o ambas, tipos de relación y esquemas. Previsualizar el resultado antes de expandir progresivamente las ramas. Permitir contraerlas sin perder la distribución personalizada.
- **CA-055c**. Con un ciclo A → B → C → A, comparar la previsualización a uno y dos niveles en cada dirección. Ampliar a tres niveles y comprobar que el recorrido termina sin duplicar A. Cancelar la previsualización y verificar que la vista sigue intacta.

### ACL-013 · Guardado de exploraciones

Opción C aprobada en la revisión transversal. Amplía ACL-012.

- **RF-055c**. Guardar la exploración como vista estática de la revisión capturada o como vista dinámica vinculada al modelo actual. Conservar en ambas la tabla de origen, profundidad, dirección, filtros, distribución y personalizaciones. La estática conserva la estructura capturada. En la dinámica, previsualizar las diferencias antes de incorporar cambios estructurales.
- **CA-055e**. Guardar la misma exploración en ambas modalidades. Proponer una nueva tabla relacionada dentro del filtro y otra fuera de él. Comprobar que la vista dinámica anticipa solo la incorporación de la primera y que la estática conserva la composición original tras aceptar el cambio.
- Renombrar y borrar vistas guardadas: [RF-061c](../014-ingenieria-inversa/spec.md) (aprobado por el promotor el 22-12-2026).

### Columnas compartidas por TablePartial

Aprobado por el promotor el 22-12-2026. Complementa la matriz de edición de D-006-2 (RF-116 de 010).

- **RF-055f**. Antes de aplicar una edición gráfica que cambie también otras tablas porque la definición está en un `TablePartial` compartido (`~nombre`), avisar de qué otras tablas se verán afectadas y pedir confirmación. Vale para renombrar, retipar y borrar una columna, para cambiar su nulabilidad o su nota y para borrar una relación declarada en el parcial. La comprobación se hace en Go y ningún camino aplica la propuesta sin confirmación. Cancelar no cambia la fuente. Rechazar, con explicación, el borrado de la última columna de un `TablePartial`.
- **CA-055f · EV-055f**. Con `TablePartial t` usado en las tablas `a` y `b`, renombrar, retipar o borrar una columna de `t` desde `a`: antes de aplicar se nombra `b` y se pide confirmación. Cancelar deja la fuente byte a byte igual; confirmar cambia el parcial. Aplicar sin confirmación se rechaza sin cambios. Si `b` define su propia columna con ese nombre, no se avisa de `b`. Borrar la única columna de `t` se rechaza.

### Borrados que arrastran otros elementos

Aprobado por el promotor el 22-12-2026. Complementa la matriz de edición de D-006-2 (RF-116 de 010).

- **RF-055g**. Al borrar una columna, borrar también, enteros, los índices que la nombran. Al borrar una tabla, quitar sus entradas de los `TableGroup`, que se conservan aunque queden vacíos. Todo ello se muestra en las diferencias antes de aplicar. Rechazar, con explicación, el borrado de la única columna de una tabla.
- **CA-055g · EV-055g**. Borrar una columna de un índice compuesto y una tabla incluida en un grupo: las diferencias muestran el índice o la entrada que desaparece y, al aceptar, la fuente compila. Borrar la única columna de una tabla se rechaza con su motivo y la fuente no cambia.

### Edición de columnas desde la interfaz

Aprobado por el promotor el 22-12-2026. Lleva a pantalla operaciones que la matriz de D-006-2 ya admite; no cambia la matriz.

- **RF-055h**. Permitir seleccionar una columna en el lienzo y en la vista estructurada (RF-105 de 005), con ratón y solo con teclado, y renombrarla, cambiar su tipo, cambiar su nulabilidad y borrarla desde el inspector. Los cambios usan la misma propuesta, las mismas diferencias, el aviso de RF-055f, el deshacer conjunto y los mismos motivos de deshabilitado que las tablas. Seleccionar una columna no permite moverla, fijarla, alinearla ni darle un estilo propio.
- **CA-055h · EV-055h**. Solo con teclado, llegar a una columna en la vista estructurada, renombrarla, cambiar su tipo y su nulabilidad y borrarla tras revisar las diferencias: la fuente solo cambia donde corresponde y «Deshacer» recupera la anterior. Con ratón, pulsar una tabla la selecciona y, con ella seleccionada, pulsar la fila de una columna selecciona la columna. En un documento de solo lectura todas las operaciones aparecen deshabilitadas con su motivo.

### Expresiones que usan una columna renombrada

Aprobado por el promotor el 22-12-2026. Complementa la matriz de edición de D-006-2 (RF-116 de 010).

- **RF-055i**. Antes de aplicar el renombrado de una columna cuyo nombre aparece en expresiones entre acentos graves (`check`, `default`, bloque `checks` e `indexes`), mostrar esas expresiones, indicando la tabla o el `TablePartial` donde están, y pedir confirmación. No reescribirlas: la persona las corrige en el código. Se revisan las expresiones de las tablas que reciben la columna, las de los `TablePartial` que usan y, en otras tablas, las menciones calificadas con su nombre o alias. No cuentan las cadenas ni los comentarios SQL, los nombres que solo contienen el de la columna, las llamadas a funciones, los tipos de una conversión ni las columnas de otras tablas. La comprobación se hace en Go y ningún camino aplica la propuesta sin confirmación. Cancelar no cambia la fuente.
- **CA-055i · EV-055i**. Renombrar `edad` en una tabla con ``check: `edad > 0` `` muestra la expresión y pide confirmación. Cancelar o aplicar sin confirmar deja la fuente byte a byte igual. Confirmar renombra la definición y sus menciones en `Ref` e `indexes`, y deja la expresión con `edad`. Una expresión con `'edad'` o `edad_min` no provoca el aviso.

### Renombrado de tablas con datos de ejemplo

Aprobado por el promotor el 23-12-2026. Concreta RF-049 de 010 para los bloques `records`.

- **RF-055j**. Al renombrar una tabla, actualizar también su nombre en la cabecera de los bloques `records tabla(columnas)` escritos fuera de ella, calificados o no por el esquema y con o sin comillas. No cambiar los datos, las columnas ni las cabeceras escritas con el alias. Los bloques `records` escritos dentro de la tabla no la nombran y no cambian. El renombrado de columnas usadas en `records` lo cubre RF-055k.
- **CA-055j · EV-055j**. Renombrar `usuarios` con un bloque `records usuarios(id, nombre)` actualiza la cabecera y deja iguales las filas, aunque contengan `usuarios`. Un bloque `records` de una tabla homónima de otro esquema no cambia. Un nombre ya usado se rechaza y la fuente queda byte a byte igual; después, renombrar a un nombre libre funciona.
- **RF-055k**. Al renombrar una columna, actualizar también su nombre en la lista de columnas de los bloques `records` que la nombran: fuera de la tabla (por nombre, esquema o alias) y dentro de ella, con o sin comillas, y en todas las tablas que la reciben si está en un `TablePartial`. No cambiar las filas ni las listas de otras tablas.
- **CA-055k · EV-055k**. Renombrar `usuarios.nombre` con `records usuarios(id, nombre)` cambia la cabecera y la definición, muestra las diferencias antes de aplicar y deja iguales las filas, aunque contengan `nombre`. Una columna homónima de otra tabla y su bloque `records` no cambian. El resultado vuelve a analizarse sin errores. Un nombre ya usado se rechaza sin cambios.
- **RF-055l**. Rechazar, con un mensaje que nombre los bloques `records` e indique editar el código, el borrado gráfico que dejaría filas sin tabla o sin columna: el de una tabla nombrada por un `records` escrito fuera de ella, el de una columna que figura en la lista de un `records` y el de una columna de una tabla con filas en un `records` sin lista de columnas. No borrar ni recortar filas. Borrar una tabla elimina los `records` escritos dentro de ella junto con su bloque, visibles en las diferencias antes de aplicar.
- **CA-055l · EV-055l**. Borrar `usuarios` o `usuarios.nombre` con `records usuarios(id, nombre)` se rechaza con ese mensaje y la fuente queda byte a byte igual. Borrar una columna que ningún `records` nombra funciona. Tras quitar el bloque `records` en el código, el borrado funciona.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 006 |
|---|---|
| VAL-003 | Topes de tamaño de fuente, número de tablas y columnas en el analizador. |
| TST-002 y TST-003 | Prueba primero en el analizador DBML y mutation testing en su cierre. |
| DS-002 | Trazos de relación y tonos de categoría desde tokens con 3:1. Los tres tipos de relación se distinguen también sin color, por el trazo. |

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- Arista de verificación (A-8): los criterios de reapertura usan la persistencia de 002. 006 entrega su matriz de capacidades de edición gráfica para [010](../010-edicion-bidireccional/spec.md).

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-001 | HU-006 | Cardinalidad ER | Comprobar ambos extremos de una relación uno a muchos tras reabrir. |
| PAR-033 | HU-006 | Grupos de tablas | Dibujar los grupos de tablas (TableGroup) de la fuente y conservarlos al reabrir. |
| PAR-034 | HU-006 | Enumeraciones | Dibujar las enumeraciones (Enum) con sus valores y su uso en columnas. |
| PAR-035 | HU-006 | Notas adhesivas | Dibujar las notas de la fuente DBML como notas en el lienzo y conservarlas al reabrir. |

## Diseño de interacción

Consultar [UX-006 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
