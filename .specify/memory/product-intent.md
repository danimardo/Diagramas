# Intención de producto — Diagramas

## 1. Metadatos

| Campo | Valor |
|---|---|
| Producto | Diagramas |
| Identificador | PI-001 |
| Versión de intención | 1.2.0 |
| Fecha | 19-12-2026 |
| Estado | Approved |
| Licencia | Apache-2.0 |
| Distribución | Pública y gratuita |
| Plataformas | Windows x64 en la primera versión; macOS Apple Silicon y Linux x64 después |
| Metodología | I-SDD mediante GitHub Spec Kit |
| Fuente inicial | [Historias.md](../../Historias.md) |
| Referencia funcional | [dquinteros/diagrams](https://github.com/dquinteros/diagrams) |

## 2. Problema

Los profesionales del desarrollo de software, arquitectura de sistemas y gestión de datos necesitan crear, comprender, mantener, documentar y compartir diagramas técnicos.

El producto debe resolver de forma integrada la edición visual y textual, la documentación automatizada, la representación de estructuras complejas y el análisis de esquemas de bases de datos.

## 3. Motivación

Desarrollar una herramienta profesional, abierta, extensible y multiplataforma que permita trabajar localmente con información técnica y automatizar la generación de documentación sin depender de servicios externos.

## 4. Contexto de uso

La aplicación atenderá dos escenarios principales.

- **Interactivo.** Creación, edición, análisis y documentación desde una aplicación de escritorio.
- **Automatizado.** Generación y conversión de diagramas desde terminales, scripts, servidores, contenedores y procesos CI/CD.

Los usuarios deberán poder consultar simultáneamente el código fuente, su representación visual y la información necesaria para interpretar y modificar el diagrama.

Se contempla tanto el uso ocasional como el trabajo profesional intensivo y recurrente.

## 5. Usuarios

| ID | Perfil | Necesidad principal |
|---|---|---|
| USR-001 | Arquitectos de software | Diseñar y documentar sistemas. |
| USR-002 | Programadores | Crear y mantener documentación técnica. |
| USR-003 | Profesionales de BI | Comprender modelos de información y dependencias. |
| USR-004 | Administradores de bases de datos | Analizar, comparar y documentar esquemas. |
| USR-005 | Procesos automatizados | Generar diagramas sin intervención humana. |

## 6. Objetivos

| ID | Objetivo |
|---|---|
| OBJ-001 | Alcanzar la paridad funcional con Diagrams, respetando las exclusiones acordadas. |
| OBJ-002 | Proporcionar edición textual y gráfica bidireccional. |
| OBJ-003 | Admitir DBML/ER, secuencia, BPMN y Mermaid. Para secuencias, admitir la sintaxis original de Diagrams, Mermaid y PlantUML, con conversión entre las tres. |
| OBJ-004 | Gestionar diagramas empresariales de gran escala. |
| OBJ-005 | Automatizar la generación y conversión mediante CLI. |
| OBJ-006 | Facilitar la interoperabilidad con herramientas externas. |
| OBJ-007 | Proporcionar distribución inteligente y organización manual del lienzo. |
| OBJ-008 | Permitir proyectos con múltiples diagramas. |
| OBJ-009 | Realizar ingeniería inversa de bases de datos. |
| OBJ-010 | Comparar esquemas y generar scripts de migración. |
| OBJ-011 | Garantizar el funcionamiento local y la privacidad. |
| OBJ-012 | Gestionar actualizaciones seguras y verificables. |
| OBJ-013 | Ofrecer una experiencia profesional, accesible y coherente. |
| OBJ-014 | Mantener una arquitectura extensible y multiplataforma. |

## 7. Alcance

### 7.1. Primera versión

**Editor**

- Edición textual con previsualización en tiempo real.
- Edición gráfica bidireccional.
- Sincronización entre código y representación visual.
- Preservación del contenido original, comentarios y formato cuando el lenguaje lo permita.
- Distribución automática, manual e inteligente.
- Alineación, cuadrícula magnética y minimización de cruces.
- Reorganización parcial y completa.
- Persistencia de posiciones y estilos.

**Diagramas de secuencia**

- Importar, editar, convertir, exportar y reabrir secuencias en las tres sintaxis mediante un modelo semántico común en Go.
- Mostrar las diferencias y pedir confirmación antes de una conversión con pérdida. Al cancelar, conservar la fuente intacta.
- Permitir el uso local sin Java mediante el adaptador Go. Ofrecer como complemento el motor oficial de PlantUML instalado por el usuario, en modo SANDBOX, sin acceso del diagrama a archivos locales ni a URL.

**Documentos y proyectos**

- Archivos fuente estándar.
- Formato propio de proyecto.
- Agrupación de múltiples diagramas.
- Conservación de metadatos y configuración visual.

**Interoperabilidad**

- PNG, SVG, PDF, JPEG y WebP.
- Markdown y HTML autónomo.
- Importación y exportación SQL.
- Intercambio con Draw.io.
- Formatos fuente de los lenguajes admitidos.

**Automatización**

- CLI independiente de una sesión gráfica.
- Conversión individual y por lotes.
- Procesamiento de carpetas.
- Integración con scripts y CI/CD.
- Códigos de salida y errores procesables automáticamente.

**Bases de datos**

- Conexiones de solo lectura.
- Ingeniería inversa de esquemas.
- Representación de tablas, campos, índices, claves y relaciones.
- Comparación de esquemas.
- Generación de scripts SQL de migración.

**Motores iniciales**

1. SQL Server.
2. PostgreSQL.
3. MySQL.
4. MariaDB.
5. SQLite.

### 7.2. Evolución posterior

Se contempla incorporar progresivamente Oracle, IBM Db2, Firebird, Snowflake, Google BigQuery, Amazon Redshift, ClickHouse y Databricks.

La arquitectura deberá facilitar su incorporación mediante conectores independientes.

Tras construir, aprobar y poner en funcionamiento la primera versión en Windows x64, se incorporarán macOS Apple Silicon y Linux x64 como escritorio y CLI. macOS con procesador Intel no está planificado.

## 8. No objetivos

| ID | Exclusión del alcance inicial |
|---|---|
| NOBJ-001 | Edición colaborativa en tiempo real. |
| NOBJ-002 | Almacenamiento y sincronización en la nube. |
| NOBJ-003 | Cuentas de usuario y autenticación propia. |
| NOBJ-004 | Integración directa con modelos de IA. |
| NOBJ-005 | Aplicaciones móviles. |
| NOBJ-006 | Versión web independiente. |
| NOBJ-007 | Ejecución de migraciones sobre bases de datos. |
| NOBJ-008 | Modificación de datos de las tablas. |
| NOBJ-009 | Compatibilidad con Visio y PowerPoint. |
| NOBJ-010 | Soporte para Graphviz y para los tipos de diagramas de PlantUML distintos de secuencia. |
| NOBJ-011 | Identidad, logotipos o vinculación corporativa con BeCall. |

## 9. Orden de prioridades

Ante conflictos entre objetivos prevalecerá el siguiente orden.

1. Integridad de los datos.
2. Seguridad.
3. Usabilidad.
4. Rendimiento.
5. Funcionalidad.
6. Estética.

Ninguna mejora visual o funcional justificará la pérdida silenciosa de información.

## 10. Restricciones obligatorias

| ID | Restricción |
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

### 10.1. Actualizaciones

Se adoptará el patrón documentado en la biblioteca de arquitectura Wails del responsable del proyecto.

- `app.Updater` y proveedor `endpoint`.
- Distribución mediante `files.mardomingo.com`.
- Canales estable y de pruebas.
- Comprobación al arrancar y cada 24 horas.
- Reintentos tras fallos de conexión.
- Comprobación manual.
- Política firmada de versión mínima.
- Descarga y verificación en segundo plano.
- Confirmación de instalación predeterminada.
- Instalación automática configurable.
- Protección de operaciones activas.
- Recuperación ante fallos.
- Pantalla «Acerca de» y novedades disponibles sin conexión.
- Preparación automatizada de paquetes y publicación manual.

La CLI respetará la última versión mínima firmada conocida. Cuando resulte incompatible, devolverá un código de error específico. Nunca descargará ni instalará actualizaciones automáticamente ni solicitará interacción gráfica.

El agente no incrementará versiones por iniciativa propia.

## 11. Preferencias negociables

| ID | Preferencia |
|---|---|
| PREF-001 | Reutilizar y adaptar el sistema de diseño existente del autor. |
| PREF-002 | Mantener una experiencia coherente entre plataformas. |
| PREF-003 | Compartir la lógica de procesamiento entre escritorio y CLI. |
| PREF-004 | Utilizar motores de diagramación y conectores intercambiables. |
| PREF-005 | Favorecer formatos abiertos, documentados y compatibles con Git. |
| PREF-006 | Priorizar dependencias mantenidas y compatibles con la distribución pública. |
| PREF-007 | Evitar dependencias externas innecesarias durante la ejecución. |

## 12. Supuestos pendientes de verificar

| ID | Supuesto |
|---|---|
| ASM-001 | Los componentes reutilizables del sistema de diseño funcionarán correctamente con Wails. |
| ASM-002 | Podrán redistribuirse los componentes seleccionados del sistema de diseño. |
| ASM-003 | Será viable compartir el procesamiento gráfico entre escritorio y CLI sin depender de una sesión gráfica. |
| ASM-004 | Los lenguajes admitidos permitirán una edición bidireccional suficientemente fiel. |
| ASM-005 | La representación de 1.000 elementos o más será viable con niveles adecuados de rendimiento. |
| ASM-006 | El actualizador de Wails se integrará correctamente con la infraestructura de distribución prevista. |
| ASM-007 | La instalación y actualización funcionarán con los permisos disponibles en cada plataforma. |
| ASM-008 | Los controladores y bibliotecas seleccionados serán compatibles con Apache-2.0 y sus condiciones de distribución. |
| ASM-009 | El intercambio con Draw.io permitirá conservar la información necesaria para los casos de uso acordados. |

## 13. Desempates delegados al agente

El agente podrá decidir, dentro del alcance aprobado, sobre los siguientes aspectos.

- Organización interna del código.
- Patrones de diseño y estructuras de datos.
- Selección de bibliotecas compatibles con las restricciones.
- Algoritmos de distribución y optimización.
- Estrategias de pruebas.
- Detalles de interacción y presentación visual.
- División técnica del trabajo en funcionalidades incrementales.

Requerirán aprobación humana las siguientes decisiones.

- Cambios de propósito o alcance.
- Modificaciones de restricciones obligatorias.
- Incorporación de servicios externos que reciban información del usuario.
- Cambios de licencia.
- Cambios de versión.
- Decisiones que impliquen pérdida de datos o reducción de garantías de seguridad.
- Modificaciones de documentos de gobierno sujetos a aprobación.

Se respetarán los grupos de reglas `ask` del arnés de desarrollo.

## 14. Criterios de éxito

| ID | Resultado observable | Objetivos |
|---|---|---|
| OUT-001 | El inventario funcional de referencia queda cubierto, salvo exclusiones aprobadas. | OBJ-001 |
| OUT-002 | El usuario puede modificar un diagrama mediante código o gráficamente y obtener una representación sincronizada. | OBJ-002 |
| OUT-003 | Se crean, guardan y recuperan diagramas de todos los lenguajes admitidos. Se puede importar, editar, exportar y reabrir una secuencia PlantUML sin Java. Las conversiones entre las tres sintaxis conservan los participantes y el orden de los mensajes compatibles y advierten de pérdidas antes de confirmar. | OBJ-003 |
| OUT-004 | Se puede navegar y trabajar con diagramas de al menos 1.000 elementos y miles de relaciones. | OBJ-004 |
| OUT-005 | Un servidor sin entorno gráfico puede generar archivos mediante CLI sin intervención humana. | OBJ-005 |
| OUT-006 | Un proceso automatizado puede convertir carpetas completas y detectar errores. | OBJ-005 |
| OUT-007 | Las exportaciones admitidas conservan el contenido y la legibilidad del diagrama. | OBJ-006 |
| OUT-008 | El usuario puede reorganizar una parte del lienzo conservando las posiciones ajenas a la selección. | OBJ-007 |
| OUT-009 | Un proyecto recupera sus diagramas, posiciones, estilos y metadatos sin pérdidas. | OBJ-008 |
| OUT-010 | Se generan diagramas desde los cinco motores iniciales sin modificar sus bases de datos. | OBJ-009 |
| OUT-011 | Se detectan diferencias entre esquemas y se generan scripts de migración sin ejecutarlos. | OBJ-010 |
| OUT-012 | Las operaciones locales funcionan sin conexión y sin transmitir contenido a terceros. | OBJ-011 |
| OUT-013 | Las actualizaciones con firma inválida se rechazan y las operaciones activas permanecen protegidas. | OBJ-012 |
| OUT-014 | La CLI aplica la política mínima conocida sin abrir ventanas ni actualizar automáticamente. | OBJ-012 |
| OUT-015 | Los flujos principales son utilizables mediante teclado y admiten temas claro y oscuro. | OBJ-013 |
| OUT-016 | Los flujos principales se validan en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos. | OBJ-014 |

Los umbrales cuantitativos de rendimiento y los conjuntos de datos de referencia se concretarán durante el refinamiento de requisitos.

## 15. Decisiones humanas

| ID | Decisión aprobada durante el descubrimiento |
|---|---|
| DEC-001 | Paridad funcional con libertad de mejora. |
| DEC-002 | Reutilización y adaptación del sistema de diseño propio. |
| DEC-003 | CLI desatendida, por lotes y compatible con CI/CD. |
| DEC-004 | Incorporación de Mermaid. |
| DEC-005 | Funcionamiento local con actualizaciones seguras. |
| DEC-006 | Política de actualización independiente para la CLI. |
| DEC-007 | Compatibilidad multiplataforma completa. |
| DEC-008 | Edición bidireccional. |
| DEC-009 | Formatos estándar y proyecto propio. |
| DEC-010 | Exportaciones ampliadas e intercambio con Draw.io. |
| DEC-011 | Distribución inteligente del lienzo. |
| DEC-012 | Público profesional y distribución pública. |
| DEC-013 | Apache-2.0 e independencia corporativa. |
| DEC-014 | Nombre del producto Diagramas. |
| DEC-015 | Integridad, seguridad y usabilidad prioritarias. |
| DEC-016 | Capacidad empresarial de 1.000 elementos o más. |
| DEC-017 | Ingeniería inversa y generación de migraciones. |
| DEC-018 | Cinco motores iniciales y ampliación progresiva. |
| DEC-019 | Primera versión con el alcance funcional completo acordado. |
| DEC-020 | Aceptación de las exclusiones propuestas. |
| DEC-021 | Admitir PlantUML solo para secuencias mediante adaptador Go y motor oficial local opcional en modo SANDBOX. Compartir el modelo con las secuencias de Diagrams y Mermaid. |
| DEC-022 | Primera versión solo para Windows x64, escritorio y CLI. Precisa DEC-007 sin derogarlo: la compatibilidad multiplataforma se mantiene como objetivo arquitectónico y se valida por fases. En la primera versión, OUT-005 y OUT-006 se cumplen en servidores Windows. |

## 16. Riesgos y pendientes

- Inventariar exhaustivamente las funcionalidades del software original.
- Validar la viabilidad de la edición bidireccional para cada lenguaje.
- Resolver el renderizado sin entorno gráfico.
- Verificar la fidelidad de las conversiones entre formatos.
- Realizar pruebas de rendimiento con diagramas empresariales.
- Validar la infraestructura de actualizaciones mediante un piloto real.
- Revisar licencias, recursos gráficos y derechos de redistribución.
- Determinar la titularidad y firma pública de los paquetes distribuidos.
- Comprobar la disponibilidad registral del nombre.
- Definir la gestión segura de credenciales de bases de datos.

## 17. Validación

| Campo | Valor |
|---|---|
| Responsable | Promotor del proyecto |
| Método | Entrevista interactiva y aprobación expresa en el chat |
| Estado | Approved |
| Fecha de aprobación | 18-12-2026 |

## 18. Historial

| Versión | Fecha | Cambio |
|---|---|---|
| 1.0.0 | 18-12-2026 | Definición inicial de la intención del producto y aprobación expresa del promotor. |
| 1.1.0 | 18-12-2026 | El promotor aprobó DEC-021 en el chat. Se amplían OBJ-003 y OUT-003 y se acota NOBJ-010. Las 17 restricciones CON permanecen intactas. |
| 1.2.0 | 19-12-2026 | El promotor aprobó DEC-022 en el chat. Se redefinen CON-007 y OUT-016 y se añade la secuencia de plataformas en §1 y §7.2. Se corrige la duplicidad de OUT-003 trasladando a §14 el texto ampliado de 1.1.0 sin cambiar su contenido. |
