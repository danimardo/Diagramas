# Especificación de HU-015 · Comparación y migraciones

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-010 · OUT-011 · Dependencias 014

## Escenarios de usuario y verificación

### HU-015 · Prioridad P1 propuesta

Como administrador de bases de datos, quiero revisar el SQL de migración antes de decidir cómo aplicarlo fuera de la aplicación.

**Comprobación independiente**. **CA-BASE-015**. Contrastar dos esquemas, revisar las diferencias y producir SQL sin ejecutarlo.

### Casos límite y recuperación

Comparar esquemas con una eliminación y una conversión ambigua. Inspeccionar el riesgo, cancelar y volver a generar el informe. Comprobar que ninguna conexión recibe SQL de migración.

## Requisitos y aceptación

### DEC-081 · Tres versiones

- **RF-060**. Comparar importación original, modelo local y catálogo actual. Resolver por conflicto o selección múltiple con valor local, remoto, manual o pendiente. Permitir cambios compatibles independientes.
- **CA-060 · EV-060**. Para VARCHAR de 100, 200 y 150, mostrar las tres longitudes. Dejar pendiente no borra el valor local ni modifica la base.

### Migración desde tres versiones

Aprobado por el promotor el 25-12-2026. Completa RF-060.

- **RF-060a**. Permitir preparar la migración de una comparación a tres versiones. La migración lleva la base de datos actual al estado resuelto: un cambio o conflicto resuelto con el valor de la base de datos solo exige actualizar el modelo; uno local o resuelto como «local» o «manual» genera la operación; uno pendiente queda fuera. Antes de preparar se muestra un resumen con esa consecuencia para cada cambio. Lo que el DBML no expresa no produce operaciones (RF-062h) y las destructivas siguen excluidas por defecto (RF-064).
- **CA-060a · EV-060a**. Con un cambio local, uno remoto, un conflicto resuelto como local, otro como manual y otro pendiente, la migración contiene solo las operaciones del local, del resuelto como local y del manual, y el resumen lo anticipa.

### Actualizar el modelo

Aprobado por el promotor el 26-12-2026. Completa RF-060a.

- **RF-060b**. En la comparación a tres versiones, «Actualizar el modelo» lleva al DBML lo resuelto con el valor de la base de datos. Antes muestra cada diferencia (antes y después) y solo escribe tras confirmarlo. La actualización se puede deshacer, conserva comentarios y formato, y respeta los permisos, el solo lectura, el modo restringido y el conflicto externo. Lo que no se pueda escribir con seguridad queda en una lista visible para hacerlo a mano, con su motivo; ante la duda, va a la lista. La base de datos no se modifica.

**Limitación aprobada** (promotor, 26-12-2026). Las acciones `ON DELETE` y `ON UPDATE` de las claves foráneas no se leen del DBML y reaparecen como diferencia al volver a comparar, también después de «Actualizar el modelo». El alcance actual de «Actualizar el modelo» queda aprobado.
- **CA-060b · EV-060b**. Con un cambio remoto de tipo y una columna nueva en la base, ver ambas diferencias antes de aplicar. Cancelar y comprobar que el DBML no cambia. Confirmar: el DBML recoge los dos cambios y conserva sus comentarios. Deshacer lo devuelve a su texto anterior. Una clave primaria cambiada en la base figura en la lista manual y no se escribe.

### Gráfico en paralelo

Aprobado por el promotor el 25-12-2026. Precisa RF-062a.

- **RF-062i**. Mostrar la comparación en un gráfico en paralelo con los dos lados, escala y desplazamiento sincronizados, una marca por diferencia con símbolo, texto y color (nunca solo color), el mismo filtro por tipo de cambio que la lista y manejo completo con teclado, en es, en, pt y fr.
- **CA-062u · EV-062u**. Con una tabla añadida, una columna modificada y una relación eliminada, cotejar las tres en la lista y en el gráfico; filtrar por modificaciones, llegar hasta la columna y cambiar la escala: los dos lados la conservan.

### Comparaciones guardadas

Aprobado por el promotor el 25-12-2026. Precisa RF-062.

- **RF-062j**. Permitir guardar una comparación en el proyecto con un nombre. La guardada conserva sus diferencias y la estructura comparada de los dos lados, sin credenciales, y se reabre sin las fuentes, solo para consultarla.
- **CA-062v · EV-062v**. Guardar una comparación, quitar una de sus fuentes y reabrirla: se ven la misma lista y el mismo gráfico, y no se puede preparar una migración desde ella.

### DEC-083 · Comparación

- **RF-062**. Comparar diagramas, conexiones y revisiones entre sí, SQL frente a base y motores diferentes mediante modelo común. Mostrar tipos equivalentes, divergencias semánticas y objetos sin correspondencia.
- **CA-062 · EV-062**. Comparar SQL Server y PostgreSQL. Una equivalencia incierta queda visible sin declararla segura.

### DEC-084 · Migración

