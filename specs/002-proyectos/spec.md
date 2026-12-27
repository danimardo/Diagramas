# Especificación de HU-002 · Persistencia, proyectos e historial

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-008 OBJ-011 · OUT-009 OUT-012 · Dependencias 001

## Escenarios de usuario y verificación

### HU-002 · Prioridad P1 propuesta

Como autor, quiero recuperar mis proyectos y borradores para continuar tras un cierre inesperado.

**Comprobación independiente**. **CA-BASE-002**. Abrir carpeta y .diagramas, guardar, detectar conflicto externo y restaurar una versión sin depender de la base original.

### Casos límite y recuperación

Abrir un proyecto en otra máquina sin su almacén local. Verificar que conserva estilos y posiciones. Modificar el original externamente y cancelar el guardado sin perder ninguna versión.

## Requisitos y aceptación

### DEC-023 · Guardado

- **RF-002**. Usar guardado manual por defecto (Ctrl+S o Cmd+S). Permitir activar guardado automático en Ajustes. Mantener recuperación independiente en SQLite.
- **CA-002 · EV-002**. Con guardado manual, editar y esperar. El archivo queda intacto y el borrador se recupera.

### DEC-024 · Sintaxis inválida

- **RF-003**. Permitir guardar manualmente texto incorrecto. Suspender el guardado automático del original durante errores de sintaxis y seguir recuperando borradores. «Error de sintaxis» es la clase de diagnóstico definida en [RF-101](../003-renderizado/spec.md); las advertencias y recomendaciones no suspenden el guardado.
- **CA-003 · EV-003**. Introducir un error y comprobar que el original no cambia automáticamente. Señalar la última escena válida como desactualizada si no se puede interpretar con seguridad. Ver PREG-052.

### DEC-025 · Frecuencia

- **RF-004**. Ofrecer 5, 10, 30, 60 o 120 s de inactividad para guardar, inicialmente 30 s. Actualizar el borrador cada 5 s con cambios, incluso en escritura continua, en segundo plano.
- **CA-004 · EV-004**. Con temporizador controlado, verificar el límite antes y después de 30 s. Sin cambios no se escribe. Con escritura continua se actualiza el borrador.

### DEC-026 · Conflicto externo

- **RF-005**. Comparar al guardar, sin vigilancia permanente. Suspender el guardado automático afectado y mantener un aviso. Permitir sobrescribir con confirmación, recargar, guardar como o cancelar.
- **CA-005 · EV-005**. Cambiar el archivo externamente y cancelar. Se mantienen los cambios locales y la recuperación. Si vuelve a cambiar antes de sustituirlo, repetir la comprobación.

### DEC-027 · Inicio

- **RF-006**. Restaurar por defecto proyectos, ventanas, pestañas en orden, documento activo, cursor, selección, zoom, posición, paneles y navegación. Ofrecer inicio en bienvenida.
- **CA-006 · EV-006**. Reabrir tras interrupción. Ofrecer recuperar cambios antes de descartarlos o sobrescribir. Respetar las pantallas disponibles.

### DEC-028 · Cierre

- **RF-007**. Agrupar cambios en un diálogo. Permitir guardar todos o seleccionados, mantener borradores, descartar con confirmación o cancelar. Ofrecer cierre silencioso con borradores persistentes.
- **CA-007 · EV-007**. Cerrar con documentos sin nombre y con ruta. En modo silencioso recuperar ambos sin alterar originales. Si falla la protección, aplicar PREG-008.

### DEC-029 · Recuperación degradada

- **RF-008**. Si falla SQLite, mantener la edición, advertir de forma persistente, reintentar y ofrecer copia de emergencia en otra ubicación. Inhabilitar el cierre silencioso mientras haya cambios sin proteger.
- **CA-008 · EV-008**. Simular disco lleno. El indicador no afirma que se guardó. Verificar copia de emergencia y recuperación posterior.

### DEC-030 · Retención

