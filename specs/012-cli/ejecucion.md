# Ejecución · 012 CLI

Registro de la prueba primero (TST-002), de las comprobaciones, de las decisiones tomadas por delegación y de lo que queda abierto. Windows 11 x64, Go 1.27.5, Node 24. Copia aislada `.local/worktrees/plaza5`, rama `012-cli`, base `ed7f9d2` (`integracion-lote2`).

El motor de exportación de 011 (`internal/export`: pintor y consolidados) lo escribe otro agente. 012 define un puerto pequeño (`Exportador`, `internal/cli/exportador.go`) y lo prueba con un doble; las tareas que dependen del motor real quedan abiertas con lo que falta.

## Pruebas

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 21-12-2026 | T001, T021 | `go test ./cmd/diagramas-cli` | FAIL: «el binario diagramas-cli no existe o no usa internal/cli» | Rojo esperado: sin `main.go` el grafo de dependencias está vacío (sin la comprobación de existencia la prueba pasaba en vacío). |
| 21-12-2026 | T001, T021 | `go test ./cmd/diagramas-cli` | PASS | `go list -deps` (GOOS=windows) sin Wails, `services`, `internal/connectors`, `internal/credentials`, controladores ni `database/sql`. Prueba de control: `internal/projects` sí arrastra `database/sql`, de modo que la lista detecta lo prohibido. |
| 21-12-2026 | T002 | `go test ./internal/cli` | PASS | Las pruebas se escribieron antes que `opciones.go`, pero no se ejecutó una corrida roja separada (habría fallado por símbolos indefinidos). Cubre las cinco exclusiones de la tarea y otras 14 combinaciones inválidas, todas con código 2. |
| 21-12-2026 | T003 | `go test ./internal/cli` | FAIL: «diagramas-cli: sin implementar», código 2 | Rojo esperado para el despachador (`help`, `version`, errores a la salida de errores). |
| 21-12-2026 | T003 | `go test ./internal/cli ./cmd/...` | PASS | Ayuda generada de la tabla de órdenes; cada opción documentada existe en el analizador. |
| 21-12-2026 | T004 | `go test ./internal/cli` (sin `configuracion.go`) | FAIL: `undefined: Fuentes`, `OrigenPredeterminado` | Rojo esperado. |
| 21-12-2026 | T004 | `go test ./internal/cli` | PASS | Las seis fuentes se retiran una a una y gana la siguiente; los ajustes locales solo con `--use-local-settings`; siete variables de entorno con el nombre de las propiedades no cambian nada; la exclusión del perfil (RF-087) prevalece y da código 2 sin revelar contenido (CA-PERFIL-01). |
| 21-12-2026 | T005, T019 | `go test ./internal/cli` | PASS tras corregir 2 casos | Las pruebas de política (`politica_test.go`) se escribieron antes de `politica.go`; la primera corrida con la implementación falló en dos casos porque mi prueba importaba dos políticas con la versión ya inferior a la mínima. Se corrigió la prueba (versión 1.5.0), no el comportamiento: `policy import` por debajo de la mínima devuelve 4 según T019. No hubo corrida roja previa separada. |
| 21-12-2026 | T005, T019 | `go test ./internal/cli` | PASS | Importar política firmada sin red; mínima inferior posterior y política anterior sin bajar la vigente; firma ajena rechazada sin cambios; `policy refresh` contra un servidor TLS local (solo política y `.sig`, 2 peticiones; sin dirección y sin red: `POL-SIN-RED`, código 1); tabla de 8 órdenes por 4 estados (por encima, igual, por debajo, beta): por debajo solo `help`, `version`, `diagnostico`, `policy check` y `policy refresh` se atienden, el resto da 4 sin crear salidas; 2 antes que 4; convertir no refresca; política que no abre falla cerrada. |
| 21-12-2026 | T005 (diagnostico) | `go test ./internal/cli -run Diagnostico` | FAIL: «diagnostico aún no está disponible», código 1 → luego PASS | Informe sin variables de entorno ni rutas, instante en UTC, no sobrescribe. |
| 21-12-2026 | T006 | `go test ./internal/cli` | PASS | `db`, `compare` y `migrate` (con cualquier argumento) dan 2 con «Disponible solo en la aplicación de escritorio» antes de la política y sin tocar red ni credenciales (la CLI no importa conectores: T021). Cubierto por `TestOrdenesReservadas` y `TestParametrosInvalidosGanaAlCodigoDePolitica`. |