- **RF-063**. Elegir motor y versión de destino, configurar equivalencias y advertir posibles pérdidas de precisión. Generar solo estructura y definiciones compatibles. Separar propuestas manuales y mostrar informe antes de exportar.
- **CA-063 · EV-063**. Una función incompatible se señala fuera del SQL listo para revisión. Ninguna operación ejecuta SQL de migración ni mueve registros.

### DEC-085 · Riesgo

- **RF-064**. Clasificar operaciones en bajo, medio, alto, crítico o indeterminado. Excluir las destructivas por defecto. Exigir autorización selectiva y registrar incluidas, excluidas y pendientes.
- **CA-064 · EV-064**. Ante DROP TABLE y reducción de VARCHAR, advertir respectivamente de riesgo crítico y alto. No garantizar seguridad con metadatos incompletos.

### DEC-086 · Reversión SQL

- **RF-065**. Entregar migración, reversión de operaciones compatibles, informe de reversibilidad y riesgos y recomendaciones de copia. Distinguir reversibilidad estructural, condicionada, dependiente de copia e indeterminada.
- **CA-065 · EV-065**. Para una tabla eliminada, advertir que recrear la estructura no restaura filas. No ejecutar ninguno de los scripts.

### A-21 · Migración y conjunto generado

- **RF-127**. Una **migración** es una configuración guardada en el proyecto: origen y destino de la comparación, motor y versión de destino, operaciones seleccionadas, correspondencias aplicadas, estrategia transaccional, última simulación (RF-063i) e identificador del último conjunto generado. Cada generación produce un **conjunto** con identificador propio, fecha en UTC y revisión de origen, escritos en la cabecera de cada archivo y en un manifiesto del conjunto. El conjunto se prepara completo en una ubicación temporal y sustituye entero al conjunto anterior de esa migración. Si la sustitución se interrumpe, se aplica la recuperación de RF-090; no se promete atomicidad entre archivos.
- **CA-127 · EV-127**. Generar dos veces la misma migración en modalidad múltiple. Todos los archivos del segundo conjunto llevan su identificador y ninguno del primero queda en el destino. Interrumpir la sustitución a mitad: al reabrir se ofrece completar o revertir según RF-090 y nunca quedan mezcladas dos generaciones sin aviso.
- **RF-127a**. Una simulación desactualizada puede descartarse con la acción «Descartar simulación», que queda registrada en el informe. Tras descartarla, se aplica RF-063m como si no se hubiera simulado.
- **CA-127a · EV-127a**. Con una simulación desactualizada de una migración de riesgo bajo, la generación está bloqueada (RF-063j). Descartarla: la generación se permite y el informe registra el descarte.

### A-20 · Instantánea del destino

- **RF-128**. Mostrar en la previsualización, el informe y la cabecera de cada archivo la fecha de la instantánea del catálogo de destino usada. Si 014 detecta después cambios en ese catálogo, la migración se marca como basada en una instantánea anterior y su simulación pierde vigencia según RF-063l.
- **CA-128 · EV-128**. Generar una migración, añadir una columna en el destino y dejar que 014 la detecte. La migración muestra el aviso, la fecha de la instantánea y la simulación queda desactualizada.


### ACL-014 · Comparación de vistas guardadas

Opción C aprobada en la revisión transversal. Amplía RF-062 y [ACL-013](../006-dbml/spec.md).

- **RF-062a**. Comparar dos vistas guardadas del mismo modelo mediante una lista textual y una representación gráfica superpuesta o en paralelo. Identificar altas, modificaciones y bajas estructurales según RF-062b, sincronizar el zoom en paralelo, filtrar por tipo de cambio, navegar entre diferencias y exportar el informe comparativo.
- **CA-062a**. Comparar dos revisiones con una tabla añadida, una columna modificada y una relación eliminada. Cotejar las tres diferencias en la lista y en ambos modos gráficos. Filtrar por modificaciones y navegar hasta la columna. Al cambiar el zoom en paralelo, comprobar que ambas vistas conservan la misma escala.
- **CA-062b**. Comparar dos vistas de una misma revisión con filtros distintos. Una tabla ausente por filtrado no constituye una baja estructural. Si la cobertura disponible impide confirmar la causa, indicar la incertidumbre sin deducir una eliminación.

### ACL-015 · Alcance de las diferencias entre vistas guardadas

Opción A aprobada en la revisión transversal. Delimita ACL-014.

- **RF-062b**. Comparar exclusivamente la estructura de tablas, columnas, claves, índices y relaciones. Excluir cambios de documentación, comentarios, metadatos descriptivos, posiciones, colores, agrupaciones, tamaños y visibilidad. Aplicar el mismo alcance a la lista, los gráficos, los filtros, los recuentos y el informe exportado.
- **CA-062e**. Comparar dos vistas que solo difieren en comentarios, documentación, metadatos descriptivos y presentación. Comprobar que se indican cero diferencias estructurales. Añadir un índice y cambiar una clave en la segunda revisión. Verificar que se identifican ambos cambios sin incorporar diferencias de presentación o documentación.

