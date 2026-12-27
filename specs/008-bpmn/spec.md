# Especificación de HU-008 · BPMN

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-003 · OUT-003 · Dependencias 003

## Escenarios de usuario y verificación

### HU-008 · Prioridad P1 propuesta

Como analista, quiero documentar procesos BPMN para revisar sus recorridos.

**Comprobación independiente**. **CA-BASE-008**. Comprobar procesos, eventos, conexiones y reapertura de la fuente.

### Casos límite y recuperación

Abrir un proceso con dos carriles, evento y bifurcación. Quitar el destino de una rama, localizar el error y restituirlo. Al reabrir deben coincidir los destinos y carriles.

## Requisitos y aceptación

El criterio de base y los resultados siguientes delimitan el comportamiento de esta historia.

- **HU-008 y HU-009**. Reabrir BPMN con carriles, eventos y compuertas. En Mermaid comprobar cada familia inventariada. Rechazar contenido ejecutable y explicar los elementos incompatibles sin borrar la fuente.

### A-12 · Contenido ejecutable

- **RF-113**. Se considera contenido ejecutable todo lo que haría ejecutar código o cargar recursos: scripts, expresiones en un lenguaje de script, manejadores de eventos, URL `javascript:`, HTML activo incrustado, importaciones y referencias a recursos remotos. Diagramas nunca lo ejecuta ni lo carga. En BPMN, el contenido de `scriptTask`, las expresiones de condición y las importaciones se conservan en la fuente como texto y se muestran con un diagnóstico informativo. Los elementos BPMN no admitidos se explican con un diagnóstico sin borrarlos.
- **CA-113 · EV-113**. Abrir un BPMN con un `scriptTask`, una condición en un lenguaje de script y una importación remota. No se ejecuta nada ni se produce ningún acceso a red. Guardar y comparar: el contenido se conserva.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 008 |
|---|---|
| VAL-002 y VAL-003 | Analizador XML con topes de tamaño, profundidad y número de elementos, y sin resolución de entidades externas. |
| TST-002 | Prueba primero en el adaptador. |

### Color en BPMN (promotor, 27-12-2026)

- **RF-113a**. Los símbolos, grosores y marcadores del estándar no cambian. Se añade color a los eventos de inicio, fin e intermedios, a las compuertas y a las tareas, y un tono por carril que toman sus tareas, en pantalla y al exportar. La exportación dibuja las mismas formas que la pantalla. Los ajustes manuales y las reglas de RF-044 de 005 mandan. El color declarado en el archivo (`bioc`, `color`) no se lee hoy y esta regla no lo cambia.

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- Arista de verificación (A-8): los criterios de reapertura usan la persistencia de 002. 008 entrega su matriz de capacidades de edición gráfica para [010](../010-edicion-bidireccional/spec.md).

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-007 | HU-008 | BPMN textual | Abrir una fuente de texto y recuperar los carriles. |
| PAR-008 | HU-008 | Flujo BPMN | Conservar eventos, compuertas y destinos de las ramas. |

## Diseño de interacción

Consultar [UX-008 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-113 es nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
