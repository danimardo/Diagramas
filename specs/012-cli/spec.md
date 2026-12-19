# Especificación de HU-012 · CLI individual y por lotes

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-005 OBJ-012 · OUT-005 OUT-006 OUT-014 · Dependencias 011

## Escenarios de usuario y verificación

### HU-012 · Prioridad P1 propuesta

Como responsable de automatización, quiero convertir lotes sin interfaz para identificar qué resultados puedo publicar.

**Comprobación independiente**. **CA-BASE-012**. Convertir una carpeta sin pantalla, identificar fallos parciales y rechazar la versión inferior a la mínima conocida.

### Casos límite y recuperación

En un equipo sin pantalla, red ni Java, convertir una carpeta con entradas válidas y erróneas. Cotejar salidas y estado global. Ante una conversión que exige confirmación, detenerla sin diálogo ni sobrescritura.

## Requisitos y aceptación

### DEC-044 · Permisos de CLI

- **RF-023**. Denegar referencias externas salvo rutas reales autorizadas para lectura por --allow-read o por configuración externa administrada. Devolver error específico sin interacción.
- **CA-023 · EV-023**. Un enlace que sale de una raíz permitida no autoriza leer el destino ni modificar el recurso vinculado.

### DEC-045 · Lotes

- **RF-024**. Continuar por defecto, ofrecer --fail-fast, resumen y JSON opcional con estado, duración y motivo por archivo. Distinguir resultados mediante códigos de salida. Cualquier fallo devuelve un valor distinto de cero.
- **CA-024 · EV-024**. Con 100 entradas y seis errores independientes, obtener 94 éxitos y seis fallos identificados. Con --fail-fast detener tras el primer fallo.

### DEC-046 · Destino existente

- **RF-025**. Proteger y registrar error por defecto. Hacer mutuamente excluyentes --overwrite, --skip-existing, --rename y --update. Omitir sin error, renombrar con sufijo o actualizar según corresponda.
- **CA-025 · EV-025**. Provocar un fallo al sobrescribir. Verificar que se conserva el destino previo. Rechazar políticas simultáneas.

### DEC-047 · Incrementales

- **RF-026**. Usar SHA-256 de fuente, recursos vinculados, estilos, configuración, versión del motor y salida en .diagramas-export.json del destino. Excluir secretos y contenido sensible.
- **CA-026 · EV-026**. Cambiar solo un recurso vinculado. --update regenera los resultados afectados y omite los idénticos.

### DEC-048 · Salida ajena

- **RF-027**. Con --update, conservar el destino modificado o sin procedencia verificable y registrar conflicto. Admitir --on-conflict=rename u overwrite expreso.
- **CA-027 · EV-027**. Editar el SVG externamente o dañar el manifiesto. Sin permiso conservarlo y con rename producir otra salida.

### DEC-049 · Recorrido

- **RF-028**. Activar subcarpetas con --recursive y conservar su estructura salvo --flatten. Admitir --include, --exclude y --max-depth. No seguir enlaces simbólicos por defecto.
- **CA-028 · EV-028**. Probar dos carpetas homónimas, un borrador excluido y un enlace circular. No recorrer ramas excluidas ni superar la profundidad.

### DEC-050 · Multiformato

- **RF-029**. Aceptar --format png,svg,pdf y otros formatos admitidos. Reutilizar procesamiento común. Permitir salida conjunta o --group-by format. Informar por par documento y formato.
- **CA-029 · EV-029**. Simular fallo PDF y comprobar PNG y SVG válidos con tres resultados individuales en JSON.

### DEC-051 · Nombres

- **RF-030**. Admitir --name-template con {name}, {project}, {folder}, {type}, {format}, {date}, {time} e {index}. Validar rutas, caracteres y colisiones antes de escribir.
- **CA-030 · EV-030**. Comprobar {project}_{folder}_{name}_{date} y rechazar un destino que escape de la carpeta de salida.

### DEC-052 · Colisiones del lote

