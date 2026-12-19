# Revisión crítica independiente de especificaciones · 19 de diciembre de 2026

[Revisión transversal previa](revision-transversal.md) · [Mapa](../docs/governance/feature-map.md) · [Intención](../.specify/memory/product-intent.md) · [Historias](../Historias.md) · [Constitución](../.specify/memory/constitution.md) · [Diseño de interacción](../docs/ux/README.md)

## Alcance, método y límites

- Revisión de solo lectura de las 17 `spec.md`, la revisión transversal y `docs/ux/README.md`, contrastadas con PI-001 v1.1.0, la constitución 1.0.0, `Historias.md`, `ARCHITECTURE.md`, los 12 ADR, el mapa y los riesgos. Base `0c0c731` más los 56 archivos restaurados sin rastrear.
- Dos agentes de lectura en paralelo (001–010 y 017; 011–016) y consolidación del coordinador. El coordinador comprobó en el texto los hallazgos bloqueantes y los marcados con ✔.
- Es una segunda opinión de otro modelo, no una auditoría humana. No se ha leído el repositorio de referencia ni ejecutado su programa. Los hechos externos (PlantUML, motores SQL, calendarios de soporte) no se contrastaron con fuentes actuales.
- No se renumera ningún identificador. Los hallazgos son escenarios de revisión documental; ninguno acredita evidencia ejecutada.

## Cotejo mecánico de identificadores

| Familia | Resultado |
|---|---|
| OBJ, OUT | Los 14 y 16 de PI-001 tienen destino en las specs. |
| DEC-021 a DEC-111 | Los 91 encabezados de Historias están en las specs. DEC-001 a DEC-020 solo viven en PI-001, como corresponde. |
| RF, RNF, CA, EV | Las 90 entradas PREG de Historias tienen destino. RF y RNF comparten numeración, por lo que sus huecos se compensan. |
| PAR-001 a PAR-031 | Coinciden con CAMBIO-002 y están repartidas por responsable. |
| ACL-001 a ACL-075 | **Solo existen en las specs.** `Historias.md`, fuente vigente (línea 63), no contiene ninguna. Véase A-1. |
| CON, NOBJ, ASM | Las specs citan solo CON-014 (016:72) y ninguna NOBJ ni ASM. Las restricciones y exclusiones no se trazan por funcionalidad. |
| HALL-001 a HALL-005 | No aparecen en ninguna spec. |
| Adiciones sin fuente | RF y CA que no existen en Historias: 002 (RF-018a, RF-ACL-074, CA-013a/b, CA-037b, CA-038a, CA-059v, CA-062l/o/r, CA-063s/v, CA-CONEX-03, CA-ACL-074), 005 (CA-044a, CA-055b/d, CA-062d/j, CA-LIENZO-01), 006 (RF-055a/b/c, CA-054a, CA-055a/c/e), 010 (RF-ACL-075, CA-ACL-075, CA-FUENTE-01), 017 (CA-035c, CA-036b, CA-037c, CA-038b, CA-070a/b) y en 011–016 las series RF-087a–k, RF-059a–m, RF-062a–g, RF-063a–q, RF-065a/b, RF-CRED-01..06, RF-CONEX-01..05 y RF-ACL-061..073. |

## Resumen

| Severidad | Número | Efecto |
|---|---|---|
| Bloqueante | 4 | Impiden planificar la funcionalidad afectada o sus consumidores. |
| Alta | 24 | Contradicción, laguna de integridad o seguridad, o criterio no verificable en un resultado OUT. |
| Media | 24 | Ambigüedad que el plan tendría que decidir. Conviene cerrarla antes. |
| Baja | 11 | Precisión o redacción. |

Ninguna spec está lista para el traspaso de autoridad tal como está. 008 BPMN es la más limpia (solo H-09).

## Bloqueantes

### B-01 · 003 · El contrato de escena y diagnósticos no está especificado ✔

