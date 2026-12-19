# Especificación de HU-008 · BPMN

Borrador para revisión · 18-12-2026 · CAMBIO-002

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

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-007 | HU-008 | BPMN textual | Abrir una fuente de texto y recuperar los carriles. |
| PAR-008 | HU-008 | Flujo BPMN | Conservar eventos, compuertas y destinos de las ramas. |

## Diseño de interacción

Consultar [UX-008 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