- **RF-009**. Configurar máximos iniciales de 90 días, 100 versiones por documento y 1 GB global. Limpiar primero versiones automáticas antiguas. Proteger borradores sin guardar y puntos manuales hasta eliminación expresa.
- **CA-009 · EV-009**. Superar cada límite. Si solo quedan objetos protegidos, avisar sin borrarlos.

### DEC-031 · Versiones

- **RF-010**. Crear versión al guardar manualmente con cambios, cada cinco minutos de edición con cambios y antes de reorganizar todo, importar, sustituir, regenerar, convertir, restaurar o recargar. Admitir puntos manuales sin duplicar contenido.
- **CA-010 · EV-010**. Editar cinco minutos y restaurar otra revisión. Comprobar que se conserva el estado anterior y que los borradores de 5 s no agotan el historial.

### DEC-034 · Unidad de guardado

- **RF-013**. Ctrl+S guarda el documento activo con fuente, posiciones, estilos y metadatos. Ctrl+Shift+S guarda todo. Usar Cmd en macOS. Señalar cambios por pestaña y separar el atajo de Guardar como. Guardar como no tiene atajo predeterminado y está en el menú Archivo y en la paleta de órdenes.
- **CA-013 · EV-013**. Con tres documentos modificados, guardar uno y reabrir el proyecto desde otro perfil. Los otros dos siguen pendientes en la sesión original. Repetir en carpeta y paquete.

### DEC-035 · Guardado múltiple

- **RF-014**. Comprobar conflictos y permisos antes de escribir. Ofrecer guardar disponibles, resolver o cancelar. Informar el resultado real por documento y retener borradores de fallos.
- **CA-014 · EV-014**. Con ocho disponibles, un conflicto y un permiso denegado, cancelar no escribe. Guardar disponibles no marca los otros dos como guardados. Respetar grupos de PREG-089.
- **RF-014, cambios apartados (decisión del promotor, 26-12-2026).** Se mantiene la recuperación de cambios no empaquetados. Preferencias › Almacenamiento lista las carpetas de `<datos>/pendientes` con proyecto, fecha y tamaño, y ofrece «Abrir carpeta» y «Eliminar», esta siempre con confirmación. Nada se borra automáticamente. Go valida que solo se abre o se borra una carpeta situada directamente dentro de `pendientes`, sin seguir enlaces.
- **CA-014a**. Con una carpeta apartada, verla en la lista, abrirla y eliminarla tras confirmar; cancelar no borra. Un nombre con ruta, `..` o un enlace se rechaza sin tocar su destino.

### DEC-036 · Espacio multiproyecto

- **RF-015**. Abrir varios proyectos y archivos independientes en una o varias ventanas. Mostrar jerarquía lateral y pertenencia de cada pestaña. Restaurar el contexto.
- **CA-015 · EV-015**. Abrir dos documentos homónimos de proyectos distintos y distinguirlos al cambiar de ventana y reiniciar.
- **RF-015a**. Decidido por el promotor el 19-12-2026. Si se abre un proyecto cuyo identificador ya está abierto desde otra ruta, como una copia duplicada de la carpeta o del paquete, avisar y ofrecer dos opciones: abrir la segunda copia en solo lectura o cancelar. Nunca mezclar documentos, historial, pestañas ni recuperación entre las dos rutas. No se modifican los archivos de ninguna de las dos copias.
- **CA-015a · EV-015a**. Abrir un proyecto y después una copia suya en otra ruta. Se muestra el aviso. Al cancelar no se abre nada más. Al elegir solo lectura, la copia se abre sin poder editarla, y sus documentos, historial y pestañas se distinguen de los del original y siguen así al reiniciar.

### DEC-037 · Vistas sincronizadas

- **RF-016**. Mantener una fuente en memoria por documento, con cambios e historial compartidos. Cada vista controla cursor, selección, zoom y desplazamiento. Un archivo reenviado por una segunda instancia (VAL-006) se abre por este mismo flujo y nunca crea una segunda fuente en memoria.
- **CA-016 · EV-016**. Editar en una ventana y guardar en otra. Ambas reflejan contenido y estado de guardado sin mover sus respectivos cursores.

### DEC-039 · Distribución local

