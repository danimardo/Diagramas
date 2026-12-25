# Especificación de HU-013 · Conectores y credenciales

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-009 OBJ-011 · OUT-010 OUT-012 · Dependencias 001

## Escenarios de usuario y verificación

### HU-013 · Prioridad P1 propuesta

Como administrador de bases de datos, quiero consultar metadatos sin dejar contraseñas en el proyecto.

**Comprobación independiente**. **CA-BASE-013**. Conectar en lectura mediante controladores nativos u ODBC y funcionar sin guardar la contraseña.

### Casos límite y recuperación

Conectar a cada motor inicial sin guardar credenciales. Denegar la lectura del catálogo, reconectar con permisos adecuados y verificar que ningún secreto aparece en el proyecto ni en los registros.

## Requisitos y aceptación

El criterio de base y los resultados siguientes delimitan el comportamiento de esta historia.

- **HU-013 y HU-014**. Denegar permisos de lectura durante una consulta. Informar del alcance incompleto, permitir reconectar y comprobar que el proyecto y los registros no contienen credenciales. Un permiso insuficiente no implica que el objeto haya desaparecido.

**CA-CRED-01 · [ADR-004](../../docs/adr/004-credenciales.md)**. Ofrecer guardado voluntario en Credential Manager en la primera versión, y en Keychain o Secret Service al incorporar esos sistemas (DEC-022). Sin almacén disponible, pedir la contraseña para la sesión interactiva. Al cerrar y reabrir, comprobar que se vuelve a solicitar y que la configuración local solo contiene referencias opacas cuando se guarda. Ante un tiempo de espera agotado, cerrar la conexión y liberar los secretos.

### A-14 · Solo lectura, controladores y tiempos de espera

- **RF-121**. Cada conector ejecuta únicamente consultas de catálogo de un conjunto fijo por motor, parametrizadas y revisadas en el plan. Nunca ejecuta SQL proporcionado por la persona ni recibido en un proyecto. Con ODBC, usa solo las funciones de catálogo del controlador y ese mismo conjunto fijo. Cuando el motor lo permite, la sesión se abre en modo de solo lectura. SQLite se abre en modo de solo lectura y sin crear ni modificar archivos auxiliares; si el archivo no puede leerse así, se informa y no se abre. Si la credencial tiene permisos de escritura, se recomienda un usuario de solo lectura sin impedir la consulta.
- **CA-121 · EV-121**. Con un usuario con permisos de escritura en cada motor de TST-006, leer el catálogo y comprobar con la auditoría del servidor que solo se ejecutaron consultas del conjunto fijo. Abrir un archivo SQLite y comprobar que su contenido, su fecha y sus archivos auxiliares no cambian. Un proyecto con una consulta incrustada no la ejecuta.
- **RF-122**. Si falta el controlador nativo u ODBC que necesita una conexión, informar qué controlador falta, sin afectar a las demás conexiones (ADR-009). Valores iniciales propuestos de tiempo de espera: 15 s para conectar y 120 s para leer el catálogo, configurables por conexión. El plan los mide y los confirma. Al agotarse, cerrar la conexión y liberar los secretos (CA-CRED-01).
- **CA-122 · EV-122**. Configurar una conexión ODBC con un controlador no instalado y otra válida. La primera informa del controlador ausente y la segunda funciona. Simular un servidor que no responde: la conexión se cierra al agotar el tiempo y no quedan secretos en memoria según la prueba de redacción.

### M-11 · Clases de error

- **RF-123**. Clasificar cada fallo en una de estas clases, con su política: **conectividad** y **tiempo de espera** son transitorios y admiten reintentos (RF-CRED-03); **credenciales rechazadas** y **cuenta bloqueada o caducada** suspenden los intentos automáticos (RF-CRED-02); **TLS o certificado**, **controlador ausente o incompatible**, **versión de servidor no admitida** y **permisos insuficientes** requieren acción de la persona y no se reintentan; un fallo **desconocido** no se reintenta y se notifica.
- **CA-123 · EV-123**. Provocar un fallo de cada clase en los contenedores de TST-006 y comprobar su clasificación, su política de reintentos y que el aviso no contiene secretos.

### A-15 · Producción protegida y ámbito de la aceptación