### Alcance frente a un modelo DBML

Aprobado por el promotor el 24-12-2026. Precisa RF-062b cuando un origen es un modelo DBML, que no lo expresa todo.

- **RF-062h**. Cuando un origen sea un modelo DBML, comparar de índices, restricciones únicas, nulos y valores predeterminados solo lo escrito en él. Lo no escrito no será una diferencia ni producirá operaciones, y las vistas, rutinas, disparadores, secuencias y acciones de claves foráneas no se compararán. La comparación y el informe de la migración indicarán qué no se compara.
- **CA-062t**. Comparar un DBML sin índices, nulos ni predeterminados escritos con un catálogo que los tiene: cero diferencias y cero operaciones. Escribir en el modelo un índice, `not null` o un predeterminado distinto: se identifica cada cambio. Escribir un predeterminado equivalente al del catálogo (`'x'` frente a `'x'::text`): no hay diferencia.

### ACL-016 · Identificación de renombrados

Opción C aprobada en la revisión transversal. Complementa RF-060, RF-062 y RF-064.

- **RF-062c**. Para reconocer tablas y columnas entre revisiones, priorizar identificadores persistentes que sean comparables entre ambos orígenes. Si faltan o no son comparables, proponer correspondencias por similitud estructural y mostrar el grado de confianza. Ante ambigüedad, pedir confirmación y permitir dejar la correspondencia pendiente según RF-060.
- **CA-062f**. Cambiar el nombre de una tabla y una columna conservando sus identificadores. Mostrar los dos renombrados sin registrar bajas y altas para los mismos objetos. Repetir con identificadores locales iguales de orígenes independientes y comprobar que la coincidencia numérica por sí sola no acredita identidad.
- **CA-062g**. Sin identificadores comparables, presentar dos columnas candidatas de estructura similar con su grado de confianza. Dejar la correspondencia pendiente y comprobar que no se genera una eliminación automática. Confirmar una candidata y verificar que se registra el renombrado correcto. Mantener las salvaguardas de RF-064 para cualquier operación destructiva.

### ACL-017 · Correspondencias manuales reutilizables

Opción C aprobada en la revisión transversal. Complementa RF-062c.

- **RF-062d**. Permitir vincular tablas o columnas equivalentes mediante una lista o gráficamente entre las dos versiones. Guardar las correspondencias confirmadas para futuras comparaciones. Permitir revisarlas, modificarlas y eliminarlas. Si la identidad de algún extremo resulta ambigua, solicitar confirmación según RF-062c antes de reutilizar la asociación.
- **CA-062h**. Confirmar una correspondencia mediante la lista, cerrar y repetir la comparación. Verificar que se recupera el vínculo. Corregirlo gráficamente, confirmar y comprobar que la lista refleja el cambio. Eliminarlo y repetir la comparación. El vínculo anterior ya no consta como confirmado y ambos modelos conservan sus objetos.
- **CA-062i**. Sustituir en el destino una tabla por otra del mismo nombre con identidad diferente. Comprobar que la asociación guardada no se aplica por nombre y que puede revisarse antes de generar SQL.

### ACL-018 · Alcance e intercambio de correspondencias

Opción C aprobada en la revisión transversal. Amplía RF-062d.

- **RF-062e**. Permitir guardar conjuntos de correspondencias en el proyecto o en una biblioteca local reutilizable entre proyectos. Permitir exportarlos e importarlos sin credenciales ni información sensible de conexión. Cada conjunto tiene un identificador propio. Cada extremo se identifica por su nombre calificado y una huella estructural (tipos de columnas y claves). Al importarlo en otro equipo, un extremo cuyo nombre coincide pero su huella no queda pendiente de confirmación según RF-062c (A-22). Antes de aplicar un conjunto, mostrar los conflictos con los vínculos existentes y permitir revisarlos y cancelar sin alterar los originales.
- **CA-129 · RF-062e**. Exportar un conjunto e importarlo en otro equipo sin las conexiones originales. Los extremos con nombre y huella iguales se reconocen. Uno con el mismo nombre y otra estructura queda pendiente y no se aplica.
- **CA-062k**. Vincular A con B en el proyecto y proponer A con C desde la biblioteca o un archivo importado. Mostrar las dos alternativas antes de aplicar cambios. Cancelar y comprobar que se conserva A con B. Repetir y elegir expresamente A con C. Comprobar el resultado en la comparación y aplicar RF-062c si algún extremo es ambiguo.

### ACL-019 · Reutilización de conjuntos de la biblioteca

Opción C aprobada en la revisión transversal. Amplía RF-062e.

- **RF-062f**. Al incorporar un conjunto de la biblioteca, elegir entre una copia independiente y un vínculo. En modo vinculado, avisar de los cambios disponibles, mostrar las diferencias y permitir aceptar cambios seleccionados tras revisar los conflictos. Conservar en el proyecto la última combinación aceptada para trabajar sin acceso a la biblioteca.
- **CA-062n**. Incorporar el mismo conjunto como copia en un proyecto y como vínculo en otro. Cambiar dos correspondencias independientes en la biblioteca. Solo el proyecto vinculado debe avisar. Revisar y cancelar sin alterar ninguno de los proyectos. Repetir y aceptar un solo cambio. Verificar que la copia sigue intacta y que la comparación del proyecto vinculado usa el cambio aceptado y el valor anterior del otro.