- **RF-018**. Conservar localmente preferencias globales y específicas por proyecto y configuración de monitores. Reubicar ventanas fuera de pantalla y permitir recuperar la distribución previa.
- **CA-018 · EV-018**. Desconectar dos monitores y reabrir. Todo queda accesible sin cambiar archivos compartidos. Reconectar y recuperar la distribución.

### DEC-040 · Alcances de guardado

- **RF-019**. Guardar todo abarca la aplicación. Guardar proyecto abarca el seleccionado. Guardar ventana abarca los documentos de la activa. Deduplicar por documento.
- **CA-019 · EV-019**. Abrir vistas repetidas en dos ventanas y un archivo suelto. Comprobar una escritura por identidad y alcance elegido.

### DEC-041 · Documento independiente

- **RF-020**. Ctrl+N solicita tipo y crea un documento sin ruta con nombre provisional y recuperación. Pedir ubicación al primer guardado. Permitir incorporarlo a un proyecto o crear uno desde varios documentos.
- **CA-020 · EV-020**. Tras reiniciar, recuperar Sin título 1. Al incorporarlo conservar fuente, estilos, posiciones e historial local.

### DEC-042 · Archivos externos

- **RF-021**. Ofrecer copiar por defecto, mover o vincular. Identificar vínculos y destinos rotos, permitir relocalizar e incluir el recurso en el paquete con confirmación. Editar un vínculo afecta al original.
- **CA-021 · EV-021**. Mover externamente un destino. Reparar la ruta y comprobar que la inclusión en el paquete exige consentimiento.

### DEC-043 · Confianza local

- **RF-022**. Abrir proyectos de terceros restringidos. Permitir revisar recursos, conceder lectura y escritura por separado, recordar y revocar permisos locales. Prohibir ejecución automática de scripts, comandos y migraciones.
- **CA-022 · EV-022**. Editar contenido interno sin autorizar una ruta de red. Revocar acceso y trasladar el proyecto a otro equipo. La confianza no viaja.

### DEC-066 · Estilos independientes

- **RF-045**. Guardar por defecto en SQLite. Ofrecer nombre.extensión.diagramas.json portable, opción global de generación y reconocimiento automático. Integrar propiedades al incorporar a proyecto.
- **CA-045 · EV-045**. Compartir la fuente y el complemento, reabrir en otro equipo y verificar posiciones sin metadatos propietarios añadidos a la fuente.
- **RF-045a** (26-12-2026). Preferencia «Complemento visual»: solo en este equipo (por omisión) o archivo compartible junto al documento. Rige los documentos sueltos; los de un proyecto guardan su complemento dentro del proyecto (RF-096). Un archivo existente se reconoce en ambos modos. Cambiar la preferencia no pierde posiciones ni estilos.
- **CA-045a**. Mover y colorear un elemento de un documento suelto en modo local: no aparece ningún archivo junto a la fuente. Pasar a compartible: aparece con lo mismo. Volver a local y reiniciar: se conserva.

### DEC-067 · Diferencias visuales

- **RF-046**. Comparar los valores locales y compartidos. Si difieren, previsualizar y elegir configuración local, compartida, solo estilos, solo posiciones o cancelar. Preservar el estado anterior.
- **CA-046 · EV-046**. Conservar lo local sin sobrescribir el complemento. Si ambas versiones coinciden no abrir diálogo.

### DEC-101 · Versiones de proyecto

- **RF-080**. Versionar formato y producto por separado. Conservar propiedades desconocidas si es seguro. Abrir en lectura si la edición es incompatible y la lectura es viable. Respaldar antes de migrar e informar del efecto.
- **CA-080 · EV-080**. Abrir un formato posterior sin sobrescribirlo. Cancelar una migración irreversible antes de aplicarla y comprobar el original.

### DEC-102 · Copias