- **Lugar**. [003](003-renderizado/spec.md):15-34. No tiene RF, RNF ni EV propios; solo CA-BASE-003 y una línea de dependencias. Historias.md:281-287 tampoco tiene DEC para HU-003.
- **Conflicto**. ARCHITECTURE.md:55-60 y ADR-006 exigen contratos de entrada, escena, diagnóstico y cancelación en Go. El único esbozo es PRO-002 (Historias.md:871-879), aún propuesta. Al menos nueve funcionalidades lo consumen: 004 (RF-048, RF-050, RF-051), 005, 006–009, 010 (RF-052, RF-ACL-075), 002 (RF-003), 011, 015 (RF-062a), 017 (RNF-070) y 001 (RF-069, idioma de los diagnósticos).
- **Lagunas**. Revisión y marca de obsoleta; semántica de cancelación (aceptada frente a terminada); si deshacer o restaurar crean revisión nueva; forma del error por fuente; correspondencia elemento ↔ rango de fuente; diagnóstico con código y parámetros o con texto; equivalencia escritorio ↔ sin pantalla (ADR-001, ASM-003); ningún criterio de escala pese a tener OUT-004; el piloto HALL-003 del motor no figura.
- **Recomendación**. Antes del plan, redactar en 003 los RF y CA del contrato, el modelo de cancelación, la lista de consumidores con su necesidad y un criterio de equivalencia escritorio/CLI. Fijar el piloto como condición de salida. No acotar las aristas 003→004–009 (feature-map.md:38) hasta entonces.

### B-02 · 007 · Las seis conversiones no tienen criterio definible y nadie las verifica ✔

- **Lugar**. [007](007-secuencias/spec.md):15-36. Sin RF, CA ni EV propios.
- **Lagunas**. «Mensajes compatibles» y «pérdida» no se definen. 007:25 compara activaciones, notas y bloques, pero OUT-003 solo garantiza participantes y orden. Falta la tabla de qué se conserva, degrada o advierte en cada dirección. PAR-006 solo cubre alt y loop (no opt, par, critical, break, autonumber, box). La «sintaxis original de Diagrams» no se fija a versión ni tiene corpus (HALL-001 abierto).
- **Cadena rota**. 007:35 delega las seis conversiones en 011, la cancelación con pérdida en 010 y la ruta sin Java en 012. En 011 no hay ningún CA de conversión de secuencias, 010 solo tiene el genérico CA-FUENTE-01 y 012 solo CA-ACL-072.
- **Decisión pendiente**. Si la CLI siempre detiene una conversión con pérdida, no habrá forma desatendida de convertir con pérdida. No consta si es definitivo o si habrá un parámetro explícito de aceptación (RF-ACL-072 menciona «parámetros explícitos» sin definirlos).
- **Recomendación**. Matriz de equivalencias y pérdidas por pareja dirigida con RF/CA/EV propios en 007, corpus mínimo por sintaxis y versión de referencia. Crear los CA en 010, 011 y 012 o retirarles la responsabilidad. Decisión del promotor sobre la aceptación de pérdidas en la CLI.

### B-03 · 001/017 · El inventario PAR no cumple el contrato del mapa y no tiene criterio de cierre ✔

- **Lugar**. [001](001-infraestructura/spec.md):41-79 y [017](017-validacion/spec.md):15, 72-82.
- **Conflicto**. feature-map.md:27 exige versión de referencia, evidencia, responsable y exclusión justificada por fila. La tabla solo tiene ID, Responsable, Capacidad y Comprobación. Historias.md:901 reconoce que todo sale del README de `main`, frente a la etiqueta v0.0.4 de RF-001. CA-BASE-017 pide «cerrar el inventario» y 017 no define cómo. HALL-001 («bloquea declarar paridad») no aparece en ninguna spec.
- **Cobertura desigual**. PAR-020 (salida SQL desde DBML) no tiene RF/CA en 011; PAR-025 (recientes) no tiene RF/CA en 002; PAR-009 a PAR-011 son los únicos requisitos de resaltado, errores en línea y vista previa en 004; PAR-029 no define «familias».
- **Recomendación**. Añadir columnas de versión, evidencia, estado y exclusión. En 001, un CA de contraste con la etiqueta, con registro por fila. En 017, un CA de cierre que exija evidencia ejecutada o exclusión aprobada por el promotor. Trasladar HALL-001 a 001 y 017.

