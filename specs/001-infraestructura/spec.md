# Especificación de HU-001 · Infraestructura, Wails y sistema de diseño

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-013 OBJ-014 · OUT-015 OUT-016 · Dependencias —

## Escenarios de usuario y verificación

### HU-001 · Prioridad P1 propuesta

Como autor, quiero abrir la aplicación en mi idioma y con mi tema para trabajar sin depender de una marca.

**Comprobación independiente**. **CA-BASE-001**. Arrancar una ventana con un enlace Go y comprobar teclado y temas sin activos corporativos.

### Casos límite y recuperación

Con la red desconectada, abrir la ventana, cambiar el tema y recorrer los controles por teclado. Al recuperar el foco, comprobar que el control activo sigue visible.

## Requisitos y aceptación

### DEC-022 · Referencia funcional

- **RF-001**. Inventariar Diagrams v0.0.4 (093a4f9), contrastar main, incidencias y solicitudes públicas. Elevar cada mejora adicional a decisión humana.
- **CA-001 · EV-001**. Ante una novedad de main, identificar origen y diferencia. Solo las capacidades aceptadas cuentan para la paridad.

### DEC-090 · Idiomas

- **RF-069**. Ofrecer español, inglés, portugués y francés desde la primera versión, con detección inicial del sistema, selección manual y traducciones ampliables. Conservar el contenido del usuario y las novedades en español con aviso traducido.
- **CA-069 · EV-069**. Cambiar idioma y comprobar que el código del documento se conserva. Verificar primer inicio en cada idioma y disponibilidad del aviso sin red.

### DS-001 a DS-003 · Sistema de diseño derivado

