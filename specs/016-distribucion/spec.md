# Especificación de HU-016 · Actualizaciones, versiones y distribución

Borrador para revisión · 18-12-2026 · CAMBIO-002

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

- **RF-073**. Comprobar versiones en segundo plano. Aplazar descarga e instalación durante procesamiento y proteger ediciones, conflictos y procesos CLI de la instalación. Mostrar bloqueos y reanudar al desaparecer.
- **CA-073 · EV-073**. Al recibir una mínima obligatoria durante una conversión, permitir terminar y preservar el trabajo. Bloquear nuevas operaciones incompatibles sin reinicio que pierda datos.

### DEC-095 · Política firmada

- **RF-074**. Limitar policy.json a versión mínima y avisos informativos de seguridad o incompatibilidad. Verificar Ed25519 y antigüedad. Conservar la última copia válida sin red. Sin ejecución de código, cambio de preferencias ni transmisión de contenido.
- **CA-074 · EV-074**. Presentar una política anterior, inválida o alterada. Mantener la válida y su mínima. No activar catálogos ni funciones remotas.

### DEC-097 · Soporte

- **RNF-076**. Mantener la última estable y ofrecer seguridad y defectos críticos a la línea mayor anterior durante 12 meses desde la sucesora. Concentrar novedades en la vigente.
- **CA-076 · EV-076**. Comparar fechas antes y después del aniversario. El fin de soporte no bloquea por sí solo el uso. Solo rige la mínima firmada.

### DEC-098 · Diagnóstico

- **RF-077**. Registrar localmente error, advertencia, información y depuración. Ofrecer visor con filtros y paquete manual con vista previa, versiones, SO, arquitectura y errores sanitizados. Prohibir envío automático.
- **CA-077 · EV-077**. Sembrar datos sintéticos y verificar ausencia de contraseñas, cadenas de conexión, SQL, diagramas y rutas personales en registros y paquete. No enviar telemetría.

### DEC-099 · Rotación

- **RNF-078**. Configurar inicialmente 30 días, 100 MB globales, 10 MB por archivo, nivel información y depuración temporal de una hora. Eliminar primero lo antiguo y permitir borrado manual.
- **CA-078 · EV-078**. Al vencer la hora desactivar depuración. Si no se puede escribir, continuar sin revelar información sensible.

### DEC-100 · Desinstalación

- **RF-079**. Conservar por defecto los datos locales. Ofrecer borrado selectivo o completo confirmado de preferencias, historial, borradores, puntos, conexiones, credenciales, confianza, cachés y registros. No eliminar originales, proyectos ni exportaciones.
- **CA-079 · EV-079**. Con borradores, advertir y ofrecer exportación antes del borrado. Tras reinstalar con conservación, verificar datos y configuración.

### DEC-105 · Compatibilidad de partida

- **RNF-084**. Evaluar Windows 11 24H2, macOS 14, Ubuntu 24.04 LTS, Debian 13 y Fedora 43 como base técnica inicial condicionada. PREG-085 revisa el soporte oficial.
- **CA-084 · EV-084**. Distinguir por sistema y edición la instalación posible del soporte oficial. No afirmar que las versiones antiguas se han probado.

### DEC-106 · Soporte oficial

- **RNF-085**. Ofrecer soporte oficial en sistemas mantenidos. Referencia inicial Windows 11 Home y Pro 25H2, Enterprise 24H2, macOS 15, Ubuntu 24.04 LTS, Debian 13 y Fedora 44. Permitir anteriores compatibles con advertencia. Revisar antes de publicar.
- **CA-085 · EV-085**. Verificar en Windows y Linux x64 y macOS Intel y ARM64. Si una versión compatible pierde mantenimiento, mostrar advertencia sin prometer soporte.

### DEC-107 · Vigilancia

- **RNF-086**. Europe/Madrid. Revisar vulnerabilidades diariamente a las 07:17 y versiones los lunes a las 07:47. Comprobar a diario la vigilancia, agrupar duplicados, alertar de críticos al detectarlos y resumir lo demás semanalmente por GitHub y correo.
- **CA-086 · EV-086**. Simular alerta, repetición y ejecución ausente. Comprobar entrega y detección de ausencia. Bloquear publicación con riesgos altos o críticos pendientes. No actualizar sin la autorización aplicable.

- **HU-016-A**. Como usuario quiero conocer e instalar una versión fiable. Comprobar al arrancar, cada 24 horas y desde «Buscar actualizaciones». Reintentar a los 10 minutos tras fallo. Separar estable y preliminares. Descargar y verificar en segundo plano, preguntar antes de instalar y reiniciar, con instalación automática opcional. Respetar PREG-073 y la mínima firmada. Si la mínima impide continuar, proteger el trabajo y ofrecer actualizar o salir. Mantener la instalación manual.
- **CA-016-A**. Simular falta de red, espera superior a 30 segundos al primer byte o sin datos, espacio inferior al paquete más 50 MB y firma Ed25519 incorrecta. Cancelar o rechazar la descarga afectada, explicar cómo recuperar y limitar a dos descargas automáticas por versión. Probar restauración del ejecutable anterior si falla el arranque. Un fallo de red por sí solo no impone una mínima nueva.
- **HU-016-B**. Como usuario quiero consultar en «Acerca de» la versión instalada, licencias y novedades en español sin red. **CA-016-B**. Desconectar la red y cotejar la versión con el paquete. El historial integrado llega hasta la versión instalada, sin anunciar versiones posteriores.

**CA-VERSION-01 · CON-014**. Si la versión coincide con la publicada, detener la generación del instalador y solicitar decisión humana. Verificar que ningún agente incrementa la versión por iniciativa propia.

**CA-VIGILANCIA-01 · RNF-086**. Contrastar una semana de invierno y otra de verano. Verificar que el análisis diario de vulnerabilidades cubre cada versión mantenida a las 07:17 de Madrid y que la revisión de nuevas versiones se realiza los lunes a las 07:47 locales.

### ACL-073 · Nueva versión mínima durante una operación

Recomendación aceptada por delegación el 19 de diciembre de 2026. Compatibiliza la protección del trabajo con la política de versiones.

- **RF-ACL-073**. Si una política válida eleva la mínima durante un trabajo activo, permitir finalizar o cancelar de forma segura y proteger los cambios antes de aplicar el bloqueo. Impedir iniciar nuevos trabajos sujetos a la mínima. Conservar el acceso a la recuperación y actualización previstas.
- **CA-ACL-073**. Recibir una mínima superior mientras se guarda un proyecto. Verificar que el guardado termina sin interrupción y que el siguiente trabajo queda bloqueado. Probar también el caso sin red con la última política válida.

## Criterios de éxito compartidos

- **OUT-013**. Las actualizaciones con firma inválida se rechazan y las operaciones activas permanecen protegidas.
- **OUT-014**. La CLI aplica la política mínima conocida sin abrir ventanas ni actualizar automáticamente.
- **OUT-016**. Los flujos principales se validan en Windows, macOS y Linux.

## Dependencias y límites

- 016 entrega primero el lector de política mínima. 012 lo consume para cerrar su prueba de versión. Después, 016 empaqueta el binario de 012. Separar esas tareas evita un ciclo entre la CLI y el instalador. El cierre de 016 requiere los artefactos completos de escritorio y CLI.

## Diseño de interacción

Consultar [UX-016 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
