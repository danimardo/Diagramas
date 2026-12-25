# Especificación de HU-014 · Ingeniería inversa

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-009 · OUT-010 · Dependencias 006 013

## Escenarios de usuario y verificación

### HU-014 · Prioridad P1 propuesta

Como analista de BI, quiero reconstruir dependencias para valorar el impacto de un cambio.

**Comprobación independiente**. **CA-BASE-014**. Obtener tablas, campos, índices, claves y relaciones en los cinco motores con permisos de lectura.

### Casos límite y recuperación

Importar un esquema, retirar acceso a una tabla y actualizar. Distinguir acceso denegado de eliminación. Recuperar acceso y cotejar índices y claves sin modificar la base.

## Requisitos y aceptación

### DEC-077 · Objetos

- **RF-056**. Representar por categoría visible u oculta tablas, columnas, claves, índices, relaciones, vistas, vistas materializadas, procedimientos, funciones, triggers y secuencias según soporte y permisos.
- **CA-056 · EV-056**. Con SQL dinámico o permisos parciales marcar dependencia desconocida. No inferir que el objeto desapareció.

### DEC-078 · Linaje

- **RF-057**. Rastrear columnas y transformaciones, agregaciones, conversiones, filtros y uniones. Recorrer dependencias ascendentes, descendentes, directas e indirectas y exportar el linaje por separado. El linaje guarda referencias entre columnas y el tipo de transformación, nunca el texto de expresiones, filtros o condiciones de unión, que forma parte de las definiciones de RF-058 y sigue su permiso (A-19). El linaje se exporta en los formatos de documentación de RF-032 y respeta las exclusiones de RF-087.
- **CA-057 · EV-057**. Seguir Ventas.Importe hasta una vista agregada. Resaltar la cadena y distinguir enlaces inciertos. No leer registros de negocio.

### Vistas de la base de datos en el diagrama

Diseño aprobado por el promotor (vistas como elementos del diagrama y panel de linaje). Concreta RF-056 y RF-057.

- **RF-057a**. En el diagrama de un documento creado por ingeniería inversa, dibujar las vistas y vistas materializadas importadas como elementos propios, con sus columnas, unidas a las tablas y vistas de las que dependen. Las dependencias son las que la importación ya calculó: las que declara el catálogo del motor y, donde no las declara, las que ya obtiene el análisis de RF-057; no se deduce nada más del SQL. Las vistas no se escriben en la fuente DBML, así que no son diferencias al comparar un modelo DBML con una conexión ni llegan a un SQL de migración.
- **RF-057b**. Ofrecer un panel de linaje para la tabla, vista o columna seleccionada, con dirección y profundidad, que liste los elementos alcanzados por nivel y el tipo de transformación de cada enlace, distinga los enlaces inciertos con texto y resalte la cadena en el diagrama. No lee la base.
- **CA-057a**. Importar una vista agregada sobre dos tablas. Comprobar que aparece en el diagrama unida a ellas, que el panel de linaje de una columna recorre hasta sus orígenes solo con teclado, que un enlace incierto se distingue sin color, que la fuente DBML no contiene la vista y que la comparación con la conexión no la muestra como diferencia.

### DEC-079 · Definiciones SQL

- **RF-058**. Guardar por defecto solo estructura y dependencias calculadas. Exigir permiso para conservar definiciones completas, advertir de datos sensibles y permitir excluirlas al compartir o retirarlas conservando estructura.
- **CA-058 · EV-058**. Tras retirar las definiciones, consultar sin red el linaje calculado. El proyecto compartido sin SQL no contiene las definiciones ni credenciales. Buscar en el proyecto y en el linaje exportado fragmentos de una expresión, un filtro y una condición de unión conocidos: no aparece ninguno.

### DEC-080 · Actualizar modelo

- **RF-059**. Comparar con la importación anterior y mostrar altas, cambios y bajas. Confirmar posibles renombrados y seleccionar cambios. Previsualizar, identificar personalizaciones afectadas y crear punto de restauración.
- **CA-059 · EV-059**. Con 15 altas, ocho cambios y tres bajas, aplicar una selección. Conservar posiciones, estilos, anotaciones y relaciones lógicas compatibles. La base no cambia.

