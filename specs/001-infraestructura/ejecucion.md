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