- **RF-124**. La clase producción es una propiedad fija de cada categoría de entorno, independiente de su nombre, color o icono (RF-CONEX-02). Renombrar una categoría no cambia su clase. Sacar una conexión de una categoría de clase producción exige una confirmación que identifica la conexión. La aceptación de comprobaciones automáticas de RF-CONEX-03 vale para un par proyecto y conexión: aceptar en un proyecto no autoriza a otro que use la misma conexión global.
- **CA-124 · EV-124**. Aceptar las comprobaciones de una conexión global de producción en el proyecto A. El proyecto B, con la misma conexión, no consulta hasta aceptarlas. Renombrar «Producción» a «Pruebas»: la clase sigue siendo producción. Mover la conexión a una categoría de otra clase pide confirmación.

### Comprobaciones automáticas autorizadas · ACL-039

- **CA-CRED-02**. Abrir un proyecto compartido sin autorización local para la conexión. Verificar que la configuración recibida no inicia consultas externas. Activar [RF-059a](../014-ingenieria-inversa/spec.md) con autorización local y comprobar que solo se consulta el catálogo en lectura. Retirar el permiso y verificar que la siguiente comprobación no accede a la base ni expone secretos.

### Comprobaciones concurrentes · ACL-040

- **CA-CRED-03**. Mantener activa una lectura del catálogo hasta el siguiente intervalo de [RF-059b](../014-ingenieria-inversa/spec.md). Solicitar también una comprobación manual para esa conexión. Verificar que nunca hay dos comprobaciones simultáneas en ella y que otra conexión autorizada puede continuar. Repetir tras un fallo de lectura y comprobar que la conexión admite una nueva comprobación.

### Cierre durante una comprobación · ACL-041

- **CA-CRED-04**. Confirmar la salida durante una lectura programada según [RF-059c](../014-ingenieria-inversa/spec.md). Cancelar la lectura y liberar la conexión. Verificar que no queda un proceso de supervisión activo y que un resultado parcial no sustituye la referencia anterior ni se interpreta como una eliminación.

### Recuperación escalonada al reabrir · ACL-042

- **CA-CRED-05**. Reabrir con cuatro conexiones pendientes, dos habilitadas, una en pausa y otra sin permiso. Según [RF-059d](../014-ingenieria-inversa/spec.md), comprobar que las dos habilitadas inician sus lecturas de forma escalonada, separadas por el intervalo que fije el plan (valor inicial propuesto: 30 s) y que las demás no acceden al catálogo. Revocar el permiso de la segunda antes de su turno y verificar que no inicia la consulta.

### ACL-051 · Fallos y recuperación de comprobaciones programadas

Opción C aprobada el 19 de diciembre de 2026. Complementa ACL-039 a ACL-043.

- **RF-CRED-01**. Distinguir fallos de conectividad, rechazo de credenciales y permisos insuficientes. Para fallos transitorios de conexión, permitir configurar reintentos con esperas progresivas. Antes de cada intento, comprobar horario, pausa, autorización y ausencia de otra consulta en la misma conexión. Detener los reintentos al cerrar la aplicación.
- **RF-CRED-02**. Si el servidor rechaza las credenciales, suspender los intentos automáticos con esas credenciales, incluidos los del siguiente intervalo programado. Ante permisos insuficientes, identificar la lectura denegada sin tratarla como un fallo transitorio de red. Notificar el fallo y la recuperación sin divulgar secretos. La suspensión se levanta cuando la persona introduce o guarda credenciales nuevas, o cuando inicia una comprobación manual y confirma expresamente reutilizar las rechazadas (M-10).
- **CA-CRED-06**. Simular una interrupción de red y comprobar que las esperas aumentan según la configuración. Pausar la conexión antes del siguiente intento y verificar que no se consulta el catálogo. Repetir al salir del horario permitido y al cerrar la aplicación.
- **CA-CRED-07**. Rechazar una contraseña y comprobar que el siguiente intervalo no vuelve a enviarla. Corregir las credenciales y repetir la comprobación con permisos de lectura insuficientes. Verificar que se identifica el nuevo problema y que solo se anuncia la recuperación completa cuando la consulta autorizada vuelve a completarse.

### ACL-052 · Política de reintentos por conexión

Opción C aprobada el 19 de diciembre de 2026. Concreta ACL-051.