### ACL-020 · Excepciones locales en conjuntos vinculados

Opción C aprobada en la revisión transversal. Amplía RF-062f.

- **RF-062g**. Permitir modificar una correspondencia para el proyecto actual sin romper el vínculo del conjunto. Mantener la excepción en el proyecto hasta que el usuario decida cambiarla o publicarla en la biblioteca local. Si la biblioteca y el proyecto modifican de forma incompatible la misma correspondencia, mostrar el conflicto antes de actualizar o publicar. Conservar ambos valores mientras el conflicto esté pendiente.
- **CA-062p**. Vincular dos proyectos a un conjunto que relaciona A con B. En el primero, cambiar el destino a C. Comprobar que la biblioteca y el segundo proyecto conservan B. Publicar expresamente la modificación y comprobar que el segundo proyecto recibe el aviso de RF-062f y conserva B hasta aceptar C.
- **CA-062q**. Partir de A con B, cambiar el destino a C en el proyecto y a D en la biblioteca. Revisar la actualización y cancelar. Repetir al intentar publicar. En ambos casos, mostrar el conflicto, conservar C en el proyecto y D en la biblioteca y mantener el vínculo. Verificar que se puede aceptar otra modificación independiente.

### ACL-021 · Organización de scripts SQL de migración

Opción C aprobada en la revisión transversal. Amplía RF-063 a RF-065.

- **RF-063a**. Permitir generar desde el escritorio un único archivo SQL de migración o varios archivos agrupados por tipo de objeto o de operación. Ordenar automáticamente las operaciones según sus dependencias e indicar el orden entre archivos. Separar las operaciones destructivas autorizadas en bloques identificados dentro del archivo único o en archivos diferenciados en la modalidad múltiple, respetando las dependencias.
- **RF-065a**. En ambas modalidades, generar scripts de reversión para las operaciones compatibles, respetando las dependencias de la reversión. Incluir en el informe los riesgos, las operaciones excluidas o pendientes y los límites de la recuperación según RF-064 y RF-065. La aplicación no ejecuta los scripts.
- **CA-063a**. Generar en las tres agrupaciones una migración que crea dos tablas, añade una clave foránea entre ellas y elimina otra tabla independiente. Verificar que ambas tablas preceden a la clave y que la eliminación queda fuera del SQL por defecto. Autorizar solo esa eliminación y comprobar su separación, su presencia en el informe y la equivalencia de las operaciones entre modalidades.
- **CA-065a**. Para el caso anterior, cotejar que la reversión retira la clave antes de eliminar las tablas creadas y que el informe distingue recrear la tabla eliminada de recuperar sus filas. Comprobar que ninguna conexión recibe SQL de migración o reversión.

### ACL-022 · Transacciones en los scripts generados

Opción C aprobada en la revisión transversal. Amplía ACL-021.

- **RF-063b**. Permitir elegir una transacción global, transacciones por bloques o generación sin instrucciones de transacción. En la modalidad de varios archivos no existe transacción global: cada archivo define sus propios bloques (A-21). Adaptar el SQL al motor y a la versión de destino. Antes de exportar, señalar las operaciones que impiden aplicar la modalidad elegida, las que no admiten reversión transaccional y aquellas cuya compatibilidad se desconoce.
- **RF-065b**. Distinguir en el informe la cobertura de la transacción, la posibilidad de revertir la estructura mediante otro script y la necesidad de una copia para recuperar datos. No presentar una operación de compatibilidad desconocida como reversible.
- **CA-063b**. Para cada motor inicial, elegir una versión y operaciones con compatibilidad documentada. Comparar el SQL generado en las tres modalidades. Comprobar los límites de la transacción global y de cada bloque, la ausencia de instrucciones de transacción en la tercera modalidad y el orden de dependencias en todas ellas.
- **CA-065b**. Solicitar una transacción global para un conjunto con una operación incompatible y otra de compatibilidad desconocida. Identificar ambas en la revisión previa y explicar por separado el riesgo de cada una. Comprobar que el informe no promete reversión total y que la aplicación no ejecuta los scripts.

### ACL-023 · Resolución de incompatibilidades transaccionales

Opción C aprobada en la revisión transversal. Complementa ACL-021 y ACL-022.

