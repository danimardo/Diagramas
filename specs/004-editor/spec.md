# Especificación de HU-004 · Editor de código y previsualización

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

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

### PAR-009 a PAR-011 · Resaltado, errores en línea y vista previa

- **RF-106**. Resaltar la sintaxis de cada lenguaje admitido, al menos palabras clave, identificadores, literales y comentarios, con colores del sistema de diseño ([RF-091](../001-infraestructura/spec.md)) y contraste suficiente en ambos temas. Mostrar los diagnósticos de [RF-101](../003-renderizado/spec.md) en su rango de fuente y retirarlos cuando la revisión vigente ya no los produce. La vista previa muestra solo la escena de la revisión vigente o la última válida marcada como obsoleta ([RF-102](../003-renderizado/spec.md)).
- **CA-106 · EV-106**. Abrir un documento de cada lenguaje y comprobar que palabras clave y comentarios se distinguen en ambos temas con contraste de 4,5:1. Introducir un error, verlo subrayado en su rango y corregirlo: el aviso desaparece con la nueva revisión. Con un error sin corregir, la vista previa indica que está obsoleta.
- **RF-106, BPMN textual** (PAR-009; decisión del promotor, 26-12-2026). Un `.bpmn` cuyo primer carácter significativo es «<» se resalta como XML; en otro caso, como la notación textual de Diagrams (PAR-007): `lane` y los tipos de nodo al principio de línea como palabras clave, flujos `->`, identificadores, etiquetas entre comillas y comentarios `#` y `//` de línea completa. El resaltado cambia al cambiar el formato del texto.
- **CA-106a**. Abrir un `.bpmn` textual: palabras clave y comentarios se distinguen. Sustituir su texto por XML: se resalta como XML sin reabrirlo.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 004 |
|---|---|
| VAL-001 | Expresiones regulares y filtros de búsqueda se validan en Go. Zod solo da el mensaje inmediato. |
| VAL-003 | Tope de resultados y de tiempo de búsqueda en proyecto. Superarlo informa sin bloquear la edición. |
| DS-002 | Colores de resaltado y de gravedad desde tokens, sin depender solo del color para distinguir gravedades. |

## Criterios de éxito compartidos

- **OUT-001**. El inventario funcional de referencia queda cubierto, salvo exclusiones aprobadas.
- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.

## Dependencias y límites

- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- Aristas de verificación (A-8): CA-048 resalta el elemento en el lienzo de 005, y RF-051 usa el deshacer de 010. Esos criterios se cierran cuando 005 y 010 estén integrados. Antes se prueban con dobles enumerados que no cuentan como extremo a extremo (TST-001).

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-009 | HU-004 | Resaltado de sintaxis | Distinguir palabras clave y comentarios al cambiar de lenguaje. |
| PAR-010 | HU-004 | Errores en línea | Localizar un error y retirar el aviso al corregirlo. |
| PAR-011 | HU-004 | Vista previa | Mostrar solo el resultado de la revisión vigente. |
| PAR-036 | HU-004 | Búsqueda de tablas | Buscar una tabla por nombre y llevarla a la vista. |
| PAR-037 | HU-004 | Autocompletado DBML | Sugerir palabras clave, tablas y columnas al escribir DBML. |
| PAR-038 | HU-004 | Plegado DBML | Plegar y desplegar bloques de tablas, enumeraciones y grupos en el editor. |

## Diseño de interacción

Consultar [UX-004 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-106 es nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