### DEC-082 · Selección de catálogo

- **RF-061**. Seleccionar jerárquicamente por esquema, nombre y tipo. Incluir dependencias ascendentes, descendentes o ambas con profundidad elegida o completa. Aplicar exclusiones y reutilizar perfiles sin credenciales.
- **CA-061 · EV-061**. Previsualizar cantidades y cancelar sin perder trabajo. Identificar inaccesibles cuando sea posible. No inferir bajas por falta de permisos.

- **HU-013 y HU-014**. Denegar permisos de lectura durante una consulta. Informar del alcance incompleto, permitir reconectar y comprobar que el proyecto y los registros no contienen credenciales. Un permiso insuficiente no implica que el objeto haya desaparecido.

### ACL-009 · Organización del modelo importado

Opción C aprobada en la revisión transversal. Complementa RF-059 y RF-061.

- **RF-061a**. Ofrecer una vista general navegable del conjunto importado, diagramas por esquema y agrupaciones automáticas según las relaciones entre tablas. Permitir crear vistas personalizadas. Cada aparición de una tabla remite a la misma entidad del modelo, sin duplicar su definición. Respetar las exclusiones de la importación.
- **CA-061a**. Importar dos esquemas con tablas homónimas y una relación entre esquemas. Navegar desde la vista general a cada esquema e identificar las tablas relacionadas en las agrupaciones. Incluir una misma tabla en dos vistas personalizadas. Comprobar que el número de tablas del modelo no aumenta y que las homónimas siguen siendo distintas.
- **CA-061b**. Confirmar un cambio de nombre durante la actualización de RF-059. Comprobar que todas las vistas del modelo actual que contienen esa tabla muestran el nuevo nombre y conservan las posiciones, estilos y anotaciones compatibles. Guardar y reabrir el proyecto y verificar que se mantienen las referencias.

### ACL-010 · Personalización por vista

Opción C aprobada en la revisión transversal. Complementa ACL-009.

- **RF-061b**. Compartir el estilo predeterminado del modelo. Permitir personalizar en cada vista la posición, el tamaño, los colores, los campos visibles y el nivel de detalle de cada tabla. Sincronizar automáticamente los cambios estructurales aceptados en el modelo entre las vistas vinculadas a la revisión actual. Ocultar un campo no altera su definición.
- **CA-061c**. Mostrar la misma tabla en una vista técnica y otra de negocio. Personalizar las cinco propiedades en la segunda y comprobar que la primera conserva su presentación. Renombrar una columna visible en ambas y comprobar que el nuevo nombre aparece en las dos sin perder las personalizaciones compatibles.

### Renombrar y borrar vistas guardadas

Añadido aprobado por el promotor el 22-12-2026. Complementa RF-061a, RF-061b y [RF-055c](../006-dbml/spec.md).

- **RF-061c**. Permitir renombrar y borrar cada vista guardada de un modelo desde el explorador de proyectos, con ratón y solo con teclado, sin necesidad de abrir su documento. El nombre nuevo sigue las reglas del nombre al crear la vista: se recortan los espacios de los extremos, no puede quedar en blanco, admite hasta 256 bytes y puede repetir el de otra vista. Renombrar cambia solo el nombre. Borrar exige una confirmación y elimina solo esa vista: ni la fuente, ni el modelo, ni las demás vistas cambian. No hay papelera ni deshacer. Si la vista borrada está abierta, sus tablas y posiciones siguen en pantalla como vista de trabajo sin guardar. En solo lectura y en modo restringido se rechazan ambas acciones.
- **CA-061g**. Con dos vistas del mismo modelo, renombrar una desde el explorador solo con teclado y comprobar que el explorador y el selector de vista muestran el nombre nuevo y que la otra vista y la fuente no cambian. Intentar un nombre en blanco: se rechaza y se conserva el anterior.
- **CA-061h**. Pedir el borrado de la vista abierta y cancelar: sigue igual. Confirmar: desaparece del explorador, del selector y del proyecto guardado; las tablas siguen en pantalla y la otra vista y la fuente no cambian. En un proyecto de solo lectura, ninguna de las dos acciones modifica archivos.

