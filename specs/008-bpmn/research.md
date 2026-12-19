# Investigación · 008 BPMN

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Analizador XML seguro

- **Decisión.** Go revisa el XML con `encoding/xml` en modo de tokens antes de pasarlo a bpmn-moddle 10.4.0 en el anfitrión JS:
  - **Rechazo.** Declaraciones `DOCTYPE` y `ENTITY`, de modo que nunca se resuelven entidades externas.
  - **Topes (VAL-003).** 16 MiB de fuente, 64 niveles de profundidad y 25.000 elementos.
  - **Desconocidos (VAL-002).** Los elementos de extensión se conservan, porque bpmn-moddle mantiene los atributos y elementos que no conoce.
  - **Piloto.** Comprueba que guardar sin cambios devuelve el mismo XML semántico y que los rangos están disponibles.

## R-002 · Sintaxis textual

- **Decisión.** La fuente textual de BPMN de Diagrams v0.0.4 (PAR-007) se trata como una sintaxis más, con su analizador y emisor en Go, si el inventario de HALL-001 confirma que existe. Si no existe, PAR-007 se propone como exclusión en el inventario de 001.

## R-003 · Contenido ejecutable (RF-113)

- **Decisión.** `scriptTask`, `conditionExpression` con lenguaje de script, `import`, manejadores y URL `javascript:` se conservan como texto. Cada uno recibe el diagnóstico informativo `BPMN-NO-SE-EJECUTA` y el inspector muestra «No se ejecuta» (ui-spec). Ni el anfitrión JS ni el frontend cargan recursos remotos.

## R-004 · Geometría

- **Decisión.** Si el XML trae BPMN DI, se usan sus coordenadas. Si no, se distribuye con elkjs por capas mediante el `Distribuidor` de 005, con los carriles como contenedores.

## R-005 · Matriz de edición (RF-116)

- **Propuesta. Pendiente del promotor (D-008-1).**

| Operación | Estado |
|---|---|
| Mover, redimensionar y estilos | Admitida en el complemento; con BPMN DI, la geometría se escribe en el DI, que es parte de la fuente, tras confirmar |
| Cambiar el nombre de un elemento | Admitida, con edición mínima del atributo `name` |
| Crear tarea, evento, compuerta o flujo | Admitida, con inserción en el proceso o carril elegido |
| Borrar | Admitida con diferencias |
| Editar scripts o expresiones | No admitida; motivo: «Contenido ejecutable: edítalo en el código» |
