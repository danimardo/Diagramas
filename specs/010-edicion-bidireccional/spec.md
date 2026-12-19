# Especificación de HU-010 · Edición bidireccional

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-002 · OUT-002 · Dependencias 004 005 006 007 008 009

## Escenarios de usuario y verificación

### HU-010 · Prioridad P1 propuesta

Como autor, quiero contrastar la fuente con el lienzo para aceptar solo los cambios deseados.

**Comprobación independiente**. **CA-BASE-010**. Verificar cambios selectivos, diferencias, cancelación y deshacer en los cuatro adaptadores.

### Casos límite y recuperación

Editar una propiedad en el lienzo y comprobar la diferencia textual. Cancelar, repetir, aceptar y deshacer. Cotejar comentarios y fragmentos ajenos en los cuatro adaptadores.

## Requisitos y aceptación

### DEC-032 · Deshacer

- **RF-011**. Compartir por documento un historial cronológico persistente entre código y lienzo. Agrupar operaciones relacionadas y ofrecer un panel de acciones para volver a un estado.
- **CA-011 · EV-011**. Mover 20 tablas o renombrar con referencias. Un solo deshacer revierte toda la acción en ambas vistas.

### DEC-033 · Nueva edición tras deshacer

- **RF-012**. Antes de vaciar la pila de rehacer al editar, conservar el estado abandonado como versión recuperable sujeta a PREG-009.
- **CA-012 · EV-012**. Deshacer cinco de diez acciones y editar. Rehacer queda vacío y el estado de diez acciones sigue recuperable.

### DEC-070 · Refactorización

- **RF-049**. Permitir reemplazo textual y renombrado semántico multidocumento. Comprobar duplicados, actualizar solo referencias inequívocas y ofrecer selección y diferencias antes de aplicar. Conservar comentarios y formato y crear punto recuperable.
- **CA-049 · EV-049**. Renombrar Clientes sin alterar comentarios ni homónimos. Mostrar ambigüedades y permitir deshacer en conjunto. Ver PREG-089.

### DEC-073 · Edición parcial

- **RF-052**. Permitir editar fragmentos válidos aislables. Destacar errores y bloquear operaciones que alteren partes ambiguas. Sin interpretación segura conservar la última escena válida como desactualizada.
- **CA-052 · EV-052**. Con una relación inválida entre 200 tablas, editar otra tabla sin reescribir el fragmento erróneo.

### DEC-110 · Cambios masivos

- **RF-089**. Comprobar permisos, dependencias, conflictos y ambigüedades. Previsualizar, crear puntos y aplicar juntos los cambios relacionados. Bloquear grupos incoherentes. Aplicar solo grupos seguros independientes previa confirmación. Revertir el grupo fallido e informar.
- **CA-089 · EV-089**. En 50 documentos con dos conflictos y uno de lectura, comprobar que ningún grupo deja referencias rotas. Si se interrumpe la reversión, aplicar PREG-090.


**CA-FUENTE-01 · PI-001 §7.1**. En cada lenguaje que lo permita, conservar comentarios y formato al editar gráficamente. Si es necesario regenerar, mostrar las diferencias antes de pedir confirmación. Cancelar debe conservar los bytes originales. Al aceptar, cotejar el texto y su representación gráfica.

### ACL-075 · Edición de una vista previa obsoleta

Recomendación aceptada por delegación el 19 de diciembre de 2026. Evita aplicar una edición visual a una revisión diferente.

- **RF-ACL-075**. Si la escena conserva una revisión anterior según RF-052, identificarla como obsoleta y deshabilitar cambios gráficos que no se puedan vincular inequívocamente a la fuente actual. Mantener la edición textual y las operaciones seguras sobre fragmentos válidos.
- **CA-ACL-075**. Introducir un error y cambiar de nombre un elemento mientras queda visible la escena anterior. Intentar editar el elemento obsoleto y verificar que no se sobrescribe la fuente. Corregir el error y recuperar la edición gráfica.

## Criterios de éxito compartidos

- **OUT-002**. El usuario puede modificar un diagrama mediante código o gráficamente y obtener una representación sincronizada.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 007 implementa DEC-021 y comparte el modelo de secuencia en Go con 009 para Mermaid. 010 verifica que cancelar una conversión con pérdida conserva la fuente. 011 comprueba las seis conversiones dirigidas. 012 prueba la ruta sin Java, sin red y sin pantalla. Si la conversión requiere confirmación, la CLI debe detenerla sin sobrescribir ni abrir diálogos.

## Diseño de interacción

Consultar [UX-010 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
