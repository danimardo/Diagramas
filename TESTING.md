# Estrategia de pruebas de Diagramas

La [matriz de calidad](docs/governance/quality-gates.md) define cuándo ejecutar cada control. El [mapa](docs/governance/feature-map.md) enlaza los resultados con PI-001. Todo comando de construcción sigue pendiente de implementación.

## Preparación

Fijar versiones de Go, Wails, Node y gestor de paquetes en 001. Usar proyectos sintéticos, perfiles y llaveros de prueba, directorios temporales por caso y bases desechables con usuarios de lectura. Nunca depender del perfil real. Registrar motor, versión, controlador, SO, CPU, WebView, fuentes, tema, escala y revisión. Un doble permite simular un fallo, pero nunca acredita compatibilidad del controlador real.

## Escenarios mínimos

| Área | Ejercicio | Evidencia esperada |
|---|---|---|
| 001 y 004 | Ejecutar una llamada Go desde la ventana, retrasar dos respuestas e invalidar una revisión. | DTO compatible, resultado más reciente visible, foco recuperado y listeners liberados. |
| 002 | Abrir, editar y cerrar. Reabrir en otro perfil, comparar carpeta y paquete, provocar disco lleno, bloqueo SQLite y cierre durante guardado. | Contenido equivalente, historial privado, original recuperable e indicación precisa de lo pendiente. |
| 002 y 010 | Modificar la fuente externamente entre lectura y guardado. Probar cancelar, recargar, sobrescribir y una segunda modificación antes de confirmar. | Ninguna sobrescritura silenciosa. Restauración y deshacer funcionan tras reiniciar. |
| 003 y 006–010 | Casos válidos, inválidos y con comentarios por lenguaje. Renombrar, reordenar, regenerar, rechazar y deshacer. | Comparar fragmentos no afectados, semántica, posiciones y diferencias propuestas. No normalizar comentarios para ocultar pérdidas. |
| 005 | Reorganizar solo una selección con objetos fijados y muchas relaciones. | Coordenadas externas estables, navegación por teclado y ausencia de pérdida de nodos. |
| 011 | Verificar archivos de referencia de cada formato, ida y vuelta donde exista importación y recursos ausentes. | Abrir con lector independiente. Contrastar contenido, geometría, texto y recortes. Documentar pérdidas de representación. |
| 012 | Ejecutar en perfil limpio sin sesión gráfica ni red, con rutas Unicode, espacios, lotes mixtos y cancelación. | Salidas legibles, estado por archivo y salida global verificable. Sin diálogo ni proceso residual. |
| 013–015 | Por motor, contrastar catálogo conocido con introspección, permisos incompletos, fallo ODBC, revocación del llavero y desconexión. | Auditoría de consultas de lectura, ningún secreto registrado y diferencias reproducibles sin aplicar migraciones. |
| 016 | Instalar paquete real limpio y sobre una versión mantenida, simular firma incorrecta, mínima almacenada, falta de espacio, fallo de arranque y desinstalación. | Paquete inválido descartado, versión mínima respetada por ambos clientes y respaldo utilizable. Verificar conservación de datos y configuración. |
| 017 | Repetir recorridos integrados en Windows x64 en la primera versión, y en macOS Apple Silicon y Linux x64 al incorporarlos (DEC-022). Comparar con el inventario de referencia. | Evidencia por plataforma, formato y capacidad, con cualquier carencia explícita. |

## Capas y límites