- **RF-CRED-03**. Ante un fallo transitorio de conexión, realizar por defecto hasta tres reintentos con esperas sucesivas de 1, 5 y 15 minutos desde el fallo anterior. Permitir configurar por conexión el número de reintentos y sus esperas, o desactivarlos. Al recuperar el acceso, cancelar los reintentos pendientes de ese fallo. Al agotarlos o desactivarlos, mantener el calendario ordinario y las restricciones de RF-CRED-01 y RF-CRED-02.
- **CA-CRED-08**. Con horario permitido y sin otra comprobación programada durante la prueba, simular fallos inmediatos desde las 09:00. Verificar intentos a las 09:01, 09:06 y 09:21 y ausencia de un cuarto reintento. Repetir con éxito a las 09:06 y comprobar que se cancela el intento de las 09:21.
- **CA-CRED-09**. Desactivar los reintentos en una conexión y configurar dos esperas de 2 y 6 minutos en otra. Provocar un fallo de red en ambas. Verificar que la primera espera a su siguiente comprobación ordinaria y que la segunda respeta sus propias esperas. Comprobar que ninguna vuelve a enviar automáticamente credenciales rechazadas.

### ACL-053 · Coincidencia de reintentos y comprobaciones programadas

Opción C aprobada el 19 de diciembre de 2026. Concreta ACL-040 y ACL-052.

- **RF-CRED-04**. Si llega una comprobación ordinaria de la misma conexión mientras queda un reintento pendiente, realizar una sola lectura en el turno ordinario. Esa lectura sustituye al siguiente reintento y cuenta dentro del límite del ciclo de fallo activo. No reiniciar el contador por la coincidencia ni desplazar los siguientes turnos ordinarios. Si ya hay una lectura en curso, compartir su resultado sin iniciar otra ni contarla dos veces.
- **CA-CRED-10**. Con comprobaciones cada 15 minutos, simular fallos inmediatos a las 09:00, 09:01 y 09:06. La lectura ordinaria de las 09:15 sustituye al tercer reintento previsto para las 09:21. Si falla, el ciclo queda agotado. Si tiene éxito, registrar la recuperación una sola vez. En ambos casos, omitir la lectura de las 09:21 y mantener el turno ordinario de las 09:30.
- **CA-CRED-11**. Mantener una lectura de reintento en curso al llegar el turno ordinario. Comprobar que solo se consulta el catálogo una vez, se registra un único resultado y se conserva el siguiente turno programado.

### ACL-054 · Comprobación manual durante un fallo

Opción C aprobada el 19 de diciembre de 2026. Complementa ACL-051 a ACL-053.

- **RF-CRED-05**. Atender inmediatamente una solicitud manual autorizada si no hay una consulta activa en esa conexión. Si existe una en curso, mostrar su progreso sin iniciar otra. Si la comprobación manual tiene éxito, cancelar los reintentos pendientes del fallo. Si falla, conservar el contador y los horarios previstos sin consumir ni reiniciar reintentos. Mantener las restricciones de RF-CRED-02 ante credenciales rechazadas o permisos insuficientes.
- **CA-CRED-12**. Tras fallos de red a las 09:00 y 09:01, solicitar una comprobación manual a las 09:03. Si vuelve a fallar la conexión, mantener el segundo reintento a las 09:06. Repetir con éxito manual y verificar que se cancela el reintento y se conserva el siguiente turno ordinario.
- **CA-CRED-13**. Solicitar una comprobación manual durante un reintento activo. Mostrar el progreso de esa lectura y contabilizar un único intento. Si el servidor rechaza las credenciales, verificar que los turnos posteriores no las reenvían automáticamente.

### ACL-055 · Credenciales no disponibles en comprobaciones automáticas

Opción C aprobada el 19 de diciembre de 2026. Complementa ADR-004 y ACL-051.

- **RF-CRED-06**. Si una comprobación automática requiere credenciales y no hay credenciales disponibles para la sesión ni en el almacén seguro, omitir la consulta y mostrar un aviso sin abrir diálogos ni quitar el foco. Desde el aviso, permitir introducirlas para la sesión o, con consentimiento explícito, guardarlas en el almacén seguro del sistema. Si el almacén no está disponible, ofrecer el uso durante la sesión.
- **CA-CRED-14**. Mientras el usuario edita, iniciar una comprobación programada sin credenciales disponibles. Verificar que se conserva el foco, se muestra el aviso y no se intenta conectar ni se programan reintentos de red. Cerrar el aviso sin introducir credenciales y comprobar que el modelo permanece intacto.
- **CA-CRED-15**. Abrir el aviso, proporcionar credenciales solo para la sesión y comprobar el acceso en lectura. Cerrar la sesión y verificar que las credenciales ya no están disponibles. Repetir con guardado voluntario y comprobar que la siguiente sesión puede recuperarlas del almacén seguro sin exponerlas en el proyecto, los avisos o los registros.

