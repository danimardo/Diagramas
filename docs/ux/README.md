# Diseño de interacción · Diagramas

19 de diciembre de 2026 · Propuesta para revisión · [Abrir el prototipo](index.html) · [Tema claro](editor.png) · [Tema oscuro](oscuro.png)

## Recorrido de cinco minutos

1. Abrir el HTML en el navegador. El ejemplo de ventas tiene cinco tablas y cuatro relaciones. No requiere servidor. Los cambios viven en memoria.
2. En Dividido, seleccionar pedidos, pulsar el lápiz y renombrarla a ordenes. Revisar las referencias en pagos y lineas. Deshacer con la flecha de la barra superior.
3. Borrar una llave de cierre, observar el aviso inferior y recuperar la fuente con Deshacer. Usar Tab para enfocar una tabla, flechas para moverla y Entrar para editar. Arrastrar el fondo para desplazar la escena.
4. Abrir Exportar y descargar SVG. Ctrl+S o Cmd+S descarga el texto DBML. El archivo de texto no conserva la distribución. Usar Inicio para volver a abrirlo.
5. Abrir Datos, consultar el ejemplo, revisar Cambios y simular con y sin la eliminación. En Ajustes alternar el tema. Ningún control del prototipo abre conexiones reales.

## Decisiones de diseño

Se prioriza el editor para trabajo frecuente de arquitectura y programación. El analista de BI y el administrador acceden a Datos y Cambios desde la misma barra. La distribución coloca la fuente junto al modelo para reducir los cambios de contexto. El prototipo usa un panel de código del 25 % con un mínimo de 280 px. Bajo 741 px apila los paneles y sitúa la navegación abajo para comprobar el comportamiento de ventanas estrechas de escritorio.

La revisión del paquete local 1.14.0 y de sus reglas UXEF orientó la escala 12/14/16 px, las jerarquías de peso, los colores semánticos por tema y el foco visible. Se han dibujado un símbolo y pictogramas SVG originales. Azul noche para navegación, índigo para selección, menta para estado y ámbar para advertencias. Segoe UI y Consolas con alternativas del sistema evitan cargar fuentes externas. El prototipo es autónomo y no incorpora el paquete corporativo. La adaptación de componentes Svelte se comprobará en ASM-001.

## Cobertura por funcionalidad

Las secciones siguientes describen la interacción y distinguen la demostración del comportamiento pendiente. La [constitución](../../.specify/memory/constitution.md), [Historias](../../Historias.md) y el [mapa](../governance/feature-map.md) conservan su autoridad.

### UX-001 · Inicio e identidad

La barra superior identifica proyecto y documento. El tema se cambia sin abandonar el trabajo. La marca representa tres entidades conectadas.

**Cobertura actual**. Temas y navegación disponibles. Falta validar la ventana nativa y la paridad de PAR-001 a PAR-031.

### UX-002 · Proyectos

Desde Inicio, abrir un archivo y reconocer el documento activo. Ante cambios locales pedir confirmación antes de sustituirlo. En producción, el diálogo de cierre agrupa documentos y permite cancelar.

**Cobertura actual**. Se admite un archivo de ejemplo por sesión. La descarga de fuente no guarda posiciones ni un proyecto portable.

### UX-003 · Renderizado

Al revisar una fuente incorrecta conservar la última escena identificada como anterior. Una respuesta tardía no desplaza una revisión más reciente.

**Cobertura actual**. Escena local simplificada. El motor sin pantalla requiere piloto.

### UX-004 · Editor

Código, Dividido y Lienzo conservan el texto. El estado inferior informa de errores. En el producto, seleccionar un diagnóstico llevará a su posición y explicará cómo corregirlo.

**Cobertura actual**. Edición, aviso y recuperación con deshacer disponibles. Sin diagnóstico por línea.

### UX-005 · Lienzo

Seleccionar una tabla y moverla con puntero o flechas. La rueda cambia el zoom y Encuadrar recupera el conjunto. Restablecer distribución conserva la fuente.

**Cobertura actual**. Interacción disponible. Pendientes minimapa, ramas y distribución inteligente.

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

Datos diferencia desarrollo de producción por nombre. Antes de autorizar producción mostrar destino, horario y permiso de lectura. Cancelar mantiene la programación inactiva.

**Cobertura actual**. Simulación local sin credenciales ni consultas.

### UX-014 · Ingeniería inversa

Consultar ejemplo y acceder a las diferencias. Los avisos deben indicar proyecto y origen. Si falta cobertura, conservar la referencia anterior y no inferir bajas.

**Cobertura actual**. Aviso y transición simulados. Falta catálogo navegable y programación real.

### UX-015 · Comparación

En Cambios, revisar origen y destino, seleccionar operaciones, identificar riesgo y simular. La eliminación aparece desmarcada. Al cambiar la selección se retira la estimación anterior del ejemplo.

**Cobertura actual**. Escenario fijo independiente del editor. La versión final debe conservar y marcar la simulación desactualizada según ACL-030. No genera ni ejecuta SQL.

### UX-016 · Distribución

En Ajustes, mostrar política vigente, comprobación manual y versión instalada. Avisar de errores y proteger el trabajo antes de instalar.

**Cobertura actual**. La acción manual explica el modo demostración. Sin red, instalación ni publicación.

### UX-017 · Accesibilidad y escala

Recorrido por teclado, etiquetas legibles, señales además del color y estados accesibles. A gran escala conservar búsqueda, cancelación y recuperación del encuadre.

**Cobertura actual**. Verificación parcial en navegador. Quedan lectores de pantalla, pruebas de contraste, escalado y mediciones nativas.

## Evidencia y límites

Windows · Chromium headless con Playwright · 19 de diciembre de 2026. Procedimiento local de revisión en .local/ux-review.cjs con Playwright Core y Chromium disponibles en el equipo. Se abrió el archivo local a 1440 × 900, 1024 × 900 y 390 × 840. El documento no presentó desbordamiento horizontal en esas tres medidas. Se revisó visualmente el tema claro a 1440 × 900 y el oscuro a 1366 × 850.

La revisión automatizada registró un desplazamiento de 10 unidades con flecha, renombrado con referencias actualizadas, deshacer, descarga de un SVG válido con cinco grupos, conservación de cinco tablas ante texto incompleto, autorización simulada, simulación y alternancia de tema. No se registraron excepciones de página en el recorrido. No se ha comprobado el conjunto de flujos en todas las medidas.

La sintaxis de ejemplo se limita a nombres simples, campos por línea, tipos de una palabra y marcas pk o ref. No usar con modelos reales para validar fidelidad. La revisión de navegador no acredita el comportamiento de Wails ni el cumplimiento global de accesibilidad. Véanse [pruebas](../../TESTING.md) y [riesgos](../governance/risks.md).
