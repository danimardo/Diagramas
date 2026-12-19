# Revisión transversal de especificaciones · 19 de diciembre de 2026

[Mapa aprobado](../docs/governance/feature-map.md) · [Intención](../.specify/memory/product-intent.md) · [Historias](../Historias.md) · [Constitución](../.specify/memory/constitution.md)

## Decisiones de esta ronda

ACL-061 recoge la opción C elegida por el usuario. ACL-062 a ACL-075 aplican su delegación expresa para las recomendaciones siguientes. Las reglas y escenarios se encuentran en cada especificación. La delegación se limita a las aclaraciones del producto.

| Decisión | HU | Materia | Motivo |
|---|---|---|---|
| ACL-061 | [014](014-ingenieria-inversa/spec.md) | Zona horaria por conexión | El usuario puede comprobar desde su equipo cuándo se consultará el servidor. |
| ACL-062 | [014](014-ingenieria-inversa/spec.md) | Horas repetidas o inexistentes | Evita consultas duplicadas y respeta las ventanas autorizadas. |
| ACL-063 | [013](013-conectores/spec.md) | Fallo de una lectura compartida | Evita multiplicar la carga del servidor por el número de proyectos. |
| ACL-064 | [014](014-ingenieria-inversa/spec.md) | Diferencias con cobertura parcial | Una consulta parcial no demuestra que falten objetos. |
| ACL-065 | [014](014-ingenieria-inversa/spec.md) | Reglas de aviso coincidentes | Hace reproducible el desempate sin ocultar reglas equivalentes. |
| ACL-066 | [015](015-migraciones/spec.md) | Coste de recálculo sin mediciones previas | Conserva el control del usuario en el primer uso y en proyectos complejos. |
| ACL-067 | [015](015-migraciones/spec.md) | Migración sin operaciones independientes | Evita interpretar un archivo vacío como una migración válida. |
| ACL-068 | [015](015-migraciones/spec.md) | Correspondencias locales en conflicto | Reutiliza la resolución selectiva de RF-060 y evita publicaciones accidentales. |
| ACL-069 | [011](011-intercambio/spec.md) | Aviso previo de vigencia de revocaciones | Da tiempo para actualizar permisos sin avisar inmediatamente al activar el plazo más corto. |
| ACL-070 | [011](011-intercambio/spec.md) | Bloqueo manual durante la edición | Evita que una edición pendiente se convierta en una autorización implícita. |
| ACL-071 | [012](012-cli/spec.md) | Resultados parciales en automatizaciones | Permite a un proceso automatizado identificar resultados incompletos. |
| ACL-072 | [012](012-cli/spec.md) | Entradas que necesitan una decisión humana | Mantiene el funcionamiento desatendido y conserva el contenido anterior. |
| ACL-073 | [016](016-distribucion/spec.md) | Nueva versión mínima durante una operación | Compatibiliza la protección del trabajo con la política de versiones. |
| ACL-074 | [002](002-proyectos/spec.md) | Apertura simultánea y conflictos externos | Evita decisiones incompatibles sobre una única fuente compartida. |
| ACL-075 | [010](010-edicion-bidireccional/spec.md) | Edición de una vista previa obsoleta | Evita aplicar una edición visual a una revisión diferente. |

## Cobertura de los borradores

| HU | Funcionalidad | Aclaraciones propias | Criterios identificados |
|---|---|---|---|
| [001](001-infraestructura/spec.md) | Infraestructura, Wails y sistema de diseño | 0 | 3 |
| [002](002-proyectos/spec.md) | Persistencia, proyectos e historial | 2 | 39 |
| [003](003-renderizado/spec.md) | Núcleo y motores de renderizado | 0 | 1 |
| [004](004-editor/spec.md) | Editor de código y previsualización | 0 | 4 |
| [005](005-lienzo/spec.md) | Lienzo y distribución inteligente | 0 | 10 |
| [006](006-dbml/spec.md) | DBML y entidad-relación | 3 | 7 |
| [007](007-secuencias/spec.md) | Secuencias de Diagrams, Mermaid y PlantUML | 0 | 1 |
| [008](008-bpmn/spec.md) | BPMN | 0 | 1 |
| [009](009-mermaid/spec.md) | Mermaid | 0 | 1 |
| [010](010-edicion-bidireccional/spec.md) | Edición bidireccional | 1 | 8 |
| [011](011-intercambio/spec.md) | Importación, exportación e interoperabilidad | 10 | 34 |
| [012](012-cli/spec.md) | CLI individual y por lotes | 2 | 23 |
| [013](013-conectores/spec.md) | Conectores y credenciales | 11 | 26 |
| [014](014-ingenieria-inversa/spec.md) | Ingeniería inversa | 18 | 40 |
| [015](015-migraciones/spec.md) | Comparación y migraciones | 27 | 50 |
| [016](016-distribucion/spec.md) | Actualizaciones, versiones y distribución | 1 | 15 |
| [017](017-validacion/spec.md) | Rendimiento, accesibilidad y validación integral | 0 | 10 |

## Resultado y límites

Se cotejaron las 17 especificaciones, los 90 encabezados DEC y las 31 filas PAR con sus destinos. Las 75 aclaraciones tienen un encabezado principal único. Se comprobaron los identificadores de requisitos y criterios, y las rutas relativas de los documentos. Las cantidades de criterios incluyen escenarios compartidos. La revisión semántica la realizó el mismo agente.

La próxima revisión de interfaz debe recorrer el cambio de zona horaria, la comprobación compartida sin permisos, el modo manual por sobrecarga, los avisos de autorización y las diferencias entre la selección y el SQL generable. Para CLI se revisará la salida en texto y JSON. HU-003 requiere comprobación de integración con sus consumidores.

Siguen vigentes los [riesgos y pilotos](../docs/governance/risks.md). La paridad completa requiere cotejo en 001 y 017. La existencia de los criterios no acredita su ejecución. El traspaso de autoridad de Historias.md sigue pendiente de aceptación. Las propuestas técnicas de datos y contratos se revisarán en los planes.
