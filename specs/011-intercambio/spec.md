# Especificación de HU-011 · Importación, exportación e interoperabilidad

Borrador para revisión · 18-12-2026 · CAMBIO-002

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

- **RF-033**. Identificar el documento incompleto, resumir incidencias y sustituir cada gráfico fallido por una sección explicativa. Devolver error. Con --strict conservar la salida previa ante cualquier fallo.
- **CA-033 · EV-033**. Con tres errores en 50 diagramas, comprobar 47 gráficos y tres avisos salvo autorización de PREG-053. Con --strict no sustituir el destino.

### DEC-055 · Perfiles

- **RF-034**. Seleccionar manualmente o por carpeta, nombre, tipo y etiquetas. Guardar perfiles reutilizables dentro del proyecto para escritorio y CLI mediante --profile. Excluir credenciales, permisos y rutas privadas.
- **CA-034 · EV-034**. Compartir el perfil cliente con otro equipo y obtener la misma selección sin transferir autorizaciones.

### DEC-056 · Selección segura

- **RF-035**. Usar perfiles manuales por defecto. En dinámicos incluir solo coincidencias y dar prioridad a exclusiones. Permitir previsualizar y simular mediante --dry-run. Excluir el código fuente por defecto.
- **CA-035 · EV-035**. Añadir un borrador que coincida con inclusión y exclusión. Comprobar que no sale y que la simulación no genera archivos.

### DEC-057 · Plantillas

- **RF-036**. Ofrecer varias plantillas prediseñadas con logotipo, colores, tipografía, encabezados, pies, título, descripción y autor. Excluir editor visual e intercambio de plantillas en la primera versión.
- **CA-036 · EV-036**. Aplicar identidad propia a una plantilla y verificar encabezados y pies en el resultado sin cambiar el diagrama.

### DEC-058 · Composición PDF

- **RF-037**. Permitir ajuste, página adaptativa y mosaico con solapamiento y marcas de continuidad. Previsualizar. Admitir --page-size con A4, A3, A2, A1, A0, Carta o automático, --orientation vertical, horizontal o automática, --fit, --tile y --scale.
- **CA-037 · EV-037**. Dividir una escena extensa y comprobar que las líneas se pueden seguir entre páginas sin omisiones.

### DEC-059 · PDF por defecto

- **RF-038**. Exportar el diagrama individual a escala natural en página adaptativa. En consolidados usar A4 con orientación automática por página. Respetar parámetros explícitos.
- **CA-038 · EV-038**. Exportar la misma escena grande de forma individual y consolidada. En el segundo caso comprobar vista general y detalles si procede.

### DEC-060 · Legibilidad

- **RF-039**. Usar umbral de texto relevante de 10 puntos, regulable de 7 a 14 mediante --min-font-size. Si la reducción automática lo incumple, incluir vista general y detalles legibles. Informar del número de páginas antes de exportar.
- **CA-039 · EV-039**. Comparar texto resultante justo por debajo y en el umbral. Comprobar los extremos y rechazar valores fuera del intervalo. Validar en impresión real.

### DEC-061 · Ajuste explícito

- **RF-040**. Si --fit exige texto inferior al umbral, prevalece el ajuste. En escritorio advertir del tamaño y ofrecer alternativas. En CLI advertir y generar, salvo --strict, que falla sin sustituir el anterior.
- **CA-040 · EV-040**. Con texto final de 4 puntos frente a 10 configurados, comprobar ambas salidas y la advertencia.

### DEC-062 · Imágenes

- **RF-041**. Usar escala 2x inicial. PNG y WebP sin pérdida y transparentes, JPEG al 95 % con fondo blanco. Admitir --scale, --width, --height, --dpi, --quality para JPEG y --background según formato. Conservar proporciones.
- **CA-041 · EV-041**. Mostrar dimensiones y advertir del riesgo de memoria. Verificar proporciones, canal alfa y fondo con cada formato.

### DEC-063 · Tema de salida

- **RF-042**. Usar claro por defecto, independiente del editor. Ofrecer oscuro, actual, monocromático y personalizado con colores de elementos, líneas, textos y fondos. Persistir selección en perfiles y admitir --theme.
- **CA-042 · EV-042**. Exportar en claro desde el editor oscuro. Reabrir y comprobar que el original conserva sus estilos.

