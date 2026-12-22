# Seguridad, distribución y mantenimiento

Responsable de decisión y avisos: promotor de Diagramas. El mantenimiento contempla versiones instaladas que siguen soportadas, incluso si ya no corresponden a la rama principal. Este documento no activa CI, servicios, notificaciones ni publicaciones.

## Destinos que deben verificarse

Por DEC-022 (PI-001 1.2.0 y constitución 2.0.0), la primera versión solo declara Windows x64. Las demás filas se conservan para la fase posterior.

| Destino | Fase | Instalador previsto | Entorno gráfico de escritorio | Prueba decisiva |
|---|---|---|---|---|
| Windows x64 | Primera versión | NSIS por usuario | WebView2 | Actualizar sin elevación en instalación por usuario y comprobar rutas con espacios. |
| Linux x64 | Posterior | DEB y RPM | WebKitGTK compatible con la versión elegida | Probar dependencias por distribución y propiedad de archivos del gestor de paquetes. |
| macOS Apple Silicon ARM64 | Posterior | PKG | WKWebView | Arrancar binario y controladores ARM64 sin suponer emulación. |
| macOS Intel x64 | No planificado | — | — | — |

Validar selección completa o solo CLI desde el instalador convencional y conversión sin sesión gráfica. No distribuir ZIP portable ni CLI independiente. Un archivo comprimido para el actualizador es un artefacto interno de actualización. En la primera versión, probar primero la selección de componentes y la instalación sin pantalla en Windows. La selección en Linux y la ubicación escribible en macOS se prueban al incorporarlos. Si los gestores requieren otra estrategia, presentar alternativas antes de cambiar el canal. Fijar versiones mínimas, controladores, WebView, entorno de construcción y cobertura real por destino en 016. Ningún destino se considera validado en esta fase.

## Actualización