### ACL-056 · Organización y reutilización de conexiones

Opción C aprobada el 19 de diciembre de 2026. Complementa ADR-004 y ACL-055.

- **RF-CONEX-01**. Permitir definir conexiones propias de un proyecto y mantener una biblioteca global del usuario para reutilizar conexiones entre proyectos. Organizar las conexiones con carpetas, etiquetas y favoritos. Identificar visualmente el entorno mediante un nombre legible sin depender solo del color. Permitir reutilizar credenciales guardadas voluntariamente en el almacén seguro del sistema según ADR-004.
- **CA-CONEX-01**. Crear una conexión exclusiva de un proyecto y otra global. Clasificarlas por carpeta y etiqueta, marcar una como favorita y distinguir desarrollo de producción sin usar el color. Abrir un segundo proyecto y comprobar que la conexión global está disponible y que la exclusiva del primero no aparece en su biblioteca.
- **CA-CONEX-02**. Usar una conexión global autorizada en dos proyectos con una credencial guardada en el almacén seguro. Comprobar que ninguno contiene el secreto. Retirar la credencial y abrir una sesión nueva. Ante una comprobación automática sin credenciales disponibles, aplicar RF-CRED-06.

### ACL-057 · Identificación de entornos y avisos de producción

Opción C aprobada el 19 de diciembre de 2026. Amplía ACL-056.

- **RF-CONEX-02**. Permitir personalizar las categorías de entorno, sus colores, iconos y etiquetas. Mantener visible la identificación del entorno activo y actualizarla al cambiar de conexión. Permitir configurar advertencias antes de conectarse a producción. Mantener el acceso de solo lectura en todos los entornos.
- **RF-CONEX-02a**. Las categorías se gestionan desde la aplicación: crear una con nombre, etiqueta, color, icono y clase; personalizar nombre, etiqueta, color, icono y aviso de las existentes; y borrar las que ninguna conexión use. La clase se elige al crear y no cambia (RF-124). Una categoría en uso, por una conexión global o de cualquier proyecto, no se borra. Tampoco la única que quede.
- **CA-CONEX-04**. Configurar desarrollo, pruebas, preproducción y producción. Alternar entre conexiones de dos proyectos y comprobar que el indicador persistente corresponde a la conexión activa. Personalizar una categoría y verificar que su etiqueta sigue siendo legible.
- **CA-CONEX-05**. Activar la advertencia y solicitar una conexión manual a producción. Comprobar que el aviso identifica el entorno antes de abrir la conexión. Desactivar la advertencia y repetir. Verificar que se mantienen los controles de permisos y solo lectura.

### ACL-058 · Comprobaciones automáticas en producción

Opción C aprobada el 19 de diciembre de 2026. Complementa ACL-039 a ACL-042 y ACL-057.

- **RF-CONEX-03**. Mantener desactivadas por defecto las comprobaciones automáticas en producción. Para activarlas, mostrar una advertencia inicial que identifique la conexión y el entorno, y exigir aceptación explícita para esa conexión y sus horarios autorizados. Permitir suspenderlas temporalmente. Aplicar estos controles al abrir el proyecto, en cada turno programado, al recuperar comprobaciones pendientes y antes de reintentar.
- **CA-CONEX-06**. Configurar dos conexiones de producción. Cancelar la activación en la primera y comprobar que ninguna inicia consultas automáticas. Aceptar después la activación de la primera y verificar que solo esa conexión consulta dentro del horario autorizado. Cambiar a producción una conexión que tenía programación en pruebas y comprobar que requiere autorización de producción.
- **CA-CONEX-07**. Suspender una conexión de producción durante la espera de un reintento. Comprobar que no se conecta durante la pausa ni fuera del horario permitido tras reanudarla. Dentro del horario, verificar que se mantienen los controles de lectura y credenciales.

### ACL-059 · Vigencia de la autorización al editar conexiones de producción

Opción C aprobada el 19 de diciembre de 2026. Amplía ACL-058.