### DEC-074 · Exportación parcial

- **RF-053**. Bloquear gráficos con errores salvo confirmación en escritorio o --allow-partial en CLI. Marcar el resultado incompleto e informar de omisiones. Rechazar junto con --strict.
- **CA-053 · EV-053**. Verificar que las advertencias no bloquean. En consolidado sin permiso, usar sección de error según PREG-033.

### DEC-088 · Draw.io

- **RF-067**. Importar y exportar .drawio y XML editable. Mantener posiciones, dimensiones, colores y conexiones compatibles. Recuperar semántica de tablas, relaciones y BPMN cuando sea fiable. Conservar objetos desconocidos como gráficos si es seguro.
- **CA-067 · EV-067**. En ida y vuelta identificar pérdidas, previsualizar y confirmar antes de convertir. Mantener intacto el original y bloquear contenido activo.

### DEC-089 · Importación SQL

- **RF-068**. Detectar dialecto, solicitar elección si es ambiguo y analizar DDL compatible distribuido entre sentencias. Previsualizar, seleccionar objetos e informar de errores por línea y sentencias sin interpretar.
- **CA-068 · EV-068**. Con CREATE, ALTER, registros y una definición inválida, importar válidos solo tras confirmar la importación parcial. Ignorar registros de INSERT, UPDATE y DELETE. No ejecutar el archivo.

### DEC-108 · Perfiles protegidos

- **RF-087**. Dar prioridad a exclusiones protegidas de documentos, fuente y definiciones SQL sobre parámetros ordinarios. Exigir autorización adicional explícita para cambiar la protección. Mantener la precedencia visual de PREG-047.
- **CA-087 · EV-087**. Con perfil cliente protegido y --include-source, devolver error descriptivo sin generar contenido incompatible. Un cambio de tema ordinario sigue permitido.


**CA-INFORME-01 · RF-033, RF-040 y RF-053**. Con un gráfico inválido y otro válido, conservar el válido y presentar una sección de error para el inválido en el consolidado ordinario sin permiso parcial. Devolver error. Repetir con --strict y comprobar que el archivo anterior queda intacto. Rechazar la combinación de --strict y --allow-partial antes de escribir.

### ACL-001 · Desbloqueo de perfiles

Opción C aprobada en la revisión transversal. Amplía DEC-108 y RF-087.

- **RF-087a**. Configurar por perfil si cambiar sus restricciones requiere confirmación explícita o contraseña. Permitir desbloquearlo temporalmente y volver a bloquearlo antes de que venza la autorización. Desbloquear permite modificar la protección, sin cambiar por sí solo las exclusiones.
- **CA-087a**. Con dos perfiles bloqueados, cancelar la confirmación del primero e introducir una contraseña incorrecta en el segundo. Ambos conservan sus restricciones. Autorizar después cada método por separado y comprobar que el permiso solo afecta al perfil elegido.
- **CA-087b**. Tras bloquear de nuevo o vencer el permiso, exigir otra autorización para modificar restricciones. Al compartir el perfil, conservar sus reglas sin transferir contraseñas ni desbloqueos. Aplicar RF-034 y la constitución al tratamiento de secretos.

### ACL-002 · Duración del desbloqueo

Opción C aprobada en la revisión transversal. Complementa ACL-001.

- **RF-087c**. Permitir configurar por perfil un desbloqueo para una operación, durante 5, 15, 30 o 60 minutos, o hasta cerrar la aplicación. Usar 15 minutos por defecto. Permitir el bloqueo manual en todas las modalidades.
- **CA-087d**. Desbloquear un perfil nuevo sin cambiar la duración. Comprobar que a los 14 minutos y 59 segundos permite iniciar un cambio de restricciones y que a los 15 minutos exige autorización para iniciar otro. Repetir en los límites de 5, 30 y 60 minutos.
- **CA-087e**. En modo de una operación, completar un cambio y comprobar que el siguiente requiere autorización. En modo de sesión, cerrar y reabrir la aplicación y comprobar que el perfil vuelve a estar bloqueado. En cada modalidad, bloquear manualmente y verificar que se exige autorización para el siguiente cambio.

### ACL-003 · Caducidad durante una operación