- **RF-081**. Ofrecer copias manuales y programables. Por defecto una diaria por proyecto abierto modificado y las diez últimas por proyecto. Destino local, externo o de red accesible. Verificar SHA-256 y restaurar como proyecto independiente por defecto.
- **RF-081, concreción (decisión del promotor, 25-12-2026).** Las copias automáticas están activadas por omisión y van a `Documentos\Diagramas\Copias\<proyecto>`. En Propiedades del proyecto se pueden desactivar, cambiar de carpeta y cifrar, con la contraseña en el llavero del sistema previo consentimiento. Si fallan, se avisa. La retención solo borra copias que creó la propia aplicación para ese proyecto.
- **RF-081, proyecto movido (defecto, 27-12-2026).** Si la copia automática falla porque no se encuentra la carpeta del proyecto, el aviso lo dice, sin culpar a la carpeta de copias. Al abrir el proyecto desde su nueva ruta, el aviso se retira en el momento.
- **RF-081, OneDrive (decisión del promotor, 26-12-2026).** Las copias automáticas siguen en `Documentos\Diagramas\Copias\<proyecto>`. Si la carpeta de destino está dentro de OneDrive (según las variables de entorno `OneDrive`, `OneDriveConsumer` y `OneDriveCommercial`, comparando rutas sin distinguir mayúsculas), se indica en Propiedades del proyecto y con un aviso la primera vez, con acceso a cambiar la carpeta o activar el cifrado. No se detectan otros sincronizadores.
- **CA-081 · EV-081**. Modificar un proyecto, verificar la copia, detectar corrupción y comprobar que la restauración no reemplaza el original. No usar nube propia.

### DEC-103 · Contenido de copia

- **RF-082**. Incluir documentos internos, diagramas, estilos y configuración visual. Archivos vinculados y definiciones SQL completas requieren inclusión explícita por proyecto. Excluir secretos, confianza y diagnósticos. «Diagnósticos» son los registros y paquetes de diagnóstico de CAMBIO-004. La última simulación de RF-063k es contenido del proyecto y se incluye.
- **RF-082, concreción (decisión del promotor, 26-12-2026).** Propiedades del proyecto ofrece «Incluir definiciones completas en las copias», desmarcada por omisión, que rige las copias manuales y automáticas. Sin marcar, las referencias `ingenieria/*.json` se copian con la estructura y sin las definiciones SQL completas; una referencia ilegible nunca se copia sin filtrar (véase la concreción siguiente). La elección se guarda solo en este equipo.
- **RF-082, referencia ilegible (decisión del promotor, 26-12-2026).** Con la casilla desmarcada, si un archivo de referencia de ingeniería es ilegible, la copia, manual o automática, se hace con todo lo demás, excluye solo ese archivo y lo dice en el informe de la copia y en un aviso que nombra el archivo y el motivo. La conversión entre carpeta y paquete no cambia: sigue impidiéndose.
- **RF-081 y RF-082, retención (decisión del promotor, 26-12-2026).** Mientras una referencia de ingeniería sea ilegible y las copias la omitan, la retención conserva, además de las diez últimas, la última copia del proyecto que la incluyó completa (una copia más), hasta que una copia posterior no omita nada. Como en el resto de la retención, solo copias creadas por la aplicación.
- **CA-082 · EV-082**. Revisar manifiesto de incluidos, excluidos e inaccesibles. Avisar si la restauración depende de recursos externos.
- **CA-082a**. Con una importación que conserva definiciones, crear una copia manual y una automática sin marcar la casilla: ninguna contiene las definiciones, ambas verifican y se restauran. Marcada, las contienen.
- **CA-082b**. Con una referencia de ingeniería ilegible y la casilla desmarcada, crear una copia manual y una automática: ambas verifican y se restauran sin ese archivo y con todo lo demás, su informe lo da por excluido y se avisa de cuál y por qué. Convertir el proyecto a paquete sigue rechazándose.
- **CA-082c**. Con una copia que incluye la referencia, estropearla y crear más de diez copias: quedan las diez últimas y esa. Reparar la referencia y crear otra copia: esa copia de más se borra.
- **CA-081a**. Con la carpeta de destino dentro de OneDrive, Propiedades lo indica y el aviso aparece hasta que la persona lo atiende, una sola vez por proyecto; fuera de OneDrive no aparece.