### Alcance de los indicadores · ACL-011

- **CA-061d**. Importar Pedidos y Clientes y excluir Auditoría mediante RF-061. Mostrar solo Pedidos en una vista. Desde el indicador de [RF-055a](../006-dbml/spec.md), permitir incorporar Clientes sin volver a consultar el catálogo. Comprobar que Auditoría no se ofrece como tabla del modelo ni se importa al explorar la relación.

### Filtros de exploración · ACL-012

- **CA-061e**. En un modelo de dos esquemas con relaciones físicas y lógicas, limitar la exploración de [RF-055b](../006-dbml/spec.md) a las físicas de un esquema. Cotejar la previsualización con cada nivel expandido. Ampliar los filtros sin modificar el perfil de importación ni incorporar tablas excluidas del modelo.

### Actualización de exploraciones guardadas · ACL-013

- **CA-061f**. Antes de aceptar un renombrado en RF-059, previsualizar su efecto en las exploraciones dinámicas de [RF-055c](../006-dbml/spec.md). Cancelar y comprobar que se mantiene el nombre original. Repetir y aceptar. Las vistas vinculadas al modelo actual muestran el nuevo nombre y las estáticas conservan el anterior.

### Correspondencias al actualizar el modelo · ACL-016

- **CA-059a**. Al actualizar desde el catálogo, aplicar [RF-062c](../015-migraciones/spec.md) para identificar renombrados. Si la similitud estructural sugiere un cambio de nombre, mostrar la confianza y solicitar confirmación según RF-059. Dejar una coincidencia ambigua pendiente sin alterar las referencias locales. Al confirmarla, conservar las personalizaciones compatibles de la entidad correcta.

### ACL-039 · Detección de cambios en bases de datos vinculadas

Opción C aprobada en la revisión transversal. Amplía RF-059.

- **RF-059a**. Comprobar los cambios de estructura manualmente por defecto. Permitir al usuario activar expresamente comprobaciones al abrir el proyecto o periódicas para una conexión autorizada. Consultar solo metadatos en lectura y presentar las diferencias sin modificar el modelo. Aplicar únicamente los cambios seleccionados y confirmados según RF-059.
- **CA-059b**. Abrir el proyecto con los ajustes iniciales y verificar que no se consulta el catálogo hasta solicitarlo. Activar por separado cada modalidad automática y comprobar que detecta una tabla nueva y una columna modificada. Cerrar la revisión sin aceptar y comprobar que el modelo conserva su estructura y sus personalizaciones.
- **CA-059c**. Interrumpir la conexión durante la lectura. Informar de la comprobación incompleta, conservar la referencia anterior y permitir el trabajo local. Al recuperar el acceso, repetir la consulta y comprobar que la interrupción no se interpreta como una eliminación.

### ACL-040 · Programación por conexión

Opción C aprobada en la revisión transversal. Concreta ACL-039.

- **RF-059b**. Permitir configurar por conexión intervalos de comprobación desde 15 minutos hasta una semana, ambos incluidos, y elegir días y horarios específicos. Permitir pausar y reanudar las comprobaciones programadas de cada conexión sin afectar a las demás. Evitar comprobaciones simultáneas sobre la misma conexión, tanto manuales como automáticas.
- **CA-059d**. Configurar una conexión cada 15 minutos en horario laboral y otra una vez por semana. Aceptar ambos extremos y rechazar intervalos fuera del rango. Comprobar que se respetan los días y horarios elegidos. Pausar la primera conexión y verificar que la segunda mantiene su calendario. Reanudar la primera sin perder su configuración.

### ACL-041 · Comprobaciones solo con la aplicación abierta

Opción A aprobada en la revisión transversal. Delimita ACL-040.