- **RF-031**. Detectar colisiones internas antes de escribir. --collision=error omite los afectados con error por defecto. number numera desde 001, folder antepone la carpeta y hash usa la ruta relativa. Nunca sobrescribir otra salida del lote.
- **CA-031 · EV-031**. Con tres modelo.dbml y --flatten, repetir y obtener nombres deterministas. Incluso --overwrite debe impedir que dos resultados compartan destino.

### DEC-068 · Reproducibilidad

- **RF-047**. Para propiedades ordinarias aplicar parámetros CLI, perfil, proyecto o complemento, ajustes locales solo con --use-local-settings y por último valores predeterminados. Respetar PREG-087.
- **CA-047 · EV-047**. Exportar en dos perfiles locales distintos y en servidor limpio con iguales entradas. Comprobar equivalencia visual por defecto.

### DEC-087 · Frontera CLI

- **RF-066**. Limitar operaciones de producto a conversión, exportación, lotes y documentación. Reservar conexiones, ingeniería inversa, comparación y generación de migraciones al escritorio. Única ampliación administrativa aprobada en PREG-075.
- **CA-066 · EV-066**. Intentar comandos db inspect, compare y migrate. Rechazarlos sin abrir conexiones ni pedir credenciales.

### DEC-096 · Política en CLI

- **RF-075**. Permitir policy check local, policy refresh explícito solo para política y policy import desde archivo con firma. Nunca reducir la mínima ni aceptar una firma inválida.
- **CA-075 · EV-075**. Sin red, importar una política firmada y rechazar luego una mínima inferior. Convertir no contacta servidores ni actualiza la aplicación.


**CA-POLITICA-01 · OUT-014**. Con versión inferior a la mínima firmada conocida, rechazar la conversión incluso sin red, devolver un código específico y conservar las salidas. No abrir ventanas ni descargar actualizaciones. Con versión igual a la mínima, permitir la conversión si se cumplen las demás condiciones.

**CA-PERFIL-01 · RF-047 y RF-087**. Un parámetro ordinario puede cambiar el tema. Si intenta incluir fuente excluida por un perfil protegido, informar del conflicto y devolver error sin revelar el contenido. Comprobar el mismo límite en la vista previa de HU-011.

### Aplicación de [ACL-001](../011-intercambio/spec.md#acl-001--desbloqueo-de-perfiles) en la CLI

- **RF-087b**. Aplicar las restricciones del perfil sin abrir diálogos ni esperar una respuesta interactiva. Una solicitud sin autorización suficiente debe fallar sin escribir contenido excluido ni revelar secretos en los diagnósticos.
- **CA-087c**. Ejecutar sin entrada interactiva una exportación permitida y otra que solicite fuente excluida. Repetir con ambas modalidades de protección y con --dry-run. La primera respeta el perfil y la segunda devuelve error sin exponer el contenido ni sustituir la salida anterior.

- **CA-087h · ACL-003**. Ejecutar una exportación autorizada mientras caduca el desbloqueo del perfil en escritorio. Comprobar que puede finalizar sin interacción y que una nueva ejecución aplica las restricciones guardadas, sin incorporar cambios pendientes.

### Autorización de exportaciones automatizadas · ACL-005

- **RF-087g**. Antes de exportar contenido restringido, comprobar que la autorización de la automatización está vigente, corresponde al perfil y cubre el contenido solicitado según [RF-087f](../011-intercambio/spec.md). Los parámetros ordinarios no conceden permisos. No exponer contraseñas ni secretos de autorización en argumentos, registros o diagnósticos.
- **CA-087m**. Ejecutar sin interfaz una exportación de fuente expresamente autorizada. Repetir sin autorización, con autorización caducada, con revocación registrada y con otro perfil. Solo la primera solicitud puede incluir la fuente. En los rechazos, devolver error sin sustituir el destino ni divulgar el contenido. Aplicar los mismos permisos en --dry-run.

### Vigencia de las revocaciones sin conexión · ACL-006