### DEC-104 · Cifrado

- **RF-083**. Ofrecer cifrado autenticado opcional por proyecto, contraseña portable y almacenamiento voluntario de clave en el llavero para copias automáticas. Advertir sobre pérdida de clave. No persistir contraseñas en claro.
- **CA-083 · EV-083**. Restaurar en otro equipo con contraseña. Con clave errónea o copia manipulada, rechazarla. Si falla el cifrado, nunca producir copia en claro.

### DEC-109 · Almacenamiento

- **RF-088**. Mostrar consumo y espacio recuperable. Ofrecer limpieza selectiva y límites configurables. Caché de renderizado 500 MB, miniaturas 100 MB, temporales hasta terminar la operación e índices reconstruibles bajo demanda. Respetar PREG-009, 078 y 081.
- **RF-088, topes de caché (decisión del promotor, 26-12-2026).** Los topes de 500 MB (caché de renderizado, dibujo) y 100 MB (miniaturas) se aplican cuando exista caché en disco o miniaturas. Mientras todo esté en memoria, basta mostrar su consumo y permitir vaciarlo.
- **CA-088 · EV-088**. Limpiar cachés y regenerar índices sin eliminar originales, borradores sin guardar, puntos protegidos ni copias fuera de su retención.

### DEC-111 · Interrupción

- **RF-090**. Registrar persistentemente operaciones multidocumento. Al arrancar detectar interrupciones y verificar originales, archivos cambiados y pendientes. Mostrar alternativas seguras de completar o revertir. Conservar respaldos hasta verificar. Permitir rescate manual y seguir con otros proyectos.
- **CA-090 · EV-090**. Interrumpir tras 18 de 30 escrituras y cambiar una externamente. No pisarla, ofrecer solo opciones verificables y recuperar manualmente si ninguna es segura. Verificar los 30 resultados y la disponibilidad de otro proyecto.


### Conservación de vistas · ACL-010

- **CA-013a**. Guardar y reabrir un proyecto con dos vistas de una misma tabla según [RF-061b](../014-ingenieria-inversa/spec.md). Comprobar que ambas conservan sus posiciones, tamaños, colores, campos visibles y niveles de detalle, y que siguen compartiendo una sola definición estructural.

### Persistencia de exploraciones · ACL-013

- **CA-013b**. Guardar las dos modalidades de [RF-055c](../006-dbml/spec.md), modificar el modelo y reabrir el proyecto sin el historial local original. Comprobar que la estática conserva la estructura capturada y la dinámica refleja los cambios aceptados. Cotejar los filtros, la profundidad, la dirección, la distribución y las personalizaciones compatibles de cada vista.

### Correspondencias del proyecto y biblioteca local · ACL-018

- **CA-062l**. Guardar un conjunto en el proyecto y otro exclusivamente en la biblioteca local según [RF-062e](../015-migraciones/spec.md). Reabrir el proyecto en otro equipo sin la biblioteca. Comprobar que conserva el primer conjunto y que el segundo no viajó con él. En el equipo inicial, abrir otro proyecto y comprobar que se puede seleccionar el conjunto local para revisarlo antes de aplicarlo.

### Disponibilidad de conjuntos vinculados · ACL-019

- **CA-062o**. Después de aceptar parcialmente una actualización según [RF-062f](../015-migraciones/spec.md), guardar el proyecto y abrirlo en otro equipo sin acceso a la biblioteca. Comprobar que la comparación usa la última combinación aceptada, sin incorporar propuestas pendientes ni conjuntos ajenos. Al recuperar el acceso, verificar que consultar las diferencias no sustituye los valores guardados.

### Persistencia de excepciones locales · ACL-020

- **CA-062r**. Guardar un proyecto con una excepción de [RF-062g](../015-migraciones/spec.md) y reabrirlo sin acceso a la biblioteca. Comprobar que la comparación utiliza la excepción. Al recuperar el acceso, verificar que el conjunto sigue vinculado, que se detectan cambios incompatibles y que la reconexión no publica la excepción.

### Portabilidad de la última simulación · ACL-031