- Probar [app.Updater de Wails](https://v3.wails.io/tutorials/04-self-update-a-wails-app/) con proveedor endpoint, versión actual sin prefijo v, interfaz propia y clave pública Ed25519 incrustada. Mantener la privada fuera de Git y del producto. La firma de actualización no confiere confianza de Windows ni notarización de Apple. Dejar certificados oficiales para otra decisión.
- Patrón previsto de manifiesto `https://files.mardomingo.com/<app>/updates/{{platform}}/{{arch}}/{{channel}}.json`. Probar el prefijo, canales estable y prerelease, selección por URL y vuelta al estable ante 404 de pruebas. Una versión preliminar actualiza solo pruebas. Una estable actualiza ambos canales y el instalador fijo.
- Comprobar al iniciar, manualmente y cada 24 h. Tras fallo, reintentar cada 10 min. Descargar y verificar en segundo plano, preguntar antes de instalar y reiniciar, con instalación automática configurable. Diferir descarga e instalación durante trabajo activo. Mostrar novedades locales de `CHANGELOG.md` en «Acerca de».
- Modelar en Go inactivo, comprobando, al día, disponible, descargando, verificando, lista, instalando y fallo. Publicar progreso como máximo cada 250 ms. Como parámetros iniciales del patrón, validar 30 s hasta primer byte y 30 s sin datos, dos intentos automáticos por versión separados 60 s y espacio libre de paquete más 50 MB. Verificar cancelación efectiva.
- Validar `<app>-policy.json` y su `.sig` antes de aceptar `min_version`. Límite previsto de 256 KB y 15 s. Conservar la mayor mínima verificada ante fallo de red, formato o firma. Sin política previa, permitir el uso local sin conexión. Una mínima superior pone el escritorio en modo restringido: permite terminar o cancelar el trabajo en curso, abrir proyectos en solo lectura, exportar una copia, generar el diagnóstico, actualizar o salir, y bloquea las demás acciones. La CLI solo consulta política local y devuelve un código específico sin red, descarga ni diálogo. Resolver en 016 cómo aprovisionar la política en equipos de solo CLI.
- Descartar paquetes inválidos. Probar copia de seguridad, cierre, sustitución, reinicio y restauración en instalación real. No prometer reversión de datos si la migración es irreversible. Diferenciar instalador inicial de binario o archivo aceptado por el actualizador. Evitar sustituciones directas en ubicaciones gestionadas por el sistema.

## Dependencias y versiones

Antes de añadir una dependencia, justificar necesidad, reutilización posible, licencia, mantenimiento, tamaño, seguridad y destinos. Registrar en el plan la versión compatible y alternativa descartada. Usar ADR si la decisión resulta costosa de revertir. No importar en la distribución el paquete privado de diseño sin revisión de titularidad y terceros. Conservar los avisos MIT cuando se reutilice código de la referencia. Revisar fuentes, iconos y licencias transitivas.

El agente propone un número y motivo. Solo el humano aprueba el cambio. Si coincide con la última publicación, detener el instalador antes de compilar. Prever tareas `wails3 task version:check`, `wails3 task version:set -- <versión>` y `wails3 task instalador`. Sincronizar versión de frontend, lockfile, configuración de build, recursos generados, Go y novedades. Verificar que la clave corresponde a la pública antes de preparar la entrega.

Crear manifiestos y comprobarlos con `wails3 updater manifest` y `wails3 updater verify` tras validar la CLI fijada. Dejar en `.local/publicacion/` fuera de Git. Publicación humana en orden de paquete, manifiestos, instalador estable y política firmada al final. Verificar disponibilidad y hashes antes de exigir una versión. No confundir la preparación con publicación efectiva.

## Vigilancia y respuesta

**Estado: no activada.** Esta sección describe la vigilancia de RNF-086. No hay flujos, programaciones, avisos ni suscripciones en marcha. Hasta que el promotor decida el control de ausencia (D-016-3), el responsable hace una revisión manual cada semana: `govulncheck ./...`, `npm audit` en `frontend/` y `motores/js/`, y versiones nuevas de lo registrado en [versiones](../versiones.md). CA-086 y CA-VIGILANCIA-01 no se pueden verificar mientras tanto y no se dan por cumplidos.

| Revisión | Hora de Madrid | Programación en UTC | Aviso |
|---|---|---|---|
| Vulnerabilidades de cada versión mantenida | Todos los días, 07:17 | 05:17 y 06:17; se ejecuta solo la que coincide | Lo crítico, al detectarlo. El resto, resumen semanal por GitHub y correo |
| Versiones nuevas | Lunes, 07:47 | 05:47 y 06:47; se ejecuta solo la que coincide | Resumen semanal |
| Que la propia vigilancia funciona | Todos los días | Pendiente de D-016-3 | Sin decidir |

1. En cambios, analizar código, secretos y dependencias según las [puertas](quality-gates.md). Configurar Dependabot sobre los manifiestos y acciones existentes. Revisar diariamente el inventario de cada versión mantenida con bases actualizadas, no solo el lockfile actual. Horario de RNF-086: 07:17 de Madrid todo el año. Como GitHub Actions programa en UTC, se programarán 05:17 y 06:17 UTC y solo se ejecutará la que coincida con las 07:17 de Madrid. La revisión de versiones nuevas de dependencias, herramientas y motores se hará los lunes a las 07:47 de Madrid, con el mismo método: 05:47 y 06:47 UTC. Agrupa lo repetido y propone; nunca actualiza por su cuenta. No se ha configurado ninguna de las dos.
2. Asociar por versión, canal, SO y CPU el commit, huellas de lockfiles y paquetes, versiones de herramientas, módulos Go, dependencias frontend, motores embebidos, WebView externo, servicios registrados, SBOM Syft y firmas. Distinguir paquete preparado, publicado, retirado y de recuperación. Mantener evidencia mientras se soporte el paquete o se reserve para recuperación. Acordar almacén duradero y permisos antes de publicar. No incluir rutas privadas ni secretos.
3. Avisar al responsable mediante GitHub y correo. Verificar suscripción y recepción con una incidencia simulada. Registrar último intento, último éxito, cobertura, herramienta, fecha de base, fallos y próxima ejecución. Un scanner fallido, una base caducada o inventario incompleto dejan el resultado desconocido.
4. [GitHub Actions](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#schedule) puede retrasar u omitir ejecuciones y desactiva programaciones en repositorios públicos tras 60 días de inactividad. Revisar desde fuera del propio flujo el último éxito y la rama predeterminada. Queda pendiente acordar control independiente o revisión manual del responsable. Una tarea ausente no puede avisar de su propia ausencia.
5. Registrar identificador y alias, fuente, componente, versión, exposición real, gravedad, artefactos afectados, mitigación y corrección. Bloquear publicaciones afectadas por hallazgos altos o críticos pendientes. No aceptar riesgos ni forzar actualizaciones. Solo el responsable puede decidir sobre excepciones y cambios incompatibles.
6. Repetir análisis y pruebas tras corregir, generar nuevo SBOM, solicitar publicación y comprobar el artefacto que se distribuye. Mantener abiertas las versiones vulnerables aún soportadas. No cerrar por el mero hecho de fusionar un cambio.
