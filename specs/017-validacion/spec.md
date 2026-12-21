# Especificación de HU-017 · Rendimiento, accesibilidad y validación integral

Borrador para revisión · 19-12-2026 · CAMBIO-002 a CAMBIO-007 · [Intención](intent.md)

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-001 OBJ-004 OBJ-013 OBJ-014 · OUT-001 OUT-004 OUT-015 OUT-016 · Dependencias 010 012 015 016

## Escenarios de usuario y verificación

### HU-017 · Prioridad P1 propuesta

Como usuario de modelos grandes, quiero navegar con teclado y mantener la respuesta del editor para localizar elementos sin perder contexto.

**Comprobación independiente**. **CA-BASE-017**. Cerrar el inventario de paridad, ejecutar escenarios grandes, accesibilidad y paquetes reales en la matriz objetivo.

### Casos límite y recuperación

Recorrer el modelo de referencia por teclado en cada plataforma declarada; en la primera versión, Windows x64. Registrar cada umbral por separado y repetir con carga superior. Verificar que se puede cancelar y recuperar el control.

## Requisitos y aceptación

### DEC-091 · Accesibilidad

- **RNF-070**. Aplicar criterios pertinentes WCAG 2.2 AA mediante WCAG2ICT. Ofrecer lectores de pantalla, teclado, alto contraste, reducción de movimiento, escalado, alternativa al arrastre y señales independientes del color.
- **CA-070 · EV-070**. Recorrer sin ratón la vista estructurada de [RF-105](../005-lienzo/spec.md), propiedades y relaciones. Verificar foco y recuperación mediante controles automáticos y prueba manual por sistema.
- **RF-134**. Lista inicial de criterios WCAG 2.2 AA pertinentes mediante WCAG2ICT, que el plan completa: 1.1.1, 1.3.1, 1.4.1, 1.4.3, 1.4.11, 2.1.1, 2.1.2, 2.3.3 si se aplica, 2.4.3, 2.4.7, 2.4.11, 2.5.7, 2.5.8, 3.3.1 y 4.1.2. Lectores de pantalla de referencia en Windows: Narrador y NVDA. Al incorporar macOS y Linux, VoiceOver y Orca (A-13).
- **CA-134 · EV-134**. Para cada criterio de la lista, registrar la comprobación automática o manual que lo cubre y su resultado. Repetir los recorridos de CA-070 con Narrador y con NVDA.

### DEC-092 · Rendimiento

- **RNF-071**. En equipo de cuatro núcleos, 16 GB de RAM y SSD, usar 1.000 tablas, 10.000 columnas y 3.000 relaciones. Arranque en frío ≤3 s, apertura ≤5 s, respuesta del editor ≤100 ms, navegación y zoom ≥45 FPS, búsqueda local ≤1 s, exportación SVG ≤5 s, memoria de edición ≤1 GB.
- **CA-071 · EV-071**. Medir por indicador, registrar hardware, escena, versión y resultados sin redondear para aprobar. Una desviación exige evidencia antes de cambiar el objetivo. Cada indicador se mide en Windows x64 sobre 20 ejecuciones y se evalúa con el percentil 95; los FPS, con el percentil 5. El escenario de RNF-071 es DBML; el plan define un escenario equivalente para secuencias, BPMN y Mermaid y lo somete a aprobación (M-1).

### DEC-093 · Sobrecarga

- **RNF-072**. Activar e indicar modo de rendimiento con renderizado visible, detalle por zoom, reducción de efectos, carga progresiva, filtros y exploración selectiva. Conservar búsqueda completa y cancelación. El modo se activa al superar alguno de los tamaños de RNF-071 o cuando la navegación cae por debajo de 45 FPS de forma sostenida, con la ventana de medida que fije el plan. Es independiente de los umbrales de recálculo de RF-063p (M-1).
- **CA-072 · EV-072**. Probar 5.000 tablas y 15.000 relaciones como ejemplo de estrés (ajustado el 19-12-2026 a los topes de 003 y 006, PLN-002). Buscar una tabla oculta y cancelar sin perder el modelo. No extender automáticamente los umbrales de 071.
- **RNF-072a**. El modo de rendimiento se activa también, con aviso, cuando una distribución automática o inteligente supera el tope de RF-104a de 003, fijado en 200 tablas o nodos de forma provisional. En ese caso coloca en cuadrícula determinista o conserva las posiciones guardadas. Decidido por el promotor el 19-12-2026.


### Recálculo de simulaciones · ACL-035

- **CA-035c**. Comprobar [RF-063o](../015-migraciones/spec.md) a ambos lados del límite de recálculo automático. Registrar el tamaño del modelo, el modo elegido y la respuesta a la cancelación. Verificar que se puede seguir trabajando durante el cálculo. Los escenarios de RNF-071 y RNF-072 son referencias de rendimiento y estrés, no definen por sí solos el límite.

### Evaluación del coste de simulación · ACL-036