### B-04 · 011/012 · No hay modelo de confianza para autorizaciones, revocaciones firmadas y perfiles protegidos

- **Lugar**. [011](011-intercambio/spec.md):101-160 (ACL-001..008) y [012](012-cli/spec.md):88-111. RF-087a–k, RF-034, CA-087b.
- **Lagunas**. Quién firma las revocaciones, con qué clave y raíz de confianza, sin servicios ni cuentas (CON-010, NOBJ-003). Cómo presenta la CLI su autorización sin secretos en argumentos (RF-087g) ni variables de entorno (ADR-004). Política ante reloj retrocedido. Qué es un perfil «protegido» y su estado por defecto. Límite de intentos de contraseña.
- **Contradicción**. RF-034 guarda los perfiles dentro del proyecto. CA-087b los transfiere «sin contraseñas ni desbloqueos». En otro equipo el perfil queda sin protección real (basta editar el JSON) o inmodificable.
- **Recomendación**. Decisión del promotor sobre emisor y clave, almacén local de verificador y bloqueo separado del proyecto, comportamiento de un perfil recibido sin verificador, canal de autorización de la CLI, política de reloj y límite de intentos. Un CA por cada punto.

## Alta

| ID | Spec y lugar | Conflicto o laguna | Recomendación |
|---|---|---|---|
| A-1 | Todas; [revision-transversal](revision-transversal.md):7 | Las 75 ACL y las adiciones del cotejo no existen en Historias, que sigue siendo la fuente. ACL-001..050 dicen «aprobada en la revisión transversal» sin fecha. ACL-062..075 son «por delegación» sin registro enlazable. ACL-069 y ACL-073 exceden una aclaración ordinaria. Cabeceras con fecha 18-12 y decisiones del 19-12. | Registro de decisiones con ID, fecha, fuente y aprobador. Marcar las delegadas para ratificación del promotor. Listar las adiciones en la propuesta de traspaso como «nuevas desde ACL». |
| A-2 | 001–017 | Ninguna spec copia la advertencia de Historias.md:67 («los criterios son verificaciones futuras»). Los EV no tienen estado. La cobertura del prototipo (navegador) puede leerse como evidencia. | Línea «sin evidencia ejecutada» en cada spec y estado por EV. |
| A-3 | [011](011-intercambio/spec.md):30, 65, 80, 99; [012](012-cli/spec.md):117 ✔ | `--strict` solo se define en 011 y 012 no lo menciona. No consta si las advertencias lo disparan, si es por archivo o por lote, ni su relación con `--fail-fast` y `--skip-existing`. Solapan «consolidado con error», «exportación parcial» y «gráfico parcial»: no se dice qué añade `--allow-partial` a un consolidado. CA-INFORME-01 sí rechaza `--strict` con `--allow-partial`. | Definir `--strict` en 012 y una tabla modo × permiso × `--strict` × tipo de fallo con salida, marca y estado. |
| A-4 | [012](012-cli/spec.md):30, 117 | Sin clases de código de salida. RF-ACL-071 enumera cuatro estados; RF-ACL-072 añade «requiere decisión» sin estado. Los conflictos de RF-027 y las colisiones de RF-031 no dicen si son fallo; un CI podría publicar un artefacto desactualizado. | Tabla estado → código → JSON con las clases mínimas, incluido conflicto y versión inferior a la mínima. |
| A-5 | [012](012-cli/spec.md):29 | No hay matriz de entradas y salidas admitidas por la CLI («otros formatos admitidos»). | Matriz entrada → salida, incluidas SQL, Draw.io y fuentes. |
| A-6 | [016](016-distribucion/spec.md):26, 68, 80; constitución IV | Tres redacciones de lo que se bloquea con la mínima: «actualizar o salir», «operaciones incompatibles» y «trabajos sujetos a la mínima». Sin red, el usuario bloqueado no puede ni exportar una copia de emergencia (PI-001 §9). | Enumerar acciones permitidas. Si ACL-073 amplía la constitución, enmienda o restricción, por decisión humana. |
| A-7 | [016](016-distribucion/spec.md):30; security-maintenance.md:22 | «Antigüedad» de la política sin umbral; aprovisionamiento en equipos solo CLI sin resolver; sin CA para «sin política previa»; comandos de diagnóstico disponibles bajo la mínima; prereleases; recuperación ante una mínima errónea (RF-075 nunca reduce); rotación de clave (CON-013). | RF/CA por punto. La recuperación ante mínima errónea es decisión del promotor. |
| A-8 | Cabeceras de 004, 005, 006–009, 011, 012, 013, 016 | Dependencias declaradas incompatibles con los criterios: 005 usa la revisión de 002 y RF de 006, 014 y 015; 004 usa resaltado de 005 y deshacer de 010; 006–009 exigen reabrir (002); 007 y 009 comparten modelo sin productor declarado; 013 verifica RF-059a–d de 014; 011 necesita RF-062a/e de 015; 012 ↔ 016 sin contrato del lector de política. | Declarar las aristas o reubicar los CA. Propietario del modelo de secuencia y del planificador de comprobaciones. Contrato versionado del lector de política. |
| A-9 | [007](007-secuencias/spec.md):19, 36; [017](017-validacion/spec.md):73 | SANDBOX de PlantUML sin datos esenciales: la versión 1.2026.10 no figura en ninguna spec; el motor oficial necesita Java y no se dice cómo se localiza ni dónde se guarda la selección (en el proyecto chocaría con RF-022); no enumera directivas (`!include`, `!includeurl`, `!import`, `%getenv`, `%load_json`, temas e imágenes remotas); sin diagnóstico para `@startuml` no secuencial (NOBJ-010). | RF/CA propios con versión, ausencia de Java o motor, lista de directivas con casos hostiles, selección local y rechazo de tipos no admitidos. |
| A-10 | [002](002-proyectos/spec.md):105, 135 | RF-021 vincula archivos externos; PRO-001 y ADR-003 sacan las rutas de los portables. No se dice dónde vive el vínculo ni cómo se reconstruye. Falta RF de manifiesto, contenedor, conversión carpeta ↔ paquete y extracción segura (ARCHITECTURE.md:66). | RF/CA de formato, extracción segura y vínculos con su lugar de persistencia. |
| A-11 | 002, 006, 014; Historias.md:59, 860 | «Vista» tiene tres significados: presentación sin duplicar, estado de edición (cursor y zoom, local en PRO-001) y vista de modelo guardada (RF-061b, RF-055c). CA-013a/b exigen que viajen en el proyecto. | Separar términos y reflejarlo en PRO-001 (HALL-005). |
| A-12 | [009](009-mermaid/spec.md):15-25; [010](010-edicion-bidireccional/spec.md):49 | No existe inventario de familias Mermaid ni propietario. Sin matriz de capacidades por lenguaje, CA-BASE-010 («cuatro adaptadores») no es verificable. «Contenido ejecutable» sin definir en 008 y 009. | Inventario de familias con versión de mermaid, tabla de capacidades por lenguaje y lista de construcciones rechazadas. |
| A-13 | [017](017-validacion/spec.md):25-26 | RNF-070 exige recorrer «la vista estructurada», que ninguna spec define. WCAG2ICT sin criterios pertinentes listados ni lector por plataforma. | RF propietario en 005 o 006 y lista de criterios y lectores. |
| A-14 | [013](013-conectores/spec.md) | Sin RF/CA base de solo lectura (CON-011): qué consultas se permiten, credenciales con permisos de escritura, ODBC con SQL arbitrario, archivos auxiliares de SQLite. Sin controlador ausente (ADR-009) ni valor de tiempo de espera. | RF/CA de solo lectura, controlador ausente y tiempo de espera, por motor. |
| A-15 | [013](013-conectores/spec.md):98, 106 | La aceptación de producción puede filtrarse entre proyectos con la biblioteca global. La categoría «producción» se puede renombrar o reasignar y eludir la autorización. | Ámbito de la aceptación y clase producción protegida. CA con dos proyectos y renombrado. |
| A-16 | [013](013-conectores/spec.md):114 | RF-CONEX-04 omite campos sensibles (ruta SQLite, DSN, cadena ODBC, controlador, instancia, referencia de credencial). No invalida la referencia ni los avisos del destino anterior. Una lectura en vuelo puede escribir datos del destino viejo. | Ampliar campos, invalidar referencia y avisos, y CA con lectura en vuelo. |
| A-17 | [014](014-ingenieria-inversa/spec.md):190, 197 | La zona del equipo por defecto desplaza ventanas autorizadas de producción al viajar. ACL-062 no cubre intervalos periódicos en la hora repetida ni suspensión o salto de reloj. | Intervalos en tiempo transcurrido, cambio de zona como cambio sensible en producción y CA de suspensión. |
| A-18 | [013](013-conectores/spec.md):122-123 | Lecturas compartidas: «compatible» sin criterio; caché sin ciclo de vida; estado por conexión o por par proyecto-conexión sin decidir (ACL-063 frente a RF-CRED-03); metadatos excluidos por un proyecto podrían persistirse. | Clave de agrupación, ciclo de vida, nivel de estado y CA con filtros distintos. |
| A-19 | [014](014-ingenieria-inversa/spec.md):30, 35 | El linaje conserva expresiones, filtros y uniones, que son fragmentos de definiciones SQL que RF-058 retira por defecto. El linaje exportado no figura en los formatos de 011 ni bajo RF-087. | Decidir si se conservan expresiones y bajo qué permiso. CA sin texto SQL tras retirar definiciones. |
| A-20 | [015](015-migraciones/spec.md):194 | El SQL se genera contra una instantánea del destino sin fecha visible ni aviso cuando 014 detecta cambios del catálogo. | Mostrar fecha, invalidar o avisar y CA. |
| A-21 | [015](015-migraciones/spec.md):106-115, 247 | «Transacción global» con varios archivos no tiene semántica. No hay identificador de conjunto ni escritura todo-o-nada; un directorio puede mezclar generaciones. ACL-067 solo cubre todas las operaciones bloqueadas: falta sin diferencias y solo destructiva excluida. Quien simuló queda bloqueado por la simulación obsoleta y quien no simuló no. La entidad «migración» no existe. | Semántica multiarchivo, identificador de conjunto, regla de SQL vacío en los tres casos, acción «descartar simulación» y entidad migración. |
| A-22 | [015](015-migraciones/spec.md):84; [011](011-intercambio/spec.md):168 | Correspondencias exportables sin clave estable entre equipos: los identificadores locales no viajan y el nombre está descartado. | Clave del conjunto y CA de importación en otro equipo. |
| A-23 | [002](002-proyectos/spec.md):30; [004](004-editor/spec.md):30 | RF-003 suspende el autoguardado ante «errores de sintaxis» sin decir qué clase de RF-050 lo activa. | Referenciar la clase del contrato de B-01. |
| A-24 | [001](001-infraestructura/spec.md) | HU-001 promete «mi tema» y un sistema de diseño, pero solo tiene RF-001 y RF-069. No hay requisito de tema, teclado, sistema de diseño ni paleta. ASM-001 y ASM-002 no se citan. Véase el apartado del sistema de diseño. | RF/CA de sistema de diseño derivado, temas, foco y ausencia de activos corporativos. |

