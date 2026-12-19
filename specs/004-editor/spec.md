# Especificación de HU-004 · Editor de código y previsualización

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-001 OBJ-013 · OUT-001 OUT-015 · Dependencias 002 003

## Escenarios de usuario y verificación

### HU-004 · Prioridad P1 propuesta

Como autor, quiero ver los errores mientras escribo para corregirlos sin perder texto.

**Comprobación independiente**. **CA-BASE-004**. Editar, presentar diagnósticos y descartar una respuesta obsoleta sin perder texto.

### Casos límite y recuperación

Introducir un error y corregirlo antes de recibir el primer diagnóstico. Comprobar que la respuesta tardía no repone el error ni desplaza el cursor.

## Requisitos y aceptación

### DEC-069 · Búsqueda

- **RF-048**. Buscar texto y estructura en documento, archivos abiertos o proyecto. Ofrecer filtros por tipo, coincidencia parcial o exacta, mayúsculas y expresiones regulares. Localizar definiciones y referencias sin IA.
- **CA-048 · EV-048**. Buscar IdCliente. Agrupar por proyecto y documento, enfocar código y resaltar el elemento en el lienzo. Probar sin resultados y expresión inválida.

### DEC-071 · Diagnósticos

- **RF-050**. Validar sintaxis, estructura y reglas de calidad configurables por lenguaje. Distinguir error, advertencia, recomendación e información. Permitir activar o desactivar reglas de buenas prácticas.
- **CA-050 · EV-050**. Una referencia inexistente genera error. Una tabla sin clave puede advertirse sin impedir guardado ni exportación. Navegar al elemento.

### DEC-072 · Correcciones

- **RF-051**. Ofrecer correcciones deterministas individuales o colectivas, con selección, diferencias y deshacer. Requerir decisión humana si existen varias interpretaciones de negocio.
- **CA-051 · EV-051**. Completar delimitador inequívoco y deshacer. No inventar la clave primaria de una tabla.

- **HU-003 y HU-004**. Cancelar un renderizado y editar otra vez. Una respuesta anterior no sustituye la escena de la revisión actual. Conservar el texto ante errores del motor.

## Criterios de éxito compartidos

- **OUT-001**. El inventario funcional de referencia queda cubierto, salvo exclusiones aprobadas.
- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-009 | HU-004 | Resaltado de sintaxis | Distinguir palabras clave y comentarios al cambiar de lenguaje. |
| PAR-010 | HU-004 | Errores en línea | Localizar un error y retirar el aviso al corregirlo. |
| PAR-011 | HU-004 | Vista previa | Mostrar solo el resultado de la revisión vigente. |

## Diseño de interacción

Consultar [UX-004 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
