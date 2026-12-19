# Especificación de HU-009 · Mermaid

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-003 OBJ-011 · OUT-003 OUT-012 · Dependencias 003

## Escenarios de usuario y verificación

### HU-009 · Prioridad P1 propuesta

Como autor, quiero abrir Mermaid localmente para revisar mis diagramas sin conexión.

**Comprobación independiente**. **CA-BASE-009**. Renderizar localmente las familias inventariadas y señalar sintaxis incompatible.

### Casos límite y recuperación

Abrir sin red un ejemplo de cada familia inventariada. Al detectar sintaxis incompatible, identificar la parte afectada y conservar el original. Repetir con una secuencia y cotejar el orden con HU-007.

## Requisitos y aceptación

El criterio de base y los resultados siguientes delimitan el comportamiento de esta historia.

- **HU-008 y HU-009**. Reabrir BPMN con carriles, eventos y compuertas. En Mermaid comprobar cada familia inventariada. Rechazar contenido ejecutable y explicar los elementos incompatibles sin borrar la fuente.

### A-12 · Familias y contenido ejecutable

- **RF-114**. Antes del plan de 009, inventariar las familias de diagrama de mermaid 13.0.0 con su estado: admitida o excluida con motivo aprobado por el promotor. La familia de secuencias es obligatoria y usa el modelo de [007](../007-secuencias/spec.md). Un documento de una familia excluida o desconocida recibe un diagnóstico de tipo no admitido y su fuente se conserva.
- **CA-114 · EV-114**. Abrir sin red un ejemplo de cada familia admitida y uno de una excluida. Las primeras se renderizan. La excluida recibe el diagnóstico y no cambia.
- **RF-115**. Aplicar la definición de contenido ejecutable de [RF-113](../008-bpmn/spec.md). Renderizar con la configuración más restrictiva de la biblioteca, que el plan verifica en mermaid 13.0.0. Ignorar y diagnosticar las directivas de inicialización que intenten relajarla, los `click` con llamadas o URL `javascript:`, el HTML activo en etiquetas y los recursos remotos. La biblioteca y sus módulos se cargan del paquete, nunca de la red.
- **CA-115 · EV-115**. Abrir un diagrama con una directiva que relaja la seguridad, un `click` con llamada, una etiqueta con `<script>` y una imagen remota. No se ejecuta nada, no hay accesos a red y cada caso tiene su diagnóstico.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 009 |
|---|---|
| VAL-003 | Topes de tamaño de fuente y de nodos antes de invocar la biblioteca. |
| TST-002 | Prueba primero en el adaptador y en la frontera con el motor web. |

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.
- **OUT-012**. Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- 007 es propietario del modelo de secuencia en Go y 009 lo consume para las secuencias Mermaid (A-8). Las conversiones se verifican en 007 (CA-108) y su comportamiento en la CLI en 012 (RF-108a).
- Arista de verificación (A-8): los criterios de reapertura usan la persistencia de 002. 009 entrega su matriz de capacidades de edición gráfica para [010](../010-edicion-bidireccional/spec.md).

## Diseño de interacción

Consultar [UX-009 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-114 y RF-115 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
