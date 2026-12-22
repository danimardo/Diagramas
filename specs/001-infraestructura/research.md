# Investigación · 001 Infraestructura

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), [ARCHITECTURE](../../ARCHITECTURE.md), [versiones](../../docs/versiones.md), [TESTING](../../TESTING.md) y documentación oficial de Wails v3 consultada mediante Context7 el 19-12-2026.

Cada entrada indica decisión, motivo y alternativas. Las marcadas **Pendiente del promotor** no se dan por aprobadas: se resuelven en la revisión del lote de planes y se recogen en la tabla final.

## R-001 · Versiones de la base

- **Decisión.** Usar las versiones exactas aprobadas en [versiones.md](../../docs/versiones.md): Wails y wails3 3.1.0, Go 1.27.5, Svelte 5.61.1, TypeScript 7.1.2, Vite 8.4.4, Tailwind CSS 4.3.5, @sveltejs/vite-plugin-svelte 7.3.3, svelte-check 4.8.1, Node.js 24.22.2 y npm 11.19.1.
- **Motivo.** Están aprobadas (pregunta 17, opción A) y cumplen CON-001 a CON-006.
- **Limitación.** El equipo tiene Go 1.25.3 y no tiene wails3. Instalar Go 1.27.5 y wails3 3.1.0 es una instalación que requiere autorización expresa en el arranque acompañado. No bloquea el plan; bloquea la implementación.

## R-002 · Decodificación de campos desconocidos en los bindings (VAL-002)

- **Hallazgo.** La documentación de Wails v3 describe la generación de bindings y la llamada a métodos con argumentos tipados, pero no documenta una opción de decodificación estricta. Lo habitual en Go (`encoding/json`) es ignorar los campos desconocidos.
- **Decisión.** Supuesto de trabajo: Wails 3.1.0 ignora los campos desconocidos. Primera tarea de implementación de 001: piloto que llama a un método con un DTO con un campo extra y registra el comportamiento real. Si los ignora, los métodos expuestos que deban rechazarlos reciben el DTO tipado y además una comprobación en el servicio: el adaptador TypeScript envía solo los campos del tipo generado y Go valida el contenido. Si la prueba demuestra que la extensión no llega a Go, se documenta que el rechazo de VAL-002 en bindings se garantiza por el tipo generado y por las pruebas de superficie, y se anota en el contrato.
- **Alternativa descartada.** Recibir `json.RawMessage` en todos los métodos y decodificar con `DisallowUnknownFields`: rechaza con certeza, pero pierde los tipos generados que exige el principio III. Se reserva como respaldo si el piloto muestra que un campo extra altera el resultado.

- **Resultado del piloto (19-12-2026, T005).** Comprobado en el código de Wails 3.1.0 (`pkg/application/bindings.go`, `BoundMethod.Call`): cada argumento se decodifica con `json.Unmarshal`, que ignora los campos desconocidos. Decisión por delegación: los DTO de entrada implementan `UnmarshalJSON` con un `json.Decoder` y `DisallowUnknownFields` sobre un tipo alias. Así se conserva el tipo generado (principio III) y Go rechaza el campo extra con `VAL-CAMPO-DESCONOCIDO`. El contrato mantiene «rechazar» (R1-28).

## R-003 · Instancia única (VAL-006)

- **Hallazgo.** Wails v3 ofrece `SingleInstanceOptions` con `UniqueID`, `EncryptionKey` opcional (AES-256-GCM), `OnSecondInstanceLaunch` y `AdditionalData`. La función recibe `SecondInstanceData` con `Args`, `WorkingDir` y `AdditionalData`.
- **Decisión.** Activar la instancia única con un `UniqueID` estable del producto. `OnSecondInstanceLaunch` entrega `Args` y `WorkingDir` a un validador Go puro de `internal/` que aplica VAL-006: rutas existentes, legibles y de tipo admitido; relativas resueltas desde `WorkingDir`; el resto se descarta y se registra por código, sin ruta. En 001 no hay tipos de documento admitidos todavía: el validador se construye con la lista vacía y 002 la amplía. Después restaura y enfoca la ventana principal.
- **Pendiente de piloto.** Comportamiento en Windows con la ventana minimizada y con la primera instancia en cierre. `EncryptionKey`: no aporta frente a otro proceso del mismo usuario y su clave tendría que vivir en el binario; no se usa.

