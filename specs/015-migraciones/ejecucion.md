# Ejecución · 015 Comparación y migraciones

Registro de prueba primero (TST-002) y de evidencias. Copia `.local/worktrees/plaza5`, rama `015-017-base`, base c1ac80a. Windows 11 Pro x64, Go 1.27.5.

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 21-12-2026 | T001 | Consulta de las páginas oficiales con WebFetch y `curl` (60 fuentes, en `data/equivalencias/fuentes.csv`) y `python data/equivalencias/derivar_pares.py` | 103 tipos, 480 filas de pares (371 equivalente, 75 con pérdida, 34 sin correspondencia) y 23 de DDL transaccional; 211 filas de pares y 6 de DDL con algún dato «sin verificar» | T021: 013 T002 consta hecha (`specs/013-conectores/tasks.md`, `docs/versiones.md`). Nada se ha probado contra servidores reales. Lo no comprobado está marcado, no inventado. |
| 21-12-2026 | T002 | — | **Pendiente del promotor** | Resumen para la revisión en [revision-equivalencias.md](revision-equivalencias.md). No se implementó nada que use las tablas (T006, T007, T010, T018 siguen abiertas). |
| 21-12-2026 | T003 (rojo) | `go test -count=1 -run Frontera ./internal/migrations/` con un `doc.go` provisional que importaba `internal/connectors` | FAIL: `internal/migrations depende de paquetes prohibidos: [diagramas/internal/connectors]` | Motivo esperado. La importación provisional se retiró. |
| 21-12-2026 | T003 (verde) | `go test -count=1 -run Frontera ./internal/migrations/` | ok | Prohíbe conectores, conexiones, credenciales y Wails, directos o transitivos. `TestFronteraDetectaRegresion` simula la regresión en memoria. |
| 21-12-2026 | T004 (rojo) | `go vet ./internal/migrations/` | FAIL: `undefined: Operacion` | Motivo esperado: el paquete no tiene tipos todavía. |
| 21-12-2026 | T005, T004 (verde) | `go test -count=1 -race ./internal/migrations/` y `golangci-lint run ./internal/migrations/` | ok; 0 issues | Orden topológico estable, dependencia externa satisfecha, entrada no válida, ciclos de claves de 2 y 3 tablas con claves diferidas, autorreferencia, ciclos de vistas, ciclo mixto, dependencias desconocidas con propagación a dependientes, repetibilidad sin modificar la entrada. |

## Decisiones por delegación

- **D-EJ-01 · Modelo de dependencias de T004.** `Dependencia{Operacion, Diferible}`: una dependencia a un identificador ausente del conjunto se da por satisfecha (el objeto ya existe en el destino); `Diferible` marca una clave foránea que puede crearse después. `Operacion.DependenciasDesconocidas` señala las operaciones que RF-063g manda a revisión manual.
- **D-EJ-02 · Ciclo resoluble.** Un ciclo se resuelve con claves diferidas solo si, al quitar las dependencias diferibles internas, no queda ningún ciclo. Si no, toda la componente va a revisión manual con el motivo `ciclo`. Una autorreferencia de clave foránea no es ciclo (va en la propia tabla).
- **D-EJ-03 · Dependientes.** Todo lo que depende de una operación en revisión, con cualquier tipo de dependencia, pasa a revisión con el motivo `depende-de-revision` (RF-063f).
- **D-EJ-04 · Datos de T001.** Los CSV y su generador viven en `data/equivalencias/`. El generador es una ayuda de edición, no parte del producto. No se aprobó nada: T002 sigue abierta.
