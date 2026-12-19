# Especificación de HU-001 · Infraestructura, Wails y sistema de diseño

Borrador para revisión · 18-12-2026 · CAMBIO-002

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


## Criterios de éxito compartidos

- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.
- **OUT-016**. Los flujos principales se validan en Windows, macOS y Linux.

## Dependencias y límites

- 001 define el inventario de paridad con una versión de referencia registrada y una fila por capacidad, evidencia, responsable y exclusión justificada. 017 lo coteja con las pruebas. No dar por completa la lista a partir del README.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-001 | HU-006 | Cardinalidad ER | Comprobar ambos extremos de una relación uno a muchos tras reabrir. |
| PAR-002 | HU-005 | Distribución automática | Reordenar sin perder conexiones ni mover elementos externos a la selección. |
| PAR-003 | HU-007 | Secuencias | Contrastar participantes, orden de mensajes y líneas de vida. |
| PAR-004 | HU-007 | Activaciones | Conservar inicio y fin de una activación al reabrir. |
| PAR-005 | HU-007 | Notas | Conservar texto y participante asociado. |
| PAR-006 | HU-007 | Fragmentos | Distinguir ramas alt y repeticiones loop. |
| PAR-007 | HU-008 | BPMN textual | Abrir una fuente de texto y recuperar los carriles. |
| PAR-008 | HU-008 | Flujo BPMN | Conservar eventos, compuertas y destinos de las ramas. |
| PAR-009 | HU-004 | Resaltado de sintaxis | Distinguir palabras clave y comentarios al cambiar de lenguaje. |
| PAR-010 | HU-004 | Errores en línea | Localizar un error y retirar el aviso al corregirlo. |
| PAR-011 | HU-004 | Vista previa | Mostrar solo el resultado de la revisión vigente. |
| PAR-012 | HU-005 | Desplazamiento | Recorrer un modelo extenso sin cambiar coordenadas del modelo. |
| PAR-013 | HU-005 | Zoom | Variar la escala sin modificar la fuente. |
| PAR-014 | HU-005 | Encuadre | Mostrar todos los elementos tras alejarse del contenido. |
| PAR-015 | HU-005 | Minimapa | Identificar el área visible y comprobar que cambia al desplazarse. |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Destacar conexiones y ofrecer información equivalente con teclado. |
| PAR-017 | HU-005 | Selección de conexiones | Distinguir la conexión seleccionada mediante clic o teclado. |
| PAR-018 | HU-005 | Animación de selección | Sustituir la animación por una señal estática con movimiento reducido. |
| PAR-019 | HU-011 | Importación SQL | Leer DDL y obtener las tablas sin ejecutar sentencias. |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastar las claves del SQL generado con el esquema. |
| PAR-021 | HU-011 | SVG | Abrir el archivo exportado y cotejar etiquetas. |
| PAR-022 | HU-011 | PNG | Cotejar dimensiones y fondo con la configuración. |
| PAR-023 | HU-011 | PDF | Comprobar que la paginación conserva el contenido. |
| PAR-024 | HU-002 | Pestañas | Cambiar de documento y recuperar su selección. |
| PAR-025 | HU-002 | Recientes | Reabrir desde la lista y explicar si el archivo ya no existe. |
| PAR-026 | HU-002 | Autoguardado | Activarlo y verificar el intervalo de RF-004 y el conflicto de RF-005. |
| PAR-027 | HU-002 | Cierre con cambios | Cancelar el cierre y conservar el trabajo. |
| PAR-028 | HU-002 | Sesión | Reabrir ventanas y pestañas según RF-006. |
| PAR-029 | HU-001 | Temas | Alternar claro y oscuro en cada familia sin modificar la fuente. |
| PAR-030 | HU-001 | Uso local | Abrir y editar sin red ni cuenta. |
| PAR-031 | HU-017 | Privacidad | Comprobar ausencia de telemetría y envío de documentos durante la edición local. |

## Diseño de interacción

Consultar [UX-001 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