- **RF-063c**. Cuando una operación impida usar la transacción global solicitada, explicar el motivo y permitir excluirla, separarla en un bloque independiente compatible con el destino o cambiar la estrategia transaccional. Antes de generar los scripts, previsualizar el orden resultante, las dependencias afectadas, las exclusiones y la cobertura real de cada transacción. Aplicar solo la alternativa que confirme el usuario.
- **CA-063c**. Partir de una operación incompatible con la transacción global, otra que depende de ella y una tercera independiente. Al excluir la primera, señalar la dependencia pendiente sin presentar la segunda como lista para ejecutar. Al separar la primera, mostrar los límites transaccionales y conservar el orden necesario. Al cambiar de estrategia, actualizar la previsualización y el informe de riesgos. Respetar RF-064 en las tres alternativas.
- **CA-063d**. Cancelar desde la previsualización y comprobar que se mantiene la estrategia inicial y no se crean ni sustituyen archivos. Repetir y confirmar una alternativa válida. Cotejar el SQL y el informe con la última previsualización sin ejecutar las sentencias.

### ACL-024 · Estrategia transaccional inicial

Opción C aprobada en la revisión transversal. Complementa ACL-022 y ACL-023.

- **RF-063d**. Al preparar una migración, recomendar automáticamente una estrategia transaccional según el motor, la versión de destino y las operaciones seleccionadas. Explicar qué características del destino y de las operaciones justifican la propuesta. Permitir modificarla antes de generar los scripts. Si cambian las condiciones, actualizar la recomendación sin sustituir una elección explícita del usuario.
- **CA-063e**. Preparar una migración con operaciones compatibles y revisar la recomendación y sus motivos. Elegir expresamente una transacción global y añadir una operación incompatible. Comprobar que la explicación identifica la operación, que la elección sigue visible y que se ofrecen las alternativas de RF-063c antes de generar archivos.
- **CA-063f**. Cambiar la versión de destino a una con compatibilidad desconocida para una operación. Comprobar que la recomendación expone la incertidumbre según RF-065b. Elegir otra estrategia válida y verificar que la previsualización y el SQL generado reflejan la elección confirmada.

### ACL-025 · Operaciones de compatibilidad desconocida

Opción C aprobada en la revisión transversal. Precisa la excepción a RF-063 para operaciones cuya compatibilidad con el destino no se ha podido determinar.

- **RF-063e**. Excluir por defecto esas operaciones del SQL principal y reunirlas en un archivo separado de revisión manual, incluso si se eligió un único script de migración. Permitir incorporar al SQL principal solo las que el usuario confirme expresamente. Registrar en el informe de riesgos la incertidumbre y la decisión por operación. La confirmación no acredita compatibilidad ni sustituye la autorización de operaciones destructivas de RF-064. Mantener fuera del SQL principal las operaciones de incompatibilidad conocida.
- **CA-063g**. Seleccionar una operación compatible, dos de compatibilidad desconocida y una incompatible. Sin confirmación, comprobar que el SQL principal contiene solo la compatible y el archivo de revisión recoge las dos inciertas. Confirmar una de estas y comprobar que la previsualización, el SQL y el informe reflejan la selección y mantienen visible la incertidumbre. La incompatible sigue fuera del SQL principal.
- **CA-063h**. Si una operación incierta es también destructiva, comprobar que aceptar la incertidumbre por sí solo no permite incluirla. Revisar las dependencias afectadas y la cobertura transaccional antes de generar los archivos, sin ejecutar el SQL.

### ACL-026 · Dependencias de operaciones excluidas

Opción C aprobada en la revisión transversal. Complementa ACL-021, ACL-023 y ACL-025.

- **RF-063f**. Al excluir una operación, mostrar el árbol de dependencias directas e indirectas afectadas. Identificar qué requisito falta en cada rama y ofrecer alternativas, como reconsiderar la exclusión si el destino lo permite o dejar la rama pendiente. Permitir generar el SQL de las operaciones independientes y de las que tengan sus requisitos resueltos. Separar las pendientes del SQL principal en un archivo de revisión manual e indicar el motivo de cada bloqueo.
- **CA-063i**. Excluir la creación de una tabla necesaria para crear una clave única de la que depende una clave foránea. Mostrar ambos niveles del árbol. Generar un índice independiente en otra tabla existente. Comprobar que solo el índice figura en el SQL principal y que las dos claves aparecen en el archivo de revisión con sus dependencias.
- **CA-063j**. Volver a incluir la creación de la tabla y recalcular la previsualización. Comprobar que la tabla precede a la clave única y esta a la foránea. Si una clave también requiere revisión por compatibilidad desconocida, mantenerla pendiente hasta la confirmación de RF-063e. Resolver una dependencia no concede autorizaciones de RF-064.

### ACL-027 · Dependencias circulares en migraciones

Opción C aprobada en la revisión transversal. Complementa ACL-021 y ACL-026.

