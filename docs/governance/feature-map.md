# Mapa de la primera versión

Aprobado el 18-12-2026. Fuente de alcance y exclusiones [PI-001](../../.specify/memory/product-intent.md). Los números identifican funcionalidades, no un calendario. El grafo expresa dependencias iniciales de construcción. El cierre exige además los cruces indicados abajo.

| ID | Funcionalidad | Depende de | Resultado que se comprobará | Objetivos | Evidencia |
|---|---|---|---|---|---|
| 001 | Infraestructura, Wails y sistema de diseño | — | Arrancar una ventana con un enlace Go y comprobar teclado y temas sin activos corporativos. | OBJ-013 OBJ-014 | OUT-015 OUT-016 |
| 002 | Persistencia, proyectos e historial | 001 | Abrir carpeta y .diagramas, guardar, detectar conflicto externo y restaurar una versión sin depender de la base original. | OBJ-008 OBJ-011 | OUT-009 OUT-012 |
| 003 | Núcleo y motores de renderizado | 001 | Producir una escena de prueba sin sesión gráfica y respetar cancelación. | OBJ-004 OBJ-014 | OUT-004 OUT-016 |
| 004 | Editor de código y previsualización | 002 003 | Editar, presentar diagnósticos y descartar una respuesta obsoleta sin perder texto. | OBJ-001 OBJ-013 | OUT-001 OUT-015 |
| 005 | Lienzo y distribución inteligente | 003 | Reordenar la selección conservando coordenadas externas, zoom y acceso por teclado. | OBJ-004 OBJ-007 | OUT-004 OUT-008 |
| 006 | DBML y entidad-relación | 003 | Interpretar claves y relaciones y conservar la fuente al reabrir. | OBJ-003 | OUT-003 |
| 007 | Secuencias de Diagrams, Mermaid y PlantUML | 003 | Importar, editar, exportar y reabrir en cada sintaxis. Convertir en ambos sentidos por pareja y comprobar participantes, orden de mensajes y advertencias de pérdida. | OBJ-003 OBJ-011 | OUT-003 OUT-012 |
| 008 | BPMN | 003 | Comprobar procesos, eventos, conexiones y reapertura de la fuente. | OBJ-003 | OUT-003 |
| 009 | Mermaid | 003 | Renderizar localmente las familias inventariadas y señalar sintaxis incompatible. | OBJ-003 OBJ-011 | OUT-003 OUT-012 |
| 010 | Edición bidireccional | 004 005 006 007 008 009 | Verificar cambios selectivos, diferencias, cancelación y deshacer en los cuatro adaptadores. | OBJ-002 | OUT-002 |
| 011 | Importación, exportación e interoperabilidad | 002 003 006 007 008 009 | Contrastar PNG, SVG, PDF, JPEG, WebP, Markdown, HTML autónomo, fuentes, SQL y Draw.io con casos de referencia. | OBJ-006 | OUT-007 |
| 012 | CLI individual y por lotes | 011 | Convertir una carpeta sin pantalla, identificar fallos parciales y rechazar la versión inferior a la mínima conocida. | OBJ-005 OBJ-012 | OUT-005 OUT-006 OUT-014 |
| 013 | Conectores y credenciales | 001 | Conectar en lectura mediante controladores nativos u ODBC y funcionar sin guardar la contraseña. | OBJ-009 OBJ-011 | OUT-010 OUT-012 |
| 014 | Ingeniería inversa | 006 013 | Obtener tablas, campos, índices, claves y relaciones en los cinco motores con permisos de lectura. | OBJ-009 | OUT-010 |
| 015 | Comparación y migraciones | 014 | Contrastar dos esquemas, revisar las diferencias y producir SQL sin ejecutarlo. | OBJ-010 | OUT-011 |
| 016 | Actualizaciones, versiones y distribución | 001 | Verificar política firmada, instalación completa o solo CLI, rechazo de firma inválida y recuperación. | OBJ-012 OBJ-014 | OUT-013 OUT-014 OUT-016 |
| 017 | Rendimiento, accesibilidad y validación integral | 010 012 015 016 | Cerrar el inventario de paridad, ejecutar escenarios grandes, accesibilidad y paquetes reales en la matriz objetivo. | OBJ-001 OBJ-004 OBJ-013 OBJ-014 | OUT-001 OUT-004 OUT-015 OUT-016 |

## Contratos que cruzan entregas

- 001 define el inventario de paridad con una versión de referencia registrada y una fila por capacidad, evidencia, responsable y exclusión justificada. 017 lo coteja con las pruebas. No dar por completa la lista a partir del README.
- 002 posee la revisión del documento. 004, 005 y 010 la consumen. 005 puede probar la geometría con escenas fijas antes de integrar la persistencia de posiciones de 002.
- 003 publica el contrato de escena y diagnósticos. 006–009 lo implementan en paralelo. Las pruebas de extremo a extremo de 004 y 005 necesitan adaptadores reales. 011 puede preparar codificadores con escenas de prueba, pero se cierra con los lenguajes reales.
- 007 implementa DEC-021 y comparte el modelo de secuencia en Go con 009 para Mermaid. 010 verifica que cancelar una conversión con pérdida conserva la fuente. 011 comprueba las seis conversiones dirigidas. 012 prueba la ruta sin Java, sin red y sin pantalla. Si la conversión requiere confirmación, la CLI debe detenerla sin sobrescribir ni abrir diálogos.
- 007 y 017 prueban por separado el adaptador Go y el motor oficial local opcional de PlantUML en modo SANDBOX. Verificar que el diagrama no puede leer archivos ni URL y que no se admiten otros tipos de PlantUML ni Graphviz.
- 011 y 014 acuerdan la representación del esquema para SQL y DBML. 015 reutiliza esa representación. Importar texto SQL nunca abre una sesión de escritura.
- 016 entrega primero el lector de política mínima. 012 lo consume para cerrar su prueba de versión. Después, 016 empaqueta el binario de 012. Separar esas tareas evita un ciclo entre la CLI y el instalador. El cierre de 016 requiere los artefactos completos de escritorio y CLI.
- 017 integra los resultados. Cada responsable mide rendimiento, accesibilidad y seguridad desde su primera entrega. La integración con 013 incluye SQL Server, PostgreSQL, MySQL, MariaDB y SQLite. Los ocho motores posteriores de PI-001 quedan fuera.

## Orden documental

Preparar las 17 especificaciones y revisar coherencia. Aclarar y diseñar cada interfaz antes del plan. Preparar después todos los planes y contratos, revisarlos y finalmente preparar todas las tareas y analizar el conjunto. Una arista solo se acota cuando existen tareas productora y consumidora, versión del contrato y verificación. Mantener el bloqueo en caso contrario. Usar la [lista de revisión](architecture-check.md) y el [protocolo de coordinación](agent-orchestration.md).
