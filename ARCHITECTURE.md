# Arquitectura de Diagramas

Diseño aprobado el 18-12-2026 y actualizado el 19-12-2026 con [CAMBIO-003 a CAMBIO-006](Historias.md#cambio-003--validación-tipos-y-configuración) y DEC-022, según la [constitución 2.1.0](.specify/memory/constitution.md). La estructura y las comprobaciones descritas son objetivos de construcción. El proyecto está en preparación documental. Consultar [PI-001](.specify/memory/product-intent.md), [Historias](Historias.md) y el [mapa de entregas](docs/governance/feature-map.md).

## Criterio de diseño

Arquitectos, programadores y equipos de BI y bases de datos necesitan consultar código, escena y diagnósticos al mismo tiempo. Una automatización necesita obtener el mismo resultado sin pantalla. Mantener una implementación de cada regla en Go y adaptadores específicos para cada entrada. Evitar un backend HTTP, procesos auxiliares permanentes, cuentas y sincronización. Una biblioteca de representación web se admite solo tras demostrar aislamiento, distribución y ejecución sin red.

~~~mermaid
flowchart TD
  V[Svelte 5] --> A[Adaptador TypeScript]
  A --> B[Bindings generados]
  B --> S[Servicios Wails]
  S --> U[Casos de uso Go]
  C[CLI] --> U
  U --> D[Documentos e historial]
  U --> M[Modelo y escenas]
  U --> X[Exportación]
  U --> E[Esquemas]
  X --> M
  F[Archivos y SQLite] -. implementan puertos .-> D
  R[Motores y lenguajes] -. implementan puertos .-> M
  K[Conectores y llaveros] -. implementan puertos .-> E
~~~

Las flechas indican dependencias de código. La raíz de composición conecta las implementaciones. Crear una interfaz pequeña donde el consumidor necesite sustituir una implementación, por ejemplo un lector de catálogo. Un tipo concreto basta para una transformación pura.

## Dónde colocar cada cambio

| Ruta prevista | Propietario y límite |
|---|---|
| `main.go`, `services/` | Composición de escritorio, registro mínimo en `application.Options.Services` y conversión de DTO. |
| `cmd/diagramas-cli/` | Argumentos, entrada y salida, códigos de proceso y cancelación. Arranca sin inicializar Wails. |
| `internal/documents/`, `internal/history/` | Fuentes, revisiones, guardado, restauración y sesión local. |
| `internal/diagrams/`, `internal/languages/` | Contrato de escena y capacidades de adaptadores DBML/ER, secuencia, BPMN y Mermaid. Mantener la sintaxis propia de cada lenguaje. |
| `internal/layout/`, `internal/rendering/`, `internal/export/` | Geometría, producción de escenas y codificación de salidas. |
| `internal/schema/`, `internal/connectors/`, `internal/credentials/` | Diferencias de esquemas y generación de SQL, lectura del catálogo y acceso opcional al llavero, respectivamente. |
| `internal/updates/` | Política y estados sin UI. El adaptador de escritorio invoca el actualizador. |
| `frontend/src/features/` | Componentes y estado por ventana y documento. Acceso a otra funcionalidad por su API pública. |
| `frontend/src/adapters/` | Único consumidor del runtime de Wails y de `frontend/bindings/`. Libera listeners al desmontar. |
| `frontend/src/shared/`, `frontend/src/design-system/` | Elementos reutilizados, temas y accesibilidad sin lógica de una funcionalidad. |
| `build/`, `Taskfile.yml`, `scripts/` | Configuración, iconos, instaladores y automatización. Fijar módulos en `go.mod` y `go.sum` y guardar el lockfile del frontend. |
| `tests/` | Pruebas entre módulos, datos sintéticos y paquetes reales. Las unitarias acompañan al código. |

**Permitido** — servicio → caso de uso de esquema → interfaz de catálogo. Adaptador ODBC → tipos públicos del esquema.  
**Prohibido** — dominio → Wails, CLI → ventana, componente → bindings, código compartido → funcionalidad concreta o generador de migraciones → conexión ejecutora. Un cambio transversal tiene un solo dueño y actualiza a sus consumidores.

## Consistencia y recuperación

| Límite y responsable | Garantía | Fallo que debe resolverse |
|---|---|---|
| Documento, 002 | La fuente guardada y el manifiesto gobiernan. La revisión identifica la base de edición. | Comparar al guardar, incluso en la CLI cuando corresponda. Si cambió el original, detener el reemplazo. La UI ofrece recargar, cancelar o confirmar sobrescritura. Una automatización devuelve error sin preguntar. |
| Proyecto, 002 | Carpeta y paquete conservan identificadores, fuentes, estilos y rutas relativas. | Preparar y validar antes de sustituir. Para varios archivos, registrar la operación recuperable y detectar cierres parciales. No prometer atomicidad entre archivos o con SQLite. |
| Sesión, 002 | SQLite transaccional local guarda historial, puntos, preferencias e índices. | Un índice se reconstruye. Si falla el historial tras guardar, comunicar qué se guardó y qué queda pendiente. No eliminar la última copia recuperable. |
| Edición, 004–010 | Cada cálculo lleva documento y revisión. Aplicar solo resultados vigentes. | Un error sintáctico conserva el texto. Marcar desactualizada la última escena válida. Mostrar diferencias y pedir confirmación antes de regenerar. |
| Procesamiento, 003 y 011–012 | Una entrada produce un resultado o diagnóstico identificable. | Cancelar libera archivos y temporales. Informar éxitos y fallos por archivo sin declarar válido un lote incompleto. Definir colisiones y códigos exactos en el contrato. |
| Esquema, 013–015 | El conector lee metadatos. El comparador recibe instantáneas y genera texto. | Un catálogo parcial indica datos desconocidos. No deducir eliminaciones. Cerrar conexión y liberar secretos ante timeout. |
| Política, 016 | Solo aumenta la mínima tras verificar su firma. | Ignorar JSON inválido y conservar la última mínima válida. Una versión inferior pone el escritorio en modo restringido (RF-130). La CLI termina con error específico. |

Las operaciones largas aceptan cancelación y un identificador de operación. Distinguir aceptación de finalización. El resultado final consultable prevalece sobre eventos de progreso tardíos, duplicados o perdidos. Acordar límites y reintentos por operación en su plan. No repetir escrituras a ciegas.

## Frontera nativa y seguridad

Inventariar ventanas, servicios, métodos exportados y eventos antes de registrar cada servicio. Documentar nombre, DTO de entrada y salida, permisos, errores estables, versión, orden y cancelación. Generar TypeScript con `wails3 generate bindings -ts` y comprobar que la regeneración deja el árbol sin cambios. Probar DTO reales en ambas direcciones. Validar en Go incluso si Svelte ya validó.

Go decide en cada frontera: métodos expuestos, archivos, configuración, argumentos de otra instancia, importaciones y red (VAL-001). Zod solo valida formularios para dar mensajes inmediatos y nunca sustituye la validación en Go. Cada frontera declara su política de campos desconocidos (VAL-002) y sus topes de tamaño, número de elementos y rango (VAL-003). Superarlos devuelve un error identificable sin modificar el original. El escritorio se ejecuta como instancia única: la segunda instancia solo reenvía archivos, que Go trata como entrada no confiable (VAL-006). El comportamiento de Wails 3.1.0 con campos desconocidos, instancia única y pánicos está sin verificar en piloto.

La *server build* (`-tags server`) existe solo para las pruebas de extremo a extremo con servicios Go reales (TST-001). Liga a loopback, usa datos temporales por ejecución y no entra en el paquete distribuido. Lo que solo existe en escritorio se protege con etiquetas de compilación. Cada publicación comprueba que el binario no contiene el servidor de pruebas.

Aplicar CSP restrictiva, navegación y destinos explícitos. No cargar iframes ni HTML o SVG no confiable con acceso al puente. Aislar el renderizado de contenido externo, impedir referencias remotas implícitas y limitar recursos. Validar enlaces, rutas absolutas, escapes, colisiones y tamaños al extraer. Separar configuración, datos, caché y registros por usuario y plataforma, fuera del ejecutable. Proteger también historial y volcados. Ningún secreto en Vite, SQLite, diagnósticos o repositorio.

## Convenciones

- Go ≥1.26 fijado en el módulo. Paquetes por responsabilidad, nombres concretos, interfaces del consumidor, errores con contexto y `errors.Is` o `errors.AsType`. Devolver errores al llamador. Reservar la salida del proceso para la raíz CLI.
- Pasar `context.Context` primero en operaciones cancelables. Definir propietario, fin y espera de cada goroutine. Sin estado global mutable sin sincronización. Usar `os.Root` para confinar rutas cuando corresponda, `log/slog` con identificadores sin contenido sensible y consultas parametrizadas. Probar con `t.Context()` y directorios temporales.
- Svelte 5 con `$props`, `$state` y `$derived`. Reservar `$effect` para interacción externa con limpieza. TypeScript estricto sin `any`, aserciones `as` ni supresiones. Validar valores desconocidos. Tailwind v4 con tema CSS. Importar iconos por rutas públicas.
- Usar `application.New` y servicios de Wails v3. No introducir APIs de v2, SvelteKit, SSR, Server Actions ni servidor Node en producción. Incrustar `frontend/dist`. No importar en bloque el paquete privado de diseño ni sus adaptadores Tauri.
- Registrar solo con `log/slog` inyectado, a través de un envoltorio que admite eventos de un catálogo con código estable, nivel por código y campos permitidos (CAMBIO-004). Los errores del frontend llegan por un binding que valida código y campos contra el catálogo. Un identificador de operación cruza los bindings. Cada error se registra una vez, en la frontera. Los pánicos se contienen y se registran. `ReplaceAttr` actúa como segunda red. Las rutas se normalizan según LOG-005.
- La interfaz usa `@diagramas/design-system`, derivado de `@becall/design-system` 1.14.0 sin material de marca (DS-001). Solo tokens y componentes del sistema, sin colores ni medidas literales. Paleta «D · Pizarra y teja» (DS-002), Inter y JetBrains Mono incluidas en el paquete (DS-003), vidrio en paneles con lienzo, editor y tablas opacos (DS-004) y selector Sistema, Claro y Oscuro (DS-005).

### Reglas de Go y su comprobación

Al crear el proyecto en 001, copiar aquí la guía de buenas prácticas de Go de la biblioteca, que está fuera del repositorio en `S:\Manuales\Spec Kit\Wails\prompts\Go_buenas_practicas.md`. Ajustarla al proyecto, conservar sus identificadores y fijar en el plan las versiones de Go y golangci-lint v2, junto con el `.golangci.yml` de partida. Hecho en 001 T024: la guía ajustada está en [docs/go-buenas-practicas.md](docs/go-buenas-practicas.md) y la configuración en [.golangci.yml](.golangci.yml). Una regla que genere falsos positivos baja a revisión y se anota en el plan, nunca se desactiva en silencio.

| Grupo | Reglas | Comprobación |
|---|---|---|
| Paquetes y nombres | P1–P9. `internal/`, sin `util` ni `common`, dominio sin Wails | Compilador, test de imports o depguard, revive y revisión |
| Errores | E1–E12. `%w`, `errors.Is` y `errors.AsType`, errores estables hacia el frontend | errcheck, errorlint, staticcheck, nilerr, test de contrato y revisión |
| Interfaces | I1–I8. Interfaces del consumidor y receptores coherentes | Compilador, revive, govet y revisión |
| Concurrencia | C1–C16. `context` primero, goroutines con dueño y sin `time.Sleep` | `go test -race`, `testing/synctest`, govet, contextcheck y revisión |
| Diseño de funciones | F1–F10. Retorno temprano, `defer`, sin globales ni `init` | revive, gocritic y revisión |
| Modernización | M1–M12. Go reciente y `os.Root` | modernize, intrange, usetesting, `go fix` y gosec |
| Tests | T1–T12. Tablas, `t.TempDir`, `t.Context`, fuzzing y `-race` | thelper, usetesting, `go test -fuzz` en tarea separada y revisión |
| Registro | L1–L6. Solo `slog` y eventos del catálogo | forbidigo o depguard, sloglint y test de redacción |
| Seguridad | S1–S13. Entrada del binding, `os/exec` sin shell y rutas | gosec, `govulncheck` con aprobación, test con `../` y casos hostiles |
| Formato | — | gofumpt, goimports o gofmt |

## Desarrollo y distribución

Diseñar `wails3 task arrancar` con `scripts/arrancar.mjs` y un único `wails3 dev` en primer plano. Resolver rutas desde el script, serializar por copia y compartir URL de Vite en loopback con `strictPort`. Ante conflicto, actualizar todos los consumidores antes del reintento acotado. Comprobar propiedad por ejecución, ruta y proceso antes de detener descendientes propios. Cerrar ordenadamente, verificar salida y fallar si la propiedad es incierta. Nunca terminar todos los procesos Node o Go.

La primera versión se distribuye y verifica solo en Windows x64 (DEC-022 y CON-007). El dominio, los casos de uso y la CLI no usan atajos exclusivos de Windows. Lo específico del sistema, como rutas de datos, llavero, instancia única, instalador y actualizador, vive en adaptadores con etiquetas de compilación. La CI de seguridad compila además para macOS y Linux para detectar roturas de portabilidad, sin declarar soporte. macOS Apple Silicon y Linux x64 se validarán cuando se incorporen.

Delimitar watchers, compilación y pruebas antes de arrancar. Excluir salidas y worktrees ajenos sin omitir bindings o recursos consumidos. En 001, antes del primer arranque, añadir al grupo rápido una prueba portátil sobre la configuración efectiva de Vite, TypeScript, Svelte, ESLint, Vitest y Playwright. Debe rechazar una copia anidada como `.local/worktrees/otra/frontend/src/App.svelte` y una salida generada, y aceptar una fuente activa, una prueba válida y los bindings y recursos requeridos. Simular en memoria la retirada de la exclusión para demostrar que la prueba detecta la regresión. Registrar la primera medición de escucha, primera petición, compilación y ventana útil. Investigar si la escucha supera 10 s. Mantener temporales en `.local/gotmp`, cachés Go por usuario y limpieza limitada a artefactos propios. El futuro README presentará el producto, capturas verificadas, plataformas, instalación, uso de escritorio y CLI, licencias y desarrollo mediante enlaces relativos.

Consultar [pruebas](TESTING.md), [distribución y seguridad](docs/governance/security-maintenance.md) y [riesgos](docs/governance/risks.md). La evolución a otros motores requiere una necesidad aprobada y evidencia de que los adaptadores actuales no bastan.

## Registro de decisiones

- [ADR-001 · Núcleo Go compartido](docs/adr/001-nucleo.md)
- [ADR-002 · Persistencia híbrida](docs/adr/002-persistencia.md)
- [ADR-003 · Dos representaciones de proyecto](docs/adr/003-proyectos.md)
- [ADR-004 · Credenciales opcionales del sistema](docs/adr/004-credenciales.md)
- [ADR-005 · Conflictos al guardar](docs/adr/005-conflictos.md)
- [ADR-006 · Renderizado híbrido intercambiable](docs/adr/006-renderizado.md)
- [ADR-007 · Sincronización bidireccional](docs/adr/007-sincronizacion.md)
- [ADR-008 · Historial persistente y restauración](docs/adr/008-historial.md)
- [ADR-009 · Controladores nativos y ODBC](docs/adr/009-conectores.md)
- [ADR-010 · Instalación y actualización firmada](docs/adr/010-distribucion.md)
- [ADR-011 · Calidad y vigilancia continua](docs/adr/011-calidad.md)
- [ADR-012 · Coordinación en Claude Code](docs/adr/012-coordinacion.md)
