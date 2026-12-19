# Especificación de HU-003 · Núcleo y motores de renderizado

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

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

### Contrato de escena y diagnósticos

Resuelve B-01 de la [revisión independiente](../revision-independiente.md). Concreta ADR-001, ADR-006 y la sección «Consistencia y recuperación» de [ARCHITECTURE.md](../../ARCHITECTURE.md). La forma física de los tipos y de su serialización se decide en el plan.

- **RF-099 · Solicitud**. Toda solicitud de escena incluye identificador de documento, revisión de la fuente, lenguaje, fuente, opciones de representación e identificador de operación. El contrato es el mismo para el escritorio y la CLI y no depende de Wails.
- **CA-099 · EV-099**. Construir una solicitud sin revisión o con lenguaje no admitido. Go la rechaza con un diagnóstico identificable antes de invocar ningún motor.
- **RF-100 · Escena**. La escena declara la revisión de la que procede y su estado: vigente u obsoleta. Cada elemento tiene un identificador estable mientras no cambie su definición en la fuente, un tipo, su geometría, referencias de estilo por token y el rango de la fuente del que procede cuando el lenguaje lo permite.
- **CA-100 · EV-100**. Renderizar dos veces la misma revisión y comparar: identificadores, geometría y rangos coinciden. Cambiar el texto de una etiqueta: el elemento conserva su identificador. Seleccionar un elemento y obtener su rango de fuente, y a la inversa.
- **RF-101 · Diagnóstico**. Cada diagnóstico tiene código estable, gravedad, rango de fuente si existe, parámetros y documento afectado. Las gravedades son las de RF-050: error, advertencia, recomendación e información. Los errores de sintaxis forman una clase propia. Esa clase es la que suspende el guardado automático en RF-003. La interfaz compone el texto en el idioma activo a partir del código y los parámetros (RF-069). El núcleo no produce texto libre para el usuario.
- **CA-101 · EV-101**. Introducir un error de sintaxis y un aviso de calidad en el mismo documento. Obtener dos diagnósticos con código, gravedad y rango distintos. Cambiar el idioma y comprobar que el texto cambia y los códigos no. Comprobar que solo el primero suspende el guardado automático.
- **RF-102 · Cancelación y vigencia**. Distinguir operación aceptada y operación terminada. Cancelar libera motores, archivos y temporales y termina con estado «cancelada». Solo se aplica el resultado cuya revisión coincide con la vigente del documento. Un resultado tardío, duplicado o de otra revisión se descarta. Si no hay interpretación válida de la revisión actual, se conserva la última escena válida marcada como obsoleta (RF-052). Todo cambio de contenido de la fuente, incluidos deshacer y restaurar, produce una revisión nueva.
- **CA-102 · EV-102**. Solicitar escenas de las revisiones 1 y 2, cancelar la 1 y hacer que su resultado llegue después del de la 2. Solo la 2 queda vigente. Deshacer hasta el texto de la 1: se crea la revisión 3 y se renderiza. Introducir un error: la escena de la 3 queda marcada como obsoleta.
- **RF-103 · Equivalencia sin pantalla**. Con la misma fuente, revisión, opciones y versión de motor, el escritorio y la CLI producen la misma escena. Se compara la serialización canónica de la escena, no una captura de pantalla.
- **CA-103 · EV-103**. Renderizar un corpus de cada lenguaje desde la ventana y desde la CLI en un equipo sin sesión gráfica. Las serializaciones canónicas son idénticas.
- **RF-104 · Escala**. El contrato admite escenas de al menos 1.000 elementos y miles de relaciones (OUT-004). El plan fija el presupuesto de tiempo y memoria a partir del piloto HALL-003. Superar el tope de VAL-003 produce un diagnóstico identificable, nunca una escena truncada sin aviso.
- **RF-104a · Tope de distribución automática**. Decidido por el promotor el 19-12-2026 (D-003-1), tras el piloto HALL-003 (research R-008 y R-009). La distribución automática e inteligente completa se ofrece hasta 200 tablas o nodos; el valor es provisional y lo confirma la medición de T015. Por encima se usa el modo de rendimiento de 017 (RNF-072), que coloca en cuadrícula determinista o conserva las posiciones guardadas, y la interfaz lo indica. El presupuesto de 2 s y 300 MB se aplica dentro del tope. Este tope no limita las escenas que se pueden abrir ni editar (RF-104).
- **CA-104 · EV-104**. Con un modelo sintético de 1.000 tablas y 3.000 relaciones, producir la escena dentro del presupuesto del plan. Con un modelo que supera el tope, obtener el diagnóstico sin alterar la fuente.

### Consumidores del contrato

| Funcionalidad | Necesidad |
|---|---|
| 001 | Idioma de los diagnósticos (RF-069). |
| 002 | Clase de error de sintaxis para suspender el guardado automático (RF-003) y revisión del documento. |
| 004 | Diagnósticos con gravedad, rango y corrección (RF-048, RF-050, RF-051). |
| 005 | Geometría e identificadores estables para navegación, selección y distribución. |
| 006 a 009 | Implementan el contrato para DBML y ER, secuencias, BPMN y Mermaid. |
| 010 | Correspondencia entre elemento y rango de fuente y estado de obsoleta (RF-052, RF-ACL-075). |
| 011 | Escena como entrada de los codificadores de exportación. |
| 012 | Equivalencia sin pantalla (RF-103). |
| 015 | Diagnósticos estructurales del modelo (RF-062a). |
| 017 | Escala y accesibilidad de la vista estructurada (RNF-070). |

## Criterios de éxito compartidos

- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-016**. Los flujos principales se validan en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos.

## Dependencias y límites

- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- Condición de salida de 003: el piloto HALL-003 mide la viabilidad del motor híbrido con QuickJS, la fidelidad y la accesibilidad del texto en SVG, y la exportación parcial con errores. Hasta tenerlo, las aristas de 003 hacia 004–009 no se acotan.
- Se aplican TST-002 (prueba primero en el contrato), TST-003 (mutation testing en los parsers) y VAL-003 (topes de entrada) de [Historias.md](../../Historias.md).

## Diseño de interacción

Consultar [UX-003 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-099 a RF-104 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
