# Corpus de BPMN (008 T002)

Fuentes pequeñas escritas para este repositorio, sin datos reales. Las pruebas de `internal/xmlsafe` e `internal/languages/bpmn` las leen; los casos de escala (más de 16 MiB o 25.000 elementos) se generan en las propias pruebas.

| Archivo | Prueba |
|---|---|
| `pedido.bpmn` | Colaboración, dos carriles, eventos de inicio y fin, compuerta exclusiva con dos ramas. También lo usa el piloto de 003. |
| `di.bpmn` | Geometría de BPMN DI: formas y puntos de paso. |
| `extensiones.bpmn` | Comentario, atributos y elementos de extensión, documentación y un elemento BPMN no admitido que se conserva. |
| `ejecutable.bpmn` | Contenido ejecutable (RF-113): `scriptTask` con guion, guion de oyente en una extensión, condición en un lenguaje de guion, importación remota y URL `javascript:`. Ninguno debe ejecutarse ni cargarse. |
| `colaboracion.bpmn` | Dos participantes, flujos de mensaje, carril anidado, subprocesos anidados, evento de borde, compuertas paralelas y evento intermedio (T016). |
| `rama-sin-destino.bpmn` | Rama de una compuerta sin `targetRef` (UI-TEST-046). |
| `latin1.bpmn` | Bytes en ISO-8859-1 con su declaración (T016). |
| `texto/pedido.bpmn` | Sintaxis textual de Diagrams v0.0.4 (PAR-007): carriles, eventos, compuertas y ramas con etiqueta. |
| `texto/rama-sin-destino.bpmn` | Sintaxis textual con una rama sin destino. |
| `hostil/dtd.bpmn` | Declaración `DOCTYPE` (`BPMN-DTD-RECHAZADA`). |
| `hostil/entidad-externa.bpmn` | Entidad externa `SYSTEM` (XXE). |
| `hostil/mil-risas.bpmn` | Entidades anidadas («mil millones de risas»). |
| `hostil/entidad-suelta.bpmn` | Declaración `ENTITY` fuera de un `DOCTYPE`. |
| `hostil/profundidad.bpmn` | 65 niveles de anidamiento, uno más que el tope (`BPMN-TOPE-SUPERADO`). |
| `hostil/codificacion-no-admitida.bpmn` | Declaración `Shift_JIS`, que no se admite (T016). |
