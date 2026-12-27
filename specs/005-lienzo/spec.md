# Especificación de HU-005 · Lienzo y distribución inteligente

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-004 OBJ-007 · OUT-004 OUT-008 · Dependencias 003

## Escenarios de usuario y verificación

### HU-005 · Prioridad P1 propuesta

Como arquitecto, quiero organizar el lienzo para explicar una parte del sistema sin alterar las demás.

**Comprobación independiente**. **CA-BASE-005**. Reordenar la selección conservando coordenadas externas, zoom y acceso por teclado.

### Casos límite y recuperación

Seleccionar dos nodos unidos a un tercero externo. Reordenar y deshacer. Comparar coordenadas externas y comprobar que las conexiones conservan sus extremos.

## Requisitos y aceptación

### DEC-038 · Paneles

- **RF-017**. Permitir acoplar, dividir vertical y horizontalmente, mover pestañas entre paneles y ventanas, maximizar temporalmente, guardar distribuciones y restablecer la inicial.
- **CA-017 · EV-017**. Separar código y escena en monitores distintos, maximizar y restaurar. Verificar también una ruta por teclado.

### DEC-064 · Estilos

- **RF-043**. Editar colores, tipografías, tamaños, bordes y conectores con grosor, recorrido y terminaciones. Permitir edición múltiple, estilos reutilizables, formato condicional, copiar, pegar y restablecer formato. Los estilos nunca se escriben en la fuente: se guardan en el complemento o en el proyecto (RF-045). Los colores se eligen entre los tokens de categoría del sistema de diseño o se validan contra el contraste mínimo.
- **CA-043 · EV-043**. Asignar color por esquema, distinguir grupos de tablas mediante una etiqueta definida por el usuario (por ejemplo, hechos y dimensiones) y destacar claves. Comparar la fuente byte a byte antes y después: no cambia.

### DEC-065 · Precedencia visual

- **RF-044**. Resolver por propiedad en orden descendente de ajuste manual, regla condicional ordenada, estilo reutilizable, valor del tipo y tema general. Mostrar origen y permitir quitar la excepción manual. Con vistas guardadas (ACL-010), el ajuste manual de la vista precede al ajuste manual del modelo, y ambos preceden a las demás capas.
- **CA-044 · EV-044**. Cambiar el fondo a rojo y conservar el borde heredado. Quitar el fondo local y recuperar el azul de la regla.


### Estilos con nombre del proyecto y reglas (26-12-2026)

- **RF-043a**. Los estilos reutilizables tienen nombre y se guardan en el proyecto: se pueden crear, aplicar, renombrar y borrar, y viajan con la carpeta o el paquete. Un documento sin proyecto los guarda en su complemento (RF-045).
- **CA-043b**. Crear un estilo, aplicarlo, renombrarlo y abrir una copia del proyecto en otro equipo: el estilo sigue aplicado con su nombre nuevo. Borrarlo devuelve los elementos a la capa siguiente sin tocar la fuente ni las posiciones.
- **RF-044a**. Reglas condicionales ordenadas por tipo o por «nombre contiene» (sin distinguir mayúsculas) que aplican un estilo. Gana la primera que coincide. El ajuste manual de un elemento manda sobre la regla (RF-044).
- **CA-044b**. Dos reglas coinciden con una tabla: se aplica la primera; al subir la segunda, cambia. Un ajuste manual del fondo no se pierde al reordenar.

### M-5 · Modos de distribución

- **RF-107**. Distinguir tres modos. **Manual**: la persona coloca cada elemento. **Automática**: un algoritmo recoloca todo el diagrama o la selección sin tener en cuenta la disposición anterior. **Inteligente**: recoloca reduciendo cruces y longitud de conexiones, respeta los elementos fijados y minimiza el desplazamiento respecto a la disposición anterior. La reorganización completa aplica la automática o la inteligente a todo el diagrama, crea antes una versión (RF-010) y se deshace en un solo paso.
- **RF-107a**. La distribución automática e inteligente respeta el tope de RF-104a de 003: hasta 200 tablas o nodos, provisional hasta T015. Por encima se aplica el modo de rendimiento de 017 y se avisa. Decidido por el promotor el 19-12-2026.
- **CA-107 · EV-107**. Fijar dos tablas y aplicar la distribución inteligente: las fijadas no se mueven y el desplazamiento medio de las demás es menor que con la automática sobre la misma escena. Aplicar la reorganización completa y deshacerla en un paso.

