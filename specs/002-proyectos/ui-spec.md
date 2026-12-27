# Especificación UX/UI · 002 Proyectos

Propuesta del 19-12-2026 · Lote 1 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define Inicio (llamada Bienvenida hasta el 27-12-2026), explorador, pestañas, guardado, cierre, conflictos, recuperación al arrancar, proyectos de terceros y propiedades del proyecto. Todo encaja en las regiones del contrato.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Retomar el trabajo | USR-001, USR-002 · diaria | Arranque | Sesión restaurada o Inicio con recientes. |
| T2 · Abrir y crear documentos | Todas · diaria | Explorador, Inicio, Ctrl+N | Pestaña con su proyecto de pertenencia visible. |
| T3 · Guardar y cerrar sin perder nada | Todas · diaria | Ctrl+S, cerrar pestaña o ventana | Cada documento queda guardado, en borrador o descartado por decisión expresa. |
| T4 · Resolver un cambio externo | USR-002 · ocasional | Guardar un documento cambiado fuera | Decisión informada, sin pisar el archivo ajeno. |
| T5 · Recuperarse de una interrupción | Todas · rara, crítica | Arranque tras un corte | Completar, revertir o rescatar sin bloquear otros proyectos. |
| T6 · Abrir un proyecto ajeno | USR-001, USR-004 · ocasional | Abrir un proyecto recibido | Contenido revisable sin conceder acceso ni ejecutar nada. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-001 | Inicio | UI-REG-006, pestaña | Contrato. Recientes, nuevo, abrir y recuperación pendiente. |
| — | Explorador | UI-REG-003 | Contrato. Árbol de proyectos y documentos, con marcas de estado. |
| UI-SCR-007 | Cierre con cambios | UI-REG-012, diálogo | Contrato. Decisión breve y bloqueante (UX-INT-005). |
| UI-SCR-010 | Nuevo documento | UI-REG-012, diálogo | Elegir tipo y destino (RF-020). |
| UI-SCR-011 | Recuperación | UI-REG-006, pestaña | Revisar operaciones interrumpidas con detalle (RF-090). |
| UI-SCR-012 | Acceso del proyecto | UI-REG-012, diálogo | Conceder o revocar permisos locales (RF-022). |
| UI-SCR-013 | Configuración local y compartida | UI-REG-012, diálogo | Previsualizar y elegir (RF-046). |
| UI-SCR-014 | Propiedades del proyecto | UI-REG-006, pestaña | Copias, cifrado, inclusión y vínculos (RF-021, RF-081 a RF-083). Sección «Copias automáticas»: activarlas, carpeta, cifrado con consentimiento y guardar (disposición: propuesta sin aprobar). Un fallo se avisa en la banda de avisos. «Incluir definiciones completas en las copias», desmarcada, se aplica al marcarla (RF-082). Si el destino está en OneDrive se indica aquí y con un aviso la primera vez, con «Revisar copias» y «Entendido» (RF-081). |

Esquemas: [Inicio y explorador](design/wireframes/bienvenida-explorador.md), [cierre con cambios](design/wireframes/cierre.md), [conflicto externo](design/wireframes/conflicto.md) y [recuperación](design/wireframes/recuperacion.md).

## UI-DEC-005 · Recuperación al arrancar

- **Tarea comparada.** T5: tras un corte, una operación de 30 escrituras quedó en 18 y un archivo cambió fuera (CA-090). Caso de error: ninguna opción es verificable.
- **A · Diálogo modal al arrancar.** Obliga a decidir antes de trabajar. Es claro, pero bloquea también los proyectos no afectados, en contra de RF-090.
- **B · Banda de avisos y pestaña Recuperación** (elegida). La banda indica qué proyectos están afectados y abre la pestaña. Los documentos afectados se abren en solo lectura hasta decidir. Los demás proyectos funcionan con normalidad. La pestaña lista cada archivo con su estado verificado (escrito, pendiente, cambiado fuera) y solo ofrece las acciones verificables: completar, revertir o rescate manual (UX-INT-003, UX-INT-004).