- **RF-059c**. Ejecutar las comprobaciones programadas de bases de datos únicamente mientras la aplicación esté abierta y el proyecto que las programa esté abierto en ella (M-12). Al confirmar la salida, detener la programación. Esta función no mantiene la aplicación en la bandeja del sistema ni configura el inicio automático.
- **CA-059e**. Programar una comprobación, cancelar la salida y comprobar que el calendario sigue activo. Después, cerrar la aplicación antes del siguiente intervalo y verificar que no se consulta el catálogo durante el cierre ni mientras la aplicación permanece cerrada. Al volver a abrirla, comprobar que se conservan el calendario y las pausas de cada conexión.

### ACL-042 · Comprobaciones pendientes al reabrir

Opción C aprobada en la revisión transversal. Complementa ACL-039 a ACL-041.

- **RF-059d**. Al reabrir la aplicación, agrupar los intervalos vencidos durante el cierre en una única comprobación pendiente por conexión. Escalonar las comprobaciones y respetar los horarios, las pausas y los permisos vigentes. Si coincide con la comprobación al abrir el proyecto, atender ambas con una sola lectura del catálogo.
- **CA-059f**. Cerrar la aplicación durante cuatro intervalos y reabrirla dentro del horario permitido con la comprobación al abrir activada. Verificar que se realiza una sola lectura por conexión pendiente y que se mantiene el calendario habitual. Repetir fuera de horario y comprobar que la recuperación espera a la siguiente ventana permitida.

### ACL-043 · Avisos de cambios estructurales

Opción C aprobada en la revisión transversal. Complementa RF-059a.

- **RF-059e**. Mostrar los cambios estructurales detectados en un centro de notificaciones integrado y mediante indicadores en cada proyecto afectado. Clasificar los avisos por importancia y permitir configurar las notificaciones del sistema operativo. Ofrecer acceso directo desde el aviso a la comparación correspondiente sin aplicar cambios. Excluir credenciales y datos sensibles de conexión.
- **CA-059g**. Detectar cambios en dos proyectos con las notificaciones del sistema desactivadas. Comprobar que ambos muestran su indicador y que cada aviso interno abre la comparación del proyecto y la conexión correctos. Cerrar la comparación sin aceptar y verificar que el modelo permanece intacto.
- **CA-059h**. Activar las notificaciones del sistema y comprobar el acceso a la comparación desde un nuevo aviso. Repetir con el permiso del sistema denegado y verificar que el centro integrado y los indicadores siguen disponibles.

### ACL-044 · Importancia de los cambios estructurales

Opción C aprobada en la revisión transversal. Amplía RF-059e.

- **RF-059f**. Clasificar automáticamente la importancia de cada aviso en alta, media, baja o informativa (M-9) según el riesgo estructural, las dependencias afectadas y el impacto potencial del cambio. Permitir personalizar la clasificación por proyecto, esquema, tabla y tipo de cambio. La importancia del aviso no modifica los controles de riesgo de [RF-064](../015-migraciones/spec.md).
- **CA-059i**. Comparar dos eliminaciones de columnas equivalentes en un catálogo completo. Una columna interviene en varias vistas y la otra carece de dependencias. Sin reglas personalizadas, comprobar que la clasificación refleja el mayor impacto de la primera. Si la cobertura del catálogo es parcial, distinguir las dependencias desconocidas de la ausencia comprobada de dependencias.
- **CA-059j**. Aplicar por separado una regla de cada ámbito y comprobar su efecto en los avisos correspondientes frente a otros fuera de su alcance. Reducir la importancia de un aviso de eliminación y verificar que la operación destructiva sigue excluida por defecto al preparar una migración.

### ACL-045 · Prioridad de las reglas de notificación

Opción C aprobada en la revisión transversal. Concreta ACL-044.

