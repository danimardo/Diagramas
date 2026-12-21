# Especificación de HU-012 · CLI individual y por lotes

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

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

- **RF-023**. Denegar referencias externas salvo rutas reales autorizadas para lectura por --allow-read o por configuración externa administrada. Devolver error específico sin interacción. La configuración externa administrada es un archivo en una ruta fija por sistema que fija el plan (VAL-005, L-9).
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

- **RF-027**. Con --update, conservar el destino modificado o sin procedencia verificable y registrar conflicto. Admitir --on-conflict=rename u overwrite expreso. --on-conflict sin --update se rechaza antes de escribir. Un conflicto no resuelto es un resultado «conflicto» de RF-118 y hace fallar el lote, para que una automatización no publique una salida desactualizada.
- **CA-027 · EV-027**. Editar el SVG externamente o dañar el manifiesto. Sin permiso conservarlo y con rename producir otra salida.

### DEC-049 · Recorrido

- **RF-028**. Activar subcarpetas con --recursive y conservar su estructura salvo --flatten. Admitir --include, --exclude y --max-depth. No seguir enlaces simbólicos por defecto.
- **CA-028 · EV-028**. Probar dos carpetas homónimas, un borrador excluido y un enlace simbólico a una carpeta superior. No recorrer ramas excluidas ni superar la profundidad. El enlace no se sigue y se informa como omitido.

### DEC-050 · Multiformato

- **RF-029**. Aceptar --format png,svg,pdf y otros formatos admitidos. Reutilizar procesamiento común. Permitir salida conjunta o --group-by format. Informar por par documento y formato.
- **CA-029 · EV-029**. Simular fallo PDF y comprobar PNG y SVG válidos con tres resultados individuales en JSON.

### DEC-051 · Nombres

- **RF-030**. Admitir --name-template con {name}, {project}, {folder}, {type}, {format}, {date}, {time} e {index}. Validar rutas, caracteres y colisiones antes de escribir. {date} produce AAAA-MM-DD y {time} HHmmss en la hora local del equipo (VAL-004).
- **CA-030 · EV-030**. Comprobar {project}_{folder}_{name}_{date} y rechazar un destino que escape de la carpeta de salida.

### DEC-052 · Colisiones del lote

- **RF-031**. Detectar colisiones internas antes de escribir. --collision=error omite los afectados con error por defecto. number numera desde 001, folder antepone la carpeta y hash añade los 8 primeros caracteres hexadecimales del SHA-256 de la ruta relativa. Nunca sobrescribir otra salida del lote.
- **CA-031 · EV-031**. Con tres modelo.dbml y --flatten, repetir con number, folder y hash y obtener en cada caso nombres deterministas e idénticos entre ejecuciones. Incluso --overwrite debe impedir que dos resultados compartan destino.

### DEC-068 · Reproducibilidad

- **RF-047**. Para propiedades ordinarias aplicar, en este orden: parámetros CLI, perfil elegido, complemento del diagrama, proyecto, ajustes locales solo con --use-local-settings y valores predeterminados (VAL-005). Las exclusiones de RF-087 prevalecen siempre. La CLI no lee ajustes de variables de entorno. Respetar PREG-087.
- **CA-047 · EV-047**. Exportar en dos perfiles locales distintos y en servidor limpio con iguales entradas. Comprobar equivalencia visual por defecto. Fijar una misma propiedad con valores distintos en las seis fuentes y retirarlas una a una: en cada paso gana la siguiente del orden. Una variable de entorno con el mismo nombre no tiene efecto.

### DEC-087 · Frontera CLI

- **RF-066**. Limitar operaciones de producto a conversión, exportación, lotes y documentación. Reservar conexiones, ingeniería inversa, comparación y generación de migraciones al escritorio. Única ampliación administrativa aprobada en PREG-075.
- **CA-066 · EV-066**. Intentar comandos db inspect, compare y migrate. Rechazarlos sin abrir conexiones ni pedir credenciales.