- **RF-087i**. Aplicar [RF-087h](../011-intercambio/spec.md) sin conexión ni interacción. Si la información de revocación supera el plazo configurado, indicar que debe actualizarse y rechazar la solicitud restringida sin sustituir el destino. Mantener disponibles las operaciones que no necesitan esa autorización.
- **CA-087o**. Con una autorización vigente y sin revocación conocida, comprobar que una exportación restringida funciona dentro del plazo. Superarlo y repetir la solicitud junto con otra ordinaria. En el modo de lote predeterminado, registrar el fallo de la restringida, completar la ordinaria y devolver un resultado global de error según RF-024. Tras actualizar la información firmada, volver a evaluar el permiso sin rehabilitar autorizaciones caducadas o revocadas.

### Plazo por perfil y avisos · ACL-007

- **CA-087q**. Aplicar el plazo de [RF-087j](../011-intercambio/spec.md) al perfil seleccionado. Antes del vencimiento, comprobar que el aviso no requiere interacción, conserva la salida JSON válida y no convierte un éxito en fallo. Una vez superado el plazo, aplicar RF-087i a las solicitudes restringidas.

### Primera ejecución sin conexión · ACL-008

- **CA-087s**. En un equipo sin información previa de revocaciones ni red, usar el paquete de [RF-087k](../011-intercambio/spec.md). Con firma válida, información vigente y permiso suficiente, completar la primera exportación restringida sin interacción. Repetir desde el estado inicial con lista ausente, firma inválida e información fuera de plazo. En cada fallo, indicar la causa, conservar el destino y permitir las exportaciones ordinarias.

### ACL-071 · Resultados parciales en automatizaciones

Recomendación aceptada por delegación el 19 de diciembre de 2026. Permite a un proceso automatizado identificar resultados incompletos.

- **RF-ACL-071**. Distinguir en la salida estructurada los resultados completos, omitidos por política de destino, incompletos y fallidos. Una salida con omisiones por errores autorizada mediante --allow-partial queda marcada como incompleta y devuelve estado global de error. Mantener el éxito de --skip-existing cuando no haya fallos.
- **CA-ACL-071**. Combinar una conversión válida, un destino omitido y un gráfico parcial. Cotejar los tres estados y el código global. Repetir sin el gráfico parcial y verificar éxito.

### ACL-072 · Entradas que necesitan una decisión humana

Recomendación aceptada por delegación el 19 de diciembre de 2026. Mantiene el funcionamiento desatendido y conserva el contenido anterior.

- **RF-ACL-072**. Ante una elección ambigua que la CLI no pueda resolver con los parámetros explícitos, informar del motivo por entrada sin solicitar interacción, escribir un resultado dudoso ni sustituir el destino. Mantener la regla de continuación de RF-024.
- **CA-ACL-072**. Convertir una secuencia que requiere aceptar pérdidas junto a otra válida. La primera conserva el destino anterior. La segunda se procesa salvo que se haya elegido --fail-fast y ya se haya detectado el fallo.

## Criterios de éxito compartidos

- **OUT-005**. Un servidor sin entorno gráfico puede generar archivos mediante CLI sin intervención humana.
- **OUT-006**. Un proceso automatizado puede convertir carpetas completas y detectar errores.
- **OUT-014**. La CLI aplica la política mínima conocida sin abrir ventanas ni actualizar automáticamente.

## Dependencias y límites

- 007 implementa DEC-021 y comparte el modelo de secuencia en Go con 009 para Mermaid. 010 verifica que cancelar una conversión con pérdida conserva la fuente. 011 comprueba las seis conversiones dirigidas. 012 prueba la ruta sin Java, sin red y sin pantalla. Si la conversión requiere confirmación, la CLI debe detenerla sin sobrescribir ni abrir diálogos.
- 016 entrega primero el lector de política mínima. 012 lo consume para cerrar su prueba de versión. Después, 016 empaqueta el binario de 012. Separar esas tareas evita un ciclo entre la CLI y el instalador. El cierre de 016 requiere los artefactos completos de escritorio y CLI.

## Diseño de interacción

Consultar [UX-012 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