## Media

| ID | Spec | Resumen y recomendación |
|---|---|---|
| M-1 | 017:30-36 | RNF-071/072 sin operación, percentil ni plataforma; carga solo DBML; modo de rendimiento sin umbral. Solapa con RF-063p. Definir indicadores y escenarios por lenguaje. |
| M-2 | 010:25; 002:60, 145 | Historial de deshacer persistente sin modelo de datos ni retención en PRO-001. Decidir clase y purga de puntos (HALL-005). |
| M-3 | 006:25-31 | RF-055: estilos de línea sin asignar a físico, lógico y sugerido; persistencia de la relación lógica (riesgo de que 011 o 015 la traten como FK). CA-054 no verificable. |
| M-4 | 005, 006, 002 | Precedencia de estilos con capas añadidas sin orden. «Hechos y dimensiones» sin fuente. CA-043 frente a CA-045 sobre qué estilo se escribe en la fuente. |
| M-5 | 005:39 | Reorganización completa (PI-001 §7.1) sin criterio; «inteligente» no se distingue de «automática». |
| M-6 | 002:135 | «Diagnósticos» en RF-082 es ambiguo; no consta si la simulación de RF-063k entra en la copia. |
| M-7 | 002, 015, 017 | Colisión de numeral: CA-035a/b, 036a, 037a (015), CA-035c, 036b, 037c, 038b (017) y CA-037b, 038a (002) frente a CA-035..038 de 011. CA-016 (HU-002) frente a CA-016-A/B (HU-016). Formatos irregulares (RF-ACL-, CA-LIENZO-01...). Renumerar solo por decisión humana; mientras, anotar la colisión. |
| M-8 | 011:114, 121 | Temporizador de RF-087c: comprobación al iniciar o al guardar; «operación» sin definir. |
| M-9 | 014:130 | Reglas de aviso: prioridad explícita frente a especificidad; niveles de importancia sin enumerar. |
| M-10 | 013:50 | RF-CRED-02 sin condición para levantar la suspensión; la comprobación manual puede reenviar credenciales rechazadas. |
| M-11 | 013:49 | Clasificación de errores sin TLS, controlador, tiempo de espera, versión ni cuenta bloqueada. Clase por defecto y su política. |
| M-12 | 014:100 | «Aplicación abierta» frente a «proyecto abierto» en RF-059c. |
| M-13 | 013:43 | CA-CRED-05 «escalonada» sin intervalo. |
| M-14 | 014:170 | «Usuario» en RF-059l sin definir con CON-010; ubicación de avisos e historial. |
| M-15 | 012:70 | RF-047 no ordena perfil, proyecto y complemento. |
| M-16 | 011:75 | Tema «actual» y «personalizado» en CLI. |
| M-17 | 011:39, 70 | Sin tope de páginas, memoria o tamaño en CLI; combinaciones de `--scale`, `--fit` y `--tile`. |
| M-18 | 016:25 | Protección de procesos CLI frente al instalador sin mecanismo ni CA. |
| M-19 | 016:50 | Desinstalación selectiva no viable igual en NSIS, PKG, DEB y RPM; credenciales por usuario. |
| M-20 | 016:65, 74 | Vigilancia diaria: 06:17 UTC solo equivale a 07:17 de Madrid en invierno; «locales» ambiguo; ausencia de ejecución no detectable por la propia tarea. |
| M-21 | 016:55, 60 | RNF-084 y RNF-085 ambos normativos; Fedora 43 ya fuera de soporte según Historias.md:893. Marcar RNF-084 como sustituido. |
| M-22 | 016:69 | Contador de dos descargas sin reinicio definido; los 60 s de security-maintenance.md no están en la spec. |
| M-23 | 011:164 | Perfil aplicable y formatos del informe comparativo de vistas. |
| M-24 | 015:226 | Complejidad sin métrica; orden con dependencias desconocidas; ciclos entre vistas, funciones y triggers. |