- **RF-091**. Crear `@diagramas/design-system` derivado de `@becall/design-system` 1.14.0 según [DS-001](../../Historias.md#cambio-006--experiencia-de-uso-y-sistema-de-diseño). Conservar componentes, API, temas y vidrio. Excluir libro de marca, recursos gráficos, Poppins y cualquier identidad de BeCall. Aplicar la paleta «D · Pizarra y teja» de DS-002, con los tokens de editor y los ocho tonos de categoría armonizados, e incluir Inter y JetBrains Mono en el paquete según DS-003. La interfaz solo usa tokens y componentes del sistema.
- **CA-091 · EV-091**. Revisar el inventario de lo copiado y lo excluido. Buscar en el repositorio y en el paquete instalado los recursos, nombres y fuentes de BeCall y no encontrar ninguno. Medir automáticamente el contraste de cada par de tokens en ambos temas: 4,5:1 en texto y 3:1 en controles, foco y gráficos. Arrancar sin red y comprobar que las fuentes se cargan del paquete. Una regla de análisis rechaza colores y medidas literales en los componentes.

### DS-005 · Apariencia

- **RF-092**. Ofrecer el selector Sistema, Claro y Oscuro. Sin preferencia previa, seguir al sistema y actualizarse cuando este cambie. Conservar Claro u Oscuro elegidos hasta volver a elegir Sistema.
- **CA-092 · EV-092**. Con un documento sin guardar, cambiar el tema del sistema. La aplicación cambia sin perder texto, selección ni historial. Elegir Oscuro, cambiar el sistema a claro y reiniciar: la aplicación sigue en oscuro.

### DS-004 · Vidrio y efectos

- **RF-093**. Aplicar vidrio en los paneles y mantener siempre opacos el lienzo, el editor y las tablas. Respetar una opacidad mínima que conserve el contraste de RF-091. Ofrecer el ajuste Efectos con Automático, Reducidos y Sin efectos. Automático sigue las preferencias del sistema de transparencia y movimiento. Si el sistema no admite el efecto, usar la variante opaca sin pérdida de función.
- **CA-093 · EV-093**. Activar en el sistema la reducción de transparencia y la de movimiento. Con Automático, los paneles pasan a opacos y las transiciones a cambios inmediatos. Repetir con cada valor del ajuste y medir el contraste del texto sobre el panel con el fondo más desfavorable.

### OUT-015 y principio VI · Teclado y foco

- **RF-094**. Hacer operables por teclado todos los controles de la ventana base, con orden de foco lógico, foco siempre visible y nombre accesible. Al volver a la ventana, restaurar el foco en el último control activo.
- **CA-094 · EV-094**. Sin ratón, recorrer la ventana base, cambiar idioma, tema y efectos, y volver al documento. Medir el contraste del indicador de foco. Comprobar con Narrador de Windows el nombre de cada control.

### Decisiones de preparación que entrega 001

Esta funcionalidad entrega la base que aplican las demás. Las decisiones están en [Historias.md](../../Historias.md).

| Decisión | Entrega en 001 | Comprobación |
|---|---|---|
| VAL-001 | Zod solo en formularios y validación decisiva en Go, con la versión fijada en el plan. | Casos compartidos con el mismo veredicto en Zod y en Go. |
| VAL-002 y VAL-003 | Política de campos desconocidos y topes para los métodos expuestos de la ventana base. | Pruebas Go por frontera. Comprobar en el plan cómo decodifica Wails 3.1.0 los campos desconocidos. |
| VAL-004 | Utilidades de fecha y hora con reloj y zona inyectados. | Cambio de hora y entradas ambiguas. |
| VAL-006 | Instancia única del escritorio. La segunda solo reenvía archivos validados en Go. | Prueba Go del validador y prueba manual guiada en Windows. |
| LOG-001, LOG-002 y LOG-005 | Envoltorio de `slog` con catálogo, depuración por defecto antes de 1.0.0 con indicador, rotación de 10 MB, 200 MB y 14 días, y rutas normalizadas. | CA-077 con depuración activa. Límite, purga, disco lleno simulado y rutas sembradas. |
| TST-001 | *Server build* para extremo a extremo, excluida del paquete. | Comando, etiquetas y comprobación de que el paquete no contiene el servidor. |
| TST-002 | Prueba primero en el núcleo Go y en los contratos de servicios y bindings. | Registro del fallo previo esperado. |
| TST-003 | Gremlins y StrykerJS aprobados como dependencias del plan, sin puerta. | Primera medición de tiempo y ruido. |
| [ARCHITECTURE.md](../../ARCHITECTURE.md) | Copia ajustada de la guía de Go, versión de golangci-lint v2 y `.golangci.yml` de partida. Prueba de regresión de exclusiones de watchers y primera medición de arranque. | La prueba rechaza una copia anidada y una salida generada, y detecta la retirada simulada de la exclusión. |


## Criterios de éxito compartidos

- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.
- **OUT-016**. Los flujos principales se validan en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos.

## Dependencias y límites

- 001 define el inventario de paridad con una versión de referencia registrada y una fila por capacidad, evidencia, responsable y exclusión justificada. 017 lo coteja con las pruebas. No dar por completa la lista a partir del README.
- HALL-001, cerrado por el promotor el 26-12-2026: la [comparación de v0.0.4 con `main`, incidencias y solicitudes de cambio](paridad-v0.0.4.md#comparación-con-main-incidencias-y-solicitudes-de-cambio-hall-001) no encontró diferencias. RF-001a sigue rigiendo el contraste por fila.

## Inventario preliminar de referencia

Contrastados el 19-12-2026 por lectura estática del código de la versión etiquetada ([detalle y hallazgos](paridad-v0.0.4.md), T043). Versión de referencia de todas las filas: Diagrams v0.0.4 (093a4f9). Las «familias» de PAR-029 son los cuatro lenguajes: DBML y ER, secuencias, BPMN y Mermaid.

- **RF-001a**. Contrastar cada fila con la versión de referencia antes de cerrar 001. Registrar por fila el resultado observado, la evidencia o la exclusión propuesta, y el estado. Una capacidad que solo figura en `main` o en el README se eleva a decisión humana según RF-001.
- **CA-001a · EV-001a**. Ninguna fila queda en estado «Propuesta» al cerrar 001. Cada fila «Contrastada» enlaza su evidencia. Cada fila «Excluida» tiene un motivo y la aprobación del promotor.

Estados posibles: Propuesta, Contrastada, Verificada (con evidencia ejecutada en 017) y Excluida (con aprobación).

| ID | Responsable | Capacidad | Comprobación | Evidencia | Estado | Exclusión |
|---|---|---|---|---|---|---|
| PAR-001 | HU-006 | Cardinalidad ER | Comprobar ambos extremos de una relación uno a muchos tras reabrir. | [E-PAR-001](paridad-v0.0.4.md#par-001) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-002 | HU-005 | Distribución automática | Reordenar sin perder conexiones ni mover elementos externos a la selección. | [E-PAR-002](paridad-v0.0.4.md#par-002) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-003 | HU-007 | Secuencias | Contrastar participantes, orden de mensajes y líneas de vida. | [E-PAR-003](paridad-v0.0.4.md#par-003) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-004 | HU-007 | Activaciones | Conservar inicio y fin de una activación al reabrir. | [E-PAR-004](paridad-v0.0.4.md#par-004) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-005 | HU-007 | Notas | Conservar texto y participante asociado. | [E-PAR-005](paridad-v0.0.4.md#par-005) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-006 | HU-007 | Fragmentos | Distinguir ramas alt y repeticiones loop. | [E-PAR-006](paridad-v0.0.4.md#par-006) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-007 | HU-008 | BPMN textual | Abrir una fuente de texto y recuperar los carriles. | [E-PAR-007](paridad-v0.0.4.md#par-007) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-008 | HU-008 | Flujo BPMN | Conservar eventos, compuertas y destinos de las ramas. | [E-PAR-008](paridad-v0.0.4.md#par-008) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-009 | HU-004 | Resaltado de sintaxis | Distinguir palabras clave y comentarios al cambiar de lenguaje. | [E-PAR-009](paridad-v0.0.4.md#par-009) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-010 | HU-004 | Errores en línea | Localizar un error y retirar el aviso al corregirlo. | [E-PAR-010](paridad-v0.0.4.md#par-010) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-011 | HU-004 | Vista previa | Mostrar solo el resultado de la revisión vigente. | [E-PAR-011](paridad-v0.0.4.md#par-011) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-012 | HU-005 | Desplazamiento | Recorrer un modelo extenso sin cambiar coordenadas del modelo. | [E-PAR-012](paridad-v0.0.4.md#par-012) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-013 | HU-005 | Zoom | Variar la escala sin modificar la fuente. | [E-PAR-013](paridad-v0.0.4.md#par-013) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-014 | HU-005 | Encuadre | Mostrar todos los elementos tras alejarse del contenido. | [E-PAR-014](paridad-v0.0.4.md#par-014) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-015 | HU-005 | Minimapa | Identificar el área visible y comprobar que cambia al desplazarse. | [E-PAR-015](paridad-v0.0.4.md#par-015) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Destacar conexiones y ofrecer información equivalente con teclado. | [E-PAR-016](paridad-v0.0.4.md#par-016) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-017 | HU-005 | Selección de conexiones | Distinguir la conexión seleccionada mediante clic o teclado. | [E-PAR-017](paridad-v0.0.4.md#par-017) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-018 | HU-005 | Animación de selección | Sustituir la animación por una señal estática con movimiento reducido. | [E-PAR-018](paridad-v0.0.4.md#par-018) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-019 | HU-011 | Importación SQL | Leer DDL y obtener las tablas sin ejecutar sentencias. | [E-PAR-019](paridad-v0.0.4.md#par-019) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastar las claves del SQL generado con el esquema. | [E-PAR-020](paridad-v0.0.4.md#par-020) · [Ejecución 017](../017-validacion/ejecucion.md#reparación-de-par-020-y-par-029-26-12-2026) | Verificada | — |
| PAR-021 | HU-011 | SVG | Abrir el archivo exportado y cotejar etiquetas. | [E-PAR-021](paridad-v0.0.4.md#par-021) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-022 | HU-011 | PNG | Cotejar dimensiones y fondo con la configuración. | [E-PAR-022](paridad-v0.0.4.md#par-022) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-023 | HU-011 | PDF | Comprobar que la paginación conserva el contenido. | [E-PAR-023](paridad-v0.0.4.md#par-023) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-024 | HU-002 | Pestañas | Cambiar de documento y recuperar su selección. | [E-PAR-024](paridad-v0.0.4.md#par-024) · Diagramas, T028 (19-12-2026): e2e `tests/e2e/proyectos/proyectos.spec.ts` «PAR-024» (selección recuperada al volver a la pestaña) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-025 | HU-002 | Recientes | Reabrir desde la lista y explicar si el archivo ya no existe. | [E-PAR-025](paridad-v0.0.4.md#par-025) · Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` UI-TEST-011 (reciente movido: motivo con Quitar y Relocalizar) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-026 | HU-002 | Autoguardado | Activarlo y verificar el intervalo de RF-004 y el conflicto de RF-005. | [E-PAR-026](paridad-v0.0.4.md#par-026) · Diagramas, T028 (19-12-2026): e2e `tests/e2e/proyectos/guardado.spec.ts` «PAR-026» (desactivado no guarda; activado guarda tras el intervalo) y `proyectos.spec.ts` UI-TEST-008 (conflicto) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-027 | HU-002 | Cierre con cambios | Cancelar el cierre y conservar el trabajo. | [E-PAR-027](paridad-v0.0.4.md#par-027) · Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` «PAR-027» (Cancelar conserva texto y estado) y UI-TEST-007 · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-028 | HU-002 | Sesión | Reabrir ventanas y pestañas según RF-006. | [E-PAR-028](paridad-v0.0.4.md#par-028) · Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` UI-TEST-013 y PAR-028 (pestañas, activa, selección y «Sin título» tras recargar) y Go `TestSesionRestauraPestanasYBorradores` (reinicio) | Contrastada | — |
| PAR-029 | HU-001 | Temas | Alternar claro y oscuro en cada familia sin modificar la fuente. | [E-PAR-029](paridad-v0.0.4.md#par-029) · [Ejecución 017](../017-validacion/ejecucion.md#reparación-de-par-020-y-par-029-26-12-2026) | Verificada | — |
| PAR-030 | HU-001 | Uso local | Abrir y editar sin red ni cuenta. | [E-PAR-030](paridad-v0.0.4.md#par-030) | Contrastada | — |
| PAR-031 | HU-017 | Privacidad | Comprobar ausencia de telemetría y envío de documentos durante la edición local. | [E-PAR-031](paridad-v0.0.4.md#par-031) | Contrastada | — |
| PAR-032 | HU-007 | Fragmentos opt y par | Distinguir fragmentos opt y par y conservarlos al reabrir. | [E-PAR-032](paridad-v0.0.4.md#par-032) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-033 | HU-006 | Grupos de tablas | Dibujar los grupos de tablas (TableGroup) de la fuente y conservarlos al reabrir. | [E-PAR-033](paridad-v0.0.4.md#par-033) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-034 | HU-006 | Enumeraciones | Dibujar las enumeraciones (Enum) con sus valores y su uso en columnas. | [E-PAR-034](paridad-v0.0.4.md#par-034) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-035 | HU-006 | Notas adhesivas | Dibujar las notas de la fuente DBML como notas en el lienzo y conservarlas al reabrir. | [E-PAR-035](paridad-v0.0.4.md#par-035) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-036 | HU-004 | Búsqueda de tablas | Buscar una tabla por nombre y llevarla a la vista. | [E-PAR-036](paridad-v0.0.4.md#par-036) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-037 | HU-004 | Autocompletado DBML | Sugerir palabras clave, tablas y columnas al escribir DBML. | [E-PAR-037](paridad-v0.0.4.md#par-037) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |
| PAR-038 | HU-004 | Plegado DBML | Plegar y desplegar bloques de tablas, enumeraciones y grupos en el editor. | [E-PAR-038](paridad-v0.0.4.md#par-038) · [Ejecución 017](../017-validacion/ejecucion.md#verificación-del-inventario-par-26-12-2026) | Verificada | — |

## Diseño de interacción

Consultar [UX-001 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-001a y RF-091 a RF-094 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Las filas PAR marcadas «Verificada» enlazan su ejecución en 017. El resto de criterios no tiene evidencia ejecutada registrada aquí. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
