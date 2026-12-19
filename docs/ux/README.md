# Diseño de interacción · Diagramas

19 de diciembre de 2026 · Aprobado · [Abrir el prototipo](index.html) · [Tema claro](editor.png) · [Tema oscuro](oscuro.png)

Regenerado y aprobado por el promotor el 19-12-2026 junto con el [contrato de arquitectura visual](../ui/arquitectura-visual.md) (UI-DEC-001 a UI-DEC-003, aprobadas) y [CAMBIO-006](../../Historias.md#cambio-006--experiencia-de-uso-y-sistema-de-diseño): paleta «D · Pizarra y teja», Inter y JetBrains Mono, vidrio en paneles y selector Sistema, Claro y Oscuro. Las propuestas de paleta comparadas están en [primera ronda](propuestas-paletas.html) y [segunda ronda](propuestas-paletas-2.html).

## Recorrido de cinco minutos

1. Abrir el HTML en el navegador. No requiere servidor. Los cambios viven en memoria. El marco y el menú simulan los nativos de Windows: en el producto los dibuja el sistema.
2. En la barra de actividades, alternar Explorador y Estructura. Seleccionar una tabla en la estructura: se selecciona también en el lienzo y en el inspector.
3. Borrar una llave en la fuente. El lienzo conserva la última vista válida marcada como obsoleta y el panel Problemas lista los errores. Pulsar un problema lleva a su línea. Deshacer con Ctrl+Z.
4. Con una tabla enfocada, F2 la renombra y actualiza sus referencias. Un nombre repetido se rechaza y conserva el anterior. Las flechas la mueven.
5. En Conexiones, leer el catálogo de desarrollo. Aparecen tres avisos con su importancia, el entorno en la barra de estado y el contador en Cambios del catálogo. Ver diferencias abre una pestaña de comparación. Simular y cambiar la selección deja la simulación desactualizada.
6. Activar comprobaciones en producción: el diálogo muestra destino, horario y alcance, y exige confirmar.
7. En Preferencias, cambiar apariencia y efectos, y simular una versión inferior a la mínima: banda de avisos, documento en solo lectura y exportación disponible.
8. Ctrl+Mayús+P abre la paleta de órdenes. F6 recorre las regiones. Cerrar la pestaña con cambios abre el diálogo de guardar.

## Decisiones de diseño

La ventana es un espacio de trabajo de documentos (UI-DEC-001): la barra de actividades cambia el panel lateral y lo que se edita o revisa se abre en pestañas, de modo que el documento no desaparece al consultar conexiones o avisos. El marco y el menú son nativos (UI-DEC-002). La ventana mínima es de 1024 × 640 px; por debajo de 1280 px el inspector y el panel lateral se pliegan (UI-DEC-003). No hay distribución de móvil.

Los colores son los tokens de DS-002 con los nombres que tendrá `@diagramas/design-system`. Los ocho tonos de categoría se han armonizado con la paleta D y superan 4,5:1 sobre la superficie y el lienzo en ambos temas. El lienzo, el editor, las tablas, la banda de avisos y la barra de estado son opacos. Los paneles y superposiciones usan vidrio, que pasa a opaco con Efectos Reducidos o Sin efectos, o si el sistema pide reducir la transparencia o el movimiento. El símbolo es un pictograma SVG original sin material de marca de terceros. El prototipo no incorpora el paquete del sistema de diseño ni sus componentes.

## Cobertura por funcionalidad

Las secciones siguientes describen la interacción y distinguen la demostración del comportamiento pendiente. La [constitución](../../.specify/memory/constitution.md), [Historias](../../Historias.md) y el [mapa](../governance/feature-map.md) conservan su autoridad.

### UX-001 · Inicio e identidad

El título de la ventana identifica proyecto y documento. La apariencia se cambia en Preferencias sin abandonar el trabajo.

**Cobertura actual**. Apariencia, efectos, regiones, paleta de órdenes y recorrido con F6 disponibles. Falta validar la ventana nativa y la paridad de PAR-001 a PAR-031.

### UX-002 · Proyectos

Desde Bienvenida o el explorador, abrir un archivo y reconocer el documento activo por su pestaña. Ante cambios locales pedir confirmación antes de sustituirlo. En producción, el diálogo de cierre agrupa documentos y permite cancelar.

**Cobertura actual**. Se admite un archivo de ejemplo por sesión. La descarga de fuente no guarda posiciones ni un proyecto portable.

### UX-003 · Renderizado

Al revisar una fuente incorrecta conservar la última escena identificada como anterior. Una respuesta tardía no desplaza una revisión más reciente.

**Cobertura actual**. Escena local simplificada. El motor sin pantalla requiere piloto.

### UX-004 · Editor

Código, Dividido y Lienzo conservan el texto. El estado inferior informa de errores. En el producto, seleccionar un diagnóstico llevará a su posición y explicará cómo corregirlo.

**Cobertura actual**. Edición, aviso y recuperación con deshacer disponibles. Sin diagnóstico por línea.

### UX-005 · Lienzo

Seleccionar una tabla y moverla con puntero o flechas. La rueda cambia el zoom y Encuadrar recupera el conjunto. Restablecer distribución conserva la fuente.

**Cobertura actual**. Interacción, inspector y vista estructurada disponibles. Pendientes minimapa, ramas y distribución inteligente.

### UX-006 · DBML

Distinguir PK y FK con texto. Mostrar el nombre, campos y tipos de cada tabla y un modo compacto. Las relaciones deben poder consultarse sin depender de las líneas.

**Cobertura actual**. Subconjunto de DBML. La fuente facilita inspeccionar referencias. Falta la vista estructurada completa.

### UX-007 · Secuencias

Elegir sintaxis de origen y destino, revisar participantes y orden de mensajes. Si hay pérdidas, mostrar diferencias y ofrecer cancelar antes de sustituir la fuente.

**Cobertura actual**. Diseño documental. Probar seis direcciones y la ruta sin Java.

### UX-008 · BPMN

Mantener carriles y eventos visibles al editar. Seleccionar una rama sin destino debe revelar el problema en el texto y permitir corregirlo sin perder el proceso.

**Cobertura actual**. Diseño documental. Pendiente recorrido con un proceso real.

### UX-009 · Mermaid

Mostrar familia y capacidades disponibles. Al encontrar una construcción incompatible conservar el original y señalar el fragmento afectado.

**Cobertura actual**. Diseño documental. Pendiente inventario por familia.

### UX-010 · Edición bidireccional

Editar la tabla seleccionada, mostrar el efecto sobre las referencias y permitir cancelar o aplicar. Ante duplicidad conservar el nombre anterior y explicar el conflicto.

**Cobertura actual**. Cambio de nombre y deshacer en el ejemplo. Falta la vista de diferencias para regeneración.

### UX-011 · Intercambio

Abrir Exportar, elegir formato y descargar. Ante texto inválido, conservar el acceso a la fuente y bloquear la salida gráfica dudosa. En producción revisar las exclusiones antes de compartir.

**Cobertura actual**. Descarga real de DBML y SVG. Pendientes perfiles, informes y demás formatos.

### UX-012 · CLI

Sin ventanas. Informar por entrada y formato, distinguir omisión de fallo y conservar la salida anterior si falta autorización. Un lote parcial devuelve error global.

**Cobertura actual**. Contrato de interacción documental. El prototipo no contiene un ejecutable.

### UX-013 · Conexiones

Conexiones diferencia desarrollo de producción con texto e icono, y la barra de estado muestra el entorno activo. Antes de autorizar producción mostrar destino, horario y permiso de lectura. Cancelar mantiene la programación inactiva.

**Cobertura actual**. Simulación local sin credenciales ni consultas.

### UX-014 · Ingeniería inversa

Consultar ejemplo y acceder a las diferencias. Los avisos deben indicar proyecto y origen. Si falta cobertura, conservar la referencia anterior y no inferir bajas.

**Cobertura actual**. Aviso y transición simulados. Falta catálogo navegable y programación real.

### UX-015 · Comparación

En la pestaña de comparación, revisar origen y destino, seleccionar operaciones, identificar riesgo y simular. La eliminación aparece desmarcada. Al cambiar la selección se retira la estimación anterior del ejemplo.

**Cobertura actual**. Escenario fijo independiente del editor. La versión final debe conservar y marcar la simulación desactualizada según ACL-030. No genera ni ejecuta SQL.

### UX-016 · Distribución

En Preferencias, mostrar política vigente, comprobación manual y versión instalada. Avisar de errores y proteger el trabajo antes de instalar.

**Cobertura actual**. La acción manual explica el modo demostración. Sin red, instalación ni publicación.

### UX-017 · Accesibilidad y escala

Recorrido por teclado, etiquetas legibles, señales además del color y estados accesibles. A gran escala conservar búsqueda, cancelación y recuperación del encuadre.

**Cobertura actual**. Verificación parcial en navegador. Quedan lectores de pantalla, pruebas de contraste, escalado y mediciones nativas.

## Evidencia y límites

Windows · Chromium de Playwright, servidor local temporal en 127.0.0.1 · 19 de diciembre de 2026. Ventana de 1440 × 900 y de 1100 × 700. Capturas: [tema claro](editor.png) y [tema oscuro](oscuro.png).

Recorrido automatizado con resultado correcto: fuente inválida con escena obsoleta y problemas listados, salto a la línea, deshacer, renombrado con referencias y rechazo de duplicado, lectura simulada del catálogo con tres avisos y entorno visible, comparación con simulación desactualizada al cambiar la selección, modo restringido con fuente de solo lectura y exportación disponible, paleta de órdenes, cambio de tema y de efectos, diálogo de cierre con cambios, F6 entre regiones y ningún botón sin nombre accesible. Sin desbordamiento horizontal en ambas medidas. La consola solo registró la ausencia de favicon.

Límites. Inter y JetBrains Mono no están instaladas en el equipo de revisión: se vieron con Segoe UI Variable y Cascadia Mono. No se ejecutó axe-core ni un lector de pantalla. El contraste del vidrio se apoya en una opacidad del 80 % sin medición sobre el peor fondo. La sintaxis de ejemplo se limita a nombres simples, campos por línea, tipos de una palabra y marcas pk o ref. La revisión de navegador no acredita el comportamiento de Wails ni el cumplimiento de accesibilidad. Véanse [pruebas](../../TESTING.md) y [riesgos](../governance/risks.md).