## Baja

| ID | Resumen |
|---|---|
| L-1 | 002:70 · RF-013 deja sin atajo Guardar como. |
| L-2 | 002:140 · RF-083 guarda la clave de copias en el llavero fuera de ADR-004 y sin esquema criptográfico justificado. |
| L-3 | PI-001:306-308 · fila OUT-003 dentro de la tabla de decisiones (seguimiento ya conocido). 006 y 008 repiten el OUT-003 ampliado sin relación. |
| L-4 | Las 17 specs en «P1 propuesta» y fecha 18-12-2026. |
| L-5 | 011:45 · RF-036 no dice dónde se guarda el logotipo ni de dónde sale el autor. |
| L-6 | 012:50 · RF-028 sin opción para seguir enlaces simbólicos; CA-028 prueba un caso imposible. |
| L-7 | 012:45 · `--on-conflict` sin `--update`. |
| L-8 | 012:65 · RF-031 `hash` sin algoritmo; CA-031 solo cubre numeración. |
| L-9 | 012:25 · «Configuración externa administrada» sin ubicación ni precedencia. |
| L-10 | 011:50 · RF-037 solapamiento sin valor; CA-037 subjetivo; CA-039 exige impresión real. |
| L-11 | 016:35 y 014:138 · CA-076 no verifica las correcciones ofrecidas; identidad de «mismo cambio» en RF-059h. |