- **Resultado del piloto (19-12-2026, T006).** En el código de Wails 3.1.0 (`pkg/application/single_instance.go`), `SingleInstanceOptions` tiene `UniqueID`, `OnSecondInstanceLaunch(SecondInstanceData)`, `AdditionalData`, `ExitCode` y `EncryptionKey`. `SecondInstanceData` lleva `Args`, `WorkingDir` y `AdditionalData`. Se usa `UniqueID = "app.diagramas.escritorio"` sin clave de cifrado. El caso de la primera instancia minimizada o en cierre se comprueba en el recorrido nativo de T042.

## R-004 · *Server build* para extremo a extremo (TST-001)

- **Hallazgo.** Wails v3 compila en modo servidor con `-tags server` y usa `application.ServerOptions{Host, Port}`. Ofrece las tareas `build:server` y `run:server` en el Taskfile de plantilla.
- **Decisión.** `Host` fijo `127.0.0.1` y puerto elegido por la prueba. El directorio de datos llega por una opción de la composición, nunca por la ruta real del usuario. El código exclusivo de escritorio (instancia única, ventanas, menús) va en archivos con `//go:build !server`. La comprobación del paquete busca en el binario distribuido la marca de compilación del modo servidor y falla si aparece.
- **Pendiente de piloto.** Qué símbolos o cadenas distinguen de forma fiable el binario de servidor en Wails 3.1.0. Se fija tras compilar ambos.

- **Resultado del piloto (19-12-2026, T007).** `pkg/application/application_server.go` lleva `//go:build server`, y las opciones de servidor (`ServerOptions`) existen en todas las compilaciones. El *host* por defecto es `localhost`; en bucle local Wails rechaza con 403 los `Host` que no sean locales, y `WebSocketAllowAllOrigins` es falso por defecto (mismo origen). La comprobación del paquete busca en el binario la cadena del arranque del modo servidor; la cadena exacta se fija al compilar ambos en T026.

## R-005 · Gestor de pánicos

- **Hallazgo.** `application.Options.PanicHandler` recibe `*application.PanicDetails` con `Time`, `Error`, `StackTrace` y `FullStackTrace`.
- **Decisión.** El gestor registra un evento del catálogo con código y operación, nunca el texto del error ni la pila completa en el registro general, porque pueden contener rutas o contenido. La pila se guarda solo en depuración y se sanea con LOG-005. La interfaz muestra un error recuperable. Pendiente de piloto: si un pánico en un método de servicio llega a este gestor o se devuelve como error al frontend.

- **Resultado del piloto (19-12-2026, T008).** `BoundMethod.Call` recupera el pánico de un método enlazado, llama a `PanicHandler` si existe y devuelve al frontend un `CallError` de tipo `RuntimeError` sin cerrar la aplicación. El gestor registra `PAN-CONTENIDO` con la operación y el origen, sin el texto del error.

## R-006 · Almacén de preferencias

- **Contexto.** [ADR-002](../../docs/adr/002-persistencia.md) asigna las preferencias a la base SQLite local. El `ui-spec` prevé el estado «Preferencias ilegibles» y VAL-002 exige conservar los campos desconocidos al reescribir.
- **Decisión propuesta. Pendiente del promotor (D-001-1).** Crear en 001 la base interna SQLite con modernc.org/sqlite v1.64.0, ya aprobado para 002 y 013, con un esquema versionado que en 001 solo tiene `preferencias(clave, valor)` y `esquema(version)`. 002 añade sus tablas con migraciones del esquema interno. Una clave desconocida se conserva porque solo se reescriben las claves modificadas.
- **Alternativa.** Archivo JSON de preferencias en 001 y paso a SQLite en 002: evita adelantar la dependencia, pero contradice ADR-002 y obliga a migrar un formato a los pocos meses.
- **Nota.** Las migraciones del esquema interno son de la propia aplicación y no afectan a CON-012, que se refiere a bases conectadas.

## R-007 · Rotación del registro (LOG-002)

- **Requisito.** Archivos de 10 MB, total de 200 MB y 14 días, lo primero que se alcance; continuar si no se puede escribir, avisar una vez y anotarlo al recuperar.
- **Decisión propuesta. Pendiente del promotor (D-001-2).** Implementación propia en `internal/logging`, como `io.Writer` para `slog.NewJSONHandler`. Se estima en un archivo con pruebas de tabla. Cubre el tope total y la retención por días, y el disco lleno queda bajo control propio.
- **Alternativa.** gopkg.in/natefinch/lumberjack.v2: conocida y con licencia MIT, pero limita por número de copias y no por tamaño total, y su mantenimiento es escaso. Habría que envolverla para cumplir el tope de 200 MB y el aviso único.

## R-008 · Idiomas (RF-069)