- **RF-059g**. Permitir configurar la prioridad de las reglas de notificación. Por defecto, aplicar la regla más específica. Una regla de tabla prevalece sobre la de su esquema y esta sobre la general del proyecto. Dentro del mismo ámbito, una regla limitada al tipo de cambio detectado es más específica que otra aplicable a todos los tipos. En caso de empate de prioridad, prevalece la mayor importancia. Mostrar en el aviso qué regla determinó la clasificación.
- **CA-059k**. Para una eliminación en Pedidos, hacer coincidir reglas generales de proyecto, esquema y tabla. Comprobar que el aviso identifica la regla de Pedidos. Añadir una regla para eliminaciones en esa tabla y comprobar que prevalece solo para ese tipo de cambio.
- **CA-059l**. Configurar dos reglas coincidentes con igual prioridad y distinta importancia. Comprobar que el aviso identifica la de mayor importancia. Dar prioridad superior a la otra y verificar que un nuevo aviso refleja la configuración elegida sin modificar RF-064.

### ACL-046 · Detecciones repetidas y recordatorios

Opción C aprobada en la revisión transversal. Amplía ACL-043 a ACL-045.

- **RF-059h**. Agrupar en un solo aviso las detecciones del mismo cambio pendiente de revisión en un proyecto y una conexión. Dos detecciones son el mismo cambio si coinciden el objeto, el tipo de cambio y los valores anterior y posterior (L-11). Mostrar la fecha y hora de la primera y la última detección y el número de repeticiones posteriores a la inicial. Permitir configurar recordatorios según la importancia del cambio. Una nueva detección no genera por sí sola otro aviso ni un recordatorio.
- **CA-059m**. Detectar el mismo cambio pendiente a las 09:00, 09:15 y 09:30. Comprobar que hay un aviso con primera detección a las 09:00, última a las 09:30 y dos repeticiones. Detectar otro cambio en la misma tabla y comprobar que no se cuenta como repetición del anterior.
- **CA-059n**. Activar recordatorios para una categoría de importancia y desactivarlos para otra. Mantener un cambio pendiente en cada categoría. Al cumplirse el plazo configurado, comprobar que solo se recuerda el primero y que el recordatorio no incrementa el contador de detecciones.

### ACL-047 · Resolución e historial de avisos

Opción C aprobada en la revisión transversal. Amplía ACL-046.

- **RF-059i**. Al resolver un aviso, conservarlo en el historial con la fecha, la hora y el motivo de resolución. Distinguir la desaparición del cambio confirmada automáticamente, su incorporación al modelo y el descarte manual del aviso. Detener los recordatorios del aviso resuelto. Descartar el aviso no modifica el modelo ni la base de datos.
- **CA-059o**. Con un cambio pendiente, interrumpir la consulta o retirar el permiso de lectura del objeto afectado. Comprobar que el aviso sigue pendiente. Recuperar el acceso y confirmar que la diferencia ha desaparecido. Verificar que el historial registra la resolución automática y conserva las fechas de detección y el contador de repeticiones.
- **CA-059p**. Incorporar uno de dos cambios pendientes al modelo y descartar manualmente el otro aviso. Comprobar que el historial distingue los dos motivos con sus fechas y horas, que solo el primer cambio se refleja en el modelo y que ninguno de los avisos resueltos genera recordatorios.

### ACL-048 · Retención de avisos resueltos

Opción A aprobada en la revisión transversal. Concreta ACL-047.

- **RF-059j**. Conservar cada aviso resuelto durante 30 días desde su fecha y hora de resolución. Al cumplirse el plazo, eliminarlo en la siguiente limpieza automática. Excluir de la limpieza los avisos pendientes, con independencia de su antigüedad.
- **CA-059q**. Partir de dos avisos detectados hace 60 días. Mantener uno pendiente y resolver el otro. Antes de que transcurran 30 días desde la resolución, comprobar que la limpieza conserva ambos. En la primera limpieza una vez cumplido el plazo, comprobar que solo se elimina el resuelto. Repetir para los tres motivos de resolución de RF-059i.

### ACL-049 · Descarte de cambios detectados

Opción C aprobada en la revisión transversal. Complementa ACL-047 y ACL-048.

