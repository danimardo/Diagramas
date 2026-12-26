# Especificación de HU-016 · Actualizaciones, versiones y distribución

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-012 OBJ-014 · OUT-013 OUT-014 OUT-016 · Dependencias 001

## Escenarios de usuario y verificación

### HU-016 · Prioridad P1 propuesta

Como usuario, quiero actualizar de forma segura sin interrumpir mi trabajo.

**Comprobación independiente**. **CA-BASE-016**. Verificar política firmada, instalación completa o solo CLI, rechazo de firma inválida y recuperación.

### Casos límite y recuperación

Simular una actualización con firma incorrecta durante un guardado. Conservar el trabajo y la versión instalada. Repetir con un paquete válido tras finalizar la operación.

## Requisitos y aceptación

### DEC-094 · Trabajo activo

- **RF-073**. Comprobar versiones en segundo plano. Aplazar descarga e instalación durante procesamiento y proteger ediciones, conflictos y procesos CLI de la instalación. Mostrar bloqueos y reanudar al desaparecer. El instalador y el actualizador detectan los procesos de escritorio y CLI que se ejecutan desde la instalación y esperan a que terminen o piden cerrarlos; nunca sustituyen un ejecutable en uso (M-18).
- **CA-073 · EV-073**. Al recibir una mínima obligatoria durante una conversión, permitir terminar y preservar el trabajo. Bloquear las operaciones que RF-130 no permite, sin reinicio que pierda datos. Lanzar una conversión larga desde la CLI e iniciar la actualización: espera a que termine y el ejecutable no se sustituye mientras tanto.

### DEC-095 · Política firmada

- **RF-074**. Limitar policy.json a versión mínima y avisos informativos de seguridad o incompatibilidad. Verificar Ed25519 y antigüedad: una política con fecha de emisión anterior a la última válida conocida se ignora, y una política antigua nunca caduca ni bloquea por sí sola. Ignorar los campos nuevos del archivo firmado (VAL-002) y rechazar archivos de más de 256 KB (VAL-003). Conservar la última copia válida sin red. Sin ejecución de código, cambio de preferencias ni transmisión de contenido.
- **CA-074 · EV-074**. Presentar una política anterior, inválida o alterada. Mantener la válida y su mínima. No activar catálogos ni funciones remotas.

### DEC-097 · Soporte

- **RNF-076**. Mantener la última estable y ofrecer seguridad y defectos críticos a la línea mayor anterior durante 12 meses desde la sucesora. Concentrar novedades en la vigente.
- **CA-076 · EV-076**. Comparar fechas antes y después del aniversario. El fin de soporte no bloquea por sí solo el uso. Solo rige la mínima firmada. Durante la ventana de soporte, una corrección de seguridad publicada para la línea vigente se ofrece también para la línea mayor anterior (L-11).

### DEC-098 · Diagnóstico

- **RF-077**. Registrar localmente error, advertencia, información y depuración. Ofrecer visor con filtros y paquete manual con vista previa, versiones, SO, arquitectura y errores sanitizados. Prohibir envío automático.
- **CA-077 · EV-077**. Sembrar datos sintéticos y verificar ausencia de contraseñas, cadenas de conexión, SQL, diagramas y rutas personales en registros y paquete. No enviar telemetría.

### DEC-099 · Rotación