- **RF-063g**. Detectar ciclos entre tablas relacionados con claves foráneas. Los ciclos entre vistas, funciones y triggers, y las operaciones cuyas dependencias se desconocen, se separan siempre para revisión manual según RF-063f (M-24). Mostrar gráficamente las tablas y relaciones que cierran cada ciclo y ofrecer un recorrido textual equivalente. Proponer una estrategia compatible con el motor y la versión de destino. Permitir revisar el orden y las restricciones resultantes antes de generar los scripts. Si no se identifica una solución segura, separar las operaciones afectadas para revisión manual y aplicar RF-063f a sus dependientes.
- **CA-063k**. Comparar dos tablas con claves foráneas recíprocas en un destino que permita añadirlas después de crear las tablas. Identificar ambas relaciones, previsualizar la creación de las dos tablas seguida de las claves y comprobar que el SQL generado conserva ambas restricciones sin duplicarlas.
- **CA-063l**. Usar un ciclo de tres tablas sin estrategia segura identificada, una operación dependiente y otra independiente. Verificar que la representación cierra el ciclo sin repetir indefinidamente las ramas. Comprobar que el archivo de revisión explica el bloqueo del ciclo y de la operación dependiente, y que solo la independiente pasa al SQL principal.

### ACL-028 · Simulación local de la migración

Opción C aprobada en la revisión transversal. Complementa ACL-014, ACL-015 y ACL-021 a ACL-027.

- **RF-063h**. Antes de generar los scripts, ofrecer la simulación según RF-063m. Al simular, aplicar en una copia local del modelo los cambios estructurales seleccionados para el SQL principal, en el orden previsto. Comparar visualmente el estado inicial con el resultado estimado. Detectar inconsistencias y advertir qué efectos son inciertos. Distinguir las operaciones excluidas o pendientes de las incluidas. No modificar el modelo original ni ejecutar SQL de migración en ninguna base de datos.
- **CA-063m**. Seleccionar una tabla nueva y un índice sobre ella. Comprobar que ambos aparecen en el resultado estimado. Excluir la tabla y actualizar la simulación. Señalar la dependencia sin resolver y comprobar que ninguno de los dos objetos aparece como creado. Cancelar y cotejar el modelo original con su estado anterior.
- **CA-063n**. Incluir expresamente una operación de compatibilidad desconocida según RF-063e. Mostrar la advertencia junto al cambio afectado sin presentarlo como resultado garantizado. Verificar que la simulación funciona sin conexión con el modelo disponible y que ninguna base de datos recibe SQL de migración.

### ACL-029 · Conservación de la última simulación

Opción A aprobada en la revisión transversal. Delimita ACL-028.

- **RF-063i**. Conservar únicamente el resultado de la última simulación completada. Al completar otra, sustituir el resultado anterior sin crear una colección de escenarios. Esta sustitución no modifica el historial del modelo original de [RF-010](../002-proyectos/spec.md).
- **CA-063o**. Simular la creación de una tabla y repetir incluyendo un índice. Comprobar que solo queda disponible la segunda simulación y que se mantienen los puntos de historial del modelo original. Cancelar un tercer intento antes de obtener un resultado y verificar que la segunda simulación sigue disponible.

### ACL-030 · Simulación desactualizada

Opción C aprobada en la revisión transversal. Complementa ACL-028 y ACL-029.

- **RF-063j**. Si se cumple algún criterio de invalidación de RF-063l, conservar el resultado visible con una advertencia de que está desactualizado. Permitir recalcularlo y bloquear la generación de los scripts correspondientes hasta completar una simulación sobre la revisión vigente.
- **CA-063p**. Simular la creación de un índice y renombrar en el modelo una columna utilizada por el índice. Comprobar que se conserva la simulación anterior con la advertencia y que intentar generar scripts no crea ni sobrescribe archivos. Cancelar el recálculo y repetir con un fallo. En ambos casos deben mantenerse la advertencia y el bloqueo.
- **CA-063q**. Recalcular correctamente con la revisión vigente. Comprobar que el nuevo resultado sustituye al anterior y desaparece la advertencia. Si la simulación vuelve a perder vigencia según RF-063l antes de generar los scripts, bloquear de nuevo la generación. Si se mantiene vigente, aplicar las comprobaciones de dependencias, compatibilidad y riesgo antes de generar.

### ACL-031 · Última simulación portable

Opción C aprobada en la revisión transversal. Complementa ACL-029 y ACL-030.

- **RF-063k**. Guardar en el proyecto únicamente la última simulación completada con la información necesaria para contrastar la estructura y la configuración de migración utilizadas. Al abrir el proyecto, comprobar su vigencia según RF-063l, incluso en otro equipo sin acceso al historial local ni a la conexión original. Excluir credenciales y datos sensibles de conexión. Respetar [RF-058](../014-ingenieria-inversa/spec.md) al conservar definiciones SQL.
- **CA-063r**. Guardar una simulación vigente, cerrar y abrir el proyecto en otro equipo sin red. Comprobar que se puede consultar el resultado y que coincide con la revisión guardada. Modificar la estructura del modelo, guardar sin recalcular y volver a abrir. Mostrar la advertencia y bloquear la generación según RF-063j hasta completar el recálculo.

### ACL-032 · Cambios que invalidan la simulación

Opción C aprobada en la revisión transversal. Precisa ACL-030 y ACL-031.

