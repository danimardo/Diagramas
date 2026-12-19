# Ejecución · 001 Infraestructura

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5, wails3 3.1.0.

## Rojo previo

| Fecha | Tareas | Comando | Resultado | Motivo esperado |
|---|---|---|---|---|
| 19-12-2026 | T009, T010, T011, T012, T013 | `go test ./internal/...` | FAIL: `undefined: Migracion`, `Abrir`, `ErrIlegible`, `NuevoFijo`, `Nuevo`… en clock, instance, logging, storage y validation | Los paquetes aún no implementan el contrato que fijan las pruebas. |
| 19-12-2026 | T014 | `go test ./internal` | PASS | Prueba de frontera: pasa sin código porque `internal/` no importa Wails. Se comprobó que falla añadiendo temporalmente una importación de Wails. |
| 19-12-2026 | T014 (comprobación) | `go test -count=1 ./internal` con `internal/tmpprueba` importando Wails | FAIL: «internal/ depende de Wails» | Confirma que la prueba de frontera detecta la dependencia. El paquete temporal se borró. |
| 19-12-2026 | T020 | `go test ./internal/platform/windows` | FAIL: `undefined: AparienciaSistema`, `RutasDesde`, `IdiomaSistema` | Adaptador de Windows sin implementar. |
| 19-12-2026 | T032 | `go test ./internal/preferences` | FAIL: `undefined: ResolverIdioma`, `Abrir`… | Caso de uso sin implementar. |
| 19-12-2026 | T021, T035, T048 | `go test ./services` | FAIL: `undefined: Registrados`, `NuevoAplicacion`, `CambioPreferenciaDTO`… | Servicios sin implementar. |
| 19-12-2026 | T030 | `npx vitest run` en `frontend/` | FAIL: menciones de la marca en `buttons/types.ts`, `forms/types.ts` y los CSS; falta `INVENTARIO.md`; contraste del vidrio sutil sobre texto claro en tema oscuro 3,63 < 4,5 | Derivación aún sin limpiar ni documentar, y opacidad sutil insuficiente en oscuro (UI-DEU-004). |

| 19-12-2026 | T033 (Zod) | `npx vitest run src/shared` | FAIL: «Failed to resolve import ./contratos» | Contratos de Zod sin escribir. Los mismos casos en Go (`TestCasosCompartidos`) pasan sobre `preferences.Validar` ya existente. |
| 19-12-2026 | T036 | `npx vitest run src/shared/i18n` | FAIL: «Failed to resolve import ./index.svelte» | i18n sin implementar. |
| 19-12-2026 | T037 | `npx vitest run src/shared/focus` | FAIL: «Failed to resolve import ./index» | Gestor de foco sin implementar. |
| 19-12-2026 | Apariencia y estado (T038, T039) | `npx vitest run src/shared/apariencia.test.ts src/shared/estado.test.ts` | FAIL: módulos inexistentes | Sin implementar. |
| 19-12-2026 | T051 | `go test ./services` | FAIL: `d.DesdeProceso undefined` | ARR-VENTANA-UTIL aún no se emitía. |

## Verde