**CA-LIENZO-01 · PI-001 §7.1**. Permitir distribución manual, automática e inteligente, alineación y ajuste a cuadrícula magnética. Partir de una escena con conexiones cruzadas y una disposición conocida con menos cruces. Comprobar el ajuste de los nodos a la cuadrícula, la alineación y la reducción de cruces en ese caso. Reabrir y cotejar posiciones y estilos. En una operación parcial, mantener las coordenadas externas.

### Estilos por vista · ACL-010

- **CA-044a**. Aplicar un color manual en una sola vista según [RF-061b](../014-ingenieria-inversa/spec.md). Cambiar después el color predeterminado del modelo. La vista personalizada conserva su color y las que lo heredan muestran el nuevo. Quitar la excepción recupera el color vigente según RF-044 sin alterar posición ni tamaño.

### Navegación entre vistas · ACL-011

- **CA-055b**. Usar solo el teclado para abrir el indicador de [RF-055a](../006-dbml/spec.md), consultar una tabla y cerrar la previsualización. Comprobar que el foco vuelve al indicador. Ocultar los indicadores y volver a mostrarlos sin modificar relaciones ni posiciones.

### Distribución al contraer ramas · ACL-012

- **CA-055d**. Desde A, expandir dos ramas que llegan a D mediante B y C según [RF-055b](../006-dbml/spec.md). Mostrar D una sola vez. Contraer la rama de B y conservar D mientras sea visible por C. Volver a expandir y cotejar las posiciones personalizadas de las tablas con las anteriores a la contracción.

### Navegación comparativa · ACL-014

- **CA-062d**. En la comparación de [RF-062a](../015-migraciones/spec.md), recorrer las diferencias mediante teclado en paralelo y en superposición. Distinguir altas, bajas y modificaciones estructurales sin depender solo del color. Según RF-062b (ACL-015), mover una tabla sin cambiar su estructura no debe generar una marca de diferencia ni una parada de navegación. Al salir, comprobar que la comparación no alteró las posiciones guardadas en las vistas.

### Vinculación entre versiones · ACL-017

- **CA-062j**. Crear una correspondencia gráfica según [RF-062d](../015-migraciones/spec.md). Repetir la vinculación mediante la lista usando solo el teclado. Verificar que ambos métodos identifican los mismos extremos y producen la misma comparación. Cancelar una corrección y comprobar que se conserva el vínculo confirmado.

### A-13 · Vista estructurada

- **RF-105**. Ofrecer, para cada diagrama, una vista estructurada alternativa al lienzo: lista jerárquica de elementos y sus relaciones, operable por teclado y legible con lector de pantalla. Seleccionar en ella selecciona en el lienzo y en el código, y a la inversa. Es la vista que recorre [RNF-070](../017-validacion/spec.md). En los lenguajes con jerarquía en la escena (BPMN, 008) la vista es un árbol anidado por `padre` (procesos › carriles › elementos › flujos, en orden de recorrido) con el patrón de árbol de ARIA (flechas, Inicio, Fin, abrir y cerrar; nivel, posición y estado anunciados) y sigue siendo usable con miles de elementos; los demás lenguajes conservan su lista.
- **CA-105 · EV-105**. Con Narrador de Windows y sin ratón, recorrer un diagrama de 50 tablas en la vista estructurada, llegar a una relación, oír sus dos extremos y su cardinalidad, y seleccionarla: el lienzo la destaca.

### Vista del lienzo (promotor, 26-12-2026)

Vale para todos los tipos de diagrama del lienzo (grafos y secuencias). Cambiar la vista nunca cambia la fuente ni las posiciones.

