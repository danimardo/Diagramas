# Constitución de Diagramas

## Principios fundamentales

### I. Propósito e integridad

Diagramas es una herramienta pública de escritorio y línea de comandos para crear,
analizar y compartir diagramas técnicos. Cada entrega debe respetar los objetivos
OBJ-001 a OBJ-014, los resultados OUT-001 a OUT-016 y las exclusiones NOBJ-001 a
NOBJ-011 de la [intención aprobada PI-001 v1.2.0](product-intent.md).

El orden de prioridad es integridad de los datos, seguridad, usabilidad, rendimiento,
funcionalidad y estética. Ante un conflicto, el plan debe explicar qué garantía protege
y cómo se verificará.

El sistema debe preservar el original ante errores y conflictos de guardado. Se prohíbe
perder información sin advertencia. Una regeneración destructiva o una conversión con
pérdidas exige mostrar las diferencias y obtener confirmación antes de aplicar el cambio.
Si la CLI necesita esa confirmación, debe detener la operación afectada sin sobrescribir
el original y devolver un error identificable.

Para OUT-003 rige el alcance ampliado por DEC-021. Las secuencias de Diagrams, Mermaid
y PlantUML deben poder importarse, editarse, exportarse, reabrirse y convertirse entre
sí sin exigir Java. Deben conservarse los participantes y el orden de los mensajes
compatibles. NOBJ-010 excluye Graphviz y los demás tipos de diagramas de PlantUML.

### II. Restricciones vinculantes

Cada fila de la tabla es obligatoria. En esta constitución, «debe» equivale a MUST y
«se prohíbe» a MUST NOT. «Se recomienda» equivale a SHOULD y exige justificar cualquier
excepción. «Puede» equivale a MAY.

| ID | Restricción obligatoria |
|---|---|
| CON-001 | Wails v3 como framework de escritorio. |
| CON-002 | Go ≥ 1.26 para la capa nativa. |
| CON-003 | Svelte 5 con runes y TypeScript. |
| CON-004 | Vite y Tailwind CSS v4. |
| CON-005 | Construcción mediante `wails3` y Taskfile. |
| CON-006 | Sin SvelteKit, SSR ni Server Actions para la interfaz empaquetada. |
| CON-007 | Arquitectura y código portables a Windows, macOS y Linux. La primera versión se distribuye y verifica en Windows x64; macOS Apple Silicon y Linux x64 se incorporan en una versión posterior. |
| CON-008 | Funcionamiento local sin conexión para las operaciones que utilizan recursos locales. |
| CON-009 | CLI funcional sin entorno gráfico. |
| CON-010 | Ausencia de cuentas propias y telemetría. |
| CON-011 | Acceso de solo lectura a las bases de datos conectadas. |
| CON-012 | Prohibición de ejecutar migraciones. |
| CON-013 | Actualizaciones firmadas criptográficamente mediante Ed25519. |
| CON-014 | Gestión de versiones con aprobación humana explícita. |
| CON-015 | Licencia Apache-2.0 para el código propio y cumplimiento de las licencias de terceros. |
| CON-016 | Identidad independiente de BeCall. |
| CON-017 | Desarrollo incremental mediante Spec Kit. |

CON-011 y CON-012 protegen las bases de datos conectadas para su análisis. Diagramas puede
generar scripts para revisión, pero se prohíbe ejecutarlos sobre esas conexiones. La
persistencia interna debe proteger los datos del usuario durante sus propias actualizaciones.

Las versiones concretas de las herramientas se mantienen en el
[inventario técnico](../../docs/versiones.md). Una versión aprobada debe cumplir las
restricciones y superar las pruebas de compatibilidad antes de declararse validada.

### III. Modularidad y contratos

El dominio Go debe funcionar sin Wails. Escritorio y CLI deben compartir las reglas de
procesamiento. Los adaptadores deben aislar interfaz, comandos, almacenamiento, motores y
conexiones mediante contratos tipados y comprobables. Se prohíbe duplicar manualmente los
tipos generados para la comunicación con Wails.

