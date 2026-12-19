# Investigación · 005 Lienzo y distribución inteligente

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-010 y UI-DEC-011), planes aprobados de [002](../002-proyectos/plan.md) y [003](../003-renderizado/plan.md), y [versiones](../../docs/versiones.md).

## R-001 · Dónde se calcula la distribución

- **Problema.** @dagrejs/dagre 3.1.1 y elkjs 0.12.2 están aprobados y son JavaScript. La CLI necesita las mismas posiciones sin ventana (RF-103).
- **Decisión propuesta. Pendiente del promotor (D-005-1).** Ejecutar dagre y elkjs en el anfitrión JavaScript de 003 (D-003-2), invocado desde `internal/layout` en Go. El escritorio y la CLI obtienen la misma geometría y el frontend solo dibuja.
- **Alternativa.** Calcular en el frontend: más simple, pero la CLI no tendría la distribución y se rompería la equivalencia.

## R-002 · Modos de distribución (RF-107)

- **Automática.** elkjs por capas, o dagre en diagramas pequeños, sin posiciones previas.
- **Inteligente.** elkjs en modo interactivo con las posiciones previas como restricción y los elementos fijados como fijos. Después, un paso propio en Go reduce el desplazamiento medio cuando no aumenta los cruces. CA-107 se mide comparando el desplazamiento medio con el de la automática sobre la misma escena.
- **Selección.** Se distribuyen solo los elementos seleccionados y las coordenadas de los demás no cambian.
- **Reorganización completa.** Crea antes una versión (RF-010) y se aplica como un único grupo de deshacer (UI-DEC-011).

## R-003 · Motor de dibujo

- **Decisión propuesta. Pendiente del promotor (D-005-2).** @xyflow/svelte 2.1.0 para los diagramas de nodos y relaciones (DBML, BPMN y familias de grafo) y konva 10.14.0 para las escenas propias (secuencias). Antes de fijarlo, un piloto mide los dos motores con 1.000 tablas y 3.000 relaciones: el objetivo es 45 FPS o más en navegación y zoom, con niveles de detalle (RF-054). Si @xyflow no llega, konva dibuja también los grafos.

## R-004 · Resolución de estilos (RF-043, RF-044)

- **Decisión.** Función pura en Go (`internal/styles`) que resuelve cada propiedad con este orden:
  1. ajuste manual de la vista;
  2. ajuste manual del modelo;
  3. regla condicional, en su orden;
  4. estilo reutilizable;
  5. valor del tipo;
  6. tema.

  Devuelve el valor y su origen, que el inspector muestra (UI-DEC-010). Los colores se eligen entre los tokens de categoría o se validan contra 3:1 sobre el lienzo de ambos temas. Los estilos nunca se escriben en la fuente: van al complemento de 002 o al proyecto.

## R-005 · Cambios visuales y deshacer

- **Decisión.** Las posiciones, tamaños, fijados y estilos son cambios del complemento visual. Viajan por `ComplementoService.AplicarCambiosVisuales` con su propia revisión visual y se registran en el mismo historial de 002, con `origen = lienzo`. Así un deshacer revierte código y lienzo en orden cronológico (RF-011).

## R-006 · Paneles y ventanas (RF-017)

- **Decisión.** Gestor de distribución en el frontend con árbol de divisiones. Las pestañas se mueven entre ventanas con las varias ventanas de Wails v3, y la distribución se guarda en la sesión de 002. Todas las acciones tienen orden en el menú Ver y en la paleta, sin arrastrar (UI-DEC-003 y ui-spec).

## R-007 · Vista estructurada (RF-105)

- **Decisión.** Árbol accesible generado desde la escena vigente (elementos y relaciones con extremos y cardinalidad), con la selección sincronizada con el lienzo y el código por identificador de elemento y rango.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-005-1 | ¿Distribución en Go con el anfitrión JS de 003? | Sí, por la equivalencia con la CLI |
| D-005-2 | Motor de dibujo | @xyflow para grafos y konva para secuencias, confirmado por el piloto de 45 FPS |