### DEC-096 · Política en CLI

- **RF-075**. Permitir policy check local, policy refresh explícito solo para política y policy import desde archivo con firma. Nunca reducir la mínima ni aceptar una firma inválida.
- **CA-075 · EV-075**. Sin red, importar una política firmada y rechazar luego una mínima inferior. Convertir no contacta servidores ni actualiza la aplicación.


### REV-004 · Por debajo de la versión mínima

- **RF-120**. Con versión inferior a la mínima firmada conocida, la CLI solo atiende la ayuda, la consulta de versión y el diagnóstico, que incluye `policy check`. Cualquier otra orden devuelve el código de política de RF-118 antes de leer entradas o escribir salidas.

**CA-POLITICA-01 · OUT-014**. Con versión inferior a la mínima firmada conocida, rechazar la conversión incluso sin red, devolver el código de política y conservar las salidas. Comprobar que ayuda, versión y diagnóstico siguen funcionando. No abrir ventanas ni descargar actualizaciones. Con versión igual a la mínima, permitir la conversión si se cumplen las demás condiciones.

**CA-PERFIL-01 · RF-047 y RF-087**. Un parámetro ordinario puede cambiar el tema. Si intenta incluir fuente excluida por el perfil, informar del conflicto y devolver error sin revelar el contenido. Comprobar el mismo límite en la vista previa de HU-011.

### REV-001 · Requisitos aplazados a una versión posterior