| Fecha | Tareas | Comando | Resultado |
|---|---|---|---|
| 19-12-2026 | T031 | `npx vitest run` y `npx svelte-check --fail-on-warnings` en `frontend/` | 8 de 8 pruebas; 0 errores y 0 avisos. Vidrio sutil en oscuro subido a 0,66. |
| 19-12-2026 | T033, T036, T037, T038, T039, T051 | `npx vitest run`, `svelte-check`, `npm run build`, `go test -count=1 . ./internal/... ./services` | 55 pruebas de Vitest; 0 errores de tipos; compilación correcta; Go en verde. |
| 19-12-2026 | Revisión en navegador (no nativa) | *server build* en 127.0.0.1:34115 con datos temporales, Playwright 1366×800 | Ventana vacía, Preferencias con Ctrl+,, tema oscuro al momento, idioma inglés conservado tras recargar. No sustituye a T040 ni a los recorridos nativos de T041. |
| 19-12-2026 | T024 | `golangci-lint run ./...` y `--build-tags server .` (v2.16.0) | 0 incidencias. La configuración de partida dio 26 (errcheck, gosec, govet shadow, noctx, intrange, modernize); 7 se corrigieron con `--fix` limitado a intrange y modernize, el resto a mano o con `//nolint` justificado. |
| 19-12-2026 | T025, T027 | `npx eslint .` y `npx vitest run` | ESLint sin errores; la regla de frontera rechazó una importación temporal de bindings desde `src/shared` (archivo borrado). Prueba de watchers en verde, incluida la retirada simulada de `.local` y `dist`. 62 pruebas. |
| 19-12-2026 | T049 (rojo) | `go test -tags server -run 'Proteccion\|Secreto' .` | FAIL: `undefined: proteger`, `undefined: secretoDeEntorno`. | Protección de la *server build* sin implementar. |
| 19-12-2026 | T049 (verde) | ídem | ok. Sin secreto, con secreto erróneo u otro `Origin`: 403. Canje del secreto por cookie HttpOnly SameSite=Strict. `WebSocketOriginPatterns` solo 127.0.0.1 y `WebSocketAllowAllOrigins` en falso (nombres contrastados en `pkg/application/application_options.go` de Wails 3.1.0). |
| 19-12-2026 | T028, T040 | `wails3 task test:e2e` (Playwright 1.66.0, canal msedge, *server build* con secreto y datos temporales por ejecución) | 8 de 8: T049 de extremo a extremo, UI-TEST-001 a 006 y el indicador de depuración. Primera ejecución: 4 fallos de la propia prueba (texto de búsqueda ambiguo, radios ocultos, alfa en `color(srgb …)`, anillo de foco dibujado en el contenedor), corregidos sin tocar el producto. Límites: es una prueba de navegador, no nativa (T041). El Windows del equipo tiene la transparencia desactivada, así que UI-TEST-002 solo observa el paso a opaco desde un estado ya opaco (anotación «limitación»). UI-TEST-004 usa el texto del buscador como contenido del usuario; el caso con documento llega con 002. |
| 19-12-2026 | T026 | `wails3 task verify` | Verde en 74 s: gofmt, go vet en ambas compilaciones, golangci-lint 0 incidencias, pruebas Go, svelte-check, ESLint, 62 pruebas de Vitest, bindings regenerados sin cambios, 8 pruebas de extremo a extremo y paquete sin modo servidor. Rojo de `verify:paquete` comprobado sobre el binario de servidor: `-tags=server` y 2 apariciones de `DIAGRAMAS_SECRETO`, frente a 0 en el paquete. Primera pasada roja por 4 hallazgos de gosec en `servidor_pruebas.go`, corregidos o justificados con `//nolint`. |
| 19-12-2026 | T029 | `gremlins unleash ./internal/validation` y `npx stryker run` | Piloto no bloqueante: Gremlins 50 % de eficacia; Stryker 80,20 %. Detalle en `docs/mediciones/calidad.md`. |
| 19-12-2026 | T047 (rojo) | `go test -run Acotad ./internal/logging` | FAIL: `clave hostil "a b" registrada como a b`; `extensión hostil registrada como .exemalo`. | Solo `codigoRecibido` estaba acotado. |
| 19-12-2026 | T047 (verde) | `go test -count=1 ./internal/logging` | ok. `clave` y `extension` acotadas a `[A-Za-z0-9._-]{1,32}`; contrato actualizado. |
| 19-12-2026 | T048 | — | Resuelto con T005 y T035 (R-002): `UnmarshalJSON` estricto en `CambioPreferenciaDTO`; `TestCampoDesconocidoRechazado`. Sin cambio adicional. |
| 19-12-2026 | T050 | — | Resuelto al fijar TypeScript 6.0.3 por delegación (`docs/versiones.md`): svelte-check, ESLint y Vitest pasan sobre los componentes Svelte 5 estrictos del proyecto. |
| 19-12-2026 | T052 | `go test -count=1 -run Ilegible ./internal/preferences` | ok a la primera. La prueba «preferencias ilegibles, historial intacto» se añadió después de implementar T034, así que no hay rojo propio: protege frente a regresiones. `data-model.md` actualizado. |
| 19-12-2026 | T042 | `node scripts/arrancar.mjs` | Escucha a los 45 404 ms, compilación previa incluida (Vite listo en 1058 ms); primera petición en 8 ms; ventana útil a los 1682 ms del inicio del proceso. Detalle en `docs/mediciones/arranque.md`. El script se detuvo por su PID propio. |
| 19-12-2026 | T043 | Clon de solo lectura de dquinteros/diagrams en `v0.0.4` (`git rev-parse` = 093a4f9) y lectura del código | 31 de 31 filas Contrastadas, con evidencia por archivo en `paridad-v0.0.4.md`. Ninguna exclusión propuesta. Tres hallazgos sin fila (diagramas de arquitectura, `opt` y `par`, extras del editor ER) se elevan al promotor. Límite: contraste estático, sin compilar la referencia; la verificación ejecutada es de 017. |
| 19-12-2026 | T046 | `wails3 task verify` sobre f39e946, Windows 11 Pro 26300 x64, Go 1.27.5, Node 24.22.2, wails3 3.1.0 | Verde en 56 s: gofmt; go vet y golangci-lint en ambas compilaciones (0 incidencias); pruebas Go; svelte-check 0 errores; ESLint; 62 pruebas de Vitest; bindings sin cambios; 8 pruebas de extremo a extremo; paquete sin modo servidor. Registro en `.local/verify-T046.txt`. Límites: no incluye los recorridos nativos con Narrador (T041, reserva humana) ni la firma y publicación. Falta el menú nativo «Ayuda › Preferencias» del ui-spec (T2), que no tiene tarea en `tasks.md`: se eleva al promotor. |