Cada contrato debe identificar quién controla el estado, qué valida, qué devuelve y cómo
comunica errores. Las operaciones asíncronas deben definir cancelación, limpieza y tratamiento
de resultados obsoletos. El plan debe justificar cada capa, servicio o dependencia transversal
con un problema concreto y comprobar los límites de la [arquitectura](../../ARCHITECTURE.md).

Cada frontera de entrada —métodos expuestos, archivos, configuración, argumentos de otra
instancia, importaciones y red— se valida en Go, que decide. Zod se limita a los formularios
para ofrecer mensajes inmediatos. Cada frontera declara su política de campos desconocidos y
sus topes de tamaño, número de elementos y rango; superarlos devuelve un error identificable
sin alterar el original. Los instantes se guardan en UTC, las horas programadas con zona IANA
y las fechas de calendario sin zona. La CLI no hereda variables de entorno ni preferencias
personales salvo petición explícita.

### IV. Seguridad y privacidad

Los servicios nativos deben exponer solo los métodos necesarios y validar en Go las entradas,
permisos, rutas y recursos externos. El contenido de un diagrama no puede adquirir acceso al
puente nativo ni iniciar conexiones no autorizadas. El motor local opcional de PlantUML debe
ejecutarse en modo SANDBOX, sin acceso del diagrama a archivos locales ni a URL.

Se prohíbe guardar secretos en proyectos, exportaciones, registros, código del frontend o
bases de datos internas. Solo se pueden conservar credenciales con consentimiento en el
almacén seguro del sistema. Si falla, la conexión interactiva debe permitir usarlas sin
persistencia. Los diagnósticos deben excluir datos sensibles.

El actualizador debe verificar la firma antes de instalar, descartar paquetes inválidos
y proteger el trabajo activo. Ambos clientes deben conservar la mayor versión mínima
firmada conocida incluso sin red. Una versión inferior pone el escritorio en modo
restringido: permite terminar o cancelar el trabajo en curso, abrir proyectos en solo
lectura, exportar una copia, generar el diagnóstico, actualizar o salir, y bloquea las
demás acciones. La versión mínima nunca se reduce. La CLI debe devolver un error específico sin abrir diálogos ni descargar
o instalar actualizaciones automáticamente.

Los registros solo admiten eventos de un catálogo con código estable, un nivel por código y
campos permitidos —identificadores, códigos y recuentos—, nunca mensajes libres ni contenido
de diagramas, SQL, credenciales o rutas personales. Se registran solo en local, con rotación y
retención acotadas; escribir un registro nunca condiciona el éxito de una operación. El paquete
de diagnóstico se genera a petición, con vista previa, y nunca se envía automáticamente.

### V. Calidad y evidencia

Cada entrega debe vincular requisitos, contratos y pruebas reproducibles sobre la revisión
integrada. En el núcleo Go y los contratos de servicios y bindings, la prueba se escribe primero
y se comprueba que falla por el motivo esperado antes de implementar. Debe cubrir los casos de éxito, fallo y recuperación aplicables. Se debe comprobar
la compatibilidad en cada destino real antes de declarar soporte. Una prueba de navegador
por sí sola no acredita el funcionamiento de la ventana nativa ni de la CLI sin pantalla.

Cada dependencia debe justificar su necesidad, mantenimiento, licencia y seguridad.
Se prohíbe publicar artefactos afectados por vulnerabilidades altas o críticas sin resolver.
Un control obligatorio ausente, fallido, interrumpido u obsoleto impide cerrar el alcance
afectado. Aplicar la [estrategia de pruebas](../../TESTING.md) y los
[controles de calidad](../../docs/governance/quality-gates.md).

### VI. Experiencia de uso y diseño

La interfaz se diseña desde las tareas de las personas de PI-001 y el alcance aprobado. Debe ser
operable por teclado, con foco visible, nombres accesibles y contraste WCAG 2.2 AA —4,5:1 en
texto y 3:1 en controles, foco y elementos gráficos—, también en diagramas y exportaciones.
Cada operación muestra su estado, permite cancelar o recuperar cuando corresponde y protege el
trabajo sin guardar.