- **RF-063l**. Invalidar la simulación si cambia la estructura del modelo o cualquier dato que afecte a la migración, incluidos el motor de destino, su versión, las operaciones seleccionadas, las correspondencias aplicadas y la estrategia transaccional. Los cambios exclusivamente visuales no la invalidan. Aplicar el mismo criterio al editar, al abrir el proyecto y antes de generar los scripts.
- **CA-063t**. Partir de una simulación vigente en cada caso. Cambiar por separado una clave, el motor, la versión, la selección de operaciones, una correspondencia utilizada y la estrategia transaccional. En cada caso, comprobar la advertencia y el bloqueo de RF-063j hasta completar el recálculo.
- **CA-063u**. Mover una tabla, cambiar su color y ajustar el zoom sin alterar la estructura ni la configuración de migración. Comprobar que la simulación sigue vigente y que se pueden generar los scripts sin repetirla si se cumplen los demás requisitos.

### ACL-033 · Simulación inicial según el riesgo

Opción C aprobada en la revisión transversal. Precisa ACL-028 y conserva ACL-030.

- **RF-063m**. Recomendar la simulación antes de la primera generación de cualquier migración. Exigir una simulación vigente si al menos una operación incluida en los scripts es destructiva o tiene riesgo alto, crítico o indeterminado según RF-064. Si todas son de riesgo bajo o medio y ninguna es destructiva, permitir la primera generación sin simular. Si ya existe una simulación desactualizada de esa migración, aplicar RF-063j aunque el riesgo actual sea bajo.
- **CA-063w**. Sin simulación previa, seleccionar operaciones no destructivas de riesgo bajo y medio. Comprobar que se ofrece simular y se permite continuar sin hacerlo. Repetir añadiendo por separado una operación destructiva autorizada, una de riesgo alto, una de riesgo crítico y una de riesgo indeterminado. En cada caso, bloquear la generación hasta completar una simulación vigente. Simular no sustituye la autorización de RF-064.
- **CA-063x**. Simular una migración de bajo riesgo y cambiar la selección manteniendo el riesgo bajo. Comprobar que se exige recalcular según RF-063l antes de generar los scripts.

### ACL-034 · Errores estructurales durante la simulación

Opción C aprobada en la revisión transversal. Complementa ACL-026 y ACL-033.

- **RF-063n**. Si la simulación detecta errores estructurales, bloquear las operaciones con errores y sus dependientes directas e indirectas. Ofrecer un informe con las causas, los elementos afectados y posibles soluciones. Permitir generar la parte independiente que cumpla los controles de riesgo y vigencia. Separar las operaciones bloqueadas según RF-063f. Si cambia la selección, recalcular la simulación según RF-063j y RF-063l.
- **CA-063y**. Simular la creación de una clave única sobre una columna inexistente, una clave foránea que depende de ella y un índice válido en otra tabla. Identificar la columna ausente y explicar el bloqueo de ambas claves. Proponer revisar la referencia a la columna. Tras recalcular la selección independiente, comprobar que el SQL principal solo contiene el índice y que el informe conserva los motivos de exclusión.
- **CA-063z**. Repetir con una operación independiente de riesgo alto. Comprobar que excluir la rama con errores no exime de simular la selección resultante. Si el recálculo falla o se cancela, conservar los archivos anteriores. Si finaliza sin errores, permitir generar la parte independiente tras los controles de RF-064.

### ACL-035 · Recálculo según el tamaño del modelo

Opción C aprobada en la revisión transversal. Complementa ACL-030 y ACL-032.

- **RF-063o**. Cuando una simulación pierda vigencia, recalcularla por defecto en segundo plano en modelos pequeños y medianos. En modelos grandes, ofrecer «Recalcular simulación» y esperar la acción del usuario. Permitir configurar el modo de recálculo, mostrar el progreso y permitir cancelar en ambos modos.
- **CA-035a**. Realizar un cambio estructural en un modelo mediano y comprobar que el recálculo comienza sin intervención y permite seguir trabajando. Modificar de nuevo el modelo mientras se calcula. El resultado de la revisión anterior no debe presentarse como vigente ni habilitar la generación de scripts.
- **CA-035b**. Repetir en un modelo grande. Iniciar manualmente, comprobar el progreso y cancelar. Conservar la última simulación completada con su advertencia y el bloqueo de RF-063j. Cambiar la preferencia a modo manual en un modelo mediano y comprobar que espera la acción del usuario.

### ACL-036 · Umbrales configurables de recálculo

Opción C aprobada en la revisión transversal. Concreta ACL-035.

- **RF-063p**. En el modo predeterminado, pasar a recálculo manual cuando se supere cualquiera de los límites configurables. Los valores iniciales son 1.000 tablas, 10.000 columnas y 3.000 relaciones. Igualar un límite no basta para superarlo. Considerar también la complejidad de las operaciones, medida como número de operaciones seleccionadas y profundidad máxima de su árbol de dependencias (M-24). La duración de simulaciones anteriores no determina el modo: solo puede dar lugar a la oferta de RF-063q (decisión del promotor, 21-12-2026). Estos indicadores no requieren conservar resultados anteriores al de RF-063i.
- **CA-036a**. Con operaciones sencillas y sin tiempos previos, comprobar que el modelo situado exactamente en los tres límites admite recálculo automático. Aumentar de forma aislada en una unidad cada magnitud respecto al caso inicial y comprobar que cada exceso activa el modo manual. Modificar un umbral y repetir el caso correspondiente.

