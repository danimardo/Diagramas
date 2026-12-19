# Investigación · 017 Rendimiento, accesibilidad y validación integral

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), [TESTING](../../TESTING.md), [puertas de calidad](../../docs/governance/quality-gates.md) y los planes de [001](../001-infraestructura/plan.md), [003](../003-renderizado/plan.md), [005](../005-lienzo/plan.md), [006](../006-dbml/plan.md) y [015](../015-migraciones/plan.md).

## R-001 · Escenarios de rendimiento (RNF-071, M-1)

- **Decisión.** Un generador determinista con semilla fija produce los modelos de referencia, para que cada ejecución mida lo mismo. Escenario DBML de la especificación: 1.000 tablas, 10.000 columnas y 3.000 relaciones.
- **Pendiente del promotor (D-017-1) · escenarios equivalentes.**

| Lenguaje | Escenario propuesto |
|---|---|
| Secuencias | 100 participantes, 2.000 mensajes y 200 fragmentos |
| BPMN | 20 carriles, 1.000 elementos y 1.500 flujos |
| Mermaid | Diagrama de flujo con 1.000 nodos y 3.000 aristas |

## R-002 · Medición (CA-071)

- **Decisión.** Un arnés en `tests/rendimiento/` ejecuta 20 veces cada indicador y registra el hardware, la escena, la versión y los resultados sin redondear. Se evalúa el percentil 95, y para los FPS el percentil 5.

| Indicador | Objetivo | Fuente de la medida |
|---|---|---|
| Arranque en frío | ≤3 s | Eventos `ARR-INICIO` y ventana útil del catálogo de 001 |
| Apertura | ≤5 s | Operación de 002 aceptada → escena lista de 003 |
| Respuesta del editor | ≤100 ms | Pulsación → revisión aplicada (004) |
| Navegación y zoom | ≥45 FPS | Contador de fotogramas del lienzo en una compilación de medida |
| Búsqueda local | ≤1 s | Operación de búsqueda de 004 |
| Exportación SVG | ≤5 s | Operación de 011 |
| Memoria de edición | ≤1 GB | Memoria del proceso leída por el adaptador de Windows |

- **Fuera de la versión distribuida.** La compilación de medida solo añade contadores; el paquete normal no los incluye.
- **Pendiente del promotor (D-017-3) · equipo de referencia.** Equipo de 4 núcleos, 16 GB de RAM y SSD con Windows 11 x64. Medir en él es una reserva humana.

## R-003 · Modo de rendimiento (RNF-072)

- **Decisión.** La regla de activación es una función pura en Go, `internal/performance`. El frontend solo envía las muestras de FPS y muestra el indicador (UI-REG-010).
  - **Activación por tamaño.** Se activa si el documento supera cualquiera de los tamaños de RNF-071.
- **Pendiente del promotor (D-017-2) · ventana de fluidez.**
  - **Activar:** cuando el percentil 5 de los FPS está por debajo de 45 durante una ventana de 3 s.
  - **Desactivar:** cuando el tamaño vuelve a estar por debajo de los límites y la navegación se mantiene en 50 FPS o más durante 10 s. La diferencia entre ambos umbrales evita que el modo oscile.
  - **Independencia:** el modo no depende de los umbrales de recálculo de RF-063p.
- **Efectos.** Paneles opacos, detalle por zoom de 006, carga progresiva con patrón y texto, y búsqueda completa y cancelable. El modo se anuncia una sola vez al lector de pantalla.

## R-004 · Accesibilidad (RNF-070, RF-134)

- **Ampliación de la lista de criterios.** La especificación deja que el plan complete la lista. **Pendiente del promotor (D-017-4):** añadir a la lista inicial:
  - 1.3.2 Secuencia significativa;
  - 1.4.4 Cambio de tamaño del texto (escalado de RNF-070);
  - 2.2.2 Poner en pausa, detener, ocultar;
  - 2.4.6 Encabezados y etiquetas;
  - 3.2.1 Al recibir el foco;
  - 3.2.2 Al recibir entradas;
  - 4.1.3 Mensajes de estado.
- **Comprobación.** Cada criterio tiene una comprobación automática, una manual o ambas, con su resultado (CA-134). Recorridos con Narrador y NVDA.
- **Pendiente del promotor (D-017-5) · herramienta automática.** axe-core integrado en Playwright, una dependencia nueva que solo se usaría en las pruebas. Su versión se fija en el arranque acompañado. La alternativa es hacer solo comprobaciones manuales, más lentas y fáciles de olvidar entre entregas.

## R-005 · Validación integral en el paquete instalado

- **Decisión.** Sobre el paquete instalado, sin consola de desarrollo, en Windows x64 (TST-005):
  - PAR-031: sin telemetría, con un monitor de red;
  - CA-077: sanitización de registros y diagnóstico;
  - CA-111 y CA-112: motor PlantUML con SANDBOX y tipos no admitidos;
  - escenarios de 013 con los cinco motores de prueba.

## R-006 · Cierre de la paridad (RF-133)

- **Decisión.** Al cerrar 017 se revisan las 31 filas de 001. Cada fila «Verificada» enlaza su ejecución y cada «Excluida» tiene aprobación. HALL-001 está resuelto. Una fila «Contrastada» sin ejecución impide declarar la paridad.
