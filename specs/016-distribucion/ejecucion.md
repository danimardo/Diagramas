# Ejecución · 016 Distribución y mantenimiento

Registro de la prueba primero (TST-002), de las comprobaciones y de las decisiones tomadas por delegación. Windows 11 x64, Go 1.27.5, wails3 3.1.0. Copia aislada `.local/worktrees/plaza2`, rama `016-distribucion`, base 1cba09d.

Ninguna prueba sale a Internet: la política y el actualizador se prueban con servidores locales `httptest` y claves Ed25519 efímeras generadas en memoria (`ed25519.GenerateKey`). Ninguna clave se escribe en disco ni en Git. Las claves de producción son T001 (reserva humana).

## Pruebas

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 20-12-2026 | T003, T028, T037 | `go test ./internal/policy/` | FAIL: `undefined: NuevoVerificador`, `ClavePublica`… | Rojo esperado: el verificador no existe. |
| 20-12-2026 | T004 | `go test -race ./internal/policy/` | PASS | Firma con clave vigente o anterior, clave desconocida y alteración rechazadas, campos nuevos ignorados, 256 KB, formato, SemVer (`1.2.0-beta` < `1.2.0`), monotonía, igual `emitida` con otro contenido, mínima que nunca baja, avisos acotados y en texto plano. Incluye `FuzzVerificar` (semilla). |
| 20-12-2026 | T005, T004 (copia local) | `go test ./internal/policy/` | FAIL: `undefined: AbrirGestor`, `ModoNormal`… | Rojo esperado: guarda y gestor sin implementar. |
| 20-12-2026 | T005, T004, T028 | `go test -race ./internal/policy/` | PASS | Modo restringido con permitidas y bloqueadas con motivo, trabajo en curso que termina y siguiente bloqueado, operación desconocida bloqueada, copia local reverificada al abrir, copia alterada descartada, rechazos que no cambian la vigente, política del instalador, archivo de 300 KB. |
| 20-12-2026 | T029 | `go test ./internal/policy/fetch/` | FAIL: `undefined: Opciones` | Rojo esperado. |
| 20-12-2026 | T029 | `go test -race ./internal/policy/...` | PASS | Servidor TLS local: descarga y `.sig`, rechazo de HTTP, 256 KB, plazo, sin red, 404, bucle de redirecciones y redirección a HTTP. |
| 20-12-2026 | T021 (prueba) | `go test ./internal/policy/` | FAIL: `undefined: FinSoporte` | Rojo esperado. |
| 20-12-2026 | T021 (prueba) | `go test -race ./internal/policy/...` | PASS | El fin de soporte no bloquea; bisiesto. |
| 20-12-2026 | T007 | `go test ./internal/inuse/ ./internal/platform/windows/` | FAIL: `undefined: Registrar`, `TipoCLI`, `winplat.BloquearExclusivo` | Rojo esperado. |
| 20-12-2026 | T007, T008 | `go test -race ./internal/inuse/ ./internal/platform/windows/` | PASS | Marca bloqueada = proceso vivo; marca sin bloqueo = resto borrado; archivos ajenos intactos; el propio PID excluido; al cerrar, la marca desaparece (`FILE_FLAG_DELETE_ON_CLOSE`). |
| 20-12-2026 | T009, T024, T025, T030 | `go test ./internal/updates/` | FAIL: `undefined: Canal`, `Version` | Rojo esperado: máquina de estados sin implementar. |
| 20-12-2026 | T009, T024, T025, T030 | `go test -race -count=3 ./internal/updates/` | PASS | Reloj simulado con `testing/synctest`: 30 s al primer byte, 30 s sin datos, dos intentos separados 60 s (120 s y 190 s exactos), recuperación al volver la red, espacio = paquete + 50 MB (frontera), firma errónea sin reintento, sin firma, solo resumen, algoritmo inesperado, firma corta, versión menor o igual, preliminar en estable, diferimiento de descarga e instalación con reanudación, progreso ≤ 1 cada 250 ms, cancelación, comprobación al arrancar, cada 24 h y reintento a 10 min, vuelta a estable ante 404, instalación automática opcional. El servidor local con el actualizador de Wails se prueba en el adaptador (T010). |

## Decisiones por delegación

| Fecha | Tema | Decisión | Motivo |
|---|---|---|---|
| 20-12-2026 | Copia local de la política | Se guardan los bytes firmados (`diagramas-policy.json` y `.sig`) y un `estado.json` en una carpeta propia de datos; al arrancar se vuelve a verificar la firma. Una copia que no verifica se descarta. | Fiel a RF-074 («conservar la última copia válida»): nada se cree sin firma. `internal/preferences` tiene claves fijas y está fuera de la zona de escritura de 016. |
| 20-12-2026 | Formato de `.sig` | Firma Ed25519 de 64 bytes en base64 (se admite también en bruto). | Coincide con la salida habitual de firma separada; la publicación es humana. |
| 20-12-2026 | Avisos (T037) | Solo tipos `seguridad` e `incompatibilidad`; como máximo 16; texto plano sin controles, espacios agrupados y 500 caracteres; versiones 64. Los tipos no previstos se descartan. | RF-074 limita los avisos a informativos; R2-35. |
| 20-12-2026 | Guardar en modo restringido | `OpTerminar` (guardar lo ya editado) sigue permitido; editar no. | RF-ACL-073: «proteger los cambios antes de aplicar el bloqueo». |
