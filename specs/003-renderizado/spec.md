# Especificación de HU-003 · Núcleo y motores de renderizado

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-004 OBJ-014 · OUT-004 OUT-016 · Dependencias 001

## Escenarios de usuario y verificación

### HU-003 · Prioridad P1 propuesta

Como programador, quiero renderizar la misma fuente sin pantalla para automatizar la documentación.

**Comprobación independiente**. **CA-BASE-003**. Producir una escena de prueba sin sesión gráfica y respetar cancelación.

### Casos límite y recuperación

Solicitar dos escenas sucesivas y cancelar la primera. Solo la segunda revisión puede aparecer como vigente. Un error debe identificar la fuente afectada y permitir repetir la operación.

## Requisitos y aceptación

El criterio de base y los resultados siguientes delimitan el comportamiento de esta historia.

- **HU-003 y HU-004**. Cancelar un renderizado y editar otra vez. Una respuesta anterior no sustituye la escena de la revisión actual. Conservar el texto ante errores del motor.

## Criterios de éxito compartidos

- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-016**. Los flujos principales se validan en Windows, macOS y Linux.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.

## Diseño de interacción

Consultar [UX-003 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