- **RF-135**. La primera vez que se abre un diagrama se ve entero y centrado, también si supera el tamaño del modo de rendimiento (sustituye en este punto la apertura por la esquina superior izquierda de D-EJ-08 de 017). Después se recuerda la vista (002 RF-006). Si al reponerla se ve menos del 10 % de los elementos, o ninguno (decisión del promotor, 26-12-2026), el diagrama se centra entero. Un elemento se ve si asoma, aunque sea en parte; en las secuencias cuentan también los mensajes. Un diagrama que la aplicación ha encuadrado (al abrirlo, al reponerlo o con «Ajustar a la ventana») sigue entero y centrado si cambia el tamaño del lienzo, hasta que la persona mueve la vista.
- **CA-135**. Abrir un modelo de varias decenas de tablas: todas se ven, centradas. Desplazarlo fuera de la vista y reabrir: vuelve a verse entero. Desplazarlo dejando visible menos del 10 % de las tablas y reabrir: vuelve a verse entero. Desplazarlo dejando visible el 10 % o más y reabrir: la vista no cambia. Una secuencia más larga que la ventana se abre entera.
- **RF-136** (modificado por el promotor el 27-12-2026). Los controles del lienzo ofrecen el conmutador «Mano» junto a «Ajustar a la ventana», activado por defecto; el estado que deje la persona se recuerda. Con la mano activada (mano inteligente), arrastrar el fondo desplaza la vista, un clic selecciona un elemento, arrastrar un elemento lo mueve y Mayús + arrastrar en el fondo selecciona con recuadro. Desactivada, el arrastre se comporta como antes (arrastrar el fondo selecciona con recuadro en los grafos; las secuencias desplazan y admiten además Mayús + arrastrar). Mantener Espacio activa la mano pura temporal: todo arrastre desplaza, sin mover ni seleccionar, salvo al escribir en un campo o en el editor. El desplazamiento con los botones central y derecho se mantiene donde ya existía.
- **CA-136** (modificado el 27-12-2026). Con la mano activada, arrastrar el fondo desplaza y conserva la selección, pulsar un elemento lo selecciona, arrastrarlo lo mueve y Mayús + arrastrar selecciona los elementos enteros del recuadro. Con la mano desactivada, arrastrar el fondo de un grafo selecciona con recuadro. Con Espacio mantenido, arrastrar sobre un elemento desplaza la vista y no mueve ni selecciona nada. Escribir un espacio en el editor lo inserta y no activa la mano. El conmutador se usa con teclado, expone su estado y lo muestra sin depender del color. Al reabrir la aplicación se conserva el estado elegido.
- **RF-137**. «Ajustar a la ventana» muestra todo el diagrama centrado (PAR-014), con el botón o con Ctrl+0 cuando el foco está en el lienzo, sin animación con movimiento reducido.
- **CA-137**. Tras alejarse del contenido, ajustar muestra todos los elementos sin cambiar la fuente ni las posiciones.
- **RF-138** (PAR-016; decisión del promotor, 26-12-2026). Al pasar el puntero por un elemento se destacan sus relaciones y los elementos de sus extremos; al pasarlo por una relación, ella y sus extremos. No depende solo del color: la relación gana grosor y el extremo un contorno discontinuo. No cambia la selección, la vista, las posiciones ni la fuente; no actúa con la mano pura (Espacio) ni mientras se arrastra, y no reconstruye la escena. La información equivalente por teclado es la vista «Estructura del diagrama» (RF-105).
- **CA-138**. En un modelo con varias tablas relacionadas, pasar el puntero por una destaca solo sus relaciones y las tablas unidas a ella; al salir, todo vuelve como estaba y la selección no cambia. Con la mano inteligente sí se destaca; con Espacio mantenido o arrastrando no se destaca nada. En una secuencia, pasar por un participante destaca sus mensajes.

### Cinta, división inicial, superposiciones y ayuda (promotor, 27-12-2026)

Valen para todos los tipos de diagrama. Ninguna cambia la fuente ni las posiciones.

