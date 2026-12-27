# Especificación de HU-011 · Importación, exportación e interoperabilidad

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-006 · OUT-007 · Dependencias 002 003 006 007 008 009

## Escenarios de usuario y verificación

### HU-011 · Prioridad P1 propuesta

Como analista de BI, quiero preparar documentos legibles para compartir solo el contenido autorizado.

**Comprobación independiente**. **CA-BASE-011**. Contrastar PNG, SVG, PDF, JPEG, WebP, Markdown, HTML autónomo, fuentes, SQL y Draw.io con casos de referencia.

### Casos límite y recuperación

Exportar una escena válida y otra con errores. Comparar la salida individual y el informe consolidado. Repetir en modo estricto y comprobar que conserva el destino anterior.

## Requisitos y aceptación

### DEC-053 · Documentación consolidada

- **RF-032**. Exportar individualmente o con --combine a PDF, HTML autónomo y Markdown. Incluir portada con nombre y descripción, índice enlazado, secciones por carpetas, títulos, descripciones, gráficos y navegación. Numerar el PDF. Fuente opcional con --include-source.
- **CA-032 · EV-032**. Abrir sin red un HTML de 25 diagramas, seguir el índice y comprobar que el código está ausente por defecto.

### DEC-054 · Consolidado con errores

- **RF-042b** (promotor, 27-12-2026). SVG, PNG, WebP, JPEG y PDF dibujan las tablas y los grupos DBML como en pantalla (RF-054b y RF-054e de 006), en el tema de exportación y también en mosaico. El nivel «claves» muestra las filas PK y FK sin tipo y «titulos» solo la cabecera. Los temas claro y oscuro usan los colores de lienzo, superficie, borde y texto del sistema de diseño, también en los demás diagramas que dibuja Go (**sin aprobar:** sustituyen a la paleta propia de la exportación). **Sin aprobar:** el tema monocromático usa blanco y grises.
- **RF-042c** (promotor, 27-12-2026: «igual que en pantalla»). La exportación de SVG, PNG, WebP, JPEG y PDF usa lo que la persona guardó en el complemento del documento: posiciones, tamaños, ajustes manuales, estilos reutilizables y reglas, con la precedencia de RF-044 de 005. Vale para DBML y, en posiciones, tamaños y estilos, para BPMN. Desde la aplicación incluye los cambios visuales aún sin recargar y las relaciones lógicas aceptadas (RF-055 de 006). La CLI usa el complemento y los estilos del proyecto si están junto al documento o en la carpeta de la entrada; si no, la colocación automática. Un complemento ilegible no impide exportar: se usa la colocación automática y se avisa. El complemento forma parte de la huella de `--update`. **Sin aprobar:** no se aplica la composición ni la distribución de una vista guardada abierta (se exporta el modelo); las relaciones sugeridas, que no son parte del modelo, no se exportan; la CLI no lee las relaciones lógicas; Mermaid conserva el SVG de su motor, que no usa el complemento.
- **CA-042c**. Mover dos tablas, cambiar el color de una y el tamaño de otra, y exportar desde la aplicación y con la CLI: la salida refleja las posiciones, el color y el tamaño. Sin complemento, la salida es la colocación automática. La fuente y el complemento no cambian.
- **RF-042d** (promotor, 27-12-2026). Las relaciones se dibujan como en pantalla: recorrido ortogonal con esquinas suaves entre los lados de los nodos que se miran, por delante de las zonas y por detrás de las tablas, en el color de relación del tema (DS-002), con trazo continuo, discontinuo o punteado según su tipo y la etiqueta de cardinalidad legible sobre un fondo opaco. En BPMN solo se recalculan las relaciones de los elementos movidos; las demás conservan su recorrido del archivo.
- **CA-042d**. Con una relación física y una lógica entre tablas movidas, comprobar en la salida que ningún tramo se dibuja sobre una tabla de sus extremos, el trazo de cada una y la cardinalidad, en claro y oscuro.

- **RF-033**. Identificar el documento incompleto, resumir incidencias y sustituir cada gráfico fallido por una sección explicativa. Devolver error. Con --strict conservar la salida previa ante cualquier fallo. El alcance de --strict y los estados de resultado se definen en [RF-118](../012-cli/spec.md).
- **CA-033 · EV-033**. Con tres errores en 50 diagramas, comprobar 47 gráficos y tres avisos salvo autorización de PREG-053. Con --strict no sustituir el destino.

### DEC-055 · Perfiles