- **RF-059k**. Al descartar un aviso, permitir ignorar el cambio durante un plazo, mientras la diferencia permanezca idéntica o mediante una regla permanente que el usuario pueda revisar y eliminar. Aplicar la exclusión a los avisos sin ocultar diferencias en la comparación manual. Conservar las exclusiones vigentes con independencia de la limpieza del historial de RF-059j.
- **CA-059r**. Descartar temporalmente un aviso. Mientras dure el plazo, comprobar que la misma diferencia no genera avisos. En la primera comprobación posterior al vencimiento, volver a avisar si persiste. Mantener el aviso original resuelto durante su periodo de retención.
- **CA-059s**. Ignorar una diferencia mientras permanezca idéntica. Repetir la consulta sin cambios y después modificar de nuevo la definición de la columna afectada. Verificar que la nueva diferencia genera un aviso. Si la diferencia desaparece de forma confirmada y reaparece después, tratarla como una nueva detección.
- **CA-059t**. Crear una regla permanente, dejar transcurrir 30 días y limpiar el historial. Comprobar que la regla sigue disponible para revisión, que no silencia cambios ajenos a su alcance y que la diferencia sigue visible al comparar manualmente. Eliminar la regla y verificar que la siguiente comprobación vuelve a notificar la diferencia si persiste.

### ACL-050 · Exclusiones personales de avisos

Opción A aprobada en la revisión transversal. Delimita ACL-049.

- **RF-059l**. Guardar localmente por usuario las tres modalidades de exclusión de RF-059k. Aplicarlas solo al usuario que las creó en ese equipo. No incluirlas en el proyecto compartido. «Usuario» es la cuenta del sistema operativo, sin cuentas propias (CON-010). Avisos, historial y exclusiones se guardan en el almacén local de esa cuenta (M-14).
- **CA-059u**. Dos usuarios del mismo equipo comprueban la misma diferencia. El primero la excluye y vuelve a abrir el proyecto. Comprobar que la exclusión vigente sigue aplicándose al primero y que el segundo recibe el aviso. Repetir con cada modalidad de exclusión.

### Avisos de fallo y recuperación · ACL-051

- **CA-059w**. Interrumpir una comprobación programada y verificar que el aviso identifica la conexión y la causa según [RF-CRED-02](../013-conectores/spec.md). Conservar la última referencia válida. Tras una nueva lectura completa, avisar de la recuperación y presentar las diferencias detectadas sin actualizar el modelo automáticamente.

### Recuperación de comprobaciones en producción · ACL-058

- **CA-059x**. Reabrir un proyecto con intervalos pendientes de una conexión de producción fuera del horario autorizado. Comprobar que ni la apertura ni la recuperación inician una consulta. Al comenzar la ventana permitida, verificar que solo se realiza una lectura si la autorización de [RF-CONEX-03](../013-conectores/spec.md) sigue vigente y la conexión no está en pausa.

### Comparación independiente tras una lectura compartida · ACL-060

- **RF-059m**. Aplicar a cada proyecto sus permisos, filtros y exclusiones de importación antes de comparar los metadatos de [RF-CONEX-05](../013-conectores/spec.md) con su propia referencia. Evaluar por separado las reglas de notificación y las exclusiones personales de avisos.
- **CA-059y**. Compartir una lectura entre dos proyectos que incluyen Pedidos. Solo el primero incluye Clientes y solo el segundo silencia un cambio en Pedidos. Al detectar cambios en ambas tablas, comprobar que el primero muestra las dos diferencias y sus avisos. El segundo muestra solo la diferencia de Pedidos en la comparación manual, sin emitir el aviso silenciado ni tratar Clientes como una baja.

### ACL-061 · Zona horaria por conexión

Opción C elegida expresamente el 19 de diciembre de 2026. El usuario puede comprobar desde su equipo cuándo se consultará el servidor.

- **RF-ACL-061**. Usar por defecto la zona horaria del equipo. Permitir seleccionar otra por conexión y aplicar sus cambios de horario de verano. Evaluar días y ventanas en la zona elegida y mostrar la próxima ejecución en hora local del equipo, con fecha y zona para distinguir cambios de día.
- **RF-ACL-061a**. En una conexión de producción que usa la zona del equipo, un cambio de zona del equipo se trata como cambio sensible de RF-CONEX-04: las comprobaciones automáticas se detienen hasta una nueva aceptación que muestra las ventanas resultantes (A-17).
- **CA-ACL-061**. Configurar dos conexiones con zonas distintas y comparar su próxima ejecución antes y después de un cambio estacional. Cambiar la zona del equipo y comprobar que la conexión con zona explícita conserva su horario de origen.