Por decisión del promotor del 19-12-2026 ([REV-001](../../Historias.md#cambio-007--decisiones-de-la-revisión-independiente)), quedan aplazados RF-087b, RF-087g, RF-087i, CA-087c, CA-087h, CA-087m, CA-087o, CA-087q y CA-087s. Su texto se conserva en el commit `0c0c731`. La CLI aplica RF-087 sin protección ni autorizaciones.

### ACL-071 · Resultados parciales en automatizaciones

Recomendación aceptada por delegación el 19 de diciembre de 2026. Permite a un proceso automatizado identificar resultados incompletos.

- **RF-ACL-071**. Distinguir en la salida estructurada los resultados completos, omitidos por política de destino, incompletos y fallidos. Una salida con omisiones por errores autorizada mediante --allow-partial queda marcada como incompleta y devuelve estado global de error. Mantener el éxito de --skip-existing cuando no haya fallos.
- **CA-ACL-071**. Combinar una conversión válida, un destino omitido y un gráfico parcial. Cotejar los tres estados y el código global. Repetir sin el gráfico parcial y verificar éxito.

### ACL-072 · Entradas que necesitan una decisión humana

Recomendación aceptada por delegación el 19 de diciembre de 2026. Mantiene el funcionamiento desatendido y conserva el contenido anterior.

- **RF-ACL-072**. Ante una elección ambigua que la CLI no pueda resolver con los parámetros explícitos, informar del motivo por entrada sin solicitar interacción, escribir un resultado dudoso ni sustituir el destino. Mantener la regla de continuación de RF-024.
- **CA-ACL-072**. Convertir una secuencia que requiere aceptar pérdidas junto a otra válida. La primera conserva el destino anterior y su resultado es «requiere decisión», con la lista de pérdidas en el JSON. La segunda se procesa salvo que se haya elegido --fail-fast y ya se haya detectado el fallo. `convert` admite varias entradas con una carpeta de salida en `--out` (decisión del promotor, 21-12-2026). Repetir con --aceptar-perdidas: ambas se convierten y el JSON incluye las pérdidas de la primera (REV-002, [RF-108a](../007-secuencias/spec.md)).

### A-3 y A-4 · Estados, códigos de salida y --strict

- **RF-118**. Cada resultado del JSON tiene uno de estos estados: completo, omitido (por --skip-existing o una exclusión), incompleto (con --allow-partial), requiere decisión (pérdidas sin --aceptar-perdidas o ambigüedad de RF-ACL-072), conflicto (RF-027 y RF-031) y fallido. El código de salida global sigue la tabla siguiente. Los números son una propuesta que el plan confirma y documenta. --strict convierte en fallido cualquier resultado incompleto o con advertencia de legibilidad de RF-040, y cada salida afectada conserva su destino anterior. Las recomendaciones de calidad de RF-050 no activan --strict. --strict se aplica por salida, no a todo el lote: los archivos no son atómicos entre sí. Es compatible con --fail-fast y --skip-existing, e incompatible con --allow-partial.

| Situación | Código |
|---|---|
| Todos los resultados completos u omitidos | 0 |
| Algún resultado fallido, incompleto o en conflicto | 1 |
| Parámetros inválidos o incompatibles, detectados antes de procesar | 2 |
| Solo hay resultados que requieren decisión, además de completos u omitidos | 3 |
| Versión inferior a la mínima firmada (RF-120) | 4 |

- **CA-118 · EV-118**. Ejecutar un lote con un resultado de cada estado y comprobar el estado de cada uno en el JSON y el código global 1. Retirar el fallido, el incompleto y el conflicto: código 3. Retirar también el que requiere decisión: código 0. Combinar --strict con --allow-partial: código 2 sin escribir nada.

### A-5 · Entradas y salidas admitidas

- **RF-119**. La CLI admite como entrada fuentes DBML, de secuencia (Diagrams, Mermaid y PlantUML), BPMN y Mermaid, sueltas o en proyectos de carpeta o `.diagramas`. Produce PNG, SVG, PDF, JPEG, WebP, Markdown, HTML autónomo, consolidados de RF-032, la misma fuente, una secuencia convertida a otra sintaxis (RF-108a), SQL desde DBML (RF-117) y Draw.io. En la primera versión, importar SQL o Draw.io como entrada solo se hace en el escritorio, porque exige previsualizar y confirmar (RF-067 y RF-068).
- **CA-119 · EV-119**. Para cada entrada y cada salida de la lista, convertir un caso de referencia sin pantalla. Pasar un archivo SQL o Draw.io como entrada: el resultado es fallido con un motivo que indica usar el escritorio.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 012 |
|---|---|
| LOG-003 | La salida estándar queda reservada a los resultados. Diagnóstico en la salida de errores, --verbose, --log-format json y --log-file. Hasta 1.0.0, depuración completa en la carpeta de registros. |
| VAL-002 y VAL-003 | Perfiles y configuración de la CLI rechazan campos desconocidos. Topes de entrada, páginas y memoria (M-17). |
| VAL-004 y VAL-005 | Marcadores de fecha y orden de configuración (RF-030 y RF-047). Los informes JSON usan UTC. |

## Criterios de éxito compartidos

- **OUT-005**. Un servidor sin entorno gráfico puede generar archivos mediante CLI sin intervención humana.
- **OUT-006**. Un proceso automatizado puede convertir carpetas completas y detectar errores.
- **OUT-014**. La CLI aplica la política mínima conocida sin abrir ventanas ni actualizar automáticamente.

## Dependencias y límites

- 007 implementa DEC-021 y verifica las conversiones (CA-108). 012 prueba la ruta sin Java, sin red y sin pantalla, y el comportamiento de --aceptar-perdidas (RF-108a, CA-ACL-072).
- 016 entrega primero el lector de política mínima. 012 lo consume para cerrar su prueba de versión. Después, 016 empaqueta el binario de 012. Separar esas tareas evita un ciclo entre la CLI y el instalador. El cierre de 016 requiere los artefactos completos de escritorio y CLI.
- El lector de política es un contrato versionado de 016 que 012 consume (A-8). Un cambio de su formato exige actualizar ambos.

## Diseño de interacción

Consultar [UX-012 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-118 a RF-120 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