- Go usa pruebas unitarias en cada paquete, pruebas de tabla, casos de frontera y concurrencia. Probar parsers y rutas con entradas malformadas. Usar `go test -race` donde esté soportado y registrar entornos sin cobertura.
- Vitest comprueba adaptadores y componentes. Playwright ejecuta las pruebas de extremo a extremo contra la *server build* de Wails con los servicios Go reales (TST-001) y la regresión visual por tema. Las pruebas de interfaz aislada con dobles enumerados complementan los estados difíciles de provocar y no cuentan como extremo a extremo. Se ejecutan con `wails3 task test:aislado` (parte de `verify`, no de `verify:quick`) sobre una segunda entrada de Vite solo para pruebas (`frontend/aislado.html` y `frontend/src/aislado/`, servida con `frontend/vite.aislado.config.ts` en el puerto 34127). Monta componentes reales con puertos falsos programables desde la página (`window.__dobles`) y su proyecto de Playwright propio está en `tests/aislado/`. Esa entrada no se empaqueta: Vite solo construye `index.html`. La equivalencia de escenas entre la *server build* y un binario sin Wails (`tests/equivalencia/`, RF-103 de 003) se ejecuta con `wails3 task test:equivalencia`, también parte de `verify`. La ventana Wails real debe probar menús, DPI, teclado, cambio de tamaño, cierre con ediciones pendientes y servicios nativos. No sustituir esta evidencia por HTTP 200.
- En exportación comparar primero estructura y texto. Comparar después imágenes con fuentes y escala fijas. Justificar tolerancias y revisar cambios de referencias. Registrar cualquier diferencia entre escritorio y CLI.
- Seguridad incluye paquetes con rutas de escape, enlaces, recursos remotos incrustados, archivos truncados y contenido activo. Usar solo datos de prueba. Verificar que ningún documento obtiene acceso al puente nativo.
- Rendimiento usa datos reproducibles de al menos 1.000 elementos y miles de relaciones. Registrar semilla, densidad, etiquetas, hardware y repeticiones. Separar carga en frío, edición, desplazamiento, zoom, layout, exportación, memoria y cancelación. Definir presupuestos medibles con datos antes de aprobar el plan. No inventar porcentajes de cobertura.

## Desarrollo y procesos

En la primera ejecución autorizada, medir por separado escucha, primera petición, compilación y ventana útil. La guía de arranque pide investigar una escucha superior a 10 s y limitar la espera a 60 s. Probar por separado una edición Svelte y una Go. Registrar el tiempo del comprobador TypeScript y los archivos incluidos antes de ampliar exclusiones.

Limitar cada prueba a sus procesos y temporales. En Windows prever Job Object y comprobar primero si `golang.org/x/sys` ya figura en el grafo. Reservar su aprobación prevista al helper de pruebas. En otros sistemas controlar grupos de procesos propios. Confirmar salida y registrar cualquier huérfano. No vaciar cachés de usuario.

Registrar el caso fallido previo a la corrección y su repetición. Si falta un resultado, identificar caso, motivo y responsable. No actualizar capturas de referencia automáticamente para silenciar diferencias.

## Estrategia integral de testing para Wails y Svelte