### ACL-062 · Horas repetidas o inexistentes

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita consultas duplicadas y respeta las ventanas autorizadas.

- **RF-ACL-062**. En un cambio estacional, ejecutar una cita de hora local repetida una sola vez. Si la hora no existe, tratarla como una comprobación pendiente y aplicar ACL-042 en la primera oportunidad permitida. Mantener las pausas y autorizaciones de producción. Los intervalos periódicos se miden en tiempo transcurrido, no en hora local. Tras una suspensión del equipo o un salto de reloj, los intervalos vencidos se agrupan como en ACL-042 y nunca se ejecuta una lectura fuera de la ventana permitida (A-17).
- **CA-ACL-062**. Simular un salto que omita las 02:30 y una transición que repita las 02:30. Verificar una sola lectura en el intervalo permitido y ninguna fuera de él. Con un intervalo de 15 minutos, cruzar la hora repetida: las lecturas siguen separadas 15 minutos reales. Suspender el equipo durante tres intervalos y reanudarlo fuera de la ventana: no hay lectura hasta la siguiente ventana, y entonces solo una.

### ACL-064 · Diferencias con cobertura parcial

Recomendación aceptada por delegación el 19 de diciembre de 2026. Una consulta parcial no demuestra que falten objetos.

- **RF-ACL-064**. Identificar las partes del catálogo que no pudieron leerse. Conservar su última referencia válida y permitir revisar por separado los cambios confirmados de objetos independientes. No resolver avisos ni inferir bajas en la parte desconocida.
- **CA-ACL-064**. Ocultar un esquema por permisos y añadir una columna en otro. Comprobar que solo la columna aparece como cambio confirmado. Restaurar los permisos y repetir sin bajas ficticias.

### ACL-065 · Reglas de aviso coincidentes

Recomendación aceptada por delegación el 19 de diciembre de 2026. Hace reproducible el desempate sin ocultar reglas equivalentes.

- **RF-ACL-065**. En la prioridad predeterminada de ACL-045, comparar primero el ámbito de tabla, esquema o proyecto y después la restricción por tipo de cambio. Ante igual prioridad e importancia, mostrar las reglas coincidentes que sustentan el resultado sin duplicar la notificación.
- **CA-ACL-065**. Enfrentar una regla de tabla a una de proyecto limitada a eliminaciones. Verificar que prevalece la de tabla. Igualar prioridades e importancia y comprobar que se muestra un solo aviso.

## Criterios de éxito compartidos

- **OUT-010**. Se generan diagramas desde los cinco motores iniciales sin modificar sus bases de datos.

## Dependencias y límites

- 011 y 014 acuerdan la representación del esquema para SQL y DBML. 015 reutiliza esa representación. Importar texto SQL nunca abre una sesión de escritura.
- Aristas de verificación (A-8): RF-059a a RF-059d se ejecutan con los conectores de 013, y sus criterios CA-CRED-02 a CA-CRED-05 están en 013.
- 017 integra los resultados. Cada responsable mide rendimiento, accesibilidad y seguridad desde su primera entrega. La integración con 013 incluye SQL Server, PostgreSQL, MySQL, MariaDB y SQLite. Los ocho motores posteriores de PI-001 quedan fuera.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 014 |
|---|---|
| LOG-004 | Cada lectura programada o manual queda en el registro de actividad de conexiones de 013. |
| VAL-004 | Horarios con zona IANA, instantes de detección y resolución en UTC, mostrados en la zona del usuario. |
| TST-006 | Ingeniería inversa contra los cuatro motores en contenedores y SQLite. |

## Diseño de interacción

Consultar [UX-014 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-ACL-061a es nuevo de esta especificación y se trasladará a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