## UI-DEC-006 · Conflicto con un cambio externo

- **Tarea comparada.** T4: guardar un documento que otra herramienta cambió. Caso de error: vuelve a cambiar mientras se decide (CA-005).
- **A · Diálogo al guardar.** Inmediato, pero desaparece al cancelar y la advertencia se pierde, en contra de RF-ACL-074.
- **B · Banda de avisos del documento con acciones** (elegida). La banda persiste mientras el documento esté activo y su pestaña muestra una marca de conflicto. Acciones: Ver diferencias, Recargar, Sobrescribir… (con confirmación), Guardar como y Más tarde. Se resuelve una vez por documento aunque tenga varias vistas. Si el archivo cambia otra vez antes de sobrescribir, la comparación se repite.

## Recorridos y foco

- **T1.** Con restauración activa se recuperan ventanas, pestañas, documento activo, cursor, selección, zoom y paneles (RF-006). Sin ella, se abre Inicio con el foco en el primer reciente. Un reciente que ya no existe muestra el motivo junto a Quitar y Relocalizar (RF-095).
- **T2.** Ctrl+N abre UI-SCR-010 con el tipo seleccionado por última vez y el foco en la lista de tipos; Entrar crea «Sin título N» en una pestaña nueva. Las pestañas muestran el proyecto cuando hay dos documentos con el mismo nombre (CA-015). El explorador marca vínculos (icono de enlace) y destinos rotos (texto «no encontrado»), con Relocalizar en su menú contextual.
- **T3.** La pestaña y el título muestran un punto con cambios. Guardar informa del resultado real por documento: «Guardando…», «Guardado» o el error, sin confirmar antes de terminar (UX-INT-001). Al cerrar con cambios, UI-SCR-007 lista los documentos con casillas, marcados todos, con Guardar seleccionados, Mantener como borradores, Descartar… y Cancelar. El foco inicial está en Guardar seleccionados. Descartar pide una segunda confirmación que nombra los documentos.
- **T4.** Ver la decisión UI-DEC-006. Ver diferencias abre una pestaña de comparación entre lo local y el archivo.
- **T6.** Un proyecto ajeno abre en modo restringido con banda de avisos: «Proyecto recibido: no se ejecuta nada y los recursos externos están bloqueados». Revisar acceso abre UI-SCR-012 con lectura y escritura separadas por recurso. Las concesiones se recuerdan solo en este equipo.

## Componentes

Árbol, pestañas con marca, diálogo con lista de casillas, banda de avisos, lista con estado, pestaña de comparación (compartida con 010 y 015), menú contextual y campo de contraseña con indicador de fortaleza para el cifrado.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| UI-EST-010 cambios sin guardar | Edición posterior al último guardado | Punto en pestaña, explorador y título. |
| Guardando | Escritura en curso | Indicador en la pestaña; la edición sigue permitida. |
| Fallo al guardar | Permiso, disco o conflicto | Banda de avisos con la causa y reintento; el borrador se conserva (RF-014). |
| UI-EST-008 conflicto | Archivo cambiado fuera al guardar | UI-DEC-006. Guardado automático suspendido para ese documento. |
| Almacén local caído | Fallo de SQLite (RF-008) | Banda persistente, reintento y copia de emergencia; cierre silencioso deshabilitado con motivo. |
| UI-EST-011 solo lectura | Formato incompatible (RF-080), recuperación pendiente o proyecto ajeno | Candado en la pestaña y motivo en la barra de estado. |
| Reciente no disponible | Movido o sin permiso | Motivo, Quitar y Relocalizar. |
| Vínculo pendiente | Proyecto abierto en otro equipo (RF-098) | Marca en el explorador y acción Relocalizar. |
| UI-EST-002 vacío | Sin recientes | Inicio con sus fichas y una nota que explica qué aparecerá en Recientes. |

