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

### Aspecto de las tablas DBML

Aprobado por el promotor el 27-12-2026 (estilo B de la maqueta). Solo DBML en esta fase; los demás lenguajes conservan su aspecto.

- **RF-054b**. Dibujar cada tabla como una tarjeta: cabecera tintada con borde superior de color y nombre centrado en seminegrita, y una fila por campo con un icono de color según la familia de su tipo, el nombre (el de la clave primaria en seminegrita), las marcas de clave primaria, clave foránea, único e índice y, a la derecha, el tipo en tono suave seguido de «?» si admite nulos. Las columnas de un índice compuesto llevan la marca de índice. Los iconos no son la única señal: cada fila tiene un nombre accesible con nombre, tipo, familia, nulabilidad y marcas, que también se ve al pasar el puntero.
- **CA-054b · EV-054b**. En una tabla con clave primaria, foránea, columna única, índice compuesto, columna nullable y enumeración, comprobar iconos, marcas, «?» y nombre accesible de cada fila, en claro y oscuro.
- **RF-054c**. Clasificar el tipo en una de estas familias: número, texto, fecha y hora, sí o no, enumeración, JSON, binario, identificador (uuid) y otro, con los tipos de PostgreSQL, SQL Server, MySQL, MariaDB, SQLite y Oracle. Una enumeración declarada en el documento cuenta como enumeración. La clasificación se hace en Go.
- **CA-054c · EV-054c**. Una tabla de casos por motor da la familia esperada; `tinyint(1)` y `bit` son sí o no, `bit varying` es binario, `uniqueidentifier` es identificador y un tipo desconocido es «otro».
- **RF-054d**. Niveles de RF-054 con la tarjeta. Esquemático: cabecera y relaciones. Relaciones: filas de clave primaria y foránea, sin tipo. Compacto: todas las filas, sin tipo. Completo: tipo, «?», y marcas de clave primaria, foránea, único e índice. Detallado: además, valor predeterminado, autoincremento y comentario de cada campo, una línea por índice y la nota de la tabla; la tarjeta crece hacia abajo lo necesario.
- **CA-054d · EV-054d**. Cambiar el nivel de una tabla por los cinco valores y comprobar qué muestra cada uno.
- **RF-054e**. Color de una tabla, por este orden: ajuste manual o regla (RF-044), color de la fuente (`headercolor`), color del `TableGroup` y color del área deducida. Un área es el prefijo del nombre antes del primer «_», o el esquema si el modelo tiene varios, cuando lo comparten al menos dos tablas; las demás tablas van a «Otras», en neutro. El área solo colorea la cabecera: no dibuja zonas, no se escribe en la fuente y no cambia nada guardado. Añadir una tabla al final de la fuente no cambia el color de ninguna otra. Un color de la fuente sin contraste se adapta en cada tema para que el texto de ese color cumpla AA. Los `TableGroup` se dibujan como zona con fondo suave, borde y nombre de su color; uno sin color recibe uno de la paleta. La deducción se calcula en Go en un único sitio y la usan pantalla, exportación y Estructura.
- **CA-054e · EV-054e**. Con tablas `venta_a`, `venta_b`, `suelta`, un `TableGroup` con color y otra tabla con `headercolor`, comprobar el color de cada una; añadir una tabla de un prefijo nuevo al final y ver que las anteriores no cambian; un `headercolor` blanco se lee en claro y uno negro en oscuro.
- **RF-054f**. La tarjeta usa la misma geometría que la escena de Go: cabecera de 32 unidades, 24 por fila y 240 de ancho. Un nombre o un tipo largos se abrevian con puntos suspensivos. Las posiciones guardadas a mano no cambian. La panorámica de modelos grandes pinta la franja de color de cada tabla.
- **CA-054f · EV-054f**. Con nombres y tipos largos no hay texto cortado por la mitad ni filas fuera de la tarjeta. Con 1.000 tablas la vista sigue fluida.
- **RF-054g** (promotor, 27-12-2026). Una enumeración es una tarjeta como la de una tabla: cabecera tintada con borde superior de color, icono de lista y nombre, y una fila por valor, en pantalla y exportada. En el nivel esquemático solo la cabecera. Los valores no se seleccionan desde la fila. **Sin aprobar:** su color es el de la familia «enumeración» (categoría 6) y un ajuste manual o una regla mandan sobre él.
- **CA-054g · EV-054g**. Una enumeración de tres valores muestra cabecera de color, icono y tres filas, en claro y oscuro y en la exportación.
- **RF-054h** (DS-002). Las líneas de relación y sus etiquetas usan el token de relación y los colores de texto y lienzo del tema: la línea cumple 3:1 sobre el lienzo y la etiqueta 4,5:1 sobre su fondo, en claro y oscuro. Las líneas pasan por delante de las zonas de grupo y por detrás de las tablas.
- **CA-054h · EV-054h**. Medir sobre los colores calculados del lienzo el contraste de la línea y de la etiqueta en ambos temas.

Detalles **sin aprobar**: la marca de índice se ve desde el nivel completo; un índice único compuesto marca «índice» y no «único»; con varios esquemas todas las áreas son esquemas; una tabla de un `TableGroup` usa su color y no el del área; los colores de la paleta se reparten por el nombre, sin repetir mientras queden libres, en el orden en que cada grupo o área aparece en la fuente; el ancho de la tabla no crece con su contenido; la zona de un grupo toma el color de la fuente o de la paleta y no el de las reglas de RF-044.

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