Opción C aprobada en la revisión transversal. Complementa ACL-002.

- **RF-087d**. Si el permiso caduca durante la edición de un perfil, conservar los cambios pendientes y exigir una nueva autorización antes de guardarlos. Hasta entonces siguen vigentes las restricciones guardadas. Las exportaciones ya autorizadas pueden finalizar con el alcance autorizado.
- **CA-087f**. Editar un perfil para incluir la fuente antes excluida y dejar vencer el permiso. Intentar guardar y cancelar la autorización. Comprobar que la edición sigue disponible y una nueva exportación sigue excluyendo la fuente. Autorizar de nuevo, guardar y comprobar que el perfil refleja el cambio.
- **CA-087g**. Iniciar una exportación autorizada y dejar vencer el permiso durante la generación. Comprobar que puede finalizar sin pedir otra autorización ni incorporar cambios pendientes del perfil.

### ACL-004 · Recuperación del acceso a perfiles con contraseña

Opción C aprobada en la revisión transversal. Complementa ACL-001.

- **RF-087e**. Al establecer la contraseña de un perfil, generar una clave de recuperación para el usuario. Permitir también recuperar el acceso mediante el almacén seguro del sistema si el usuario activó esa opción expresamente. Ambos métodos funcionan sin conexión ni cuenta propia. Si ninguno está disponible, permitir crear otro perfil sin desbloquear ni modificar el original.
- **CA-087i**. Sin red ni almacén configurado, comprobar que una clave incorrecta mantiene el bloqueo y que la clave válida permite recuperar el acceso al perfil correspondiente.
- **CA-087j**. Con consentimiento previo, recuperar el acceso desde el almacén seguro sin introducir la clave de recuperación. Sin consentimiento, comprobar que no se guardan credenciales. Verificar que ni el proyecto compartido ni las exportaciones o los registros contienen la clave o la contraseña.
- **CA-087k**. Sin clave válida y con el almacén inaccesible, crear un perfil nuevo. Comprobar que el original conserva sus restricciones y sigue bloqueado.

### ACL-005 · Autorizaciones para automatizaciones

Opción C aprobada en la revisión transversal. Complementa RF-034 y RF-087.

- **RF-087f**. Permitir conceder y revocar autorizaciones específicas para automatizaciones. Definir para cada autorización el perfil, el contenido permitido y la caducidad configurable. La autorización permite exportar únicamente lo concedido además del contenido ordinario del perfil. No modifica sus restricciones ni se transfiere al compartir el proyecto.
- **CA-087l**. Autorizar a una automatización a incluir la fuente en un perfil que excluye fuente y definiciones SQL. Verificar que la autorización no permite incluir las definiciones SQL ni usar la excepción en otro perfil. Revocarla y comprobar que la siguiente solicitud de fuente se rechaza donde ya consta la revocación.

### ACL-006 · Revocación sin conexión

Opción C aprobada en la revisión transversal. Complementa ACL-005.

- **RF-087h**. Permitir importar revocaciones firmadas y configurar el periodo máximo de uso de la información de revocación sin actualizarla. Validar localmente la autorización y las revocaciones conocidas. Al superar el plazo, bloquear solo las exportaciones que requieran permisos adicionales de automatización.
- **CA-087n**. En un equipo desconectado, importar una revocación con firma inválida. Rechazarla sin renovar el plazo ni perder revocaciones conocidas. Importar después la revocación válida y comprobar que la siguiente solicitud restringida se rechaza aunque la autorización aún no haya caducado.

### ACL-007 · Plazo de actualización de revocaciones por perfil

Opción C aprobada en la revisión transversal. Concreta ACL-006.

- **RF-087j**. Configurar por perfil el plazo máximo sin actualizar la información de revocación. Ofrecer 24 horas, 7, 15, 30 o 90 días. Usar 7 días por defecto y avisar antes del vencimiento. El aviso no renueva el plazo ni cambia la caducidad de la autorización.
- **CA-087p**. Con la misma información firmada y permisos vigentes, mantener el plazo predeterminado en un perfil y seleccionar 24 horas en otro. Comprobar el aviso previo en cada perfil. A las 48 horas, solo el segundo debe rechazar la exportación restringida por antigüedad de la información. Repetir con los demás plazos disponibles.