- **CA-063s**. Completar dos simulaciones y guardar el proyecto como carpeta y como archivo .diagramas. Abrir ambas variantes sin la base SQLite del equipo original y comprobar que solo se recupera la segunda simulación según [RF-063k](../015-migraciones/spec.md). Con datos ficticios de conexión, comprobar que el resultado y sus metadatos no contienen contraseñas, tokens, cadenas de conexión ni direcciones privadas de servidores. Verificar que las copias respetan RF-082.

### Vigencia al reabrir el proyecto · ACL-032

- **CA-063v**. Guardar y reabrir un proyecto tras cambiar solo la presentación del diagrama. Verificar que la simulación permanece vigente. Después, cambiar únicamente la versión de destino y guardar sin recalcular. Abrir en otro equipo y comprobar que la simulación se identifica como desactualizada según [RF-063l](../015-migraciones/spec.md), aunque la estructura siga intacta.

### Preferencia de recálculo por proyecto · ACL-037

- **CA-037b**. Abrir dos proyectos aptos para recálculo automático. Aceptar el cambio a manual por duración en el primero según [RF-063q](../015-migraciones/spec.md). Cerrar y volver a abrir ambos. Tras un cambio estructural, comprobar que solo el primero espera la acción del usuario. Restablecer el modo automático en ese proyecto y verificar que se conserva al reabrirlo.

### ACL-038 · Preferencias locales de rendimiento

Opción C aprobada en la revisión transversal. Concreta RF-018 y ACL-037.

- **RF-018a**. Conservar las preferencias generales de rendimiento de cada usuario en cada equipo. Permitir excepciones locales por proyecto para el modo de recálculo y sus umbrales de tamaño y duración. Cada excepción prevalece sobre la preferencia general correspondiente. Al quitarla, aplicar el valor general vigente. Excluir estas preferencias del proyecto portable.
- **CA-038a**. Configurar 10 segundos como umbral general y 30 para un proyecto. Cambiar el general a 15 segundos. Comprobar que el proyecto conserva 30 y que los demás sin excepción usan 15. Quitar la excepción y verificar que el primero también usa 15.

### Portabilidad y exclusiones personales · ACL-050

- **CA-059v**. Crear una regla de exclusión de avisos según [RF-059l](../014-ingenieria-inversa/spec.md). Compartir el proyecto como carpeta y como archivo .diagramas. Comprobar que ninguna variante contiene la regla. En otro equipo sin exclusiones locales y con acceso autorizado al catálogo, verificar que se notifica la misma diferencia.

### Conexiones de proyectos compartidos · ACL-056

- **CA-CONEX-03**. Compartir un proyecto que utiliza una conexión propia y otra de la [biblioteca global](../013-conectores/spec.md). Comprobar que el proyecto no transporta secretos, permisos locales ni la biblioteca del usuario. Abrirlo en otro equipo con una conexión del mismo nombre y verificar que la coincidencia del nombre no autoriza el acceso automático al servidor.

### ACL-074 · Apertura simultánea y conflictos externos

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita decisiones incompatibles sobre una única fuente compartida.

- **RF-ACL-074**. Ante cambios externos en un documento con varias vistas, resolver el conflicto una vez por documento y propagar el resultado a las vistas. Al cancelar, conservar el texto local, los borradores y la advertencia pendiente.
- **CA-ACL-074**. Abrir dos vistas, cambiar la fuente externamente y cancelar la recarga. Verificar que las dos mantienen la misma revisión local y que sus posiciones de navegación siguen independientes.

### PAR-025 · Recientes

- **RF-095**. Mantener localmente una lista de proyectos y documentos recientes por usuario, sin incluirla en el proyecto. Al reabrir un elemento que ya no existe o no es accesible, explicar el motivo y ofrecer quitarlo o relocalizarlo.
- **CA-095 · EV-095**. Abrir tres proyectos, mover uno y quitar el permiso de lectura a otro. Al reabrir desde la lista, cada caso muestra su motivo. El tercero abre normalmente.

### A-10 · Formato portable y vínculos

