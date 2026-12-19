# Especificación de HU-007 · Secuencias de Diagrams, Mermaid y PlantUML

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-003 OBJ-011 · OUT-003 OUT-012 · Dependencias 003

## Escenarios de usuario y verificación

### HU-007 · Prioridad P1 propuesta

Como programador, quiero intercambiar secuencias entre tres sintaxis para reutilizar diagramas existentes.

**Comprobación independiente**. **CA-BASE-007**. Importar, editar, exportar y reabrir en cada sintaxis. Convertir en ambos sentidos por pareja y comprobar participantes, orden de mensajes y advertencias de pérdida.

### Casos límite y recuperación

Convertir cada sintaxis a las otras dos. Comparar participantes y orden. Cancelar ante pérdidas y cotejar la fuente byte a byte. Repetir sin Java. En el motor opcional comprobar que se rechazan lecturas de archivos y URL.

## Requisitos y aceptación

El criterio de base y los resultados siguientes delimitan el comportamiento de esta historia.

- **HU-007**. Probar las seis direcciones entre Diagrams, Mermaid y PlantUML. Comparar participantes, mensajes, activaciones, notas y bloques. Ante pérdidas, mostrar diferencias y permitir cancelar sin tocar el original.

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.
- **OUT-012**. Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- 007 implementa DEC-021 y comparte el modelo de secuencia en Go con 009 para Mermaid. 010 verifica que cancelar una conversión con pérdida conserva la fuente. 011 comprueba las seis conversiones dirigidas. 012 prueba la ruta sin Java, sin red y sin pantalla. Si la conversión requiere confirmación, la CLI debe detenerla sin sobrescribir ni abrir diálogos.
- 007 y 017 prueban por separado el adaptador Go y el motor oficial local opcional de PlantUML en modo SANDBOX. Verificar que el diagrama no puede leer archivos ni URL y que no se admiten otros tipos de PlantUML ni Graphviz.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-003 | HU-007 | Secuencias | Contrastar participantes, orden de mensajes y líneas de vida. |
| PAR-004 | HU-007 | Activaciones | Conservar inicio y fin de una activación al reabrir. |
| PAR-005 | HU-007 | Notas | Conservar texto y participante asociado. |
| PAR-006 | HU-007 | Fragmentos | Distinguir ramas alt y repeticiones loop. |

## Diseño de interacción

Consultar [UX-007 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
