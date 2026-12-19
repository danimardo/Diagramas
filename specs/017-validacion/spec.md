# Especificación de HU-017 · Rendimiento, accesibilidad y validación integral

Borrador para revisión · 18-12-2026 · CAMBIO-002

[Historias](../../Historias.md) · [PI-001](../../.specify/memory/product-intent.md) · [Constitución](../../.specify/memory/constitution.md) · [Mapa](../../docs/governance/feature-map.md)

OBJ-001 OBJ-004 OBJ-013 OBJ-014 · OUT-001 OUT-004 OUT-015 OUT-016 · Dependencias 010 012 015 016

## Escenarios de usuario y verificación

### HU-017 · Prioridad P1 propuesta

Como usuario de modelos grandes, quiero navegar con teclado y mantener la respuesta del editor para localizar elementos sin perder contexto.

**Comprobación independiente**. **CA-BASE-017**. Cerrar el inventario de paridad, ejecutar escenarios grandes, accesibilidad y paquetes reales en la matriz objetivo.

### Casos límite y recuperación

Recorrer el modelo de referencia por teclado en cada plataforma. Registrar cada umbral por separado y repetir con carga superior. Verificar que se puede cancelar y recuperar el control.

## Requisitos y aceptación

### DEC-091 · Accesibilidad

- **RNF-070**. Aplicar criterios pertinentes WCAG 2.2 AA mediante WCAG2ICT. Ofrecer lectores de pantalla, teclado, alto contraste, reducción de movimiento, escalado, alternativa al arrastre y señales independientes del color.
- **CA-070 · EV-070**. Recorrer sin ratón la vista estructurada, propiedades y relaciones. Verificar foco y recuperación mediante controles automáticos y prueba manual por sistema.

### DEC-092 · Rendimiento

- **RNF-071**. En equipo de cuatro núcleos, 16 GB de RAM y SSD, usar 1.000 tablas, 10.000 columnas y 3.000 relaciones. Arranque en frío ≤3 s, apertura ≤5 s, respuesta del editor ≤100 ms, navegación y zoom ≥45 FPS, búsqueda local ≤1 s, exportación SVG ≤5 s, memoria de edición ≤1 GB.
- **CA-071 · EV-071**. Medir por indicador, registrar hardware, escena, versión y resultados sin redondear para aprobar. Una desviación exige evidencia antes de cambiar el objetivo.

### DEC-093 · Sobrecarga

- **RNF-072**. Activar e indicar modo de rendimiento con renderizado visible, detalle por zoom, reducción de efectos, carga progresiva, filtros y exploración selectiva. Conservar búsqueda completa y cancelación.
- **CA-072 · EV-072**. Probar 8.000 tablas y 25.000 relaciones como ejemplo de estrés. Buscar una tabla oculta y cancelar sin perder el modelo. No extender automáticamente los umbrales de 071.


### Recálculo de simulaciones · ACL-035

- **CA-035c**. Comprobar [RF-063o](../015-migraciones/spec.md) a ambos lados del límite de recálculo automático. Registrar el tamaño del modelo, el modo elegido y la respuesta a la cancelación. Verificar que se puede seguir trabajando durante el cálculo. Los escenarios de RNF-071 y RNF-072 son referencias de rendimiento y estrés, no definen por sí solos el límite.

### Evaluación del coste de simulación · ACL-036

- **CA-036b**. Comparar modelos de idéntico tamaño por debajo de los límites de [RF-063p](../015-migraciones/spec.md). Variar por separado la complejidad de las operaciones y la duración previa disponible. Registrar qué factor determinó el modo de recálculo. Repetir sin tiempos previos. Cambiar los umbrales de recálculo no modifica los objetivos de RNF-071.

### Umbral de duración · ACL-037

- **CA-037c**. Para cada valor de [RF-063q](../015-migraciones/spec.md), comprobar el comportamiento justo antes, al alcanzar y al superar el umbral. Verificar que la oferta de cambio permite continuar o cancelar el cálculo y que la duración por sí sola no invalida un resultado vigente.

### Aislamiento de preferencias de rendimiento · ACL-038

- **CA-038b**. Abrir el mismo proyecto con una simulación vigente en dos equipos y con otro usuario en el primero. Aplicar una excepción de recálculo manual solo al usuario inicial del primer equipo según [RF-018a](../002-proyectos/spec.md). Comprobar que la simulación sigue vigente, que el archivo portable no cambia y que cada usuario conserva sus propias preferencias al reabrir el proyecto.

### Accesibilidad de los avisos de cambios · ACL-043

- **CA-070a**. Con teclado y lector de pantalla, localizar el indicador de un proyecto, abrir el centro de notificaciones de [RF-059e](../014-ingenieria-inversa/spec.md), identificar la importancia de un aviso sin depender del color y acceder a su comparación. Verificar el recorrido con las notificaciones del sistema desactivadas.

### Identificación accesible del entorno · ACL-057

- **CA-070b**. Cambiar de conexión mediante teclado y comprobar con lector de pantalla que se identifica el entorno activo según [RF-CONEX-02](../013-conectores/spec.md). Con alto contraste y sin distinguir colores, diferenciar preproducción de producción y reconocer el destino de la advertencia.

## Criterios de éxito compartidos

- **OUT-001**. El inventario funcional de referencia queda cubierto, salvo exclusiones aprobadas.
- **OUT-004**. Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones.
- **OUT-015**. Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro.
- **OUT-016**. Los flujos principales se validan en Windows, macOS y Linux.

## Dependencias y límites

- 001 define el inventario de paridad con una versión de referencia registrada y una fila por capacidad, evidencia, responsable y exclusión justificada. 017 lo coteja con las pruebas. No dar por completa la lista a partir del README.
- 007 y 017 prueban por separado el adaptador Go y el motor oficial local opcional de PlantUML en modo SANDBOX. Verificar que el diagrama no puede leer archivos ni URL y que no se admiten otros tipos de PlantUML ni Graphviz.
- 017 integra los resultados. Cada responsable mide rendimiento, accesibilidad y seguridad desde su primera entrega. La integración con 013 incluye SQL Server, PostgreSQL, MySQL, MariaDB y SQLite. Los ocho motores posteriores de PI-001 quedan fuera.

## Inventario preliminar de referencia

Escenarios propuestos, pendientes de contraste con la versión etiquetada.

| ID | Responsable | Capacidad | Comprobación |
|---|---|---|---|
| PAR-031 | HU-017 | Privacidad | Comprobar ausencia de telemetría y envío de documentos durante la edición local. |

## Diseño de interacción

Consultar [UX-017 y su cobertura en el prototipo](../../docs/ux/README.md) y el [ejemplo navegable](../../docs/ux/index.html).

## Estado del traspaso

La fuente vigente sigue siendo Historias.md junto con PI-001 y la constitución. La prioridad y los ejemplos quedan sujetos a revisión. PRO-001 y PRO-002 siguen pendientes.