- **CA-036b**. Comparar modelos de idéntico tamaño por debajo de los límites de [RF-063p](../015-migraciones/spec.md). Variar por separado la complejidad de las operaciones y la duración previa disponible. Registrar qué factor determinó el modo de recálculo: la complejidad puede hacerlo manual, la duración previa nunca (solo da lugar a la oferta de pasar a manual de RF-063q, sin cambiar el modo sin aceptación). Repetir sin tiempos previos. Cambiar los umbrales de recálculo no modifica los objetivos de RNF-071.

### Umbral de duración · ACL-037

- **CA-037c**. Para cada valor de [RF-063q](../015-migraciones/spec.md), comprobar el comportamiento justo antes, al alcanzar y al superar el umbral. Verificar que la oferta de cambio permite continuar o cancelar el cálculo y que la duración por sí sola no invalida un resultado vigente.

### Aislamiento de preferencias de rendimiento · ACL-038

- **CA-038b**. Abrir el mismo proyecto con una simulación vigente en dos equipos y con otro usuario en el primero. Aplicar una excepción de recálculo manual solo al usuario inicial del primer equipo según [RF-018a](../002-proyectos/spec.md). Comprobar que la simulación sigue vigente, que el archivo portable no cambia y que cada usuario conserva sus propias preferencias al reabrir el proyecto.

### Accesibilidad de los avisos de cambios · ACL-043

- **CA-070a**. Con teclado y lector de pantalla, localizar el indicador de un proyecto, abrir el centro de notificaciones de [RF-059e](../014-ingenieria-inversa/spec.md), identificar la importancia de un aviso sin depender del color y acceder a su comparación. Verificar el recorrido con las notificaciones del sistema desactivadas.

### Identificación accesible del entorno · ACL-057

- **CA-070b**. Cambiar de conexión mediante teclado y comprobar con lector de pantalla que se identifica el entorno activo según [RF-CONEX-02](../013-conectores/spec.md). Con alto contraste y sin distinguir colores, diferenciar preproducción de producción y reconocer el destino de la advertencia.

### B-03 · Cierre del inventario de paridad

- **RF-133**. Cerrar el inventario de [001](../001-infraestructura/spec.md) solo cuando cada fila esté «Verificada», con evidencia ejecutada que se enlaza, o «Excluida», con motivo y aprobación del promotor. HALL-001 debe estar resuelto. Una fila «Contrastada» sin evidencia ejecutada impide declarar la paridad (OUT-001).
- **CA-133 · EV-133**. Revisar el inventario al cerrar 017: ninguna fila está en «Propuesta» ni «Contrastada», cada «Verificada» enlaza la ejecución que la demuestra y cada «Excluida» tiene aprobación registrada.

### Decisiones de preparación aplicables

| Decisión | Aplicación en 017 |
|---|---|
| CAMBIO-004 | PAR-031 y CA-077 se repiten en el paquete instalado, sin consola de desarrollo. |
| TST-001 y TST-004 | Recorridos integrados contra la *server build* y pruebas manuales guiadas en los equipos del promotor, con registro de entorno. |
| TST-005 | La matriz objetivo de la primera versión es Windows x64. |
| Principio VI | Contraste, foco, movimiento reducido y transparencia reducida verificados con los tokens de RF-091 y el ajuste de RF-093. |

## Criterios de éxito compartidos

- **OUT-001**. El inventario funcional de referencia queda cubierto, salvo exclusiones aprobadas.
- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.
- **OUT-016**. Los flujos principales se validan en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos.

## Dependencias y límites

- 001 define el inventario de paridad con una versión de referencia registrada y una fila por capacidad, evidencia, responsable y exclusión justificada. 017 lo coteja con las pruebas. No dar por completa la lista a partir del README.
- 007 y 017 prueban por separado el adaptador Go y el motor oficial local opcional de PlantUML en modo SANDBOX. Verificar que el diagrama no puede leer archivos ni URL y que no se admiten otros tipos de PlantUML ni Graphviz. 017 repite CA-111 y CA-112 en el paquete instalado.
- Las referencias a CA-035c, CA-036b, CA-037c y CA-038b de esta especificación se citan como «017 · CA-035c» y similares, para distinguirlas de 002, 011 y 015 (REV-005).
- 017 integra los resultados. Cada responsable mide rendimiento, accesibilidad y seguridad desde su primera entrega. La integración con 013 incluye SQL Server, PostgreSQL, MySQL, MariaDB y SQLite. Los ocho motores posteriores de PI-001 quedan fuera.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada según [RF-001a](../001-infraestructura/spec.md). El estado y la evidencia de cada fila se registran en 001.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-031 | HU-017 | Privacidad | Comprobar ausencia de telemetría y envío de documentos durante la edición local. |

## Diseño de interacción

Consultar [UX-017 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución 2.1.0. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes. RF-133 y RF-134 son nuevos de esta especificación y se trasladarán a Historias.md con el traspaso.

**Evidencia.** Ningún criterio tiene evidencia ejecutada. Los EV son verificaciones futuras. El prototipo de navegador de `docs/ux` no cuenta como evidencia.