### ACL-037 · Duración del recálculo automático

Opción C aprobada en la revisión transversal. Concreta ACL-036.

- **RF-063q**. Permitir elegir un umbral de 3, 5, 10, 15, 30 o 60 segundos, con 10 segundos por defecto. Cuando un recálculo automático supere el umbral, ofrecer pasar al modo manual para los siguientes recálculos. Recordar la elección como excepción local del proyecto según [RF-018a](../002-proyectos/spec.md). Superar el umbral no cancela el cálculo en curso ni cambia el modo sin aceptación. Lo mismo vale para la duración de la simulación anterior: si superó el umbral, la aplicación sigue recalculando sola y ofrece pasar a manual; el modo solo cambia si la persona acepta, y si rechaza o no responde sigue en automático.
- **CA-037a**. Con el umbral predeterminado, comprobar que al cumplirse 10 segundos aún no se ofrece el cambio y que al superar ese tiempo se ofrece sin detener el cálculo. Rechazar el cambio y comprobar que se mantiene el modo automático si se siguen cumpliendo las demás condiciones de RF-063p. Repetir con una simulación anterior que superó el umbral: el siguiente recálculo comienza solo en modo automático y se ofrece pasar a manual; sin aceptar, el modo no cambia.

### ACL-066 · Coste de recálculo sin mediciones previas

Recomendación aceptada por delegación el 19 de diciembre de 2026. Conserva el control del usuario en el primer uso y en proyectos complejos.

- **RF-ACL-066**. En ausencia de tiempos previos aplicar los umbrales de tamaño y evaluar la selección de operaciones. Si tiene dependencias sin resolver, identificar los grupos afectados y permitir revisar los independientes. Para cálculos lentos aplicar la sugerencia de ACL-037 sin imponer el cambio de modo. Respetar la elección manual del proyecto.
- **CA-ACL-066**. Abrir un modelo pequeño sin mediciones, superar el umbral temporal y rechazar la sugerencia. Comprobar que el cálculo continúa. Cambiar a manual y verificar que una edición posterior no inicia otro cálculo.

### ACL-067 · Migración sin operaciones independientes

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita interpretar un archivo vacío como una migración válida.

- **RF-ACL-067**. Cuando todas las operaciones estén bloqueadas, ofrecer el informe y el archivo de revisión aplicable. Indicar que no hay SQL principal generable y preservar los archivos principales anteriores. Aplicar la misma regla cuando no hay diferencias y cuando la única operación es destructiva y está excluida (A-21).
- **CA-ACL-067**. Bloquear la única rama por una referencia ausente. Comprobar que el informe explica el bloqueo y que no se genera un script principal vacío. Corregir la referencia y recalcular. Repetir con dos esquemas idénticos y con una única eliminación excluida: en ambos casos hay informe y no hay script principal.

### ACL-068 · Correspondencias locales en conflicto

Recomendación aceptada por delegación el 19 de diciembre de 2026. Reutiliza la resolución selectiva de RF-060 y evita publicaciones accidentales.

- **RF-ACL-068**. Al revisar una excepción de ACL-020, permitir conservar el valor local, adoptar el de la biblioteca o dejar la decisión pendiente. Si se conserva la excepción, mantener el vínculo para el resto del conjunto. Publicar requiere una acción separada.
- **CA-ACL-068**. Resolver dos conflictos en sentidos opuestos y dejar un tercero pendiente. Reabrir y cotejar los tres estados sin que cambie la biblioteca.

## Criterios de éxito compartidos

- **OUT-011**. Se detectan diferencias entre esquemas y se generan scripts de migración sin ejecutarlos.

## Dependencias y límites

- 011 y 014 acuerdan la representación del esquema para SQL y DBML. 015 reutiliza esa representación. Importar texto SQL nunca abre una sesión de escritura.
- Las referencias a CA-035a, CA-035b, CA-036a y CA-037a de esta especificación se citan como «015 · CA-035a» y similares, para distinguirlas de 002, 011 y 017 (REV-005).

### Decisiones de preparación aplicables

| Decisión | Aplicación en 015 |
|---|---|
| TST-003 | Mutation testing en la generación de SQL y en la detección de operaciones destructivas. |
| TST-006 | CA-063b se ejecuta contra los cuatro motores en contenedores y SQLite. |
| VAL-004 | Fechas de instantánea y de generación en UTC con RFC 3339. |
| CON-012 | Ningún SQL de migración se ejecuta sobre una conexión. |

## Diseño de interacción

Consultar [UX-015 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-127, RF-127a, RF-128 y CA-129 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