Concreta ADR-003 y PRO-001. El formato físico del contenedor `.diagramas` se fija en el plan.

- **RF-096**. La carpeta y el archivo `.diagramas` contienen el mismo manifiesto, con versión de formato (RF-080), identificadores de documento, fuentes, estilos, posiciones y vistas guardadas de modelo, todos con rutas relativas. Permitir convertir carpeta en paquete y paquete en carpeta conservando identificadores. Las rutas absolutas locales, la confianza (RF-022) y las credenciales nunca entran en ninguno de los dos.
- **CA-096 · EV-096**. Convertir una carpeta en paquete y el paquete de nuevo en carpeta. El manifiesto y las fuentes son equivalentes y ningún archivo contiene rutas absolutas ni el nombre de usuario.
- **RF-097**. Validar en Go el paquete antes de extraerlo. Rechazar rutas absolutas, componentes `..`, enlaces simbólicos, nombres duplicados o que difieran solo en mayúsculas, y entradas que superen los topes de VAL-003. Extraer en una ubicación temporal y sustituir solo tras validar.
- **CA-097 · EV-097**. Abrir paquetes con `../fuera.txt`, una ruta absoluta, un enlace simbólico, dos nombres que difieren solo en mayúsculas y una entrada de tamaño excesivo. Cada uno se rechaza con un diagnóstico identificable y no se escribe nada fuera de la ubicación temporal.
- **RF-098**. Guardar el vínculo a un archivo externo de RF-021 solo en el almacén local del equipo. El manifiesto registra que el documento está vinculado, sin la ruta. En otro equipo, el vínculo aparece pendiente de relocalizar.
- **CA-098 · EV-098**. Vincular un archivo externo, compartir el proyecto y abrirlo en otro equipo. El documento aparece como vínculo pendiente y no se intenta abrir ninguna ruta del equipo original.

### A-11 · Términos de vista

- **Vista de documento**: ventana o pestaña que muestra una fuente en memoria (RF-016).
- **Estado de navegación**: cursor, selección, zoom y desplazamiento de una vista de documento. Es local y no viaja (RF-006 y RF-018).
- **Vista guardada de modelo**: presentación de un subconjunto del modelo con posiciones, estilos y filtros propios (RF-055c y RF-061b). Viaja con el proyecto (CA-013a y CA-013b).

### Decisiones de preparación aplicables

| Decisión | Aplicación en 002 |
|---|---|
| VAL-002 | Conservar los campos desconocidos del manifiesto y de los archivos de proyecto según RF-080, y los de las preferencias locales al reescribirlas. |
| VAL-003 | Topes de tamaño y número de elementos al abrir carpetas y paquetes. |
| VAL-004 | Instantes del historial y de las copias en UTC con RFC 3339, mostrados en la zona del usuario. |
| VAL-006 | Archivos recibidos de una segunda instancia: RF-016 y RF-022. |

## Criterios de éxito compartidos

- **OUT-009**. Un proyecto recupera sus diagramas, posiciones, estilos y metadatos sin pérdidas.
- **OUT-012**. Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- Decisiones que se trasladan al plan, conforme a la revisión independiente: modelo de datos y retención del historial de deshacer frente a los puntos de RF-010 (M-2, HALL-005), y esquema criptográfico de RF-083 con la clave guardada en el llavero según ADR-004 (L-2).
- En las referencias a CA-037b y CA-038a, citar «002 · CA-037b» y «002 · CA-038a» para distinguirlas de 011, 015 y 017 (REV-005).

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-024 | HU-002 | Pestañas | Cambiar de documento y recuperar su selección. |
| PAR-025 | HU-002 | Recientes | Reabrir desde la lista y explicar si el archivo ya no existe. Ver RF-095. |
| PAR-026 | HU-002 | Autoguardado | Activarlo y verificar el intervalo de RF-004 y el conflicto de RF-005. |
| PAR-027 | HU-002 | Cierre con cambios | Cancelar el cierre y conservar el trabajo. |
| PAR-028 | HU-002 | Sesión | Reabrir ventanas y pestañas según RF-006. |