- **RF-150**. Un documento se abre con el código a la izquierda y el diagrama a la derecha, al 50 %. Si la persona ya eligió otra distribución (pestañas, arriba y abajo u otra), se respeta. Sin elección propia y con una ventana más estrecha que la mínima del contrato visual (1024 px lógicos, por ejemplo con zoom del 200 %), código y diagrama quedan en pestañas. «Restablecer distribución inicial» vuelve a la división.
- **CA-150**. Abrir un documento sin haber tocado la distribución: código a la izquierda y diagrama a la derecha, con anchos iguales. Unir en pestañas y reabrir la aplicación: siguen las pestañas. Restablecer: vuelve la división. A 900 px de ancho sin elección previa: pestañas.
- **RF-151**. Ningún menú, desplegable ni globo flotante se sale de la ventana: se desplaza o cambia de lado junto a su control y, si no cabe entero, tiene desplazamiento propio. Vale en el borde derecho e inferior, con la ventana mínima y con zoom del 200 %.
- **CA-151**. A 1024 × 640 y a 512 × 320, abrir cada menú de la barra del documento: el menú queda entero dentro de la ventana y todas sus opciones se alcanzan.
- **RF-152**. Las acciones del diagrama y de la distribución están en una sola cinta a todo el ancho del área de documento, por encima del código y del diagrama, sin pestañas y en los grupos Navegar, Vista guardada, Mostrar, Organizar y Ventana. Los lenguajes sin vistas ni detalle muestran solo los grupos con acciones propias. La cinta se pliega a una fila de iconos con un botón, lo recuerda, se pliega sola si falta ancho y, si aún no cabe, pasa los grupos sobrantes a un menú «Más». La leyenda de trazos se abre desde su botón. Es una barra de herramientas con una sola parada de tabulación y flechas. El estado activado no depende solo del color. Se conservan las acciones, los atajos y los avisos anteriores, también en la ventana aparte del lienzo.
- **CA-152**. En un modelo DBML, todas las acciones anteriores se ejecutan desde la cinta con ratón y solo con teclado. En una secuencia Mermaid no aparecen Vista guardada ni Detalle. Plegarla, recargar: sigue plegada. A 1024 px no hay desplazamiento horizontal y todas las acciones se alcanzan.
- **RF-153**. Los botones de la cinta, de la barra de actividades, de la barra de estado y los botones de icono explican lo que hacen con un globo propio que sustituye a `title`: nombre, atajo si lo tiene y una frase. Aparece al pasar el puntero, tras un retardo breve, y al enfocar con el teclado; se cierra con Escape; el puntero puede entrar en él (WCAG 1.4.13); se asocia con `aria-describedby` y no se sale de la ventana. Un botón apagado sigue pudiendo enfocarse, muestra además el motivo y no actúa.
- **CA-153**. Enfocar «Fijar» sin selección con el teclado: se lee nombre, frase y motivo; pulsarlo no hace nada; Escape cierra el globo. Pasar el puntero del botón al globo no lo cierra.
- **RF-154**. El sistema de diseño ofrece una interrogación desplegable (Toggletip) con una explicación más larga: se abre al pulsarla, se anuncia, se cierra con Escape o al pulsar fuera y no se sale de la ventana. Su colocación en las pantallas es una fase posterior. La colocación la fija RF-155.
- **CA-154**. Con teclado, abrir la interrogación, leer la explicación y cerrarla con Escape sin perder el foco.
- **RF-155** (promotor, 27-12-2026, punto 4). Interrogaciones de RF-154 explican para qué sirve cada cosa en cuatro zonas: cinta y diagrama (relaciones sugeridas, indicadores, vistas guardadas, detalle, reorganización automática e inteligente y leyenda); paneles laterales (Estructura, con la leyenda visual de áreas, iconos y marcas; Inspector, con el origen del estilo; Problemas, Historial y puntos de restauración, y Búsqueda); conexiones y migraciones (entornos y clase producción, autorización, comprobaciones programadas, comparación, destino, estrategia, simulación y que la aplicación nunca ejecuta el SQL); preferencias y exportación (copias y retención, referencias omitidas, cambios apartados, cachés, guardado automático, formatos, temas y opciones). Cada explicación tiene de dos a cuatro frases en lenguaje llano: qué hace, cuándo usarlo y qué no cambia. Solo se pone donde el nombre no basta, en es, en, pt y fr. En la cinta hay como mucho una por grupo; plegada, una sola para todo lo que muestra. No añade paradas de tabulación a la barra y no altera el plegado ni «Más».
- **CA-155**. En un modelo DBML, abrir con teclado la interrogación del grupo «Organizar», leer la diferencia entre automática e inteligente y cerrarla con Escape sin perder el foco. Con la cinta plegada hay una sola interrogación y contiene las mismas explicaciones. En un diálogo, Escape cierra la explicación y deja el diálogo abierto. En una secuencia no aparecen las explicaciones de acciones que no existen.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 005 |
|---|---|
| DS-002 y DS-004 | Lienzo siempre opaco. Tonos de categoría, selección, rejilla y relaciones desde tokens con contraste de 3:1. |
| VAL-003 | Tope de elementos por escena con diagnóstico identificable (RF-104). |
| Principio VI | Movimiento reducido según el ajuste Efectos (RF-093). PAR-018 lo verifica. |