## Sistema de diseño y prototipo (petición del promotor)

- [docs/ux/index.html](../docs/ux/index.html):3 define colores propios: acento `#414ccc` (índigo violáceo), tonos de tabla con violeta `#9e67ce`, Segoe UI y valores literales. [docs/ux/README.md](../docs/ux/README.md):17 lo reconoce: «El prototipo es autónomo y no incorpora el paquete corporativo».
- El sistema del autor (`@becall/design-system`; 1.11.3 en este equipo, 1.14.0 en el de origen) usa azul `#008AAB` y naranja `#E99B35`, cristal, fondo ambiental y Poppins. Su changelog sustituyó «la paleta violeta de NetworkBench, Segoe UI» del antiguo Graphite Glass. El prototipo se parece a esa identidad retirada.
- Contraste medido: líneas de relación `#8296b4` sobre `#f4f6fa` 2,78:1 y tono `#d08830` sobre blanco 2,90:1, por debajo del 3:1 de WCAG 1.4.11. El texto cumple.
- NOBJ-011 y CON-016 impiden usar tal cual la identidad de BeCall. El precedente de LexVox conserva componentes, API y generador de tokens y sustituye solo las anclas por una paleta propia elegida por el promotor y validada en contraste.
- Ninguna decisión registrada fija la paleta de Diagramas (véase A-24). **Decisión pendiente del promotor.** Hasta entonces, el prototipo no debe tomarse como referencia de color.

