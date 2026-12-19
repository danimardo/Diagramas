Existe este software :
"https://github.com/dquinteros/diagrams/releases"
 Y creo que tiene licencia abierta. Entonces a mí me gustaría A partir de él, crear un fichero historias.md con las historias de usuario y las especificaciones para replicar lo que hace este software.. Porque quiero mejorar este software, que haga lo mismo, pero mejorarlo. Y que sea una aplicación hecha con Wails.
Quiero que la aplicación funcione tal cual funciona esta, pero que a mayores por línea de comandos se pueda mandarle un fichero y que lo saque a PNG o a SVG o a PDF.

## Visión y decisiones transversales · 18-12-2026

El texto inicial se conserva como origen de la idea. La [intención aprobada PI-001](.specify/memory/product-intent.md) fija propósito, alcance, exclusiones y resultados. Diagramas será una herramienta pública Apache-2.0 con identidad propia para arquitectura de software, programación, BI y bases de datos. El escritorio y la CLI procesarán documentos locales sin conexión.

El [mapa de las 17 funcionalidades](docs/governance/feature-map.md) organiza la primera versión y sus dependencias. La [arquitectura](ARCHITECTURE.md) enlaza las doce decisiones aceptadas. El promotor aprobó en el chat la generación de este conjunto documental el 18-12-2026 mediante «ok». La implementación requiere su propio alcance aprobado.

### Acuerdos antes del traspaso a cada diseño

| Decisiones | Resultado acordado |
|---|---|
| ADR-001 y ADR-006 | Compartir el núcleo Go entre Wails y la CLI. Admitir motores nativos y web intercambiables con ejecución sin pantalla. |
| ADR-002 y ADR-003 | Proyecto portable como carpeta o archivo comprimido .diagramas, con manifiesto JSON versionado. Los archivos son la fuente de verdad. SQLite local usa SQL directo parametrizado sin ORM para preferencias, recientes, índices, sesión e historial. |
| ADR-004 y ADR-009 | Credenciales opcionales en el almacén seguro del sistema. Conectores nativos Go preferentes y ODBC complementario. Consultar solo metadatos de lectura y generar migraciones sin ejecutarlas. |
| ADR-005, ADR-007 y ADR-008 | Detectar conflictos al guardar, sin vigilancia permanente ni fusión automática. Modificar fragmentos y confirmar regeneraciones tras ver diferencias. Mantener historial entre sesiones, recuperación, comparación y retención configurable. |
| ADR-010 | Primera versión en Windows x64 (DEC-022). Después, macOS Apple Silicon ARM64 y Linux x64; macOS Intel no está planificado. Instalador convencional completo o solo CLI. Firma propia inicial y preparación para certificados oficiales. |
| ADR-011 | Controles rápidos, por impacto y completos. Seguimiento diario de versiones mantenidas, avisos por GitHub y correo al responsable y bloqueo de publicaciones con vulnerabilidades graves o críticas pendientes. |
| ADR-012 | Claude Code como único agente de desarrollo. Coordinación con aislamiento por escritor, revisión crítica e integración verificable. |

### Secuencias · PI-001 v1.1.0 · DEC-021

La funcionalidad 007 permitirá importar, editar, convertir, exportar y reabrir secuencias en la sintaxis original de Diagrams, Mermaid y PlantUML. El núcleo Go compartirá el modelo semántico. Si una conversión puede perder información, se mostrarán las diferencias antes de pedir confirmación.