### Texto legible sobre un fondo elegido (promotor, 27-12-2026)

- **RF-154a**. Si la persona, una regla o la fuente ponen un color de fondo a un elemento y no el del texto, el nombre, los campos, los tipos, los iconos y las marcas pasan a negro o blanco, el que más contraste dé sobre ese fondo (al menos 4,5:1), en claro y oscuro, en pantalla y al exportar. Si la persona fijó el color del texto, se respeta.
- **RF-154b** (promotor, 27-12-2026). Varias relaciones entre los mismos dos elementos, en cualquier sentido, se dibujan en paralelo y con sus etiquetas separadas, en un orden estable, en pantalla y al exportar (diagramas de flujo, estados, clases, entidad-relación y DBML).

## Criterios de éxito compartidos

- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-008**. El usuario puede reorganizar una parte del lienzo conservando las posiciones ajenas a la selección.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- **RF-105a** (promotor, 27-12-2026, opción B de la maqueta). En DBML, la vista estructurada agrupa las tablas por `TableGroup` o por área (RF-054e de 006), con un encabezado del color del grupo y su recuento. Cada tabla muestra su nombre en JetBrains Mono seminegrita con la marca de su color y el número de relaciones; al abrirla, sus campos con icono de familia, nombre, marcas y tipo a la derecha, y sus relaciones como texto. Un filtro busca por nombre de tabla y de campo. Conserva el patrón de árbol, el teclado, la ventana virtual de filas y los nombres accesibles completos. BPMN y los demás lenguajes conservan su árbol. **Sin aprobar:** los grupos empiezan abiertos y se pueden plegar; «Otras» va al final; filtrando por un campo la tabla se abre con solo los campos que coinciden; cuando no hay ningún grupo ni área no se muestran encabezados. Al abrir una tabla van primero los campos y después las relaciones, como en la maqueta (cambia el orden de UI-DEC-022 de 006), y el número cuenta todas las que la tocan, salientes y entrantes; una entrante se lee con su origen calificado.

- Aristas de verificación (A-8): CA-044a usa las vistas de 014 (RF-061b); CA-055b y CA-055d, la exploración de 006 (RF-055a y RF-055b); CA-062d y CA-062j, la comparación de 015 (RF-062a a RF-062d); la persistencia de posiciones, la revisión de 002. 005 entrega primero la geometría con escenas fijas, y esos criterios se cierran cuando el productor correspondiente está integrado.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-002 | HU-005 | Distribución automática | Reordenar sin perder conexiones ni mover elementos externos a la selección. |
| PAR-012 | HU-005 | Desplazamiento | Recorrer un modelo extenso sin cambiar coordenadas del modelo. |
| PAR-013 | HU-005 | Zoom | Variar la escala sin modificar la fuente. |
| PAR-014 | HU-005 | Encuadre | Mostrar todos los elementos tras alejarse del contenido. |
| PAR-015 | HU-005 | Minimapa | Identificar el área visible y comprobar que cambia al desplazarse. |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Destacar conexiones y ofrecer información equivalente con teclado. |
| PAR-017 | HU-005 | Selección de conexiones | Distinguir la conexión seleccionada mediante clic o teclado. |
| PAR-018 | HU-005 | Animación de selección | Sustituir la animación por una señal estática con movimiento reducido. |

## Diseño de interacción

Consultar [UX-005 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-105 y RF-107 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