## Decisiones que corresponden al promotor

1. Paleta y derivación del sistema de diseño (apartado anterior).
2. Ratificación de las ACL delegadas y de las adiciones sin fuente (A-1).
3. Aceptación de pérdidas en conversiones desde la CLI (B-02).
4. Modelo de confianza de autorizaciones y perfiles protegidos (B-04).
5. Acciones permitidas bajo la versión mínima y posible enmienda de la constitución IV (A-6), y recuperación ante una mínima errónea (A-7).
6. Renumeración de las colisiones de identificadores (M-7), si se desea.

## Siguiente paso propuesto

Cerrar las interfaces pendientes empezando por B-01 (contrato de 003), que desbloquea más consumidores. Después B-02, B-03 y B-04 con las decisiones anteriores. Resueltos los bloqueantes y las altas de cada funcionalidad, presentar el cotejo para aceptar el traspaso de autoridad de Historias.md una a una. Las medias pueden pasar al plan como decisiones explícitas si el promotor lo acepta.

## Estado tras la propagación del 19-12-2026

Decisiones del promotor en [CAMBIO-007](../Historias.md#cambio-007--decisiones-de-la-revisión-independiente). Las concreciones de redacción se revisaron por lotes y el promotor las aceptó. «Plan» indica que la decisión pasa como decisión explícita al plan de la funcionalidad. Ningún hallazgo tiene todavía evidencia ejecutada.

| Hallazgo | Estado | Dónde |
|---|---|---|
| B-01 | Cerrado | 003: RF-099 a RF-104 y tabla de consumidores. Piloto HALL-003 como condición de salida. |
| B-02 | Cerrado | 007: RF-108, RF-108a y RF-109 a RF-112; REV-002. Celdas «a confirmar» de la matriz se resuelven con el corpus antes de cerrar 007. |
| B-03 | Cerrado | 001: RF-001a y columnas de evidencia, estado y exclusión. 017: RF-133. |
| B-04 | Cerrado por aplazamiento | REV-001: RF-087a a RF-087k, ACL-001 a ACL-008, ACL-069 y ACL-070 a una versión posterior. |
| A-1 | Cerrado | REV-003 y registro de aclaraciones ratificadas en Historias.md. |
| A-2 | Cerrado | Línea de evidencia en las 17 especificaciones. |
| A-3, A-4 | Cerrado | 012: RF-118. Números de código propuestos, a confirmar en el plan. |
| A-5 | Cerrado | 012: RF-119. |
| A-6 | Cerrado | REV-004, 016: RF-130, 012: RF-120. Principio IV enmendado en la constitución 2.1.0. |
| A-7 | Cerrado | 016: RF-074 y RF-131. |
| A-8 | Cerrado | Aristas declaradas en 004 a 009, 012, 013, 014 y 016. Propietario del modelo de secuencia: 007. |
| A-9 | Cerrado | 007: RF-110 a RF-112. |
| A-10 | Cerrado; formato físico al plan | 002: RF-096 a RF-098. |
| A-11 | Cerrado | 002: términos de vista. Reflejo en PRO-001 en el plan (HALL-005). |
| A-12 | Cerrado; inventario pendiente de aprobación | 008: RF-113. 009: RF-114 y RF-115. 010: RF-116. |
| A-13 | Cerrado | 005: RF-105. 017: RF-134. |
| A-14 | Cerrado | 013: RF-121 y RF-122. |
| A-15 | Cerrado | 013: RF-124. |
| A-16 | Cerrado | 013: RF-CONEX-04 y CA-CONEX-08a. |
| A-17 | Cerrado | 014: RF-ACL-061a y RF-ACL-062. |
| A-18 | Cerrado | 013: RF-CONEX-05. |
| A-19 | Cerrado | 014: RF-057 y CA-058. |
| A-20 | Cerrado | 015: RF-128. |
| A-21 | Cerrado | 015: RF-127, RF-127a, RF-063b y ACL-067. |
| A-22 | Cerrado | 015: RF-062e y CA-129. |
| A-23 | Cerrado | 002: RF-003 remite a RF-101. |
| A-24 | Cerrado | CAMBIO-006 y 001: RF-091 a RF-094. |
| M-1 | Cerrado; escenarios por lenguaje al plan | 017: CA-071 y RNF-072. |
| M-2 | Plan | Plan de 002. |
| M-3, M-4, M-5 | Cerrado | 006: RF-055. 005: RF-043, RF-044 y RF-107. |
| M-6 | Cerrado | 002: RF-082. |
| M-7 | Cerrado | REV-005. |
| M-8 | Sin objeto | RF-087c aplazado por REV-001. |
| M-9 a M-14 | Cerrado | 014: RF-059f, RF-059c, RF-059l. 013: RF-CRED-02, RF-123 y CA-CRED-05. |
| M-15 | Cerrado | 012: RF-047 (VAL-005). |
| M-16, M-17 | Cerrado; cifras al plan | 011: RF-042 y RF-037. Topes de VAL-003. |
| M-18 a M-22 | Cerrado | 016: RF-073, RF-079, RNF-086, RNF-084 y HU-016-A. security-maintenance actualizado. |
| M-23 | Cerrado | 011: dependencias. |
| M-24 | Cerrado | 015: RF-063p y RF-063g. |
| L-1 | Cerrado | 002: RF-013. |
| L-2 | Plan | Plan de 002. |
| L-3 | Cerrado | PI-001 1.2.0 unifica OUT-003. Su repetición en 006 y 008 es pertinente porque abarca todos los lenguajes. |
| L-4 | Parcial | Fechas actualizadas. La prioridad «P1 propuesta» sigue pendiente de decisión del promotor. |
| L-5 a L-10 | Cerrado | 011: RF-036, RF-037, CA-037 y CA-039. 012: CA-028, RF-027, RF-031 y RF-023. |
| L-11 | Cerrado | 016: CA-076. 014: RF-059h. |
| Sistema de diseño | Cerrado; prototipo pendiente | CAMBIO-006. Contrato visual y prototipo regenerado en el paso 6. |

Conflicto detectado al propagar: RNF-078 contradecía LOG-001 y LOG-002. Prevalecen estas, con nota en Historias.md y en 016.