- **RF-034**. Seleccionar manualmente o por carpeta, nombre, tipo y etiquetas. Guardar perfiles reutilizables dentro del proyecto para escritorio y CLI mediante --profile. Excluir credenciales, permisos y rutas privadas.
- **CA-034 · EV-034**. Compartir el perfil cliente con otro equipo y obtener la misma selección sin transferir autorizaciones.

### DEC-056 · Selección segura

- **RF-035**. Usar perfiles manuales por defecto. En dinámicos incluir solo coincidencias y dar prioridad a exclusiones. Permitir previsualizar y simular mediante --dry-run. Excluir el código fuente por defecto.
- **CA-035 · EV-035**. Añadir un borrador que coincida con inclusión y exclusión. Comprobar que no sale y que la simulación no genera archivos.

### DEC-057 · Plantillas

- **RF-036**. Ofrecer varias plantillas prediseñadas con logotipo, colores, tipografía, encabezados, pies, título, descripción y autor. Excluir editor visual e intercambio de plantillas en la primera versión. El logotipo es un recurso del proyecto con ruta relativa. El autor es un campo que escribe la persona en el perfil o la plantilla; nunca se toma del usuario del sistema.
- **CA-036 · EV-036**. Aplicar identidad propia a una plantilla y verificar encabezados y pies en el resultado sin cambiar el diagrama.

### DEC-058 · Composición PDF

- **RF-037**. Permitir ajuste, página adaptativa y mosaico con solapamiento y marcas de continuidad. Previsualizar. Admitir --page-size con A4, A3, A2, A1, A0, Carta o automático, --orientation vertical, horizontal o automática, --fit, --tile y --scale. Solapamiento inicial de 10 mm, ajustable. --fit es incompatible con --tile y con --scale; --tile admite --scale. Una combinación incompatible se rechaza antes de escribir.
- **CA-037 · EV-037**. Dividir una escena extensa en mosaico. Cada conexión que cruza un borde de página tiene marca de continuidad en las dos páginas y ningún elemento queda fuera de todas ellas. Rechazar --fit con --tile.

### DEC-059 · PDF por defecto

- **RF-038**. Exportar el diagrama individual a escala natural en página adaptativa. En consolidados usar A4 con orientación automática por página. Respetar parámetros explícitos.
- **CA-038 · EV-038**. Exportar la misma escena grande de forma individual y consolidada. En el segundo caso comprobar vista general y detalles si procede.

### DEC-060 · Legibilidad

- **RF-039**. Usar umbral de texto relevante de 10 puntos, regulable de 7 a 14 mediante --min-font-size. Si la reducción automática lo incumple, incluir vista general y detalles legibles. Informar del número de páginas antes de exportar.
- **CA-039 · EV-039**. Comparar texto resultante justo por debajo y en el umbral. Comprobar los extremos y rechazar valores fuera del intervalo. La impresión real es una prueba manual guiada, separada de la automática.

### DEC-061 · Ajuste explícito

- **RF-040**. Si --fit exige texto inferior al umbral, prevalece el ajuste. En escritorio advertir del tamaño y ofrecer alternativas. En CLI advertir y generar, salvo --strict, que falla sin sustituir el anterior.
- **CA-040 · EV-040**. Con texto final de 4 puntos frente a 10 configurados, comprobar ambas salidas y la advertencia.

### DEC-062 · Imágenes

- **RF-041**. Usar escala 2x inicial. PNG y WebP sin pérdida y transparentes, JPEG al 95 % con fondo blanco. Admitir --scale, --width, --height, --dpi, --quality para JPEG y --background según formato. Conservar proporciones.
- **CA-041 · EV-041**. Mostrar dimensiones y advertir del riesgo de memoria. Verificar proporciones, canal alfa y fondo con cada formato.

### DEC-063 · Tema de salida

- **RF-042**. Usar claro por defecto, independiente del editor. Ofrecer oscuro, actual, monocromático y personalizado con colores de elementos, líneas, textos y fondos. Persistir selección en perfiles y admitir --theme. En la CLI no existe tema «actual» y se rechaza. «Personalizado» solo se toma de un perfil o del proyecto. Las exportaciones incrustan Inter y JetBrains Mono (DS-003).
- **CA-042 · EV-042**. Exportar en claro desde el editor oscuro. Reabrir y comprobar que el original conserva sus estilos.

### Nivel de detalle al exportar (26-12-2026)