Decisiones del 19-12-2026 en [CAMBIO-005](Historias.md#cambio-005--estrategia-de-pruebas), con los criterios del manual de preparación. No existe código ni herramienta instalada. Las versiones se fijan en el plan de 001. Las pruebas descritas son verificaciones futuras y ninguna se ha ejecutado.

### Clasificación y destinos

Aplicación local sin backend remoto, cuentas ni sesiones. Escritorio Wails y CLI comparten el núcleo Go. La primera versión verifica solo Windows x64 (TST-005 y DEC-022, con CON-007 y OUT-016 enmendados el 19-12-2026). Los escenarios de macOS y Linux de este documento quedan diferidos y sin soporte declarado hasta incorporar esos sistemas. Mantener el código portable: lo específico del sistema va en adaptadores con etiquetas de compilación y se compila al menos en la CI de seguridad.

| Riesgo alto | Funcionalidades | Motivo |
|---|---|---|
| Pérdida silenciosa de información | 002, 007, 010, 011, 015 | Guardado, conversiones con pérdida, regeneración, exportación y SQL de migración |
| Seguridad y privacidad | 011, 012, 013, 014, 016 | Exclusiones de perfil, rutas, credenciales, producción y política firmada |
| Concurrencia y obsolescencia | 003, 004, 010, 014 | Cancelación, respuestas tardías y lecturas programadas |

### Niveles y herramientas previstas

| Nivel | Herramienta | Alcance | Frecuencia |
|---|---|---|---|
| 0 · Estático | gofmt, go vet, golangci-lint, svelte-check, ESLint, TypeScript | Formato, tipos, imports y arquitectura | Bucle rápido por impacto |
| 1 · Unidad | `go test` con tablas, `t.TempDir`, `-race`, fuzzing nativo; Vitest | Dominio, parsers, validadores (VAL), políticas y adaptadores TS | Por lote |
| 2 · Componente | Vitest y Testing Library, bindings y `@wailsio/runtime` simulados | Estados de componentes Svelte | Al cerrar el lote |
| 3 · Integración | `go test` entre paquetes, SQLite temporal, auxiliar Rust real | Servicios Wails como adaptador fino, persistencia, exportación | Por impacto |
| 3 · Motores | `go test` con contenedores Docker (TST-006) | Conectores e introspección de SQL Server, PostgreSQL, MySQL y MariaDB | Cierre de 013–015 y cambio de conector |
| 4 · Aceptación | Pruebas derivadas de CA y EV | Comportamiento observable de cada spec | Cierre de historia |
| 5 · Extremo a extremo | Playwright contra la *server build* (TST-001) | Flujos críticos con servicios Go reales | Puertas acordadas |
| 5 · Interfaz aislada | Playwright con dobles enumerados | Respuestas tardías, errores raros | Por impacto; no es extremo a extremo |
| 6 · Nativo | Pruebas manuales guiadas en Windows | Ventana, menús, diálogos, DPI, instancia única (VAL-006), instalador y actualizador | Cierre de historia y publicación |
| 6 · Transversal | Accesibilidad automática y manual, regresión visual por tema, rendimiento | OUT-004, OUT-015, RNF-070 a RNF-072 | Puertas acordadas |

### Reglas de escritura y organización

- En el núcleo Go de `internal/` y en los contratos de servicios y bindings, la prueba va primero y debe fallar por el motivo esperado (TST-002). Fuera del núcleo, completar al cerrar el lote, salvo errores de producción, seguridad o pérdida de datos.
- Trabajar por lotes funcionales coherentes. No crear un test por archivo, función o componente. Priorizar comportamiento observable, contratos, errores y permisos.
- Localizar elementos por rol y nombre accesible. Usar `data-testid` solo si no basta. No sincronizar con esperas fijas.
- Inyectar reloj, zona horaria y semillas. Cubrir el cambio de hora de VAL-004.
- Probar la superficie expuesta: solo los servicios previstos, solo los métodos que usa la interfaz y rechazo de entradas manipuladas, rutas fuera de alcance, campos desconocidos (VAL-002) y tamaños excesivos (VAL-003).
- Comprobar que la regeneración de bindings deja el árbol sin cambios.
- Probar el registro con un manejador `slog` falso: código de evento correcto y ausencia de datos personales (LOG-001 a LOG-005).

### *Server build* y paquete distribuido

La *server build* compila con la etiqueta `server`, liga a loopback y usa un directorio de datos temporal por ejecución. Nunca apunta a datos o claves reales. Proteger con etiquetas el código solo de escritorio. Registrar qué compilación ejecuta cada prueba y sus diferencias con el paquete. Comprobar en cada publicación que el binario distribuido no contiene el servidor HTTP de pruebas.

### Fuzzing, mutación y cobertura

- Fuzzing nativo de Go en parsers de DBML, secuencias, BPMN y Mermaid, en decodificadores de manifiesto y perfiles y en el lector de `policy.json`. Los hallazgos pasan a `testdata/fuzz/` como regresiones.
- Mutation testing en piloto no bloqueante (TST-003) sobre el código cambiado de parsers, conversiones de 007, SQL de migración y detección destructiva de 015, política mínima de 016 y validadores VAL. Excluir bindings generados, configuración y registro. Cada superviviente genera una tarea. La conversión en puerta requiere datos del piloto y aprobación.
- Cobertura en una ejecución dedicada, con perfiles limpios en un directorio ignorado por Git. Sin umbral hasta disponer de línea base. Revisar especialmente las ramas de validación, errores, permisos y límites.

### Ejecución escalonada, evidencia y coste

- Mantener `verify:quick`, `verify:impact` y `verify` de las [puertas](docs/governance/quality-gates.md). Calcular impacto contra la base integrada y reutilizar evidencia válida.
- Registrar cada ejecución en `.local/verification/runs.jsonl`, excluido de Git, con base, comando, selección, resultado y duración.
- Medir con el benchmark de verificación en las puertas de cierre de historia o fase, con informes en `.local/benchmark/`. La plantilla se incorporará en la fase de arranque si existe.
- Una sola validación pesada a la vez. Una ejecución interrumpida no es evidencia.
- Una prueba intermitente se repite aislada antes de atribuir el fallo al cambio. Si persiste, se marca, se registra y se corrige o se pone en cuarentena con responsable y fecha.

### Preguntas abiertas sobre testing

- Versiones exactas de Playwright, Vitest, Testing Library, Gremlins, StrykerJS y testcontainers-go, e imagen de cada motor (plan de 001 y 013).
- Comportamiento de Wails 3.1.0 con campos desconocidos, instancia única y gestor de pánicos, sin verificar en piloto.
- Presupuestos de duración de cada suite y de la puerta completa, pendientes de la primera medición.
