# Ejecución · 007 Secuencias

Registro de la prueba primero (TST-002) y de las comprobaciones de la implementación. Windows 11 x64, Go 1.27.5. Copia aislada `plaza3`, rama `007-secuencias`, base 75fd9a9.

## Rojo previo y verde

| Fecha | Tareas | Comando | Resultado | Notas |
|---|---|---|---|---|
| 19-12-2026 | T004 | `go test ./internal/languages/sequence/` | FAIL: `undefined: Pos`, `Secuencia`, `SintaxisMermaid`, `ParticipanteActor`, `Paso`… | Rojo esperado: el modelo aún no existe. |
| 19-12-2026 | T004, T005 | `go test -race ./internal/languages/sequence/` | PASS | Verde: modelo con pasos ordenados, tipos, notas, fragmentos y activaciones reconstruidas (éxito, sobrantes ignoradas y abiertas al final). |
| 19-12-2026 | T010 (rojo) | `go test ./internal/languages/sequence/diagrams/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador de Diagrams sin escribir; casos del corpus `.seq` según R-007. |
| 19-12-2026 | T010 (verde) | `go test -race ./internal/languages/sequence/diagrams/` | PASS | Corpus `.seq`, palabra clave como participante, línea no reconocida con rango UTF-16 y recuperación, `end` suelto, bloque sin cerrar, tope de anidamiento. |
| 19-12-2026 | T008 (rojo) | `go test ./internal/languages/sequence/mermaid/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador Mermaid sin escribir. |
| 19-12-2026 | T009 (verde) | `go test -race ./internal/languages/sequence/mermaid/` | PASS | Corpus `.mmd` (tipos `@{type}`, flechas de mermaid 13, cajas, `rect`, numeración, título, comentarios), atajo `-` tras flecha (D875), errores y recuperación. |
| 19-12-2026 | T006 (rojo) | `go test ./internal/languages/sequence/plantuml/` | FAIL: `undefined: Analizar` | Rojo esperado: analizador PlantUML y filtro sin escribir. |
| 19-12-2026 | T007 (verde) | `go test -race ./internal/languages/sequence/plantuml/` | PASS | Corpus `.puml` (8 tipos de participante, flechas, `++`/`--`, `return`, notas en bloque, `group`, `ref`, divisor, retardo, cajas, estilos y colores), 9 casos hostiles con un diagnóstico por directiva, prueba de importaciones sin `os`/`net`/`syscall`, clases y actividad rechazados con la fuente intacta. |
| 19-12-2026 | T006, T008, T010 (fuzzing) | `go test -run=^$ -fuzz=FuzzAnalizar -fuzztime=30s` en `diagrams`, `mermaid` y `plantuml` | FAIL en `mermaid`: rango que parte una runa con `"\u2005\x85"` | `Lineas` buscaba el texto recortado con `strings.Index`, que encuentra el byte `\x85` dentro de U+2005. |
| 19-12-2026 | T006, T008, T010 (fuzzing, tras corregir) | ídem, 30 s cada uno | PASS (diagrams 2,0 M ejecuciones; mermaid y plantuml sin fallos) | Recorte por funciones de espacio; el caso queda como regresión en `testdata/fuzz`. |
| 19-12-2026 | T005-T010 | `golangci-lint run ./internal/languages/sequence/...` | 0 issues | — |
| 19-12-2026 | T011 (rojo) | `go test ./internal/languages/sequence/` | FAIL: `undefined: EscenaDe` | Rojo esperado: escena sin escribir. |
| 19-12-2026 | T011 (verde, escena) | `go test -race ./internal/languages/sequence/` | PASS | Geometría de v0.0.4, identificadores estables, opt y par distinguidos, tope REN-TOPE-SUPERADO. |
| 19-12-2026 | T011, T023 (rojo, adaptador) | `go test ./internal/languages/sequence/adaptador/` | FAIL: `undefined: Detectar`, `NuevoMotor`… | Rojo esperado: Motor, Lenguaje y fachada sin escribir. |
| 19-12-2026 | T012, T022 (rojo) | `go test ./internal/convert/sequence/` | FAIL: build failed (sin `adaptador` ni `Convertir`) | Rojo esperado: emisores, conversión e informe sin escribir. |
| 19-12-2026 | T011, T023 (verde) | `go test -race ./internal/languages/sequence/adaptador/` | PASS | Motor (`secuencias-go` 1) con escenas válidas, sin escena ante error de sintaxis o tipo no admitido, contexto cancelado; Lenguaje cumple `languages.Verificar` y corrige SEQ-FALTA-FIN; opt y par distinguidos en las tres sintaxis y conservados al reabrir (PAR-032). |
| 19-12-2026 | T012, T013, T014 (verde) | `go test -race ./internal/convert/sequence/` | PASS | Seis direcciones sobre 34 casos del corpus: participantes y orden iguales; cada construcción que cambia tiene aviso; resultado reanalizable sin errores. Matriz generada en `tests/corpus/secuencias/clasificacion.md` sin celdas «a confirmar». |
| 19-12-2026 | T022 (parcial) | ídem, `TestHuellaEstableYSensible` | PASS | Huella estable y sensible a la fuente; `ComprobarConfirmacion` rechaza con CNV-PERDIDAS-SIN-CONFIRMAR sin huella o con una ajena. |
| 19-12-2026 | T011-T014, T023 | `golangci-lint run ./internal/languages/sequence/... ./internal/convert/...` | 0 issues | — |
| 19-12-2026 | T016, T022 (rojo) | `go test ./services/ -run Conversion` | FAIL: `e.c.Conversion undefined`, `undefined: ConversionDTO` | Rojo esperado: servicio sin escribir. |
| 19-12-2026 | T016, T022 (verde) | `go test -race ./services/` | PASS | Previsualizar con avisos y línea de origen; Crear rechaza sin huella (CNV-PERDIDAS-SIN-CONFIRMAR) sin crear nada; con huella crea un documento nuevo y la fuente queda idéntica byte a byte; sin avisos no pide huella; revisión obsoleta, destino no válido, documento inexistente, origen con directiva hostil, documento DBML; recuperación tras corregir; campos desconocidos rechazados; prueba de superficie actualizada. |
| 19-12-2026 | T011, T016 (composición) | `go build ./... && go test -race .` | PASS | `main.go` registra el motor `secuencias-go`, el Lenguaje «secuencias» y `ConversionService`. `frontend/dist/index.html` vacío creado solo para compilar (ignorado por git). |
| 19-12-2026 | T016 (bindings) | `wails3 generate bindings -clean=true -ts -i` | 12 servicios, 45 métodos | Solo cambian `index.ts`, `models.ts` y el nuevo `conversionservice.ts`. |
| 19-12-2026 | T015 (rojo) | `go test ./internal/languages/sequence/` y `./internal/languages/sequence/adaptador/` | FAIL: `undefined: MatrizEdicion`, `OperacionEdicion`, `CambiarEtiqueta` | Rojo esperado: matriz y edición mínima sin escribir. |
| 19-12-2026 | T015 (verde) | `go test -race ./internal/languages/sequence/...` | PASS | Matriz de R-006 (8 operaciones, mover entre fragmentos no admitida con SEQ-EDICION-CAMBIA-ESTRUCTURA). Cambiar etiqueta en las tres sintaxis: un solo cambio dentro de la declaración, fuente idéntica fuera de él, modelo igual salvo la etiqueta, color conservado; rechazos de implícito, desconocido, salto de línea y fuente con errores. |