### ACL-008 · Primera autorización sin conexión

Opción C aprobada en la revisión transversal. Complementa ACL-005 a ACL-007.

- **RF-087k**. Incluir en el paquete inicial de autorización de la automatización la información de revocaciones firmada, incluso si la lista está vacía. Permitir su validación local desde la primera ejecución. Aplicar el plazo del perfil a la antigüedad de la información firmada. Importar de nuevo el paquete no reinicia ese plazo ni anula revocaciones conocidas.
- **CA-087r**. Importar un paquete con lista vacía firmada y vigente en un equipo nuevo y desconectado. Comprobar que se reconoce la autorización. Importar después una revocación válida y repetir la importación inicial. La autorización debe seguir revocada.

### Informe comparativo de vistas · ACL-014

- **CA-062c**. Exportar el informe de [RF-062a](../015-migraciones/spec.md) desde el escritorio. Cotejar las vistas de origen y destino, el sentido de la comparación y la representación textual y gráfica de los mismos cambios estructurales según RF-062b (ACL-015). Verificar que un cambio de comentario o posición no se contabiliza en el informe. Comprobar que las restricciones de RF-087 se aplican también a las vistas históricas y que el informe no revela contenido excluido.

### Intercambio de correspondencias · ACL-018

- **CA-062m**. Exportar un conjunto de [RF-062e](../015-migraciones/spec.md) asociado a conexiones con credenciales y cadenas de conexión de prueba. Verificar que el archivo no contiene contraseñas, tokens, cadenas de conexión ni direcciones privadas de servidores. Importarlo en otro equipo sin las conexiones originales y comprobar que se pueden revisar las correspondencias y sus conflictos sin acceder a las bases de datos.

### ACL-069 · Aviso previo de vigencia de revocaciones

Recomendación aceptada por delegación el 19 de diciembre de 2026. Da tiempo para actualizar permisos sin avisar inmediatamente al activar el plazo más corto.

- **RF-ACL-069**. Avisar cuando queden 24 horas o menos para superar el plazo del perfil. Para el plazo mínimo de 24 horas, avisar durante las últimas 6 horas. Mostrar el tiempo restante y la acción para actualizar. La CLI incluirá el aviso sin romper la salida estructurada ni cambiar un código de éxito.
- **CA-ACL-069**. Con plazo de siete días, comparar la salida al quinto y al sexto día. Con plazo de un día, comprobar que el aviso comienza a las 18 horas. Superado el plazo aplicar RF-087i.

### ACL-070 · Bloqueo manual durante la edición

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita que una edición pendiente se convierta en una autorización implícita.

- **RF-ACL-070**. Aplicar al bloqueo manual la misma protección de cambios pendientes que a la caducidad en ACL-003. La autorización del escritorio no concede permisos a automatizaciones independientes.
- **CA-ACL-070**. Bloquear mientras se modifica una exclusión, intentar guardar y cancelar la autorización. Comprobar que se conserva el borrador y que la CLI sigue aplicando la última configuración guardada.

## Criterios de éxito compartidos

- **OUT-007**. Las exportaciones admitidas conservan el contenido y la legibilidad del diagrama.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- 007 implementa DEC-021 y comparte el modelo de secuencia en Go con 009 para Mermaid. 010 verifica que cancelar una conversión con pérdida conserva la fuente. 011 comprueba las seis conversiones dirigidas. 012 prueba la ruta sin Java, sin red y sin pantalla. Si la conversión requiere confirmación, la CLI debe detenerla sin sobrescribir ni abrir diálogos.
- 011 y 014 acuerdan la representación del esquema para SQL y DBML. 015 reutiliza esa representación. Importar texto SQL nunca abre una sesión de escritura.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-019 | HU-011 | Importación SQL | Leer DDL y obtener las tablas sin ejecutar sentencias. |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastar las claves del SQL generado con el esquema. |
| PAR-021 | HU-011 | SVG | Abrir el archivo exportado y cotejar etiquetas. |
| PAR-022 | HU-011 | PNG | Cotejar dimensiones y fondo con la configuración. |
| PAR-023 | HU-011 | PDF | Comprobar que la paginación conserva el contenido. |

## Diseño de interacción

Consultar [UX-011 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