## Diseño de interacción

Consultar [UX-002 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes y se contrastan en el plan (HALL-005). RF-095 a RF-098 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.

## Crear y ampliar proyectos (aprobado el 24-12-2026)

Concreta RF-020, RF-096 y RF-080. Aprobado por el promotor el 24-12-2026.

- **RF-020a**. «Nuevo proyecto…», en Inicio y en el menú de la aplicación, pide un nombre y una carpeta vacía, crea el manifiesto y abre el proyecto.
- **RF-020b**. Al abrir una carpeta con diagramas y sin `manifest.json`, ofrecer convertirla en proyecto y mostrar antes la lista de archivos que se incluirán. No se modifica ningún archivo existente: solo se añade el manifiesto. El diálogo ofrece las casillas «Conceder lectura» y «Conceder escritura», ambas desmarcadas (decisión del promotor, 26-12-2026). Sin marcar ninguna, el proyecto se abre restringido (RF-022); lo marcado lo valida y lo concede Go, y la escritura exige la lectura. Se aplican los topes y las validaciones de rutas del manifiesto; nada de fuera de la carpeta entra en él y los enlaces no se siguen.
- **RF-020c**. «Añadir al proyecto» incorpora documentos sueltos, con o sin ruta, a un proyecto abierto o a uno nuevo creado desde varios documentos. No sobrescribe un archivo existente sin confirmación.
- Los proyectos de solo lectura y en modo restringido no cambian.

Criterios: **CA-020a**, crear un proyecto en una carpeta vacía lo abre con escritura y una carpeta con contenido se rechaza sin tocarla. **CA-020b**, tras convertir, cada archivo previo conserva sus bytes y la única novedad es `manifest.json`; sin marcar las casillas el proyecto queda restringido y, al marcarlas, queda con exactamente los permisos marcados. **CA-020c**, incorporar sobre un archivo existente sin confirmar no escribe nada.

## Inicio, cierre y documento con ejemplo (aprobado el 27-12-2026)

Concreta RF-006, RF-007, RF-020 y RF-095. El promotor eligió el 27-12-2026 el comportamiento y la propuesta C de la maqueta.

- **RF-007a**. El menú Archivo ofrece «Cerrar» (Ctrl+W), que cierra el documento activo, y «Cerrar todo», que cierra todos los documentos y después los proyectos abiertos. Con cambios sin guardar se pregunta antes con el diálogo agrupado de RF-007, también con el cierre silencioso activado, que solo se aplica al cerrar la ventana. Cancelar, o un documento que no se pueda cerrar, deja abiertos los proyectos.
- **RF-007b**. Cerrar un proyecto lo retira del explorador, de la búsqueda y de los trabajos programados. No modifica ni borra sus archivos, sus permisos, su historial ni su entrada en recientes. Un proyecto con documentos abiertos no se puede cerrar.
- **RF-006a**. La pantalla «Bienvenida» se llama «Inicio». Al cerrar el último documento se muestra Inicio, y el menú Ver ofrece «Ir al inicio». El valor guardado de la preferencia no cambia.
- **RF-020d**. Al crear un documento se elige su lenguaje, explicado con un dibujo y una frase, y si empieza con un ejemplo pequeño (marcado por omisión) o en blanco. El ejemplo se escribe en el idioma de la aplicación y se dibuja sin errores. Mientras no se modifique, el documento no tiene cambios sin guardar: se cierra sin preguntar y la sesión lo vuelve a crear.
- **RF-095a**. En la lista de recientes, el botón de quitar está junto al nombre y dice «Quitar de recientes». Quitar no borra el archivo.

Criterios: **CA-007a**, con un proyecto abierto y un documento modificado, «Cerrar todo» pregunta; al cancelar no se cierra nada y al descartar quedan cerrados el documento y el proyecto, los archivos conservan sus bytes y se muestra Inicio. **CA-020d**, los cinco lenguajes en los cuatro idiomas crean un ejemplo que se analiza y se dibuja sin errores; cerrarlo sin tocarlo no pregunta, y tras modificarlo sí.