- **RF-042a**. Al exportar un diagrama DBML se elige el nivel de detalle: como se ve (el del zoom del lienzo), solo títulos, claves (PK y FK) o completo. Desde la aplicación el nivel por omisión es «como se ve», para que la salida coincida con la pantalla (promotor, 27-12-2026); «compacto» se exporta sin tipos, y el nivel solo cambia las filas, no la posición ni el tamaño de las tablas. La CLI exporta completo. **Sin aprobar:** «detallado» se exporta como completo, y si las tablas visibles tienen niveles distintos vale el del zoom. En los demás lenguajes no se ofrece.
- **CA-042a**. Exportar el mismo modelo en «solo títulos», «claves» y «completo»: el primero no contiene columnas, el segundo solo las claves y el tercero todas. La fuente y el lienzo no cambian.

### DEC-074 · Exportación parcial

- **RF-053**. Bloquear gráficos con errores salvo confirmación en escritorio o --allow-partial en CLI. Marcar el resultado incompleto e informar de omisiones. Rechazar junto con --strict.
- **CA-053 · EV-053**. Verificar que las advertencias no bloquean. En consolidado sin permiso, usar sección de error según PREG-033.

### DEC-088 · Draw.io

- **RF-067**. Importar y exportar .drawio y XML editable. Mantener posiciones, dimensiones, colores y conexiones compatibles. Recuperar semántica de tablas, relaciones y BPMN cuando sea fiable. Conservar objetos desconocidos como gráficos si es seguro.
- **CA-067 · EV-067**. En ida y vuelta identificar pérdidas, previsualizar y confirmar antes de convertir. Mantener intacto el original y bloquear contenido activo según la definición de [RF-113](../008-bpmn/spec.md).

### DEC-089 · Importación SQL

- **RF-068**. Detectar dialecto, solicitar elección si es ambiguo y analizar DDL compatible distribuido entre sentencias. Previsualizar, seleccionar objetos e informar de errores por línea y sentencias sin interpretar.
- **CA-068 · EV-068**. Con CREATE, ALTER, registros y una definición inválida, importar válidos solo tras confirmar la importación parcial. Ignorar registros de INSERT, UPDATE y DELETE. No ejecutar el archivo.

### DEC-108 · Exclusiones de perfil

- **RF-087**. Dar prioridad a las exclusiones del perfil sobre documentos, fuente y definiciones SQL frente a los parámetros ordinarios. Cambiar las exclusiones es una edición ordinaria del perfil, sin protección adicional en la primera versión (REV-001). Mantener la precedencia visual de PREG-047.
- **CA-087 · EV-087**. Con el perfil cliente que excluye la fuente y --include-source, devolver error descriptivo sin generar contenido incompatible. Un cambio de tema ordinario sigue permitido.


**CA-INFORME-01 · RF-033, RF-040 y RF-053**. Con un gráfico inválido y otro válido, conservar el válido y presentar una sección de error para el inválido en el consolidado ordinario sin permiso parcial. Devolver error. Repetir con --strict y comprobar que el archivo anterior queda intacto. Rechazar la combinación de --strict y --allow-partial antes de escribir.

### REV-001 · Requisitos aplazados a una versión posterior