- **RF-CONEX-04**. Al guardar cambios sensibles en una conexión de producción autorizada, invalidar la autorización de comprobaciones automáticas y exigir una nueva aceptación explícita antes de reanudarlas. Son sensibles los cambios de servidor, instancia, puerto, base de datos, ruta del archivo SQLite, DSN o cadena ODBC, controlador, usuario, referencia de credencial, método de autenticación o entorno. Conservar la autorización ante cambios exclusivamente visuales, de nombre descriptivo o de etiquetas. Al cambiar el destino, la credencial guardada no se envía al nuevo destino sin confirmarlo, los avisos pendientes se marcan como del destino anterior y el resultado de una lectura que estaba en curso se descarta (A-16).
- **CA-CONEX-08**. Partir de una conexión autorizada y modificar cada campo sensible por separado. Comprobar que la apertura, los turnos programados, las comprobaciones pendientes y los reintentos no inician lecturas con la autorización anterior. Revisar el destino actualizado y autorizarlo de nuevo. Verificar que se respetan los horarios y las pausas.
- **CA-CONEX-08a**. Cambiar el servidor mientras una lectura está en curso. Su resultado no actualiza la referencia. La credencial guardada no se envía al nuevo servidor hasta confirmarlo y los avisos anteriores aparecen marcados como del destino anterior.
- **CA-CONEX-09**. Cambiar el nombre descriptivo, la etiqueta, el icono y el color sin cambiar el entorno ni el destino. Verificar que el siguiente turno autorizado mantiene su programación y no requiere una nueva aceptación.

### ACL-060 · Consultas compartidas entre proyectos

Opción C aprobada el 19 de diciembre de 2026. Amplía ACL-040 y ACL-056.

- **RF-CONEX-05**. Agrupar las comprobaciones programadas coincidentes de proyectos que usan la misma conexión global cuando una lectura del catálogo pueda atenderlas respetando el destino, la identidad y los permisos efectivos. Reutilizar los metadatos compatibles sin ampliar el acceso de ningún proyecto. Comprobar la autorización, el horario y las pausas de cada solicitud antes de agruparla. Atender las solicitudes incompatibles autorizadas por separado, sin consultas simultáneas sobre la misma conexión. Dos solicitudes son compatibles si coinciden la conexión, el destino efectivo, la identidad y los filtros de catálogo. Los metadatos compartidos solo existen durante esa lectura: no se crea una caché común persistente y cada proyecto guarda solo lo que admiten sus filtros. El estado de reintentos y suspensión es por conexión, y la autorización, por proyecto y conexión (A-18).
- **CA-CONEX-10**. Programar dos proyectos autorizados para leer el mismo catálogo a la misma hora. Verificar que se realiza una sola lectura. Repetir con un proyecto en pausa y comprobar que no recibe resultados ni actualiza su referencia. Repetir con permisos incompatibles y comprobar que no se reutilizan metadatos entre ambos proyectos.

### ACL-063 · Fallo de una lectura compartida

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita multiplicar la carga del servidor por el número de proyectos.

- **RF-ACL-063**. Ante un fallo de conectividad de una lectura agrupada, mantener un solo ciclo de reintentos para la conexión. Volver a comprobar la elegibilidad de cada proyecto antes de entregarle resultados. Aplicar ACL-051 si cambia la causa del fallo.
- **CA-ACL-063**. Interrumpir una consulta compartida por dos proyectos y pausar uno antes del reintento. Comprobar que solo hay un reintento y que solo el proyecto habilitado recibe el resultado.

## Criterios de éxito compartidos

- **OUT-010**. Se generan diagramas desde los cinco motores iniciales sin modificar sus bases de datos.
- **OUT-012**. Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros.

## Dependencias y límites

- 017 integra los resultados. Cada responsable mide rendimiento, accesibilidad y seguridad desde su primera entrega. La integración con 013 incluye SQL Server, PostgreSQL, MySQL, MariaDB y SQLite. Los ocho motores posteriores de PI-001 quedan fuera.
- Aristas de verificación (A-8): CA-CRED-02 a CA-CRED-05 verifican RF-059a a RF-059d de [014](../014-ingenieria-inversa/spec.md) y se cierran cuando 014 está integrado.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 013 |
|---|---|
| LOG-004 | Registro de actividad de conexiones separado, con una entrada por lectura, 90 días de retención y consulta desde Datos. Sin credenciales, cadenas de conexión ni datos. |
| TST-006 | SQL Server, PostgreSQL, MySQL y MariaDB en contenedores Docker locales con versión fijada, esquema sintético, usuario de solo lectura y usuario sin permisos. SQLite con el controlador integrado. |
| VAL-003 y VAL-004 | Topes de objetos y tamaño del catálogo leído. Horarios con zona IANA e instantes en UTC. |

## Diseño de interacción

Consultar [UX-013 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-121 a RF-124 y CA-CONEX-08a son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