El adaptador Go funcionará sin Java. El usuario podrá seleccionar el motor oficial instalado localmente en modo SANDBOX. La versión de referencia para validar la integración es [PlantUML 1.2026.10](https://github.com/plantuml/plantuml/releases/tag/v1.2026.10). Se mantienen fuera del alcance Graphviz y los demás tipos de PlantUML. Véanse OBJ-003, OUT-003 y NOBJ-010 en [PI-001](.specify/memory/product-intent.md).

### Fuentes vigentes y seguimiento

Antes de transferir una decisión, cotejar cada requisito con su destino y conservar el identificador. Cuando se acepte el traspaso, enlazar aquí la especificación vigente para comportamiento y el plan o contrato para diseño. Sustituir el resumen transferido por referencias para evitar reglas divergentes. A esta fecha no hay especificaciones ni planes transferidos.

- [Propuesta de constitución](docs/governance/constitution-proposal.md) y [revisión de planes](docs/governance/architecture-check.md).
- [Instrucciones comunes](AGENTS.md), [entrada de Claude Code](CLAUDE.md) y [coordinación](docs/governance/agent-orchestration.md).
- [Estrategia de pruebas](TESTING.md), [calidad](docs/governance/quality-gates.md), [seguridad y distribución](docs/governance/security-maintenance.md) y [riesgos pendientes](docs/governance/risks.md).

## Refinamiento de requisitos · CAMBIO-001

Revisión de 18 de diciembre de 2026. La entrevista ha concluido. Quedan pendientes el cierre de la revisión y el traspaso a Spec Kit. Las decisiones de la entrevista y las propuestas técnicas tienen estados distintos.

### Alcance y conservación

El texto precedente se conserva íntegro, en su orden y ubicación originales. Base de Historias.md con SHA-256 `6EE996342B31F6B723E4239295E1F49C6380353C197AA4D4C66155DD4763EBB8`. Esta revisión solo añade secciones.

| Origen | Contenido conservado o evidencia | Desarrollo |
|---|---|---|
| ORIG-001 | Petición de replicar la referencia | HU-001 y HU-017, con inventario pendiente |
| ORIG-002 | Conversión por línea de comandos a PNG, SVG y PDF | HU-011 y HU-012 |
| ORIG-003 | Visión y ADR-001 a ADR-012 de [arquitectura](ARCHITECTURE.md) | Las 17 historias y sus dependencias |
| ORIG-004 | Secuencias y DEC-021 | HU-007 y HU-010 |
| ORIG-005 | [PI-001](.specify/memory/product-intent.md) y [constitución](.specify/memory/constitution.md) | OBJ y OUT de cada historia |
| ORIG-006 | Respuestas de la entrevista de refinamiento del 18 de diciembre de 2026 | PREG-001 a PREG-090 |

Arquitectos, programadores, equipos de BI y especialistas en bases de datos necesitan editar diagramas, revisar cambios y generar documentación sin depender de un servicio. Las automatizaciones necesitan resultados reproducibles y fallos identificables. La distribución es pública e independiente de Becall, bajo Apache-2.0. Las 17 restricciones CON de PI-001 siguen vigentes. Las preferencias pendientes no se convierten en obligaciones.

Quedan fuera las cuentas y la nube propias, la telemetría, la edición colaborativa en tiempo real, IA, clientes web y móviles, Visio, PowerPoint, Graphviz y PlantUML fuera de secuencias. Las conexiones externas requieren una acción del usuario. La edición y la exportación locales funcionan sin conexión.

Una **fuente** contiene el texto editable. Una **vista** presenta un documento sin duplicarlo. Un **borrador** protege trabajo pendiente y un **punto de historial** permite volver a una revisión. Una **copia** permite recuperar el proyecto fuera del almacén local. Un **grupo** reúne cambios que perderían coherencia si se aplicaran por separado.

### Cómo leer el registro

Cada HU corresponde al número del [mapa de funcionalidades](docs/governance/feature-map.md). Hereda sus objetivos, resultados y dependencias. El criterio base de cada historia procede del mapa. La fuente de comportamiento sigue siendo Historias.md junto con PI-001 y la constitución hasta aceptar el traspaso individual. Ninguna de las 17 historias se declara transferida.

Cada entrada DEC recoge una decisión aprobada en la entrevista. El número de PREG identifica la respuesta dentro de ORIG-006 y coincide con el de RF o RNF, CA y EV. La decisión suma 21 a ese número para conservar el registro anterior. La historia que contiene la entrada fija su contexto y destino. El análisis resume el compromiso técnico del agente. La letra elegida es la evidencia del usuario. Las alternativas se sintetizan sin reconstruir opciones literales ausentes.

Los criterios son verificaciones futuras. Para cada EV se conservarán entrada, plataforma, versión, acción, salida y diferencias frente al resultado esperado. En cambios persistentes se cotejarán fuente e historial antes y después de éxito, cancelación, fallo y reapertura. En CLI se capturarán también salida estándar, errores, código y archivos. Las comprobaciones de escritorio requieren evidencia nativa. Se reconsiderará una decisión si contradice una restricción o falla su escenario, con revisión humana antes de cambiar el comportamiento.

### HU-001 · Infraestructura, Wails y sistema de diseño

Como autor, quiero abrir la aplicación en mi idioma y con mi tema para trabajar sin depender de una marca.

OBJ-013 OBJ-014 · OUT-015 OUT-016 · Dependencias —

**CA-BASE-001**. Arrancar una ventana con un enlace Go y comprobar teclado y temas sin activos corporativos.

#### DEC-022 · Referencia funcional

- PREG-001 · Elección C · Aprobada
- **RF-001**. Inventariar Diagrams v0.0.4 (093a4f9), contrastar main, incidencias y solicitudes públicas. Elevar cada mejora adicional a decisión humana.
- **CA-001 · EV-001**. Ante una novedad de main, identificar origen y diferencia. Solo las capacidades aceptadas cuentan para la paridad.
- Análisis del agente. La etiqueta sola no descubre mejoras posteriores.

#### DEC-090 · Idiomas

- PREG-069 · Elección C · Aprobada
- **RF-069**. Ofrecer español, inglés, portugués y francés desde la primera versión, con detección inicial del sistema, selección manual y traducciones ampliables. Conservar el contenido del usuario y las novedades en español con aviso traducido.
- **CA-069 · EV-069**. Cambiar idioma y comprobar que el código del documento se conserva. Verificar primer inicio en cada idioma y disponibilidad del aviso sin red.
- Análisis del agente. Dos idiomas dejarían fuera a usuarios lusófonos y francófonos.

### HU-002 · Persistencia, proyectos e historial

Como autor, quiero recuperar mis proyectos y borradores para continuar tras un cierre inesperado.

OBJ-008 OBJ-011 · OUT-009 OUT-012 · Dependencias 001

**CA-BASE-002**. Abrir carpeta y .diagramas, guardar, detectar conflicto externo y restaurar una versión sin depender de la base original.

#### DEC-023 · Guardado

- PREG-002 · Elección C · Aprobada
- **RF-002**. Usar guardado manual por defecto (Ctrl+S o Cmd+S). Permitir activar guardado automático en Ajustes. Mantener recuperación independiente en SQLite.
- **CA-002 · EV-002**. Con guardado manual, editar y esperar. El archivo queda intacto y el borrador se recupera.
- Análisis del agente. Guardar siempre modificaría archivos de Git al experimentar.

#### DEC-024 · Sintaxis inválida

- PREG-003 · Elección C · Aprobada
- **RF-003**. Permitir guardar manualmente texto incorrecto. Suspender el guardado automático del original durante errores de sintaxis y seguir recuperando borradores.
- **CA-003 · EV-003**. Introducir un error y comprobar que el original no cambia automáticamente. Señalar la última escena válida como desactualizada si no se puede interpretar con seguridad. Ver PREG-052.
- Análisis del agente. Bloquear todo guardado impediría conservar trabajo incompleto.

#### DEC-025 · Frecuencia

- PREG-004 · Elección C · Aprobada
- **RF-004**. Ofrecer 5, 10, 30, 60 o 120 s de inactividad para guardar, inicialmente 30 s. Actualizar el borrador cada 5 s con cambios, incluso en escritura continua, en segundo plano.
- **CA-004 · EV-004**. Con temporizador controlado, verificar el límite antes y después de 30 s. Sin cambios no se escribe. Con escritura continua se actualiza el borrador.
- Análisis del agente. Un único temporizador dejaría sin protección la edición continua.

#### DEC-026 · Conflicto externo

- PREG-005 · Elección C · Aprobada
- **RF-005**. Comparar al guardar, sin vigilancia permanente. Suspender el guardado automático afectado y mantener un aviso. Permitir sobrescribir con confirmación, recargar, guardar como o cancelar.
- **CA-005 · EV-005**. Cambiar el archivo externamente y cancelar. Se mantienen los cambios locales y la recuperación. Si vuelve a cambiar antes de sustituirlo, repetir la comprobación.
- Análisis del agente. Un diálogo inmediato interrumpiría otros documentos.

#### DEC-027 · Inicio

- PREG-006 · Elección C · Aprobada
- **RF-006**. Restaurar por defecto proyectos, ventanas, pestañas en orden, documento activo, cursor, selección, zoom, posición, paneles y navegación. Ofrecer inicio en bienvenida.
- **CA-006 · EV-006**. Reabrir tras interrupción. Ofrecer recuperar cambios antes de descartarlos o sobrescribir. Respetar las pantallas disponibles.
- Análisis del agente. La bienvenida obligatoria pierde el contexto anterior.

#### DEC-028 · Cierre

- PREG-007 · Elección C · Aprobada
- **RF-007**. Agrupar cambios en un diálogo. Permitir guardar todos o seleccionados, mantener borradores, descartar con confirmación o cancelar. Ofrecer cierre silencioso con borradores persistentes.
- **CA-007 · EV-007**. Cerrar con documentos sin nombre y con ruta. En modo silencioso recuperar ambos sin alterar originales. Si falla la protección, aplicar PREG-008.
- Análisis del agente. Preguntar por pestaña dificulta revisar el conjunto.

#### DEC-029 · Recuperación degradada

- PREG-008 · Elección C · Aprobada
- **RF-008**. Si falla SQLite, mantener la edición, advertir de forma persistente, reintentar y ofrecer copia de emergencia en otra ubicación. Inhabilitar el cierre silencioso mientras haya cambios sin proteger.
- **CA-008 · EV-008**. Simular disco lleno. El indicador no afirma que se guardó. Verificar copia de emergencia y recuperación posterior.
- Análisis del agente. Bloquear la edición impediría rescatar trabajo.

#### DEC-030 · Retención

- PREG-009 · Elección C · Aprobada
- **RF-009**. Configurar máximos iniciales de 90 días, 100 versiones por documento y 1 GB global. Limpiar primero versiones automáticas antiguas. Proteger borradores sin guardar y puntos manuales hasta eliminación expresa.
- **CA-009 · EV-009**. Superar cada límite. Si solo quedan objetos protegidos, avisar sin borrarlos.
- Análisis del agente. Un único límite no controla antigüedad y volumen.

#### DEC-031 · Versiones

- PREG-010 · Elección C · Aprobada
- **RF-010**. Crear versión al guardar manualmente con cambios, cada cinco minutos de edición con cambios y antes de reorganizar todo, importar, sustituir, regenerar, convertir, restaurar o recargar. Admitir puntos manuales sin duplicar contenido.
- **CA-010 · EV-010**. Editar cinco minutos y restaurar otra revisión. Comprobar que se conserva el estado anterior y que los borradores de 5 s no agotan el historial.
- Análisis del agente. Versionar cada borrador agotaría la retención.

#### DEC-034 · Unidad de guardado

- PREG-013 · Elección C · Aprobada
- **RF-013**. Ctrl+S guarda el documento activo con fuente, posiciones, estilos y metadatos. Ctrl+Shift+S guarda todo. Usar Cmd en macOS. Señalar cambios por pestaña y separar el atajo de Guardar como.
- **CA-013 · EV-013**. Con tres documentos modificados, guardar uno y reabrir el proyecto desde otro perfil. Los otros dos siguen pendientes en la sesión original. Repetir en carpeta y paquete.
- Análisis del agente. Guardar todo siempre publicaría cambios ajenos al documento activo.

#### DEC-035 · Guardado múltiple

- PREG-014 · Elección C · Aprobada
- **RF-014**. Comprobar conflictos y permisos antes de escribir. Ofrecer guardar disponibles, resolver o cancelar. Informar el resultado real por documento y retener borradores de fallos.
- **CA-014 · EV-014**. Con ocho disponibles, un conflicto y un permiso denegado, cancelar no escribe. Guardar disponibles no marca los otros dos como guardados. Respetar grupos de PREG-089.
- Análisis del agente. La cancelación universal bloquearía documentos independientes.

#### DEC-036 · Espacio multiproyecto

- PREG-015 · Elección C · Aprobada
- **RF-015**. Abrir varios proyectos y archivos independientes en una o varias ventanas. Mostrar jerarquía lateral y pertenencia de cada pestaña. Restaurar el contexto.
- **CA-015 · EV-015**. Abrir dos documentos homónimos de proyectos distintos y distinguirlos al cambiar de ventana y reiniciar.
- Análisis del agente. Una sola ventana por proyecto limita las comparaciones.

#### DEC-037 · Vistas sincronizadas

- PREG-016 · Elección C · Aprobada
- **RF-016**. Mantener una fuente en memoria por documento, con cambios e historial compartidos. Cada vista controla cursor, selección, zoom y desplazamiento.
- **CA-016 · EV-016**. Editar en una ventana y guardar en otra. Ambas reflejan contenido y estado de guardado sin mover sus respectivos cursores.
- Análisis del agente. Copias independientes generarían conflictos internos.

#### DEC-039 · Distribución local

- PREG-018 · Elección C · Aprobada
- **RF-018**. Conservar localmente preferencias globales y específicas por proyecto y configuración de monitores. Reubicar ventanas fuera de pantalla y permitir recuperar la distribución previa.
- **CA-018 · EV-018**. Desconectar dos monitores y reabrir. Todo queda accesible sin cambiar archivos compartidos. Reconectar y recuperar la distribución.
- Análisis del agente. Guardar geometría personal en el proyecto crea cambios ajenos al contenido.

#### DEC-040 · Alcances de guardado

- PREG-019 · Elección C · Aprobada
- **RF-019**. Guardar todo abarca la aplicación. Guardar proyecto abarca el seleccionado. Guardar ventana abarca los documentos de la activa. Deduplicar por documento.
- **CA-019 · EV-019**. Abrir vistas repetidas en dos ventanas y un archivo suelto. Comprobar una escritura por identidad y alcance elegido.
- Análisis del agente. Un único alcance no cubre proyectos simultáneos.

#### DEC-041 · Documento independiente

- PREG-020 · Elección C · Aprobada
- **RF-020**. Ctrl+N solicita tipo y crea un documento sin ruta con nombre provisional y recuperación. Pedir ubicación al primer guardado. Permitir incorporarlo a un proyecto o crear uno desde varios documentos.
- **CA-020 · EV-020**. Tras reiniciar, recuperar Sin título 1. Al incorporarlo conservar fuente, estilos, posiciones e historial local.
- Análisis del agente. Obligar a crear un proyecto retrasa bocetos independientes.

#### DEC-042 · Archivos externos

- PREG-021 · Elección C · Aprobada
- **RF-021**. Ofrecer copiar por defecto, mover o vincular. Identificar vínculos y destinos rotos, permitir relocalizar e incluir el recurso en el paquete con confirmación. Editar un vínculo afecta al original.
- **CA-021 · EV-021**. Mover externamente un destino. Reparar la ruta y comprobar que la inclusión en el paquete exige consentimiento.
- Análisis del agente. Copiar siempre impediría compartir un esquema vivo.

#### DEC-043 · Confianza local

- PREG-022 · Elección C · Aprobada
- **RF-022**. Abrir proyectos de terceros restringidos. Permitir revisar recursos, conceder lectura y escritura por separado, recordar y revocar permisos locales. Prohibir ejecución automática de scripts, comandos y migraciones.
- **CA-022 · EV-022**. Editar contenido interno sin autorizar una ruta de red. Revocar acceso y trasladar el proyecto a otro equipo. La confianza no viaja.
- Análisis del agente. Confiar en permisos incluidos en el proyecto expondría recursos privados.

#### DEC-066 · Estilos independientes

- PREG-045 · Elección C · Aprobada
- **RF-045**. Guardar por defecto en SQLite. Ofrecer nombre.extensión.diagramas.json portable, opción global de generación y reconocimiento automático. Integrar propiedades al incorporar a proyecto.
- **CA-045 · EV-045**. Compartir la fuente y el complemento, reabrir en otro equipo y verificar posiciones sin metadatos propietarios añadidos a la fuente.
- Análisis del agente. Solo SQLite impide compartir presentación.

#### DEC-067 · Diferencias visuales

- PREG-046 · Elección C · Aprobada
- **RF-046**. Comparar los valores locales y compartidos. Si difieren, previsualizar y elegir configuración local, compartida, solo estilos, solo posiciones o cancelar. Preservar el estado anterior.
- **CA-046 · EV-046**. Conservar lo local sin sobrescribir el complemento. Si ambas versiones coinciden no abrir diálogo.
- Análisis del agente. Elegir siempre una fuente descartaría trabajo de otra persona.

#### DEC-101 · Versiones de proyecto

- PREG-080 · Elección C · Aprobada
- **RF-080**. Versionar formato y producto por separado. Conservar propiedades desconocidas si es seguro. Abrir en lectura si la edición es incompatible y la lectura es viable. Respaldar antes de migrar e informar del efecto.
- **CA-080 · EV-080**. Abrir un formato posterior sin sobrescribirlo. Cancelar una migración irreversible antes de aplicarla y comprobar el original.
- Análisis del agente. Rechazar toda versión posterior impide lectura compatible.

#### DEC-102 · Copias

- PREG-081 · Elección C · Aprobada
- **RF-081**. Ofrecer copias manuales y programables. Por defecto una diaria por proyecto abierto modificado y las diez últimas por proyecto. Destino local, externo o de red accesible. Verificar SHA-256 y restaurar como proyecto independiente por defecto.
- **CA-081 · EV-081**. Modificar un proyecto, verificar la copia, detectar corrupción y comprobar que la restauración no reemplaza el original. No usar nube propia.
- Análisis del agente. El historial local no protege ante pérdida de su almacenamiento.

#### DEC-103 · Contenido de copia

- PREG-082 · Elección C · Aprobada
- **RF-082**. Incluir documentos internos, diagramas, estilos y configuración visual. Archivos vinculados y definiciones SQL completas requieren inclusión explícita por proyecto. Excluir secretos, confianza y diagnósticos.
- **CA-082 · EV-082**. Revisar manifiesto de incluidos, excluidos e inaccesibles. Avisar si la restauración depende de recursos externos.
- Análisis del agente. Una copia indiscriminada podría divulgar contenido externo.

#### DEC-104 · Cifrado

- PREG-083 · Elección C · Aprobada
- **RF-083**. Ofrecer cifrado autenticado opcional por proyecto, contraseña portable y almacenamiento voluntario de clave en el llavero para copias automáticas. Advertir sobre pérdida de clave. No persistir contraseñas en claro.
- **CA-083 · EV-083**. Restaurar en otro equipo con contraseña. Con clave errónea o copia manipulada, rechazarla. Si falla el cifrado, nunca producir copia en claro.
- Análisis del agente. Cifrar solo manualmente dejaría fuera la programación.

#### DEC-109 · Almacenamiento

- PREG-088 · Elección C · Aprobada
- **RF-088**. Mostrar consumo y espacio recuperable. Ofrecer limpieza selectiva y límites configurables. Caché de renderizado 500 MB, miniaturas 100 MB, temporales hasta terminar la operación e índices reconstruibles bajo demanda. Respetar PREG-009, 078 y 081.
- **CA-088 · EV-088**. Limpiar cachés y regenerar índices sin eliminar originales, borradores sin guardar, puntos protegidos ni copias fuera de su retención.
- Análisis del agente. Una limpieza opaca dificulta controlar el espacio.

#### DEC-111 · Interrupción

- PREG-090 · Elección C · Aprobada
- **RF-090**. Registrar persistentemente operaciones multidocumento. Al arrancar detectar interrupciones y verificar originales, archivos cambiados y pendientes. Mostrar alternativas seguras de completar o revertir. Conservar respaldos hasta verificar. Permitir rescate manual y seguir con otros proyectos.
- **CA-090 · EV-090**. Interrumpir tras 18 de 30 escrituras y cambiar una externamente. No pisarla, ofrecer solo opciones verificables y recuperar manualmente si ninguna es segura. Verificar los 30 resultados y la disponibilidad de otro proyecto.
- Análisis del agente. Revertir o completar automáticamente puede destruir trabajo posterior.

### HU-003 · Núcleo y motores de renderizado

Como programador, quiero renderizar la misma fuente sin pantalla para automatizar la documentación.

OBJ-004 OBJ-014 · OUT-004 OUT-016 · Dependencias 001

**CA-BASE-003**. Producir una escena de prueba sin sesión gráfica y respetar cancelación.

### HU-004 · Editor de código y previsualización

Como autor, quiero ver los errores mientras escribo para corregirlos sin perder texto.

OBJ-001 OBJ-013 · OUT-001 OUT-015 · Dependencias 002 003

**CA-BASE-004**. Editar, presentar diagnósticos y descartar una respuesta obsoleta sin perder texto.

#### DEC-069 · Búsqueda

- PREG-048 · Elección C · Aprobada
- **RF-048**. Buscar texto y estructura en documento, archivos abiertos o proyecto. Ofrecer filtros por tipo, coincidencia parcial o exacta, mayúsculas y expresiones regulares. Localizar definiciones y referencias sin IA.
- **CA-048 · EV-048**. Buscar IdCliente. Agrupar por proyecto y documento, enfocar código y resaltar el elemento en el lienzo. Probar sin resultados y expresión inválida.
- Análisis del agente. La búsqueda literal mezcla referencias y comentarios.

#### DEC-071 · Diagnósticos

- PREG-050 · Elección C · Aprobada
- **RF-050**. Validar sintaxis, estructura y reglas de calidad configurables por lenguaje. Distinguir error, advertencia, recomendación e información. Permitir activar o desactivar reglas de buenas prácticas.
- **CA-050 · EV-050**. Una referencia inexistente genera error. Una tabla sin clave puede advertirse sin impedir guardado ni exportación. Navegar al elemento.
- Análisis del agente. Validar solo sintaxis deja inconsistencias estructurales.

#### DEC-072 · Correcciones

- PREG-051 · Elección C · Aprobada
- **RF-051**. Ofrecer correcciones deterministas individuales o colectivas, con selección, diferencias y deshacer. Requerir decisión humana si existen varias interpretaciones de negocio.
- **CA-051 · EV-051**. Completar delimitador inequívoco y deshacer. No inventar la clave primaria de una tabla.
- Análisis del agente. Corregir sin revisión podría cambiar el significado.

### HU-005 · Lienzo y distribución inteligente

Como arquitecto, quiero organizar el lienzo para explicar una parte del sistema sin alterar las demás.

OBJ-004 OBJ-007 · OUT-004 OUT-008 · Dependencias 003

**CA-BASE-005**. Reordenar la selección conservando coordenadas externas, zoom y acceso por teclado.

#### DEC-038 · Paneles

- PREG-017 · Elección C · Aprobada
- **RF-017**. Permitir acoplar, dividir vertical y horizontalmente, mover pestañas entre paneles y ventanas, maximizar temporalmente, guardar distribuciones y restablecer la inicial.
- **CA-017 · EV-017**. Separar código y escena en monitores distintos, maximizar y restaurar. Verificar también una ruta por teclado.
- Análisis del agente. Los modos fijos limitan comparaciones simultáneas.

#### DEC-064 · Estilos

- PREG-043 · Elección C · Aprobada
- **RF-043**. Editar colores, tipografías, tamaños, bordes y conectores con grosor, recorrido y terminaciones. Permitir edición múltiple, estilos reutilizables, formato condicional, copiar, pegar y restablecer formato.
- **CA-043 · EV-043**. Asignar color por esquema, distinguir hechos y dimensiones y destacar claves sin introducir cambios innecesarios en la fuente.
- Análisis del agente. Editar cada elemento sería costoso en modelos extensos.

#### DEC-065 · Precedencia visual

- PREG-044 · Elección C · Aprobada
- **RF-044**. Resolver por propiedad en orden descendente de ajuste manual, regla condicional ordenada, estilo reutilizable, valor del tipo y tema general. Mostrar origen y permitir quitar la excepción manual.
- **CA-044 · EV-044**. Cambiar el fondo a rojo y conservar el borde heredado. Quitar el fondo local y recuperar el azul de la regla.
- Análisis del agente. Un estilo completo ocultaría propiedades válidas de otras capas.

### HU-006 · DBML y entidad-relación

Como especialista en datos, quiero distinguir claves y relaciones para interpretar un modelo.

OBJ-003 · OUT-003 · Dependencias 003

**CA-BASE-006**. Interpretar claves y relaciones y conservar la fuente al reabrir.

#### DEC-075 · Detalle de tablas

- PREG-054 · Elección C · Aprobada
- **RF-054**. Ofrecer niveles esquemático con nombre y relaciones, relaciones con PK y FK, compacto con columnas sin tipos, completo con tipos, nulabilidad, claves y restricciones, y detallado con índices, valores predeterminados y comentarios. Configurar globalmente, por tabla y por zoom.
- **CA-054 · EV-054**. Fijar una tabla y cambiar el zoom. Las demás se adaptan. Elegir detalle de exportación sin cambiar la vista.
- Análisis del agente. Mostrar todos los campos dificulta entender modelos grandes.

#### DEC-076 · Relaciones

- PREG-055 · Elección C · Aprobada
- **RF-055**. Distinguir por trazo continuo, discontinuo y punteado relaciones físicas, lógicas y sugeridas. Sugerir por nombres, tipos, claves y convenciones sobre metadatos. Permitir aceptar, rechazar u ocultar.
- **CA-055 · EV-055**. Aceptar una sugerencia y comprobar que no genera automáticamente una clave foránea ni una migración sin autorización explícita.
- Análisis del agente. Solo claves físicas ocultan relaciones de BI.

### HU-007 · Secuencias de Diagrams, Mermaid y PlantUML

Como programador, quiero intercambiar secuencias entre tres sintaxis para reutilizar diagramas existentes.

OBJ-003 OBJ-011 · OUT-003 OUT-012 · Dependencias 003

**CA-BASE-007**. Importar, editar, exportar y reabrir en cada sintaxis. Convertir en ambos sentidos por pareja y comprobar participantes, orden de mensajes y advertencias de pérdida.

### HU-008 · BPMN

Como analista, quiero documentar procesos BPMN para revisar sus recorridos.

OBJ-003 · OUT-003 · Dependencias 003

**CA-BASE-008**. Comprobar procesos, eventos, conexiones y reapertura de la fuente.

### HU-009 · Mermaid

Como autor, quiero abrir Mermaid localmente para revisar mis diagramas sin conexión.

OBJ-003 OBJ-011 · OUT-003 OUT-012 · Dependencias 003

**CA-BASE-009**. Renderizar localmente las familias inventariadas y señalar sintaxis incompatible.

### HU-010 · Edición bidireccional

Como autor, quiero contrastar la fuente con el lienzo para aceptar solo los cambios deseados.

OBJ-002 · OUT-002 · Dependencias 004 005 006 007 008 009

**CA-BASE-010**. Verificar cambios selectivos, diferencias, cancelación y deshacer en los cuatro adaptadores.

#### DEC-032 · Deshacer

- PREG-011 · Elección C · Aprobada
- **RF-011**. Compartir por documento un historial cronológico persistente entre código y lienzo. Agrupar operaciones relacionadas y ofrecer un panel de acciones para volver a un estado.
- **CA-011 · EV-011**. Mover 20 tablas o renombrar con referencias. Un solo deshacer revierte toda la acción en ambas vistas.
- Análisis del agente. Pilas separadas desincronizarían las vistas.

#### DEC-033 · Nueva edición tras deshacer

- PREG-012 · Elección B · Aprobada
- **RF-012**. Antes de vaciar la pila de rehacer al editar, conservar el estado abandonado como versión recuperable sujeta a PREG-009.
- **CA-012 · EV-012**. Deshacer cinco de diez acciones y editar. Rehacer queda vacío y el estado de diez acciones sigue recuperable.
- Análisis del agente. Se evita perder la rama anterior sin imponer navegación por ramas.

#### DEC-070 · Refactorización

- PREG-049 · Elección C · Aprobada
- **RF-049**. Permitir reemplazo textual y renombrado semántico multidocumento. Comprobar duplicados, actualizar solo referencias inequívocas y ofrecer selección y diferencias antes de aplicar. Conservar comentarios y formato y crear punto recuperable.
- **CA-049 · EV-049**. Renombrar Clientes sin alterar comentarios ni homónimos. Mostrar ambigüedades y permitir deshacer en conjunto. Ver PREG-089.
- Análisis del agente. El reemplazo textual indiscriminado rompe referencias.

#### DEC-073 · Edición parcial

- PREG-052 · Elección C · Aprobada
- **RF-052**. Permitir editar fragmentos válidos aislables. Destacar errores y bloquear operaciones que alteren partes ambiguas. Sin interpretación segura conservar la última escena válida como desactualizada.
- **CA-052 · EV-052**. Con una relación inválida entre 200 tablas, editar otra tabla sin reescribir el fragmento erróneo.
- Análisis del agente. Bloquear todo impediría corregir elementos independientes.

#### DEC-110 · Cambios masivos

- PREG-089 · Elección C · Aprobada
- **RF-089**. Comprobar permisos, dependencias, conflictos y ambigüedades. Previsualizar, crear puntos y aplicar juntos los cambios relacionados. Bloquear grupos incoherentes. Aplicar solo grupos seguros independientes previa confirmación. Revertir el grupo fallido e informar.
- **CA-089 · EV-089**. En 50 documentos con dos conflictos y uno de lectura, comprobar que ningún grupo deja referencias rotas. Si se interrumpe la reversión, aplicar PREG-090.
- Análisis del agente. Un guardado parcial ordinario no basta para una refactorización.

### HU-011 · Importación, exportación e interoperabilidad

Como analista de BI, quiero preparar documentos legibles para compartir solo el contenido autorizado.

OBJ-006 · OUT-007 · Dependencias 002 003 006 007 008 009

**CA-BASE-011**. Contrastar PNG, SVG, PDF, JPEG, WebP, Markdown, HTML autónomo, fuentes, SQL y Draw.io con casos de referencia.

#### DEC-053 · Documentación consolidada

- PREG-032 · Elección C · Aprobada
- **RF-032**. Exportar individualmente o con --combine a PDF, HTML autónomo y Markdown. Incluir portada con nombre y descripción, índice enlazado, secciones por carpetas, títulos, descripciones, gráficos y navegación. Numerar el PDF. Fuente opcional con --include-source.
- **CA-032 · EV-032**. Abrir sin red un HTML de 25 diagramas, seguir el índice y comprobar que el código está ausente por defecto.
- Análisis del agente. Un PDF único no cubre documentación navegable y Git.

#### DEC-054 · Consolidado con errores

- PREG-033 · Elección C · Aprobada
- **RF-033**. Identificar el documento incompleto, resumir incidencias y sustituir cada gráfico fallido por una sección explicativa. Devolver error. Con --strict conservar la salida previa ante cualquier fallo.
- **CA-033 · EV-033**. Con tres errores en 50 diagramas, comprobar 47 gráficos y tres avisos salvo autorización de PREG-053. Con --strict no sustituir el destino.
- Análisis del agente. Omitir sin aviso presentaría una cobertura falsa.

#### DEC-055 · Perfiles

- PREG-034 · Elección C · Aprobada
- **RF-034**. Seleccionar manualmente o por carpeta, nombre, tipo y etiquetas. Guardar perfiles reutilizables dentro del proyecto para escritorio y CLI mediante --profile. Excluir credenciales, permisos y rutas privadas.
- **CA-034 · EV-034**. Compartir el perfil cliente con otro equipo y obtener la misma selección sin transferir autorizaciones.
- Análisis del agente. Volver a seleccionar en cada ejecución aumenta errores.

#### DEC-056 · Selección segura

- PREG-035 · Elección C · Aprobada
- **RF-035**. Usar perfiles manuales por defecto. En dinámicos incluir solo coincidencias y dar prioridad a exclusiones. Permitir previsualizar y simular mediante --dry-run. Excluir el código fuente por defecto.
- **CA-035 · EV-035**. Añadir un borrador que coincida con inclusión y exclusión. Comprobar que no sale y que la simulación no genera archivos.
- Análisis del agente. Incluir novedades automáticamente arriesga una divulgación.

#### DEC-057 · Plantillas

- PREG-036 · Elección B · Aprobada · Recomendación inicial C
- **RF-036**. Ofrecer varias plantillas prediseñadas con logotipo, colores, tipografía, encabezados, pies, título, descripción y autor. Excluir editor visual e intercambio de plantillas en la primera versión.
- **CA-036 · EV-036**. Aplicar identidad propia a una plantilla y verificar encabezados y pies en el resultado sin cambiar el diagrama.
- Análisis del agente. Una plantilla fija limita la identidad. El editor completo queda descartado.

#### DEC-058 · Composición PDF

- PREG-037 · Elección C · Aprobada
- **RF-037**. Permitir ajuste, página adaptativa y mosaico con solapamiento y marcas de continuidad. Previsualizar. Admitir --page-size con A4, A3, A2, A1, A0, Carta o automático, --orientation vertical, horizontal o automática, --fit, --tile y --scale.
- **CA-037 · EV-037**. Dividir una escena extensa y comprobar que las líneas se pueden seguir entre páginas sin omisiones.
- Análisis del agente. El ajuste obligatorio compromete la lectura.

#### DEC-059 · PDF por defecto

- PREG-038 · Elección C · Aprobada
- **RF-038**. Exportar el diagrama individual a escala natural en página adaptativa. En consolidados usar A4 con orientación automática por página. Respetar parámetros explícitos.
- **CA-038 · EV-038**. Exportar la misma escena grande de forma individual y consolidada. En el segundo caso comprobar vista general y detalles si procede.
- Análisis del agente. Una misma escala no sirve por igual para pantalla e impresión.

#### DEC-060 · Legibilidad

- PREG-039 · Elección C · Aprobada
- **RF-039**. Usar umbral de texto relevante de 10 puntos, regulable de 7 a 14 mediante --min-font-size. Si la reducción automática lo incumple, incluir vista general y detalles legibles. Informar del número de páginas antes de exportar.
- **CA-039 · EV-039**. Comparar texto resultante justo por debajo y en el umbral. Comprobar los extremos y rechazar valores fuera del intervalo. Validar en impresión real.
- Análisis del agente. Un umbral fijo impide ajustar densidad y lectura.

#### DEC-061 · Ajuste explícito

- PREG-040 · Elección C · Aprobada
- **RF-040**. Si --fit exige texto inferior al umbral, prevalece el ajuste. En escritorio advertir del tamaño y ofrecer alternativas. En CLI advertir y generar, salvo --strict, que falla sin sustituir el anterior.
- **CA-040 · EV-040**. Con texto final de 4 puntos frente a 10 configurados, comprobar ambas salidas y la advertencia.
- Análisis del agente. Dividir siempre ignoraría una orden explícita de página única.

#### DEC-062 · Imágenes

- PREG-041 · Elección C · Aprobada
- **RF-041**. Usar escala 2x inicial. PNG y WebP sin pérdida y transparentes, JPEG al 95 % con fondo blanco. Admitir --scale, --width, --height, --dpi, --quality para JPEG y --background según formato. Conservar proporciones.
- **CA-041 · EV-041**. Mostrar dimensiones y advertir del riesgo de memoria. Verificar proporciones, canal alfa y fondo con cada formato.
- Análisis del agente. La resolución fija no se adapta a impresión y pantallas.

#### DEC-063 · Tema de salida

- PREG-042 · Elección C · Aprobada
- **RF-042**. Usar claro por defecto, independiente del editor. Ofrecer oscuro, actual, monocromático y personalizado con colores de elementos, líneas, textos y fondos. Persistir selección en perfiles y admitir --theme.
- **CA-042 · EV-042**. Exportar en claro desde el editor oscuro. Reabrir y comprobar que el original conserva sus estilos.
- Análisis del agente. Heredar siempre el editor dificulta imprimir.

#### DEC-074 · Exportación parcial

- PREG-053 · Elección C · Aprobada
- **RF-053**. Bloquear gráficos con errores salvo confirmación en escritorio o --allow-partial en CLI. Marcar el resultado incompleto e informar de omisiones. Rechazar junto con --strict.
- **CA-053 · EV-053**. Verificar que las advertencias no bloquean. En consolidado sin permiso, usar sección de error según PREG-033.
- Análisis del agente. Exportar sin marca produciría documentación engañosa.

#### DEC-088 · Draw.io

- PREG-067 · Elección C · Aprobada
- **RF-067**. Importar y exportar .drawio y XML editable. Mantener posiciones, dimensiones, colores y conexiones compatibles. Recuperar semántica de tablas, relaciones y BPMN cuando sea fiable. Conservar objetos desconocidos como gráficos si es seguro.
- **CA-067 · EV-067**. En ida y vuelta identificar pérdidas, previsualizar y confirmar antes de convertir. Mantener intacto el original y bloquear contenido activo.
- Análisis del agente. Una imagen plana impediría seguir editando.

#### DEC-089 · Importación SQL

- PREG-068 · Elección C · Aprobada
- **RF-068**. Detectar dialecto, solicitar elección si es ambiguo y analizar DDL compatible distribuido entre sentencias. Previsualizar, seleccionar objetos e informar de errores por línea y sentencias sin interpretar.
- **CA-068 · EV-068**. Con CREATE, ALTER, registros y una definición inválida, importar válidos solo tras confirmar la importación parcial. Ignorar registros de INSERT, UPDATE y DELETE. No ejecutar el archivo.
- Análisis del agente. Omitir sin diagnóstico oculta estructura incompleta.

#### DEC-108 · Perfiles protegidos

- PREG-087 · Elección C · Aprobada
- **RF-087**. Dar prioridad a exclusiones protegidas de documentos, fuente y definiciones SQL sobre parámetros ordinarios. Exigir autorización adicional explícita para cambiar la protección. Mantener la precedencia visual de PREG-047.
- **CA-087 · EV-087**. Con perfil cliente protegido y --include-source, devolver error descriptivo sin generar contenido incompatible. Un cambio de tema ordinario sigue permitido.
- Análisis del agente. La prioridad absoluta de la CLI permitiría divulgación accidental.
- [REV-001](#cambio-007--decisiones-de-la-revisión-independiente), 19-12-2026: en la primera versión se mantiene la prioridad de las exclusiones del perfil. La autorización adicional para cambiar la protección queda aplazada junto con ACL-001 a ACL-008.

### HU-012 · CLI individual y por lotes

Como responsable de automatización, quiero convertir lotes sin interfaz para identificar qué resultados puedo publicar.

OBJ-005 OBJ-012 · OUT-005 OUT-006 OUT-014 · Dependencias 011

**CA-BASE-012**. Convertir una carpeta sin pantalla, identificar fallos parciales y rechazar la versión inferior a la mínima conocida.

#### DEC-044 · Permisos de CLI

- PREG-023 · Elección C · Aprobada
- **RF-023**. Denegar referencias externas salvo rutas reales autorizadas para lectura por --allow-read o por configuración externa administrada. Devolver error específico sin interacción.
- **CA-023 · EV-023**. Un enlace que sale de una raíz permitida no autoriza leer el destino ni modificar el recurso vinculado.
- Análisis del agente. Los permisos exclusivamente manuales dificultan automatizaciones repetidas.

#### DEC-045 · Lotes

- PREG-024 · Elección C · Aprobada
- **RF-024**. Continuar por defecto, ofrecer --fail-fast, resumen y JSON opcional con estado, duración y motivo por archivo. Distinguir resultados mediante códigos de salida. Cualquier fallo devuelve un valor distinto de cero.
- **CA-024 · EV-024**. Con 100 entradas y seis errores independientes, obtener 94 éxitos y seis fallos identificados. Con --fail-fast detener tras el primer fallo.
- Análisis del agente. Detener siempre desperdicia resultados independientes.

#### DEC-046 · Destino existente

- PREG-025 · Elección C · Aprobada
- **RF-025**. Proteger y registrar error por defecto. Hacer mutuamente excluyentes --overwrite, --skip-existing, --rename y --update. Omitir sin error, renombrar con sufijo o actualizar según corresponda.
- **CA-025 · EV-025**. Provocar un fallo al sobrescribir. Verificar que se conserva el destino previo. Rechazar políticas simultáneas.
- Análisis del agente. Sobrescribir siempre puede destruir trabajo anterior.

#### DEC-047 · Incrementales

- PREG-026 · Elección C · Aprobada
- **RF-026**. Usar SHA-256 de fuente, recursos vinculados, estilos, configuración, versión del motor y salida en .diagramas-export.json del destino. Excluir secretos y contenido sensible.
- **CA-026 · EV-026**. Cambiar solo un recurso vinculado. --update regenera los resultados afectados y omite los idénticos.
- Análisis del agente. La fecha del archivo no detecta cambios de recursos.

#### DEC-048 · Salida ajena

- PREG-027 · Elección C · Aprobada
- **RF-027**. Con --update, conservar el destino modificado o sin procedencia verificable y registrar conflicto. Admitir --on-conflict=rename u overwrite expreso.
- **CA-027 · EV-027**. Editar el SVG externamente o dañar el manifiesto. Sin permiso conservarlo y con rename producir otra salida.
- Análisis del agente. Actualizar a ciegas borra ediciones externas.

#### DEC-049 · Recorrido

- PREG-028 · Elección C · Aprobada
- **RF-028**. Activar subcarpetas con --recursive y conservar su estructura salvo --flatten. Admitir --include, --exclude y --max-depth. No seguir enlaces simbólicos por defecto.
- **CA-028 · EV-028**. Probar dos carpetas homónimas, un borrador excluido y un enlace circular. No recorrer ramas excluidas ni superar la profundidad.
- Análisis del agente. Aplanar por defecto causa colisiones.

#### DEC-050 · Multiformato

- PREG-029 · Elección C · Aprobada
- **RF-029**. Aceptar --format png,svg,pdf y otros formatos admitidos. Reutilizar procesamiento común. Permitir salida conjunta o --group-by format. Informar por par documento y formato.
- **CA-029 · EV-029**. Simular fallo PDF y comprobar PNG y SVG válidos con tres resultados individuales en JSON.
- Análisis del agente. Ejecutar cada formato por separado repite trabajo.

#### DEC-051 · Nombres

- PREG-030 · Elección C · Aprobada
- **RF-030**. Admitir --name-template con {name}, {project}, {folder}, {type}, {format}, {date}, {time} e {index}. Validar rutas, caracteres y colisiones antes de escribir.
- **CA-030 · EV-030**. Comprobar {project}_{folder}_{name}_{date} y rechazar un destino que escape de la carpeta de salida.
- Análisis del agente. Los prefijos fijos no distinguen proyectos y carpetas.

#### DEC-052 · Colisiones del lote

- PREG-031 · Elección C · Aprobada
- **RF-031**. Detectar colisiones internas antes de escribir. --collision=error omite los afectados con error por defecto. number numera desde 001, folder antepone la carpeta y hash usa la ruta relativa. Nunca sobrescribir otra salida del lote.
- **CA-031 · EV-031**. Con tres modelo.dbml y --flatten, repetir y obtener nombres deterministas. Incluso --overwrite debe impedir que dos resultados compartan destino.
- Análisis del agente. La resolución implícita perdería resultados.

#### DEC-068 · Reproducibilidad

- PREG-047 · Elección C · Aprobada
- **RF-047**. Para propiedades ordinarias aplicar parámetros CLI, perfil, proyecto o complemento, ajustes locales solo con --use-local-settings y por último valores predeterminados. Respetar PREG-087.
- **CA-047 · EV-047**. Exportar en dos perfiles locales distintos y en servidor limpio con iguales entradas. Comprobar equivalencia visual por defecto.
- Análisis del agente. Heredar preferencias personales hace impredecible la automatización.

#### DEC-087 · Frontera CLI

- PREG-066 · Elección A · Aprobada · Recomendación inicial C
- **RF-066**. Limitar operaciones de producto a conversión, exportación, lotes y documentación. Reservar conexiones, ingeniería inversa, comparación y generación de migraciones al escritorio. Única ampliación administrativa aprobada en PREG-075.
- **CA-066 · EV-066**. Intentar comandos db inspect, compare y migrate. Rechazarlos sin abrir conexiones ni pedir credenciales.
- Análisis del agente. Ampliar la CLI a bases de datos exigiría otra política de credenciales.

#### DEC-096 · Política en CLI

- PREG-075 · Elección C · Aprobada
- **RF-075**. Permitir policy check local, policy refresh explícito solo para política y policy import desde archivo con firma. Nunca reducir la mínima ni aceptar una firma inválida.
- **CA-075 · EV-075**. Sin red, importar una política firmada y rechazar luego una mínima inferior. Convertir no contacta servidores ni actualiza la aplicación.
- Análisis del agente. Una instalación solo CLI necesita recibir políticas aun aislada.

### HU-013 · Conectores y credenciales

Como administrador de bases de datos, quiero consultar metadatos sin dejar contraseñas en el proyecto.

OBJ-009 OBJ-011 · OUT-010 OUT-012 · Dependencias 001

**CA-BASE-013**. Conectar en lectura mediante controladores nativos u ODBC y funcionar sin guardar la contraseña.

### HU-014 · Ingeniería inversa

Como analista de BI, quiero reconstruir dependencias para valorar el impacto de un cambio.

OBJ-009 · OUT-010 · Dependencias 006 013

**CA-BASE-014**. Obtener tablas, campos, índices, claves y relaciones en los cinco motores con permisos de lectura.

#### DEC-077 · Objetos

- PREG-056 · Elección C · Aprobada
- **RF-056**. Representar por categoría visible u oculta tablas, columnas, claves, índices, relaciones, vistas, vistas materializadas, procedimientos, funciones, triggers y secuencias según soporte y permisos.
- **CA-056 · EV-056**. Con SQL dinámico o permisos parciales marcar dependencia desconocida. No inferir que el objeto desapareció.
- Análisis del agente. Limitar a tablas impide evaluar dependencias reales.

#### DEC-078 · Linaje

- PREG-057 · Elección C · Aprobada
- **RF-057**. Rastrear columnas y transformaciones, agregaciones, conversiones, filtros y uniones. Recorrer dependencias ascendentes, descendentes, directas e indirectas y exportar el linaje por separado.
- **CA-057 · EV-057**. Seguir Ventas.Importe hasta una vista agregada. Resaltar la cadena y distinguir enlaces inciertos. No leer registros de negocio.
- Análisis del agente. El linaje por tabla pierde la expresión de origen.

#### DEC-079 · Definiciones SQL

- PREG-058 · Elección C · Aprobada
- **RF-058**. Guardar por defecto solo estructura y dependencias calculadas. Exigir permiso para conservar definiciones completas, advertir de datos sensibles y permitir excluirlas al compartir o retirarlas conservando estructura.
- **CA-058 · EV-058**. Tras retirar las definiciones, consultar sin red el linaje calculado. El proyecto compartido sin SQL no contiene las definiciones ni credenciales.
- Análisis del agente. Conservar todo por defecto expondría lógica interna.

#### DEC-080 · Actualizar modelo

- PREG-059 · Elección C · Aprobada
- **RF-059**. Comparar con la importación anterior y mostrar altas, cambios y bajas. Confirmar posibles renombrados y seleccionar cambios. Previsualizar, identificar personalizaciones afectadas y crear punto de restauración.
- **CA-059 · EV-059**. Con 15 altas, ocho cambios y tres bajas, aplicar una selección. Conservar posiciones, estilos, anotaciones y relaciones lógicas compatibles. La base no cambia.
- Análisis del agente. Regenerar desde cero destruye personalizaciones.

#### DEC-082 · Selección de catálogo

- PREG-061 · Elección C · Aprobada
- **RF-061**. Seleccionar jerárquicamente por esquema, nombre y tipo. Incluir dependencias ascendentes, descendentes o ambas con profundidad elegida o completa. Aplicar exclusiones y reutilizar perfiles sin credenciales.
- **CA-061 · EV-061**. Previsualizar cantidades y cancelar sin perder trabajo. Identificar inaccesibles cuando sea posible. No inferir bajas por falta de permisos.
- Análisis del agente. Importar todo dificulta aislar un área de negocio.

### HU-015 · Comparación y migraciones

Como administrador de bases de datos, quiero revisar el SQL de migración antes de decidir cómo aplicarlo fuera de la aplicación.

OBJ-010 · OUT-011 · Dependencias 014

**CA-BASE-015**. Contrastar dos esquemas, revisar las diferencias y producir SQL sin ejecutarlo.

#### DEC-081 · Tres versiones

- PREG-060 · Elección C · Aprobada
- **RF-060**. Comparar importación original, modelo local y catálogo actual. Resolver por conflicto o selección múltiple con valor local, remoto, manual o pendiente. Permitir cambios compatibles independientes.
- **CA-060 · EV-060**. Para VARCHAR de 100, 200 y 150, mostrar las tres longitudes. Dejar pendiente no borra el valor local ni modifica la base.
- Análisis del agente. Priorizar automáticamente un lado pierde decisiones de diseño.

#### DEC-083 · Comparación

- PREG-062 · Elección C · Aprobada
- **RF-062**. Comparar diagramas, conexiones y revisiones entre sí, SQL frente a base y motores diferentes mediante modelo común. Mostrar tipos equivalentes, divergencias semánticas y objetos sin correspondencia.
- **CA-062 · EV-062**. Comparar SQL Server y PostgreSQL. Una equivalencia incierta queda visible sin declararla segura.
- Análisis del agente. Exigir igual motor impide planificar traslados.

#### DEC-084 · Migración

- PREG-063 · Elección C · Aprobada
- **RF-063**. Elegir motor y versión de destino, configurar equivalencias y advertir posibles pérdidas de precisión. Generar solo estructura y definiciones compatibles. Separar propuestas manuales y mostrar informe antes de exportar.
- **CA-063 · EV-063**. Una función incompatible se señala fuera del SQL listo para revisión. Ninguna operación ejecuta SQL de migración ni mueve registros.
- Análisis del agente. Forzar traducción total ocultaría incompatibilidades.

#### DEC-085 · Riesgo

- PREG-064 · Elección C · Aprobada
- **RF-064**. Clasificar operaciones en bajo, medio, alto, crítico o indeterminado. Excluir las destructivas por defecto. Exigir autorización selectiva y registrar incluidas, excluidas y pendientes.
- **CA-064 · EV-064**. Ante DROP TABLE y reducción de VARCHAR, advertir respectivamente de riesgo crítico y alto. No garantizar seguridad con metadatos incompletos.
- Análisis del agente. Incluir todo facilitaría pérdidas al ejecutar el script externamente.

#### DEC-086 · Reversión SQL

- PREG-065 · Elección C · Aprobada
- **RF-065**. Entregar migración, reversión de operaciones compatibles, informe de reversibilidad y riesgos y recomendaciones de copia. Distinguir reversibilidad estructural, condicionada, dependiente de copia e indeterminada.
- **CA-065 · EV-065**. Para una tabla eliminada, advertir que recrear la estructura no restaura filas. No ejecutar ninguno de los scripts.
- Análisis del agente. Solo producir el avance impide anticipar recuperación.

### HU-016 · Actualizaciones, versiones y distribución

Como usuario, quiero actualizar de forma segura sin interrumpir mi trabajo.

OBJ-012 OBJ-014 · OUT-013 OUT-014 OUT-016 · Dependencias 001

**CA-BASE-016**. Verificar política firmada, instalación completa o solo CLI, rechazo de firma inválida y recuperación.

#### DEC-094 · Trabajo activo

- PREG-073 · Elección C · Aprobada
- **RF-073**. Comprobar versiones en segundo plano. Aplazar descarga e instalación durante procesamiento y proteger ediciones, conflictos y procesos CLI de la instalación. Mostrar bloqueos y reanudar al desaparecer.
- **CA-073 · EV-073**. Al recibir una mínima obligatoria durante una conversión, permitir terminar y preservar el trabajo. Bloquear nuevas operaciones incompatibles sin reinicio que pierda datos.
- Análisis del agente. Vigilar solo guardados no protege procesos simultáneos.

#### DEC-095 · Política firmada

- PREG-074 · Elección B · Aprobada
- **RF-074**. Limitar policy.json a versión mínima y avisos informativos de seguridad o incompatibilidad. Verificar Ed25519 y antigüedad. Conservar la última copia válida sin red. Sin ejecución de código, cambio de preferencias ni transmisión de contenido.
- **CA-074 · EV-074**. Presentar una política anterior, inválida o alterada. Mantener la válida y su mínima. No activar catálogos ni funciones remotas.
- Análisis del agente. La mínima sola no explica incompatibilidades.

#### DEC-097 · Soporte

- PREG-076 · Elección B · Aprobada
- **RNF-076**. Mantener la última estable y ofrecer seguridad y defectos críticos a la línea mayor anterior durante 12 meses desde la sucesora. Concentrar novedades en la vigente.
- **CA-076 · EV-076**. Comparar fechas antes y después del aniversario. El fin de soporte no bloquea por sí solo el uso. Solo rige la mínima firmada.
- Análisis del agente. Mantener solo la última elimina el periodo de transición.

#### DEC-098 · Diagnóstico

- PREG-077 · Elección C · Aprobada
- **RF-077**. Registrar localmente error, advertencia, información y depuración. Ofrecer visor con filtros y paquete manual con vista previa, versiones, SO, arquitectura y errores sanitizados. Prohibir envío automático.
- **CA-077 · EV-077**. Sembrar datos sintéticos y verificar ausencia de contraseñas, cadenas de conexión, SQL, diagramas y rutas personales en registros y paquete. No enviar telemetría.
- Análisis del agente. Los errores graves aislados no permiten reconstruir un fallo.

#### DEC-099 · Rotación

- PREG-078 · Elección B · Aprobada
- **RNF-078**. Configurar inicialmente 30 días, 100 MB globales, 10 MB por archivo, nivel información y depuración temporal de una hora. Eliminar primero lo antiguo y permitir borrado manual.
- **CA-078 · EV-078**. Al vencer la hora desactivar depuración. Si no se puede escribir, continuar sin revelar información sensible.
- [LOG-001 y LOG-002](#cambio-004--registro-y-diagnóstico), 19-12-2026: sustituyen los valores de RNF-078 (10 MB por archivo, 200 MB y 14 días, y depuración por defecto antes de 1.0.0). La depuración temporal de una hora rige a partir de 1.0.0.
- Análisis del agente. Retención excesiva aumenta exposición y consumo.

#### DEC-100 · Desinstalación

- PREG-079 · Elección C · Aprobada
- **RF-079**. Conservar por defecto los datos locales. Ofrecer borrado selectivo o completo confirmado de preferencias, historial, borradores, puntos, conexiones, credenciales, confianza, cachés y registros. No eliminar originales, proyectos ni exportaciones.
- **CA-079 · EV-079**. Con borradores, advertir y ofrecer exportación antes del borrado. Tras reinstalar con conservación, verificar datos y configuración.
- Análisis del agente. Borrar siempre arriesga trabajo no publicado.

#### DEC-105 · Compatibilidad de partida

- PREG-084 · Elección B · Aprobada como referencia inicial, revisada por DEC-106 para soporte oficial
- **RNF-084**. Evaluar Windows 11 24H2 x64 como base técnica inicial condicionada de la primera versión (DEC-022). Al incorporar los demás sistemas, evaluar macOS 14 en Apple Silicon, Ubuntu 24.04 LTS, Debian 13 y Fedora 43 o sus sucesores mantenidos. PREG-085 revisa el soporte oficial.
- **CA-084 · EV-084**. Distinguir por sistema y edición la instalación posible del soporte oficial. No afirmar que las versiones antiguas se han probado.
- Análisis del agente. Se buscó equilibrio entre cobertura y mantenimiento.

#### DEC-106 · Soporte oficial

- PREG-085 · Elección C · Aprobada
- **RNF-085**. Ofrecer soporte oficial en sistemas mantenidos. Referencia de la primera versión: Windows 11 Home y Pro 25H2 y Enterprise 24H2, en x64 (DEC-022). Referencia posterior: macOS 15 en Apple Silicon, Ubuntu 24.04 LTS, Debian 13 y Fedora 44 o sus sucesores mantenidos. Permitir anteriores compatibles con advertencia. Revisar antes de publicar.
- **CA-085 · EV-085**. En la primera versión, verificar en Windows x64. Al incorporarlos, verificar en Linux x64 y macOS ARM64. macOS Intel no está planificado. Si una versión compatible pierde mantenimiento, mostrar advertencia sin prometer soporte.
- Análisis del agente. Corrige el riesgo de prometer soporte a sistemas obsoletos en PREG-084.

#### DEC-107 · Vigilancia

- PREG-086 · Elección C · Aprobada
- **RNF-086**. Europe/Madrid. Revisar vulnerabilidades diariamente a las 07:17 y versiones los lunes a las 07:47. Comprobar a diario la vigilancia, agrupar duplicados, alertar de críticos al detectarlos y resumir lo demás semanalmente por GitHub y correo.
- **CA-086 · EV-086**. Simular alerta, repetición y ejecución ausente. Comprobar entrega y detección de ausencia. Bloquear publicación con riesgos altos o críticos pendientes. No actualizar sin la autorización aplicable.
- Análisis del agente. Un proceso parado no puede avisar por sí solo.

### HU-017 · Rendimiento, accesibilidad y validación integral

Como usuario de modelos grandes, quiero navegar con teclado y mantener la respuesta del editor para localizar elementos sin perder contexto.

OBJ-001 OBJ-004 OBJ-013 OBJ-014 · OUT-001 OUT-004 OUT-015 OUT-016 · Dependencias 010 012 015 016

**CA-BASE-017**. Cerrar el inventario de paridad, ejecutar escenarios grandes, accesibilidad y paquetes reales en la matriz objetivo.

#### DEC-091 · Accesibilidad

- PREG-070 · Elección C · Aprobada
- **RNF-070**. Aplicar criterios pertinentes WCAG 2.2 AA mediante WCAG2ICT. Ofrecer lectores de pantalla, teclado, alto contraste, reducción de movimiento, escalado, alternativa al arrastre y señales independientes del color.
- **CA-070 · EV-070**. Recorrer sin ratón la vista estructurada, propiedades y relaciones. Verificar foco y recuperación mediante controles automáticos y prueba manual por sistema.
- Análisis del agente. Solo el lienzo visual excluye usuarios de tecnologías de apoyo.

#### DEC-092 · Rendimiento

- PREG-071 · Elección B · Aprobada
- **RNF-071**. En equipo de cuatro núcleos, 16 GB de RAM y SSD, usar 1.000 tablas, 10.000 columnas y 3.000 relaciones. Arranque en frío ≤3 s, apertura ≤5 s, respuesta del editor ≤100 ms, navegación y zoom ≥45 FPS, búsqueda local ≤1 s, exportación SVG ≤5 s, memoria de edición ≤1 GB.
- **CA-071 · EV-071**. Medir por indicador, registrar hardware, escena, versión y resultados sin redondear para aprobar. Una desviación exige evidencia antes de cambiar el objetivo.
- Análisis del agente. Se prefirió equilibrio entre fluidez y coste de optimización.

#### DEC-093 · Sobrecarga

- PREG-072 · Elección C · Aprobada
- **RNF-072**. Activar e indicar modo de rendimiento con renderizado visible, detalle por zoom, reducción de efectos, carga progresiva, filtros y exploración selectiva. Conservar búsqueda completa y cancelación.
- **CA-072 · EV-072**. Probar 5.000 tablas y 15.000 relaciones como ejemplo de estrés (ajustado el 19-12-2026 a los topes de 003 y 006, PLN-002). Buscar una tabla oculta y cancelar sin perder el modelo. No extender automáticamente los umbrales de 071.
- Análisis del agente. Una advertencia por sí sola no mantiene la interacción.

### Escenarios complementarios derivados de las fuentes vigentes

- **HU-003 y HU-004**. Cancelar un renderizado y editar otra vez. Una respuesta anterior no sustituye la escena de la revisión actual. Conservar el texto ante errores del motor.
- **HU-007**. Probar las seis direcciones entre Diagrams, Mermaid y PlantUML. Comparar participantes, mensajes, activaciones, notas y bloques. Ante pérdidas, mostrar diferencias y permitir cancelar sin tocar el original.
- **HU-008 y HU-009**. Reabrir BPMN con carriles, eventos y compuertas. En Mermaid comprobar cada familia inventariada. Rechazar contenido ejecutable y explicar los elementos incompatibles sin borrar la fuente.
- **HU-013 y HU-014**. Denegar permisos de lectura durante una consulta. Informar del alcance incompleto, permitir reconectar y comprobar que el proyecto y los registros no contienen credenciales. Un permiso insuficiente no implica que el objeto haya desaparecido.
- **HU-016-A**. Como usuario quiero conocer e instalar una versión fiable. Comprobar al arrancar, cada 24 horas y desde «Buscar actualizaciones». Reintentar a los 10 minutos tras fallo. Separar estable y preliminares. Descargar y verificar en segundo plano, preguntar antes de instalar y reiniciar, con instalación automática opcional. Respetar PREG-073 y la mínima firmada. Si la mínima impide continuar, proteger el trabajo y ofrecer actualizar o salir. Mantener la instalación manual.
- **CA-016-A**. Simular falta de red, espera superior a 30 segundos al primer byte o sin datos, espacio inferior al paquete más 50 MB y firma Ed25519 incorrecta. Cancelar o rechazar la descarga afectada, explicar cómo recuperar y limitar a dos descargas automáticas por versión. Probar restauración del ejecutable anterior si falla el arranque. Un fallo de red por sí solo no impone una mínima nueva.
- **HU-016-B**. Como usuario quiero consultar en «Acerca de» la versión instalada, licencias y novedades en español sin red. **CA-016-B**. Desconectar la red y cotejar la versión con el paquete. El historial integrado llega hasta la versión instalada, sin anunciar versiones posteriores.

### Diseño técnico y límites de aprobación

Se mantienen [versiones](docs/versiones.md) y [arquitectura](ARCHITECTURE.md). Wails 3.1.0, Go 1.27.5, Svelte 5.61.1, TypeScript 7.1.2, Vite 8.4.4, Tailwind 4.3.5 y Rust auxiliar 1.100.1. SQLite local sin ORM. Go valida entradas y aplica las reglas sin importar Wails en el dominio. Los adaptadores usan los enlaces TypeScript generados. No se requiere servidor HTTP de negocio.

El actualizador de escritorio usa app.Updater con interfaz propia, versión sin prefijo v, clave pública incrustada y privada fuera del repositorio. Patrón de manifiesto por canal `https://files.mardomingo.com/<app>/updates/{{platform}}/{{arch}}/{{channel}}.json`. Verificar manifiesto, paquete y política según su contrato de firma. La CLI no descarga actualizaciones. PREG-075 se limita a la política. No aumentar la versión sin autorización. Ante coincidencia con la publicada, detener la generación del instalador y consultar. Validar en piloto la publicación y la sustitución en un directorio escribible.

Durante la preparación no se crea el ejecutable. En la fase de arranque, documentar en README el uso previsto de `wails3 task arrancar`, identificar la instancia propia y compartir el puerto acordado con Vite. Probar puerto ocupado y salida limpia sin terminar procesos ajenos. El diseño no acredita la existencia de tareas.

#### Propuesta técnica pendiente · Datos locales

PRO-001. Modelo lógico para contrastar en los planes de HU-002 y HU-010. Cada campo es obligatorio salvo marca ?. Las claves externas remiten a la clave primaria indicada. Las rutas locales, la confianza y las credenciales quedan fuera de los archivos portables.

| Entidad | Campos candidatos | Invariante |
|---|---|---|
| documento | id TEXT PK, ruta TEXT?, revision INTEGER | Una identidad por documento, incluso sin nombre |
| vista | id TEXT PK, documento_id TEXT FK documento, estado TEXT | Cursor y zoom independientes |
| punto | id TEXT PK, documento_id TEXT FK documento, hash TEXT, contenido BLOB, clase TEXT | Conservar borradores y puntos protegidos durante la purga |
| operacion | id TEXT PK, estado TEXT | Estados previstos preparada, aplicando, verificando, revirtiendo, manual, cerrada |
| elemento | operacion_id TEXT FK operacion, documento_id TEXT FK documento, hash_previo TEXT?, hash_final TEXT, respaldo TEXT? | PK compuesta por ambas referencias. Una creación puede carecer de original |

Registrar el grupo antes de escribir. Tras un fallo, contrastar cada destino con sus huellas antes de ofrecer una acción. Verificar el grupo antes de cerrar y liberar respaldos. Un diario local no garantiza atomicidad entre archivos. Probar cierre forzado, espacio agotado y cambios externos durante la recuperación.

#### Propuesta técnica pendiente · Contratos

PRO-002. Organizar paquetes Go por responsabilidad. Separar edición y revisión de documentos, renderizado cancelable, almacenamiento, exportación y consulta de catálogos. El escritorio y la CLI comparten casos de uso autorizados. Mantener los controladores y el sistema de archivos en adaptadores para probar el dominio sin GUI ni conexiones reales.

| Operación candidata | Entrada → salida | Fallo y recuperación |
|---|---|---|
| Renderizar | identidad, revisión, fuente, opciones → escena y diagnósticos | Cancelar y descartar respuestas obsoletas |
| Preparar cambios | revisiones y selección → grupos, diferencias y riesgos | Volver a calcular si cambia una revisión |
| Aplicar grupo | grupo confirmado y huellas → estado por documento | Revertir o recuperar según PREG-090 |
| Exportar | fuentes, perfil y destinos → resultados por formato | Explicar conflictos sin revelar rutas sensibles |
| Consultar catálogo | referencia local de conexión y filtros → metadatos y cobertura | Distinguir acceso denegado de resultado vacío |

Correlacionar eventos de avance y finalización con una operación y retirar suscripciones al cerrar la vista. Validar rutas reales, permisos, pertenencia al grupo y revisión en Go incluso si la interfaz los comprobó. Para CLI, separar los datos estructurados del diagnóstico, usar cero para éxito y un valor distinto de cero ante fallo. Quedan pendientes los esquemas definitivos y códigos específicos. Nunca ejecutar SQL de migración sobre una conexión.

### Hallazgos, evidencia y transferencia

| ID | Estado e impacto | Acción de cierre |
|---|---|---|
| HALL-001 | Abierto, bloquea declarar paridad | Contrastar la etiqueta con main, incidencias y solicitudes de cambio. Registrar diferencias y decisiones por capacidad en HU-001 y HU-017 |
| HALL-002 | Abierto, trazabilidad de HU-007 | PI-001 conserva dos formulaciones de OUT-003. Cotejar con DEC-021 y la constitución al transferir, sin perder las tres sintaxis |
| HALL-003 | Pendiente de piloto, HU-003 y HU-011 | Medir viabilidad del motor híbrido con QuickJS, fidelidad y accesibilidad del texto en SVG, y exportación parcial de selecciones con errores |
| HALL-004 | Pendiente de piloto, HU-016 y HU-017 | Revalidar sistemas mantenidos, permisos del instalador, firma, recuperación y umbrales con paquetes reales |
| HALL-005 | Pendiente de plan, HU-002 y HU-010 | Contrastar PRO-001 y PRO-002 con los casos de conflicto, interrupción y migración antes de adoptar tablas o interfaces |

La consulta del 18 de diciembre de 2026 identifica [v0.0.4 y sus publicaciones](https://github.com/dquinteros/diagrams/releases) y el [README de referencia](https://github.com/dquinteros/diagrams). Inventario inicial para contraste: zoom, desplazamiento, encuadre, minimapa, resaltado de conexiones, animación, pestañas, CodeMirror, autoguardado, secuencias con líneas de vida, activaciones, notas, alt y loop, y BPMN textual. No se pudo completar la comparación directa de main, incidencias y solicitudes de cambio. El inventario no aprueba capacidades adicionales.

Referencias de contraste para el plan de pruebas y mantenimiento consultadas el mismo día: [WCAG2ICT](https://www.w3.org/TR/wcag2ict-22/), [Windows](https://learn.microsoft.com/en-us/windows/release-health/windows11-release-information), [Apple](https://support.apple.com/en-us/100100) y [Fedora 43](https://discussion.fedoraproject.org/t/fedora-43-will-be-reaching-end-of-life-december-02-2026/209761). La matriz elegida requiere verificación antes de cada publicación.

Aplicar [pruebas](TESTING.md), [puertas de calidad](docs/governance/quality-gates.md), [seguridad](docs/governance/security-maintenance.md) y [coordinación](docs/governance/agent-orchestration.md). En cada traspaso, cotejar HU, DEC, RF/RNF y CA con la especificación, asignar el diseño al plan o contrato y enlazar las evidencias desde las tareas. Conservar la fuente anterior hasta la aceptación. No hay resultados de implementación ni pruebas nativas en esta revisión.

**Historial**. CAMBIO-001 añade la síntesis de la entrevista y ejemplos de aceptación. PRO-001 y PRO-002 quedan fuera del alcance aprobado. El cierre global exige resolver los bloqueos y revisar el documento aplicado.

## CAMBIO-002 · Inventario preliminar de paridad

Propuesta de revisión de 18-12-2026 para OBJ-001 y OUT-001. La [publicación v0.0.4](https://github.com/dquinteros/diagrams/releases) identifica 093a4f9. La evidencia funcional de todas las filas procede del [README de main](https://github.com/dquinteros/diagrams#readme). Falta comprobar cada fila en la versión etiquetada. Los escenarios son propuestas de verificación. Cualquier ampliación requiere la decisión prevista en DEC-022.

HU-001 mantiene el inventario. La HU de cada fila responde de la comprobación funcional y HU-017 coteja la evidencia integral. No se propone excluir ninguna capacidad. La tecnología interna, el estilo de marca y el empaquetado se rigen por la arquitectura propia y ADR-010.

| ID | HU responsable | Capacidad documentada | Comprobación propuesta |
|---|---|---|---|
| PAR-001 | HU-006 | Cardinalidad ER | Comprobar ambos extremos de una relación uno a muchos tras reabrir. |
| PAR-002 | HU-005 | Distribución automática | Reordenar sin perder conexiones ni mover elementos externos a la selección. |
| PAR-003 | HU-007 | Secuencias | Contrastar participantes, orden de mensajes y líneas de vida. |
| PAR-004 | HU-007 | Activaciones | Conservar inicio y fin de una activación al reabrir. |
| PAR-005 | HU-007 | Notas | Conservar texto y participante asociado. |
| PAR-006 | HU-007 | Fragmentos | Distinguir ramas alt y repeticiones loop. |
| PAR-007 | HU-008 | BPMN textual | Abrir una fuente de texto y recuperar los carriles. |
| PAR-008 | HU-008 | Flujo BPMN | Conservar eventos, compuertas y destinos de las ramas. |
| PAR-009 | HU-004 | Resaltado de sintaxis | Distinguir palabras clave y comentarios al cambiar de lenguaje. |
| PAR-010 | HU-004 | Errores en línea | Localizar un error y retirar el aviso al corregirlo. |
| PAR-011 | HU-004 | Vista previa | Mostrar solo el resultado de la revisión vigente. |
| PAR-012 | HU-005 | Desplazamiento | Recorrer un modelo extenso sin cambiar coordenadas del modelo. |
| PAR-013 | HU-005 | Zoom | Variar la escala sin modificar la fuente. |
| PAR-014 | HU-005 | Encuadre | Mostrar todos los elementos tras alejarse del contenido. |
| PAR-015 | HU-005 | Minimapa | Identificar el área visible y comprobar que cambia al desplazarse. |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Destacar conexiones y ofrecer información equivalente con teclado. |
| PAR-017 | HU-005 | Selección de conexiones | Distinguir la conexión seleccionada mediante clic o teclado. |
| PAR-018 | HU-005 | Animación de selección | Sustituir la animación por una señal estática con movimiento reducido. |
| PAR-019 | HU-011 | Importación SQL | Leer DDL y obtener las tablas sin ejecutar sentencias. |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastar las claves del SQL generado con el esquema. |
| PAR-021 | HU-011 | SVG | Abrir el archivo exportado y cotejar etiquetas. |
| PAR-022 | HU-011 | PNG | Cotejar dimensiones y fondo con la configuración. |
| PAR-023 | HU-011 | PDF | Comprobar que la paginación conserva el contenido. |
| PAR-024 | HU-002 | Pestañas | Cambiar de documento y recuperar su selección. |
| PAR-025 | HU-002 | Recientes | Reabrir desde la lista y explicar si el archivo ya no existe. |
| PAR-026 | HU-002 | Autoguardado | Activarlo y verificar el intervalo de RF-004 y el conflicto de RF-005. |
| PAR-027 | HU-002 | Cierre con cambios | Cancelar el cierre y conservar el trabajo. |
| PAR-028 | HU-002 | Sesión | Reabrir ventanas y pestañas según RF-006. |
| PAR-029 | HU-001 | Temas | Alternar claro y oscuro en cada familia sin modificar la fuente. |
| PAR-030 | HU-001 | Uso local | Abrir y editar sin red ni cuenta. |
| PAR-031 | HU-017 | Privacidad | Comprobar ausencia de telemetría y envío de documentos durante la edición local. |

### Seguimiento de la revisión

- HALL-001 sigue abierto. Falta comparar la etiqueta con main, incidencias y solicitudes de cambio. Registrar para cada diferencia la revisión, el origen, el resultado observado y la decisión de alcance. No se ha ejecutado el programa original.
- HALL-002 tiene criterio de interpretación inequívoco según la [constitución](.specify/memory/constitution.md). Rige OUT-003 ampliado por DEC-021. HU-007 debe conservar las seis conversiones dirigidas, el orden de los mensajes compatibles y las advertencias de pérdida. La duplicación editorial en PI-001 sigue pendiente.
- HALL-003 y HALL-004 requieren pilotos y pruebas de distribución en sus fases correspondientes. HALL-005 se revisará en los planes de HU-002 y HU-010. PRO-001 y PRO-002 siguen pendientes.

## CAMBIO-003 · Validación, tipos y configuración

Decisiones del promotor del 19-12-2026, tomadas en el chat al aplicar el prompt de validación del manual de preparación (`Uso_de_Esquemas_zod.md`). Las especificaciones se generaron antes de este paso. Estas decisiones se propagarán a 001, 002, 011, 012, 013 y 014 al terminar los prompts de preparación. Complementan ARCHITECTURE.md y la constitución IV: Go valida toda entrada en la frontera, los tipos de los bindings se generan desde Go y TypeScript no usa aserciones como validación. La [revisión independiente](specs/revision-independiente.md) enumera los hallazgos citados.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| VAL-001 | Usar Zod solo en los formularios del frontend para mensajes inmediatos. Go repite la validación, aplica las reglas de negocio y decide. | 001 fija la versión en su plan. Una prueba con casos compartidos obtiene el mismo veredicto en Zod y en Go. |
| VAL-002 | Tratar los campos desconocidos por frontera. Rechazar en métodos expuestos y en perfiles o configuración de la CLI con error identificable. Conservar en manifiesto y archivos de proyecto según RF-080 y en preferencias locales al reescribirlas. Ignorar los campos nuevos de `policy.json` firmado. Las importaciones externas siguen RF-067 y RF-068. | Pruebas Go por frontera. El plan de 001 comprueba cómo decodifica Wails 3.1.0 los campos desconocidos de un binding, sin verificar en piloto. |
| VAL-003 | Acotar toda lectura de disco o red por tamaño, número de elementos y rango numérico. Al superar un tope, devolver un error identificable sin alterar el original. | Cada plan propone sus cifras a partir de escenarios aprobados, como RNF-071, las mide y las somete a aprobación con el plan. Rige ya el límite de `policy.json`. Cubre la base de M-17. |
| VAL-004 | Guardar instantes en UTC con RFC 3339 y mostrarlos en la zona e idioma del usuario. Guardar horas programadas como hora local con zona IANA, nunca con un desfase fijo. Guardar fechas de calendario como AAAA-MM-DD sin zona. En la CLI, `{date}` produce AAAA-MM-DD y `{time}` HHmmss en la hora local del equipo. Los informes JSON de la CLI usan UTC. Rechazar entradas de fecha ambiguas. | Pruebas con reloj y zona inyectados, cambio de hora y entradas ambiguas. Cubre el formato de A-17. |
| VAL-005 | Completar RF-047 con este orden para propiedades ordinarias: parámetros CLI, perfil elegido, complemento del diagrama, proyecto, ajustes locales solo con --use-local-settings y valores predeterminados. RF-087 prevalece siempre. La CLI no lee ajustes de variables de entorno. La configuración externa administrada de RF-023 es un archivo en una ruta fija por sistema. | CA-047 ampliado con las seis fuentes en conflicto. El plan de 012 fija la ruta. Cierra M-15. |
| VAL-006 | Ejecutar el escritorio como instancia única. La segunda instancia solo reenvía archivos. Go trata sus argumentos como entrada no confiable, exige ruta existente, legible y de tipo admitido, resuelve las relativas desde el directorio recibido y abre cada archivo por el flujo normal, con RF-022 y detección de conflictos. Descartar y registrar los demás argumentos sin ejecutar acciones. La CLI no participa. | Prueba Go del validador y prueba manual guiada en Windows en 001, y en macOS y Linux al incorporarlos (DEC-022), sin verificar en piloto. Protege RF-016. |

La enmienda constitucional derivada queda preparada para aplicarse junto con las de los demás prompts de preparación, con aprobación expresa del promotor.

## CAMBIO-004 · Registro y diagnóstico

Decisiones del promotor del 19-12-2026, tomadas en el chat al aplicar el prompt de registro del manual de preparación (`Añadir_uso_de_log_profesional.md`). Completan RF-077, CA-077, RF-079 y RF-082 sin modificarlos. Se mantienen la ausencia de telemetría de CON-010 y la prohibición de envío automático. Se propagarán a 001, 012, 013, 014 y 017 al terminar los prompts de preparación.

Criterios técnicos aplicados según el manual: `log/slog` inyectado y sin registrador global. Un envoltorio que solo admite eventos de un catálogo con código estable, un nivel por código y campos permitidos, formados por identificadores, códigos y recuentos. Los errores del frontend llegan por un binding que valida código y campos contra el catálogo, nunca por la consola. Un identificador de operación cruza los bindings. Los errores se registran una vez en la frontera. Los pánicos se contienen y se registran. La redacción mediante `ReplaceAttr` actúa como segunda red de seguridad.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| LOG-001 | Mientras la versión del producto sea inferior a 1.0.0, registrar por defecto con nivel de depuración. Aplicar el mismo saneamiento en todos los niveles y mostrar un indicador mientras la depuración esté activa. El nivel por defecto a partir de 1.0.0 queda pendiente de decisión del promotor. | 001. Repetir CA-077 con depuración activa. |
| LOG-002 | Rotar archivos de 10 MB con un máximo de 200 MB y 14 días, lo que se alcance antes, eliminando primero lo más antiguo. Si no se puede escribir por espacio o permisos, continuar la operación, suspender el registro, avisar una vez y anotarlo al recuperar. Escribir un registro nunca condiciona el éxito de una operación. | 001 elige la biblioteca de rotación en su plan. Pruebas de límite, purga y disco lleno simulado. |
| LOG-003 | En la CLI, reservar la salida estándar a los resultados. Escribir el diagnóstico legible en la salida de errores con nivel información, depuración con --verbose y formato estructurado con --log-format json. Hasta 1.0.0, guardar además la depuración completa en la carpeta de registros del usuario con la rotación de LOG-002. Si no es escribible, continuar sin archivo y avisar una vez. --log-file elige otro destino. | 012. Comprobar que la salida estándar se interpreta como JSON y que la de errores no contiene depuración sin --verbose. |
| LOG-004 | Ampliación de alcance aprobada. Mantener un registro de actividad de conexiones separado del general, con una entrada por lectura que incluya identificador y nombre visible de la conexión, entorno, origen manual o programado, autorización de RF-CONEX-03, inicio, fin, resultado y códigos de las consultas de catálogo ejecutadas. Excluir credenciales, cadenas de conexión y datos. Conservar 90 días con independencia de LOG-002 y consultar desde Datos. Borrar con RF-079 o a petición. No incluirlo en el paquete de diagnóstico salvo elección expresa. | 013 y 014. Comprobar retención, ausencia de secretos y correspondencia con las lecturas realizadas. |
| LOG-005 | En el registro local, expresar las rutas relativas al proyecto o con la carpeta personal sustituida por `~`, sin el nombre de usuario del sistema. En el paquete de diagnóstico, sustituir cada ruta por su extensión y un identificador opaco estable. La vista previa de RF-077 muestra exactamente el contenido. | 001. Pruebas con rutas sembradas en ambos destinos. |

Cada plan define el catálogo de eventos de su funcionalidad con código, significado, nivel, campos permitidos y condición de emisión. La prueba del registro se repite en el paquete instalado, sin consola de desarrollo. La enmienda constitucional derivada se acumula con la de CAMBIO-003.

## CAMBIO-005 · Estrategia de pruebas

Decisiones del promotor del 19-12-2026, tomadas en el chat al aplicar el prompt de pruebas del manual de preparación (`Tests.md`). La estrategia detallada se encuentra en [TESTING.md](TESTING.md) y las puertas en [quality-gates.md](docs/governance/quality-gates.md). Se propagará a las 17 especificaciones al terminar los prompts de preparación.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| TST-001 | Ejecutar las pruebas de extremo a extremo con Playwright contra la *server build* de Wails, con servicios Go reales y datos temporales aislados. Verificar que esa compilación no entra en el paquete distribuido. Usar además pruebas de interfaz aislada con dobles enumerados para estados difíciles de provocar; nunca cuentan como extremo a extremo. Cubrir ventana nativa, menús, diálogos, escalado e instancia única mediante pruebas manuales guiadas. | 001 fija comando, etiquetas y exclusión del paquete. |
| TST-002 | En el núcleo Go de `internal/` y en los contratos de servicios y bindings, escribir primero la prueba y comprobar que falla por el motivo esperado. Fuera del núcleo, completar las pruebas al cerrar el lote, salvo errores de producción, seguridad o pérdida de datos. | Evidencia mediante commit en rojo previo o registro del fallo en `ejecucion.md`. Enmienda constitucional acumulada. |
| TST-003 | Pilotar mutation testing sin bloquear entregas: Gremlins para Go y StrykerJS para TypeScript, aprobados como dependencias del plan de 001. Aplicarlo sobre el código cambiado de parsers, conversiones de 007, SQL de migración y detección destructiva de 015, política mínima de 016 y validadores VAL, en el cierre de esas historias y de forma programada. Cada mutante superviviente genera una tarea. | Tras medir tiempo y ruido, el plan propone si pasa a puerta con umbral y el promotor lo aprueba. |
| TST-004 | Verificar en equipos locales del promotor, sin ejecutores de CI para otros sistemas. Mantener la CI de seguridad y vigilancia de ADR-011. | Registro de entorno por ejecución. |
| TST-005 | Cambio de alcance decidido por el promotor: la primera versión se limita a Windows x64, escritorio y CLI. macOS Apple Silicon y Linux x64 se abordarán cuando la aplicación esté construida, aprobada y funcionando. macOS Intel no está planificado. Mantener el código portable y aislar lo específico del sistema en adaptadores con etiquetas de compilación. | Aplicado el 19-12-2026 con aprobación expresa: DEC-022 en PI-001 1.2.0, que redefine CON-007 y OUT-016; constitución 2.0.0; ADR-010, RNF-084, RNF-085 y CA-085 actualizados. |
| TST-006 | Probar SQL Server, PostgreSQL, MySQL y MariaDB en contenedores Docker locales, con versión fijada, esquema sintético, un usuario de solo lectura y otro sin permisos, destruidos al terminar. SQLite usa el controlador integrado. Ejecutar esta suite fuera del bucle diario, al cerrar 013 a 015 y al cambiar un conector. | Docker Desktop 28.4.0 comprobado en el equipo el 19-12-2026. testcontainers-go se aprueba en el plan. |

## CAMBIO-006 · Experiencia de uso y sistema de diseño

Decisiones del promotor del 19-12-2026, tomadas en el chat al aplicar el prompt de UX del manual de preparación (`UX.md`). Resuelven el hallazgo A-24 de la [revisión independiente](specs/revision-independiente.md): HU-001 carecía de requisitos de sistema de diseño. Se mantienen NOBJ-011 y CON-016. Las propuestas de paleta comparadas quedan como registro en [primera ronda](docs/ux/propuestas-paletas.html) y [segunda ronda](docs/ux/propuestas-paletas-2.html). Se propagará a 001 y a las especificaciones con interfaz al terminar los prompts de preparación.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| DS-001 | Derivar `@diagramas/design-system` de `@becall/design-system` 1.14.0, en `F:\Apps\desigm-systems\becall-design-system`, versión comprobada el 19-12-2026. Conservar componentes, API, temas y material de vidrio. Excluir el libro de marca, los recursos gráficos, Poppins y cualquier elemento de identidad de BeCall. Añadir tokens de editor: categorías de tabla, línea de relación, selección, rejilla, alta, baja, cambio y pérdida de información. | 001. Inventario de lo copiado y de lo excluido. Ningún recurso de marca de BeCall en el repositorio ni en el paquete. |
| DS-002 | Usar la paleta «D · Pizarra y teja»: principal `#2F5A8A` en claro y `#86A9D6` en oscuro, acento teja `#B5532E` y `#E59A77`, y neutros piedra. Los valores completos de cada token figuran en la segunda ronda. Armonizar con ella los ocho tonos de categoría. | 001. Comprobar automáticamente el contraste de cada par, con 4,5:1 para texto y 3:1 para controles, foco y gráficos, en ambos temas. |
| DS-003 | Usar Inter para la interfaz y JetBrains Mono para código y fuentes textuales, ambas con licencia OFL e incluidas en el paquete, sin descarga remota. Usarlas también en las exportaciones para obtener el mismo resultado en cualquier equipo. | 001 y 011. Licencias en el inventario de ADR-011. Exportación comparada en un equipo sin esas fuentes instaladas. |
| DS-004 | Aplicar vidrio a todos los paneles: barra de herramientas, explorador, inspector, menús, superficies flotantes y diálogos. Lienzo, editor de código y tablas del diagrama son siempre opacos. Cada panel mantiene una opacidad mínima que conserve los contrastes de DS-002 sobre el peor fondo. Pasar a superficies opacas, sin perder funciones, cuando el sistema pida reducir la transparencia o cuando el usuario elija Efectos: Automático, Reducidos o Sin efectos. | 001. Pruebas visuales por tema y modo de efectos. Medir el coste con escenas grandes de OUT-015. Si supera el presupuesto del plan, el plan propone una medida y el promotor la aprueba. |
| DS-005 | Ofrecer el selector de apariencia Sistema, Claro y Oscuro. Sin preferencia previa, seguir al sistema y actualizarse al cambiar este, sin perder trabajo. Conservar Claro u Oscuro elegidos hasta que se vuelva a elegir Sistema. | 001. Cambio de tema del sistema durante una edición sin guardar. |
| DS-006 | **Contrato y prototipo aprobados el 19-12-2026: [docs/ui](docs/ui/arquitectura-visual.md) y [docs/ux](docs/ux/index.html). Diseño de las 16 funcionalidades con interfaz aprobado el mismo día en sus `ui-spec.md` (UI-DEC-004 a UI-DEC-020); 012 es de nivel 0 y no lo necesita.** Elaborar el contrato de arquitectura visual en `docs/ui/` después de propagar las decisiones de preparación a las especificaciones, separando lo observado en el prototipo de lo propuesto. Regenerar el prototipo de `docs/ux` con DS-001 a DS-003 y someter ambos a aprobación del promotor. Diseñar después las funcionalidades de impacto visual 2 y 3. Ningún plan empieza antes. | Preparación global. Contrato y prototipo aprobados, con referencia en el seguimiento. |

La enmienda constitucional derivada, un principio nuevo de experiencia de uso y diseño, se acumula con las de CAMBIO-003 a CAMBIO-005.

## CAMBIO-007 · Decisiones de la revisión independiente

Decisiones del promotor del 19-12-2026, tomadas en el chat para cerrar los asuntos reservados de la [revisión independiente](specs/revision-independiente.md). Se propagan a las especificaciones afectadas en el paso 5 de la preparación.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| REV-001 | Resuelve B-04. Aplazar a una versión posterior los perfiles protegidos y las autorizaciones de automatización: RF-087a a RF-087k con sus criterios, ACL-001 a ACL-008, ACL-069 y ACL-070. Se mantiene RF-087: perfiles de exportación con exclusiones, sin contraseña, desbloqueo, firma ni revocación. Un parámetro ordinario nunca incluye contenido que el perfil excluye. | 011 y 012 retiran los requisitos aplazados y conservan RF-087. CA-PERFIL-01 se reformula sin «perfil protegido». |
| REV-002 | Resuelve B-02 en la CLI. Una conversión de secuencias con pérdida se detiene por defecto con un código de salida específico y un JSON que enumera cada pérdida, sin escribir. Con `--aceptar-perdidas` convierte e incluye las pérdidas en el informe. La fuente original nunca se sobrescribe. | 007 define la matriz de conservación, degradación y pérdida de las seis direcciones. 012 añade el parámetro, el código y el caso de prueba con y sin aceptación. |
| REV-003 | Resuelve A-1. Ratificar ACL-009 a ACL-061 en bloque y, tras su revisión individual, ACL-062 a ACL-068, ACL-071, ACL-074 y ACL-075. ACL-072 queda concretada por REV-002 y ACL-073 por REV-004. Las precisiones de A-17, A-18, M-9, A-21 y A-3 con A-4 completan ACL-062, ACL-063, ACL-065, ACL-067 y ACL-071 sin cambiar su sentido. | Registro de aclaraciones ratificadas en esta sección. |
| REV-004 | Resuelve A-6 y A-7. Por debajo de la versión mínima firmada, el escritorio entra en modo restringido. Permite terminar o cancelar el trabajo en curso, abrir proyectos en solo lectura, exportar una copia del proyecto o de sus fuentes, generar el paquete de diagnóstico, actualizar o instalar manualmente y salir. Bloquea editar, importar, conectar, comparar, migrar y convertir. La CLI solo atiende ayuda, versión y diagnóstico, y para el resto devuelve el código específico. La mínima nunca baja: una mínima errónea se corrige publicando una versión que la cumpla. | 016 enumera las acciones y sus pruebas. Enmienda del principio IV aplicada en la constitución 2.1.0 el 19-12-2026. |
| REV-005 | Resuelve M-7. No renumerar. Desambiguar los numerales parecidos con la tabla siguiente y citar con la funcionalidad delante cuando haya confusión posible, por ejemplo «015 · CA-035a». Los identificadores nuevos siguen un solo formato: `RF-NNN`, `CA-NNN` y sufijos en minúscula. | Comprobado el 19-12-2026: ningún identificador RF, RNF, CA o EV está definido en dos especificaciones. |

### Registro de aclaraciones ratificadas

| Aclaraciones | Fuente | Fecha de ratificación | Aprobador | Estado |
|---|---|---|---|---|
| ACL-001 a ACL-008 | Revisión transversal, opción C | — | — | Aplazadas por REV-001 |
| ACL-009 a ACL-061 | Revisión transversal, opciones elegidas por el promotor | 19-12-2026 | Promotor | Vigentes |
| ACL-062 a ACL-068, ACL-071, ACL-074, ACL-075 | [Revisión transversal](specs/revision-transversal.md), por delegación | 19-12-2026, tras revisión individual | Promotor | Vigentes, con las precisiones de REV-003 |
| ACL-069, ACL-070 | Revisión transversal, por delegación | — | — | Aplazadas por REV-001 |
| ACL-072 | Revisión transversal, por delegación | 19-12-2026 | Promotor | Vigente, concretada por REV-002 |
| ACL-073 | Revisión transversal, por delegación | 19-12-2026 | Promotor | Vigente, sustituida en su alcance por REV-004 |

### Numerales que pueden confundirse

| Numerales | Funcionalidad de cada uno |
|---|---|
| CA-035, CA-036, CA-037, CA-038 | 011 |
| CA-035a, CA-035b, CA-036a, CA-037a | 015 |
| CA-035c, CA-036b, CA-037c, CA-038b | 017 |
| CA-037b, CA-038a | 002 |
| CA-016 | 002 (HU-002) |
| CA-016-A, CA-016-B | 016 (HU-016) |

La enmienda del principio IV derivada de REV-004 se acumula para aplicarla con aprobación expresa al final del paso 5.

## CAMBIO-008 · Decisiones de los planes que modifican especificaciones

Decisiones del promotor del 19-12-2026, tomadas en el chat al aprobar los planes del paso 7. Las demás decisiones de los planes (D-NNN-n) no cambian requisitos y constan en cada `plan.md`.

| ID | Decisión aprobada | Destino y comprobación |
|---|---|---|
| PLN-001 | D-009-2, opción A. En Mermaid, salvo la familia de secuencias, el mínimo común de RF-116 se limita a aplicar estilos y cambiar etiquetas, porque la biblioteca calcula la distribución. Mover y redimensionar aparecen deshabilitados con el motivo «Mermaid calcula la distribución». | RF-116 y CA-116 de [010](specs/010-edicion-bidireccional/spec.md), matriz de [009](specs/009-mermaid/plan.md). CA-116 comprueba la excepción. |
| PLN-002 | Resuelve R1-06 de la revisión independiente de planes. CA-072 pasa de 8.000 tablas y 25.000 relaciones a 5.000 tablas y 15.000 relaciones, dentro de los topes de 006 (5.000 tablas) y 003 (25.000 elementos). Los topes no cambian. | CA-072 de [017](specs/017-validacion/spec.md), UI-TEST-052 y 017 T010. |