Por decisión del promotor del 19-12-2026 ([REV-001](../../Historias.md#cambio-007--decisiones-de-la-revisión-independiente)), la primera versión no incluye perfiles protegidos ni autorizaciones de automatización. Quedan aplazados ACL-001 a ACL-008 (RF-087a a RF-087k y CA-087a a CA-087r), ACL-069 y ACL-070 con sus criterios. Su texto se conserva en el commit `0c0c731` para retomarlo. RF-087 sigue vigente sin protección.

### Informe comparativo de vistas · ACL-014

- **CA-062c**. Exportar el informe de [RF-062a](../015-migraciones/spec.md) desde el escritorio. Cotejar las vistas de origen y destino, el sentido de la comparación y la representación textual y gráfica de los mismos cambios estructurales según RF-062b (ACL-015). Verificar que un cambio de comentario o posición no se contabiliza en el informe. Comprobar que las restricciones de RF-087 se aplican también a las vistas históricas y que el informe no revela contenido excluido.

### Intercambio de correspondencias · ACL-018

- **CA-062m**. Exportar un conjunto de [RF-062e](../015-migraciones/spec.md) asociado a conexiones con credenciales y cadenas de conexión de prueba. Verificar que el archivo no contiene contraseñas, tokens, cadenas de conexión ni direcciones privadas de servidores. Importarlo en otro equipo sin las conexiones originales y comprobar que se pueden revisar las correspondencias y sus conflictos sin acceder a las bases de datos.

### PAR-020 · Salida SQL desde DBML

- **RF-117**. Exportar DDL desde un modelo DBML en el dialecto elegido, con tablas, columnas, tipos, claves primarias y foráneas físicas, índices y restricciones. Las relaciones lógicas y sugeridas no se exportan como claves foráneas (RF-055). Una construcción sin equivalente en el dialecto se advierte y no se inventa.
- **CA-117 · EV-117**. Exportar un modelo con claves compuestas, una relación física y una lógica. Analizar el SQL con la importación de RF-068: las claves coinciden con el modelo y la relación lógica no aparece.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 011 |
|---|---|
| VAL-002 | Las importaciones de Draw.io y SQL siguen RF-067 y RF-068: lo desconocido se informa y no se ejecuta. |
| VAL-003 | Topes de tamaño de archivo importado, número de objetos, páginas y memoria estimada de imagen. Superarlos avisa antes de exportar (RF-041). |
| DS-003 | Fuentes incrustadas en PDF, SVG y HTML para obtener el mismo resultado en cualquier equipo. |
| TST-003 | Mutation testing en el analizador SQL. |

### Diseño aprobado el 26-12-2026 · etiquetas, plantillas y exportación parcial

Aprobado por el promotor. Precisa RF-034, RF-036 y RF-053 sin renumerarlos.

- **RF-034 (etiquetas)**. Las etiquetas son de cada documento. Se editan en las propiedades del documento desde el explorador, se guardan en el manifiesto del proyecto, viajan con él y sirven de filtro en la selección dinámica de los perfiles.
- **RF-036 (identidad de la plantilla)**. En la pestaña Publicación se personalizan el logotipo del proyecto, los colores con comprobación de contraste, la tipografía entre las ya incluidas, el encabezado, el pie, el título, la descripción y el autor escrito. No hay editor visual. El logotipo es una entrada no confiable: solo PNG o JPEG, con tope de tamaño y de dimensiones, y con ruta dentro del proyecto. SVG no se admite.
- **RF-053 (gráfico parcial)**. Sin gráfico vigente, los formatos de imagen siguen deshabilitados. Un gráfico parcial se exporta con la marca visible «Incompleto» en la propia salida. La marca sigue el idioma de la interfaz (decisión del promotor del 26-12-2026): «Incompleto» en español y portugués, «Incomplete» en inglés e «Incomplet» en francés. La CLI usa su idioma configurado si existe y, si no, español.

- **RF-042e** (promotor, 27-12-2026: «igual que en pantalla»). SVG, PNG, WebP, JPEG y PDF dibujan los diagramas de flujo, clases, entidad-relación, estados y secuencia de Mermaid desde la escena, como la pantalla (009 RF-115a a e, 007 RF-112a), con el complemento del documento; sustituye para estas familias a lo dicho en RF-042c sobre el SVG del motor. BPMN dibuja las formas y colores de 008 RF-113a. Las demás familias de Mermaid conservan el SVG de su motor. Límites: lo que la escena no representa tampoco se ve en pantalla (formato Markdown de las etiquetas, iconos e imágenes dentro de nodos y las formas no listadas en RF-115a).

## Criterios de éxito compartidos

- **OUT-007**. Las exportaciones admitidas conservan el contenido y la legibilidad del diagrama.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- Las conversiones entre sintaxis de secuencia se verifican en [007](../007-secuencias/spec.md) (CA-108). 011 no tiene criterios de conversión de secuencias (B-02).
- El informe comparativo de vistas de CA-062c usa el perfil seleccionado y los formatos de RF-032 (M-23).
- 011 y 014 acuerdan la representación del esquema para SQL y DBML. 015 reutiliza esa representación. Importar texto SQL nunca abre una sesión de escritura.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-019 | HU-011 | Importación SQL | Leer DDL y obtener las tablas sin ejecutar sentencias. |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastar las claves del SQL generado con el esquema. Ver RF-117. |
| PAR-021 | HU-011 | SVG | Abrir el archivo exportado y cotejar etiquetas. |
| PAR-022 | HU-011 | PNG | Cotejar dimensiones y fondo con la configuración. |
| PAR-023 | HU-011 | PDF | Comprobar que la paginación conserva el contenido. |

## Diseño de interacción

Consultar [UX-011 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-117 es nuevo de esta especificación y se trasladará a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