- **Decisión.** Sin biblioteca. Un catálogo de mensajes por idioma en `frontend/src/shared/i18n/` (es, en, pt, fr) con claves tipadas generadas del catálogo español, que es la referencia. Una prueba comprueba que los cuatro idiomas tienen las mismas claves. Go no traduce: devuelve códigos de error estables con parámetros y el frontend los presenta. La detección inicial usa el idioma de la interfaz de Windows, que Go lee y entrega en el arranque.
- **Alternativa descartada.** Bibliotecas i18n de Svelte: añaden una dependencia para algo que cubren un mapa tipado y `Intl`.

## R-009 · Apariencia y efectos del sistema (RF-092, RF-093)

- **Decisión.** Go lee en Windows el tema de las aplicaciones y el ajuste «Efectos de transparencia», y escucha sus cambios. Entrega ambos al frontend como evento del adaptador. Movimiento reducido: `prefers-reduced-motion` en la vista web y, si el piloto muestra que WebView2 no lo refleja, el ajuste «Efectos de animación» de Windows leído desde Go. Wails v3 emite un evento de cambio de tema en Windows; el piloto confirma su nombre en 3.1.0.
- **Ubicación.** Lectura en un adaptador con `//go:build windows`; en otros sistemas devuelve «sin preferencia» hasta incorporarlos (CON-007).

## R-010 · Sistema de diseño derivado (RF-091, DS-001 a DS-003)

- **Decisión.** Copiar el paquete de `F:\Apps\desigm-systems\becall-design-system` 1.14.0 a `frontend/src/design-system/` con nombre `@diagramas/design-system` y versión inicial 0.1.0. Pendiente de confirmar con el promotor la numeración (D-001-3). Excluir libro de marca, recursos gráficos, Poppins y nombres de BeCall. Registrar cada archivo copiado, modificado o excluido en `frontend/src/design-system/INVENTARIO.md`.
- **Fuentes.** Inter y JetBrains Mono en WOFF2 desde sus repositorios oficiales, con licencia OFL. La versión exacta y el hash se fijan al descargarlas en el arranque acompañado y se registran en versiones.md y en el inventario de ADR-011.
- **Comprobaciones sin dependencias nuevas.** Contraste: prueba Vitest que calcula la relación WCAG de cada par de tokens declarado en ambos temas. Literales: prueba Vitest que recorre `frontend/src/features` y `frontend/src/shared` y rechaza colores y medidas literales fuera de `design-system`. Marca: prueba que busca nombres y archivos de BeCall en el repositorio y en `frontend/dist`.

## R-011 · Herramientas de calidad

- **Decisión.** Las herramientas decididas en CAMBIO-004 y CAMBIO-005 entran en 001: golangci-lint v2, ESLint, Vitest, Testing Library para Svelte, Playwright, Gremlins, StrykerJS y Zod. Ninguna versión está comprobada en este plan. **Pendiente del promotor (D-001-4):** fijar cada versión exacta en el arranque acompañado tras comprobar la vigente y su licencia, y registrarla en versiones.md antes de instalar.
- **Zod (VAL-001).** Solo en formularios. En 001 lo usa Preferencias para dar el mensaje inmediato de un valor no admitido. Los casos compartidos viven en `tests/validation/casos-001.json` y se ejecutan contra Zod y contra Go.

## R-012 · Arranque y watchers

- **Decisión.** `wails3 task arrancar` con `scripts/arrancar.mjs` según ARCHITECTURE. La prueba portátil de exclusiones lee la configuración efectiva de Vite, TypeScript, Svelte, ESLint, Vitest y Playwright y comprueba los casos aceptados y rechazados descritos allí. Temporales en `.local/gotmp`.

## R-013 · Reglas de Go

- **Decisión.** Copiar `S:\Manuales\Spec Kit\Wails\prompts\Go_buenas_practicas.md` como `docs/go-buenas-practicas.md`, ajustarlo y enlazarlo desde ARCHITECTURE. Crear `.golangci.yml` de partida con los linters de la tabla de ARCHITECTURE. Un falso positivo pasa a revisión y se anota en el plan.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-001-1 | ¿Adelantar a 001 la base interna SQLite para las preferencias? | Sí, con esquema versionado y solo la tabla de preferencias (R-006). |
| D-001-2 | ¿Rotación propia o lumberjack? | Propia en `internal/logging` (R-007). |
| D-001-3 | Numeración inicial de `@diagramas/design-system` | 0.1.0, independiente del producto (R-010). |
| D-001-4 | Versiones de herramientas de calidad y fuentes | Fijarlas en el arranque acompañado tras comprobarlas y antes de instalar (R-011). |
| D-001-5 | Instalar Go 1.27.5 y wails3 3.1.0 en el equipo | Autorizar en el arranque acompañado, no ahora (R-001). |