Prioridad cuando coinciden: almacén local caído > recuperación pendiente > conflicto > fallo al guardar > solo lectura.

## Ventana y adaptación

Las pestañas que no caben se desplazan con flechas y un menú de pestañas abiertas. Los nombres largos se recortan por el centro y el nombre completo aparece en la información emergente y en el nombre accesible.

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-007 | RF-007 | Cerrar la ventana con un «Sin título» y un documento con ruta: el diálogo lista ambos; Mantener como borradores cierra y al reabrir se recuperan sin cambiar los originales. |
| UI-TEST-008 | RF-005, RF-ACL-074 | Cambiar fuera un documento abierto en dos vistas y guardar: aparece una sola banda; cancelar la mantiene y las dos vistas conservan la misma revisión. |
| UI-TEST-009 | RF-090 | Simular una operación interrumpida: la banda aparece, los documentos afectados están en solo lectura y otro proyecto se edita con normalidad. |
| UI-TEST-010 | RF-015 | Abrir dos documentos homónimos de proyectos distintos: las pestañas muestran el proyecto y Narrador lo anuncia. |
| UI-TEST-011 | RF-095 | Abrir desde recientes un proyecto movido y otro sin permiso: cada uno muestra su motivo con Quitar y Relocalizar. |
| UI-TEST-012 | RF-022 | Abrir un proyecto ajeno: no se ejecuta nada, los recursos externos aparecen bloqueados y conceder lectura no concede escritura. |
| UI-TEST-013 | RF-020 | Ctrl+N, elegir DBML y escribir sin guardar; reiniciar: «Sin título 1» se recupera. |
| UI-TEST-046 | RF-055c | Bajo un modelo DBML del explorador, flecha derecha muestra sus vistas guardadas (o «Sin vistas guardadas»); crear una la añade sin volver a expandir; flecha abajo y izquierda recorren el árbol y Enter abre la vista como vista de trabajo. F2 y Supr sobre la vista la renombran o la borran ([UI-DEC-021](../014-ingenieria-inversa/ui-spec.md), RF-061c). |

## Reglas UXEF aplicadas

UX-NAV-004, UX-NAV-005, UX-INT-001, UX-INT-002, UX-INT-003, UX-INT-004, UX-INT-005, UX-A11Y-005, UX-LAYOUT-005.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 1.

## Paleta de órdenes (25-12-2026)

Aprobado por el promotor: Ctrl+Mayús+P abre las órdenes del menú con su atajo, búsqueda sin distinguir acentos, las no disponibles atenuadas con su motivo, las recientes arriba y manejo completo por teclado; el botón de la pantalla vacía la abre.

Detalles, propuesta sin aprobar: diálogo con campo de búsqueda y lista (combobox); flechas, Inicio, Fin, Intro y Escape; la opción no disponible se puede recorrer para leer el motivo pero no se ejecuta; se recuerdan las cinco últimas órdenes en este equipo, marcadas «Reciente»; no se abre sobre otro diálogo; solo contiene las entradas del menú, no otras órdenes de la ventana.

## Preferencias › Almacenamiento (25-12-2026)

Categoría nueva de UI-SCR-004 (RF-088, T086). Muestra el total del historial local y, por proyecto, lo que ocupa cada tipo (puntos manuales, de emergencia, borradores, deshacer y automáticos). «Ver qué se liberaría» enseña cuántos puntos automáticos y cuánto espacio antes de «Liberar»; borradores, puntos manuales y de emergencia y copias no se pueden quitar desde aquí. Los límites editables son días, versiones por documento y tamaño máximo en MB; si al guardar se borraría algo, se dice cuánto y se pide confirmación. El aviso de límite superado lleva el botón «Ir a Almacenamiento».

