# Especificación de HU-007 · Secuencias de Diagrams, Mermaid y PlantUML

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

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

### B-02 · Modelo de secuencia y conversiones

007 es el propietario del modelo de secuencia en Go. 009 lo consume para Mermaid y 008 no lo usa.

- **RF-108**. Convertir entre las tres sintaxis a través del modelo común. Cada construcción de la tabla siguiente se clasifica, por dirección, como **conservada** (mismo significado en el destino), **degradada** (se representa con otra construcción y se advierte) o **perdida** (no tiene representación y se advierte). Antes de confirmar, mostrar la lista de degradaciones y pérdidas con su línea de origen. Cancelar no modifica nada. La conversión siempre escribe un documento nuevo y nunca sobrescribe la fuente.
- **CA-108 · EV-108**. Para cada una de las seis direcciones, convertir el corpus de referencia y comprobar que participantes, orden de los mensajes y cada construcción conservada coinciden, y que cada degradación o pérdida aparece en la lista antes de confirmar. Cancelar y comparar la fuente byte a byte.
- **RF-109**. Fijar el corpus de referencia por sintaxis: Diagrams v0.0.4 (093a4f9), mermaid 13.0.0 y PlantUML 1.2026.10, con al menos un ejemplo por construcción de la tabla. Las celdas marcadas «a confirmar» se resuelven con ese corpus antes de cerrar 007, y cualquier cambio de clasificación se presenta al promotor.
- **CA-109 · EV-109**. Ninguna celda queda «a confirmar» al cerrar 007. Cada clasificación enlaza el caso del corpus que la demuestra.

| Construcción | Mermaid ↔ PlantUML | Con Diagrams |
|---|---|---|
| Participantes y orden de declaración | Conservada | A confirmar (HALL-001) |
| Mensajes síncronos, asíncronos y de respuesta, en orden | Conservada | A confirmar |
| Activaciones | Conservada | A confirmar |
| Notas sobre uno o varios participantes | Conservada | A confirmar |
| Fragmentos alt/else, loop, opt, par, break y critical | Conservada | A confirmar |
| Numeración automática | Conservada | A confirmar |
| Cajas que agrupan participantes | Conservada | A confirmar |
| Tipos de participante de PlantUML (actor, base de datos, cola…) | Hacia Mermaid: actor se conserva; el resto, a confirmar con mermaid 13.0.0 | A confirmar |
| `group` y `ref` de PlantUML | Hacia Mermaid: degradada o perdida, a confirmar | A confirmar |
| Divisores y retardos de PlantUML | Hacia Mermaid: perdida, a confirmar | A confirmar |
| Estilos, colores y temas en línea | Degradada: se trasladan al complemento si existe equivalente | A confirmar |

### REV-002 · Conversión desde la CLI

- **RF-108a**. En la CLI, una conversión con degradaciones o pérdidas se detiene por defecto con el código de salida específico y un informe JSON que enumera cada una, sin escribir. Con `--aceptar-perdidas`, convierte e incluye la misma lista en el informe. Sin degradaciones ni pérdidas, convierte sin el parámetro. Lo verifica [012](../012-cli/spec.md).

### A-9 · PlantUML

- **RF-110**. El adaptador Go interpreta secuencias PlantUML sin Java. El motor oficial PlantUML 1.2026.10 es opcional: la persona indica en los ajustes locales del equipo la ruta del ejecutable de Java y la del motor. Esa selección no viaja con el proyecto. Si falta Java o el motor, la opción aparece como no disponible y el adaptador Go sigue funcionando. El motor se ejecuta en modo SANDBOX, sin red, con tiempo y memoria acotados.
- **CA-110 · EV-110**. En un equipo sin Java, abrir, editar, exportar y reabrir una secuencia PlantUML. Configurar el motor oficial, abrir el proyecto en otro equipo y comprobar que la selección no viajó.
- **RF-111**. Ambos caminos rechazan, con un diagnóstico por directiva, `!include`, `!includeurl`, `!includesub`, `!import`, `%getenv`, `%load_json`, temas remotos e imágenes o recursos remotos, y cualquier otra directiva que lea archivos, variables de entorno o URL. El resto del diagrama se interpreta si es posible.
- **CA-111 · EV-111**. Abrir un diagrama con cada directiva hostil y una ruta a un archivo existente del equipo. Ninguna lectura de archivos, entorno ni red se produce, comprobado con un monitor de accesos, y cada directiva recibe su diagnóstico.
- **RF-112**. Un documento `@startuml` cuyo contenido no es una secuencia se rechaza con un diagnóstico de tipo no admitido (NOBJ-010), sin modificar la fuente.
- **CA-112 · EV-112**. Abrir un diagrama de clases y uno de actividad en PlantUML. Ambos reciben el diagnóstico y su fuente se conserva.

### Aspecto de las secuencias (promotor, 27-12-2026)

- **RF-112a**. Cada participante tiene un color estable en su cabecera, su línea de vida y sus activaciones: añadir participantes al final no cambia los anteriores. Lleva icono solo si la fuente declara su clase (`actor`, `database`, `queue` y demás); el nombre y el icono bastan sin color. Los bloques (`alt`, `loop`, `opt`, `par` y demás) y las notas tienen fondo suave. Vale para Mermaid, PlantUML y las secuencias propias, en pantalla y al exportar. Los ajustes manuales de RF-044 de 005 mandan.
- **RF-112b** (promotor, 27-12-2026; maqueta `otros tipos`). La palabra de un bloque (`alt`, `loop`, `opt`, `par` y las demás) va en una pestaña en su esquina superior izquierda y la condición, aparte, en tono suave; las condiciones de sus ramas, en el mismo tono. La pantalla y la exportación coinciden.

## Criterios de éxito compartidos

- **OUT-003**. Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar.
- **OUT-012**. Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- 007 implementa DEC-021 y es propietario del modelo de secuencia en Go que consume 009 para Mermaid. 007 verifica las seis conversiones dirigidas (CA-108). 010 verifica que cancelar una conversión con pérdida conserva la fuente (CA-FUENTE-01). 012 prueba la ruta sin Java, sin red y sin pantalla, y el comportamiento de RF-108a. 011 no tiene criterios de conversión de secuencias.
- Se aplican TST-003 (mutation testing en las conversiones), VAL-003 (topes del analizador) y la reapertura de 002 (A-8).
- 007 entrega su matriz de capacidades de edición gráfica para [010](../010-edicion-bidireccional/spec.md) (RF-116).
- 007 y 017 prueban por separado el adaptador Go y el motor oficial local opcional de PlantUML en modo SANDBOX. Verificar que el diagrama no puede leer archivos ni URL y que no se admiten otros tipos de PlantUML ni Graphviz.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-003 | HU-007 | Secuencias | Contrastar participantes, orden de mensajes y líneas de vida. |
| PAR-004 | HU-007 | Activaciones | Conservar inicio y fin de una activación al reabrir. |
| PAR-005 | HU-007 | Notas | Conservar texto y participante asociado. |
| PAR-006 | HU-007 | Fragmentos | Distinguir ramas alt y repeticiones loop. Los demás fragmentos de la tabla de RF-108 se verifican con CA-108. |
| PAR-032 | HU-007 | Fragmentos opt y par | Distinguir fragmentos opt y par y conservarlos al reabrir. |

## Diseño de interacción

Consultar [UX-007 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-108, RF-108a y RF-109 a RF-112 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