La interfaz usa solo tokens y componentes del sistema de diseño canónico del proyecto, sin
colores ni medidas literales; extenderlo exige justificación y revisión. La aplicación ofrece
Sistema, Claro y Oscuro, con Sistema como valor inicial, y respeta la reducción de transparencia
y de movimiento con una alternativa sin pérdida de función. El vidrio se usa como material de
superficie, nunca detrás de contenido que deba leerse con precisión.

La arquitectura visual aprobada en `docs/ui/` es vinculante y cambiarla exige revisión. Se
prohíben los patrones manipuladores. Los criterios de experiencia se expresan como
comportamiento observable y se verifican con evidencia propia de su destino.

## Preparación y entrega

1. Partir de [Historias](../../Historias.md) y del [mapa de funcionalidades](../../docs/governance/feature-map.md).
   Identificar la fuente vigente y conservar los identificadores durante cada traspaso.
2. Preparar todas las especificaciones del alcance inicial y revisar su coherencia.
   Aclarar las dudas de comportamiento y completar el diseño de interfaz aplicable.
3. Preparar después todos los planes y contratos. Revisar cada plan con la
   [lista de arquitectura](../../docs/governance/architecture-check.md) y comprobar el conjunto.
4. Desglosar todas las tareas, identificar dependencias y recursos compartidos y revisar
   la cobertura global. Se prohíbe crear el ejecutable durante la preparación documental.
5. Obtener aprobación humana explícita del plan y del alcance antes de implementar.
   Registrar la autorización y comprobar el entorno en el arranque acompañado.

Una vez aceptado el traspaso, la especificación gobierna el comportamiento y el plan y
sus contratos gobiernan el diseño. Mantener una fuente vigente por decisión. Todo cambio
de comportamiento debe propagarse desde la especificación hasta las pruebas.

## Responsabilidades y revisión

El coordinador debe comprobar el alcance, el aislamiento de cada escritor y la integración
antes de marcar una tarea terminada. Los cambios críticos de seguridad, contratos,
concurrencia o migraciones requieren revisión adicional de solo lectura.

Se prohíbe a los agentes ampliar el alcance, modificar el gobierno o los permisos, aceptar
riesgos de seguridad, publicar o realizar otras acciones reservadas sin autorización
humana explícita. Aplicar las [instrucciones de trabajo](../../AGENTS.md) y el
[protocolo de coordinación](../../docs/governance/agent-orchestration.md).

Ante una contradicción, detener solo el trabajo afectado, mostrar las fuentes y explicar
el impacto. Se prohíbe cambiar la intención para justificar una implementación existente.

## Gobierno

La constitución prevalece sobre las prácticas operativas del proyecto. Cada plan debe
evaluar su cumplimiento antes de diseñar y tras concretar los contratos. El coordinador
debe repetir la revisión antes de implementar y al cerrar el alcance, con evidencia de
cobertura y discrepancias pendientes.

Toda enmienda requiere documentar el motivo, las alternativas, el impacto, la transición
y la aprobación humana expresa. Revisar la intención, especificaciones, planes, contratos,
tareas y pruebas afectados. Una excepción puntual no modifica la constitución. Se prohíbe
convertir preferencias, supuestos, proveedores, calendarios o detalles temporales del
arnés en obligaciones permanentes sin una enmienda aprobada.

La versión constitucional es independiente de las versiones del producto y de PI-001.
Aplicar versionado semántico según el efecto del cambio.

- **MAJOR** al eliminar o redefinir de forma incompatible una obligación o principio.
- **MINOR** al incorporar un principio o sección o ampliar sustancialmente sus garantías.
- **PATCH** al aclarar o corregir el texto sin cambiar su significado.

Conservar la fecha de ratificación inicial y actualizar la fecha de enmienda al modificar
el texto normativo. Registrar la decisión y revisar los documentos dependientes.

**Version**: 2.1.0 | **Ratified**: 2026-12-18 | **Last Amended**: 2026-12-19