**Cachés e índices** (T093, **propuesta sin aprobar**). Sección de la misma categoría: dice que no se guardan miniaturas ni cachés en disco, cuenta los dibujos y los documentos indexados en memoria y ofrece «Vaciar cachés e índices» (desactivado si no hay nada), con aviso de cuántos se vaciaron. Se cuenta al abrir la categoría. También se permite en modo restringido, porque no cambia datos.

**Cambios apartados** (T099; la función está aprobada por el promotor el 26-12-2026, la disposición es **propuesta sin aprobar**). Sección de la misma categoría: una fila por carpeta de `pendientes` con proyecto (o el nombre de la carpeta si no se puede leer), fecha y tamaño, y los botones «Abrir carpeta» (desactivado si el sistema no lo permite, con la ruta visible) y «Eliminar», que pide confirmación en la propia fila con «Cancelar» y «Eliminar definitivamente». Sin carpetas, lo dice.

**Copia con referencias omitidas** (T098, textos y disposición **propuesta sin aprobar**). En Propiedades, tras crear la copia, un aviso nombra cada archivo y el motivo; la copia automática lo muestra en la banda de avisos hasta que una copia posterior no omita nada.

Detalles, **propuesta sin aprobar**: casillas por proyecto para elegir qué liberar; los archivos sueltos y lo sin proyecto conocido forman un grupo; un contenido compartido cuenta una sola vez, en el tipo más protegido; intervalos de 1 a 3650 días, 10 a 1000 versiones y 100 MB a 100 GB; los límites de borradores y de deshacer no se editan; liberar y guardar límites se bloquean en modo restringido.

## Crear y ampliar proyectos (24-12-2026)

Las tres funciones (RF-020a a RF-020c) están **aprobadas por el promotor el 24-12-2026**. Los detalles de pantalla siguientes son **propuesta**, pendientes de revisión.

| Elemento | Propuesta |
|---|---|
| Entradas | «Nuevo proyecto» en Inicio y «Nuevo proyecto…» en Archivo (menú nativo) y en el explorador. «Añadir al proyecto…» en Archivo y en el explorador, solo con documentos sueltos abiertos. |
| UI-SCR-032 · Nuevo proyecto | Diálogo con Nombre y Carpeta vacía (escribir o Examinar). Una carpeta inexistente se crea si su carpeta superior existe. El foco empieza en Nombre; Intro crea. |
| UI-SCR-033 · Convertir carpeta | Se abre al intentar abrir una carpeta sin manifiesto que tenga diagramas. Muestra Nombre (propuesto: el de la carpeta), la lista de archivos que se incluirán y los omitidos con su motivo. Casillas «Conceder lectura» y «Conceder escritura», desmarcadas; la escritura incluye la lectura, como en «Revisar acceso…» (RF-020b). Cancelar no escribe nada. Sin diagramas se mantiene el error actual. |
| UI-SCR-034 · Añadir al proyecto | Lista con casilla y ruta relativa de cada documento suelto (marcado: el activo) y destino: un proyecto abierto en que se pueda escribir, o «Proyecto nuevo». Se **copia** el texto actual; el archivo original no cambia. La pestaña pasa a ser la del documento del proyecto. |
| Sobrescritura | Si un destino existe, no se escribe nada; el diálogo lo nombra y ofrece «Sobrescribir y añadir». Una ruta que ya está en el manifiesto no se puede sobrescribir. |
| Archivo ya dentro del proyecto | Si el documento suelto es el propio archivo de destino, solo se añade al manifiesto; con cambios sin guardar se pide guardar antes. |
| Omisiones al convertir | Carpetas que empiezan por punto y `node_modules` no se recorren; enlaces, rutas no válidas, archivos mayores que el tope y subcarpetas que ya son proyectos se listan como omitidos. |
| Confianza | El proyecto nuevo y vacío creado por la persona queda con lectura y escritura concedidas (**propuesta sin aprobar**). Una carpeta convertida puede ser ajena: se abre restringida, como cualquier carpeta, y la persona concede con «Revisar acceso…» (RF-022). |