- **RNF-078**. Configurar inicialmente 30 días, 100 MB globales, 10 MB por archivo, nivel información y depuración temporal de una hora. Eliminar primero lo antiguo y permitir borrado manual. **Valores sustituidos por [LOG-001 y LOG-002](../../Historias.md#cambio-004--registro-y-diagnóstico)**: 10 MB por archivo, 200 MB y 14 días, lo que se alcance antes; depuración por defecto mientras la versión sea inferior a 1.0.0, con indicador visible. La depuración temporal de una hora rige a partir de 1.0.0, cuando el promotor fije el nivel por defecto.
- **CA-078 · EV-078**. Antes de 1.0.0, comprobar que la depuración está activa con su indicador y que la rotación respeta LOG-002. A partir de 1.0.0, al vencer la hora desactivar depuración. Si no se puede escribir, continuar sin revelar información sensible.

### DEC-100 · Desinstalación

- **RF-079**. Conservar por defecto los datos locales. En la primera versión, el desinstalador NSIS por usuario ofrece borrado selectivo o completo confirmado de preferencias, historial, borradores, puntos, conexiones, credenciales, confianza, cachés y registros. No eliminar originales, proyectos ni exportaciones.
- **CA-079 · EV-079**. Con borradores, advertir y ofrecer exportación antes del borrado. Tras reinstalar con conservación, verificar datos y configuración.

### DEC-105 · Compatibilidad de partida

- **RNF-084**. Evaluar Windows 11 24H2 x64 como base técnica inicial condicionada de la primera versión (DEC-022). Al incorporar los demás sistemas, evaluar macOS 14 en Apple Silicon, Ubuntu 24.04 LTS, Debian 13 y Fedora 43 o sus sucesores mantenidos. PREG-085 revisa el soporte oficial. Es una base de evaluación, no un compromiso de soporte: el soporte lo fija RNF-085 (M-21).
- **CA-084 · EV-084**. Distinguir por sistema y edición la instalación posible del soporte oficial. No afirmar que las versiones antiguas se han probado.

### DEC-106 · Soporte oficial

- **RNF-085**. Ofrecer soporte oficial en sistemas mantenidos. Referencia de la primera versión: Windows 11 Home y Pro 25H2 y Enterprise 24H2, en x64 (DEC-022). Referencia posterior: macOS 15 en Apple Silicon, Ubuntu 24.04 LTS, Debian 13 y Fedora 44 o sus sucesores mantenidos. Permitir anteriores compatibles con advertencia. Revisar antes de publicar.
- **CA-085 · EV-085**. En la primera versión, verificar en Windows x64. Al incorporarlos, verificar en Linux x64 y macOS ARM64. macOS Intel no está planificado. Si una versión compatible pierde mantenimiento, mostrar advertencia sin prometer soporte.

### DEC-107 · Vigilancia

- **RNF-086**. Europe/Madrid. Las horas son de Madrid en invierno y en verano; si el programador de tareas solo admite UTC, programar ambas horas UTC posibles y ejecutar solo la que corresponde a la hora de Madrid (M-20). Revisar vulnerabilidades diariamente a las 07:17 y versiones los lunes a las 07:47. Comprobar a diario la vigilancia, agrupar duplicados, alertar de críticos al detectarlos y resumir lo demás semanalmente por GitHub y correo.
- **CA-086 · EV-086**. Simular alerta, repetición y ejecución ausente. Comprobar entrega y detección de ausencia. Bloquear publicación con riesgos altos o críticos pendientes. No actualizar sin la autorización aplicable.

- **HU-016-A**. Como usuario quiero conocer e instalar una versión fiable. Comprobar al arrancar, cada 24 horas y desde «Buscar actualizaciones». Reintentar a los 10 minutos tras fallo. Separar estable y preliminares. Descargar y verificar en segundo plano, preguntar antes de instalar y reiniciar, con instalación automática opcional. Respetar PREG-073 y la mínima firmada. Si la mínima impide continuar, proteger el trabajo y aplicar el modo restringido de RF-130. Mantener la instalación manual. Los dos intentos automáticos de descarga por versión están separados 60 s; el contador se reinicia al aparecer una versión nueva o al pulsar «Buscar actualizaciones» (M-22).
- **CA-016-A**. Simular falta de red, espera superior a 30 segundos al primer byte o sin datos, espacio inferior al paquete más 50 MB y firma Ed25519 incorrecta. Cancelar o rechazar la descarga afectada, explicar cómo recuperar y limitar a dos descargas automáticas por versión. Probar restauración del ejecutable anterior si falla el arranque. Un fallo de red por sí solo no impone una mínima nueva.
- **HU-016-B**. Como usuario quiero consultar en «Acerca de» la versión instalada, licencias y novedades en español sin red. **CA-016-B**. Desconectar la red y cotejar la versión con el paquete. El historial integrado llega hasta la versión instalada, sin anunciar versiones posteriores.

### REV-004 · Modo restringido y política (A-6 y A-7)

- **RF-130**. Por debajo de la mínima firmada, el escritorio entra en modo restringido. Permite terminar o cancelar el trabajo en curso, abrir proyectos en solo lectura, exportar una copia del proyecto o de sus fuentes, generar el paquete de diagnóstico, actualizar o instalar manualmente y salir. Bloquea editar, importar, conectar, comparar, migrar y convertir, y explica por qué. La mínima nunca baja: una mínima errónea se corrige publicando una versión que la cumpla.
- **CA-130 · EV-130**. Con una versión inferior a la mínima y sin red, abrir un proyecto: se abre en solo lectura, se puede exportar una copia y generar el diagnóstico, y las acciones bloqueadas aparecen deshabilitadas con su motivo. Importar después una política con una mínima menor: se ignora.
- **RF-131**. El instalador incluye la última política firmada vigente al empaquetar, de modo que un equipo de solo CLI conoce la mínima desde la instalación. Sin política previa, se permite el uso local sin conexión. Las versiones preliminares se comparan según SemVer: 1.2.0-beta es inferior a 1.2.0. Para rotar la clave de firma (CON-013), una versión nueva incluye la clave pública nueva junto a la anterior y acepta políticas firmadas por cualquiera de las dos hasta la siguiente versión mayor.
- **CA-131 · EV-131**. Instalar solo la CLI en un equipo sin red: `policy check` muestra la política incluida. Con una versión 1.2.0-beta y una mínima 1.2.0, la CLI devuelve el código de política. Firmar una política con la clave nueva y otra con la anterior: ambas se aceptan en la versión de transición; una firmada con una clave desconocida se rechaza.

### REV-005 · Línea de órdenes en el PATH del usuario (decisión del promotor, 21-12-2026)

- **RF-132**. El instalador ofrece una casilla **sin marcar** para añadir la carpeta de `diagramas-cli` al PATH **del usuario** (`HKCU\Environment`); nunca el del sistema ni con elevación. Al añadirla: conserva el tipo del valor (`REG_EXPAND_SZ` por defecto) y su contenido íntegro, no duplica la entrada (sin distinguir mayúsculas ni la barra final), no trunca valores largos, rechaza una carpeta con `;` o, en un valor expandible, con `%`, y avisa del cambio de entorno a Windows (`WM_SETTINGCHANGE`). Al desinstalar retira **solo** la entrada que añadió, y solo si la añadió el instalador. La instalación silenciosa no la activa salvo el parámetro explícito `/PATH=1`. La lógica vive en un ejecutable propio ya incluido (`diagramas-cli.exe`, orden interna `--instalador-path`), no en cadenas de NSIS, que truncan a 1024 caracteres.
- **CA-132 · EV-132**. Con una clave de registro de prueba propia bajo `HKCU\Software` (nunca el PATH real): añadir conserva el tipo y las demás entradas byte a byte, un valor de más de 4 000 caracteres no se trunca, repetir no duplica, una entrada ya presente que no añadió el instalador no se retira, quitar deja el valor como estaba y un valor vacío o ausente se maneja sin dejar `;` sobrantes. En la prueba real (T019) la casilla viene sin marcar y el PATH del usuario recupera su copia exacta tras desinstalar.

**CA-VERSION-01 · CON-014**. Si la versión coincide con la publicada, detener la generación del instalador y solicitar decisión humana. Verificar que ningún agente incrementa la versión por iniciativa propia.

**CA-VIGILANCIA-01 · RNF-086**. Contrastar una semana de invierno y otra de verano. Verificar que el análisis diario de vulnerabilidades cubre cada versión mantenida a las 07:17 de Madrid y que la revisión de nuevas versiones se realiza los lunes a las 07:47 locales.

### ACL-073 · Nueva versión mínima durante una operación

Recomendación aceptada por delegación el 19 de diciembre de 2026. Compatibiliza la protección del trabajo con la política de versiones.

- **RF-ACL-073**. Si una política válida eleva la mínima durante un trabajo activo, permitir finalizar o cancelar de forma segura y proteger los cambios antes de aplicar el bloqueo. Impedir iniciar nuevos trabajos sujetos a la mínima. Conservar el acceso a la recuperación y actualización previstas.
- **Trabajo en curso** (decisión del promotor, 26-12-2026; RF-073 y RF-ACL-073). Cuentan como trabajo en curso: exportar (incluida la publicación de documentación), publicar, convertir un proyecto entre carpeta y paquete, importar de una base de datos, crear y restaurar copias (manuales y automáticas) y simular migraciones. Conectar y comparar no cuentan. Cada trabajo se cuenta desde que empieza hasta que termina, falla o se cancela. Uno ya iniciado cuando se eleva la mínima termina o se cancela; los nuevos se rechazan si RF-130 no los permite. La banda «puedes terminar o cancelar» cuenta solo los trabajos anteriores a la restricción (aprobado por el promotor el 26-12-2026).
- **CA-ACL-073**. Recibir una mínima superior mientras se guarda un proyecto. Verificar que el guardado termina sin interrupción y que el siguiente trabajo queda bloqueado. Probar también el caso sin red con la última política válida.

## Criterios de éxito compartidos

- **OUT-013**. Las actualizaciones con firma inválida se rechazan y las operaciones activas permanecen protegidas.
- **OUT-014**. La CLI aplica la política mínima conocida sin abrir ventanas ni actualizar automáticamente.
- **OUT-016**. Los flujos principales se validan en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos.

## Dependencias y límites

- 016 entrega primero el lector de política mínima. 012 lo consume para cerrar su prueba de versión. Después, 016 empaqueta el binario de 012. Separar esas tareas evita un ciclo entre la CLI y el instalador. El cierre de 016 requiere los artefactos completos de escritorio y CLI.
- El lector de política es un contrato versionado que consume 012 (A-8).

### Decisiones de preparación aplicables

| Decisión | Aplicación en 016 |
|---|---|
| DEC-022 y TST-005 | Solo instalador NSIS por usuario para Windows x64 en la primera versión. |
| LOG-001, LOG-002 y LOG-005 | Visor y paquete de diagnóstico con rutas sustituidas por identificadores opacos. Sustituyen los valores de RNF-078. |
| VAL-002 y VAL-003 | Campos nuevos de policy.json ignorados y límite de 256 KB. |
| TST-003 | Mutation testing en el lector de política mínima. |

## Diseño de interacción

Consultar [UX-016 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-130 y RF-131 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso. RF-130 requiere la enmienda del principio IV de la constitución derivada de REV-004.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