Detalles decididos al implementar, igualmente **propuesta sin aprobar**: en el menú Archivo, «Nuevo proyecto…» va tras «Nuevo documento…» y «Añadir al proyecto…» tras «Abrir…», sin atajos; la ruta propuesta al añadir es el nombre del documento con la extensión de su tipo; el destino inicial es el primer proyecto abierto en que se puede escribir; tras crear o convertir se muestra el explorador; una carpeta sin manifiesto recibida al arrancar no ofrece conversión.

Fuera de alcance: mover o vincular (RF-021) al añadir, y deshacer persistente del documento suelto en el documento nuevo del proyecto.

## Preferencia «Complemento visual» (26-12-2026, propuesta sin aprobar)

En Preferencias › Guardado, grupo de opciones «Complemento visual (posiciones y estilos)»: «Solo en este equipo» (por omisión) y «Archivo junto al documento (.diagramas.json)». La ayuda aclara que los proyectos siempre lo llevan dentro.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.

## Inicio y cierre (27-12-2026)

Aplica RF-006a, RF-007a, RF-007b, RF-020d y RF-095a. Respuestas del promotor el 27-12-2026.

### UI-DEC-044 · Pantalla de inicio

- **Tarea comparada.** Una persona que abre la aplicación por primera vez decide qué pulsar sin conocer los términos «documento», «proyecto» o «paquete». Caso de contraste: quien ya tiene recientes y quiere retomarlos.
- **A · Portadas.** Cuatro fichas iguales en fila y los recientes debajo.
- **B · Lista ilustrada.** Fichas apiladas y los recientes en una columna.
- **C · Crear y continuar** (elegida por el promotor). A la izquierda «Crear algo nuevo»: ficha Nuevo documento con los cinco lenguajes a la vista y ficha Nuevo proyecto. A la derecha «Continuar con lo que tienes»: recientes, Abrir archivo o paquete y Abrir carpeta de proyecto. Ahorra un paso al crear.

| Elemento | Comportamiento |
|---|---|
| Fichas | Cada acción tiene un color de categoría, un dibujo vectorial decorativo y una explicación. El contenido se centra con un ancho máximo de 1120 px y pasa a una columna si no cabe. |
| Lenguajes | Pulsar uno abre UI-SCR-010 con ese lenguaje marcado. |
| Recientes | Icono, nombre, tipo y ruta. El botón de quitar es una X junto al nombre, con el rótulo «Quitar de recientes». Sin disponibilidad, motivo y Relocalizar. |
| UI-SCR-010 | Cinco fichas con dibujo, nombre técnico y una frase, y «Con un ejemplo» (marcado) o «En blanco». Es un grupo de opciones: se recorre con flechas e Intro crea. |
| Menú | Archivo añade «Cerrar» (Ctrl+W) y «Cerrar todo»; Ver añade «Ir al inicio». Cerrar se atenúa sin documento activo y Cerrar todo sin documentos ni proyectos. También están en la paleta de órdenes. |
| Cerrar todo | Cierra también las pestañas de propiedades de los proyectos cerrados. Preferencias y Recuperación siguen abiertas. |

Los textos de las explicaciones, los dibujos y el contenido de los ejemplos son **propuesta sin aprobar**. También que la ficha Nuevo documento se pueda pulsar entera, y que se recuerde durante la sesión si se eligió empezar en blanco.

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-156 | RF-006a, RF-095a | A 1366 × 768 las cuatro acciones y cuatro recientes se ven sin desplazarse, y a 2558 px el botón de quitar está a menos de 480 px del nombre. |
| UI-TEST-157 | RF-020d | Elegir Mermaid en Inicio y crear con el ejemplo muestra un dibujo sin errores; cerrarlo no pregunta y vuelve a Inicio. |
| UI-TEST-158 | RF-007a, RF-007b | «Cerrar todo» con cambios pregunta; cancelar conserva todo y descartar deja el explorador vacío y muestra Inicio. |
