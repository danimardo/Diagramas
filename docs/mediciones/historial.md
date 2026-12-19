# Mediciones del historial y de los topes de apertura

Medición de 002 T034 para D-002-1 (deshacer persistente) y D-002-2 (topes de apertura de R-004). No es una puerta; confirma o ajusta las cifras antes de cerrar 002.

- **Base.** Rama `002-proyectos`, sobre cf36c3e más los cambios de T034, sin confirmar.
- **Sistema.** Windows 11 Pro 26300, Go 1.27.5, disco local NTFS con el antivirus del sistema activo.
- **Comandos.**
  - `DIAGRAMAS_MEDIR=1 go test -count=1 -run TestMedirDeshacer -v ./internal/history`
  - `DIAGRAMAS_MEDIR=1 go test -count=1 -run TestMedirPaquetes -v ./internal/projects`
- Las pruebas se omiten sin la variable, así que no pesan en `verify`.

## D-002-1 · Deshacer persistente

Corpus: un documento DBML generado de 64 KiB, 1 MiB y 4 MiB. Se registran 500 grupos (el tope de D-002-1), cada uno con una línea distinta cambiada, y después se deshacen 50.

| Documento | Registrar un grupo (media) | Deshacer un paso (media) | Tamaño lógico de los contenidos | Base en disco |
|---|---|---|---|---|
| 64 KiB | 8,7 ms | 6,9 ms | 32,9 MB | 3,1 MB |
| 1 MiB | 11,1 ms | 11,3 ms | 525,4 MB | 21,9 MB |
| 4 MiB | 17,7 ms | 18,1 ms | 2 101,4 MB | 81,3 MB |

### Lectura

- La latencia por grupo y por paso de deshacer se mantiene por debajo de 20 ms hasta 4 MiB. D-002-1 (500 grupos, 90 días, contenidos completos deduplicados) se confirma.
- **Hallazgo.** El tope global de 1 GB (RF-009) contaba el tamaño lógico (`contenido.tamano`). Con un solo documento de 4 MiB, el deshacer ya suma 2,1 GB lógicos aunque ocupe 81 MB en disco. La purga por espacio se habría disparado siempre y habría vaciado los puntos automáticos sin necesidad.
- **Ajuste (decidido por delegación).** El tope cuenta los bytes almacenados (comprimidos), `sum(length(datos))`, que es el espacio que RF-088 muestra al usuario. Prueba `TestTopeCuentaBytesAlmacenados`: roja con el cálculo anterior y verde con el nuevo. Las pruebas de retención por espacio usan ahora datos aleatorios, incompresibles.
- Se conservan los 20 borradores más recientes por documento (`Limites.BorradoresPorDocumento`), y el deshacer cuenta dentro del tope porque sus contenidos están en la misma tabla.

## D-002-2 · Topes de apertura

| Caso | Paquete | Validar | Extraer | Pico de heap |
|---|---|---|---|---|
| 19 999 entradas de 4 KiB más el manifiesto (tope de 20 000) | 84,9 MB | 1,04 s | 29,4 s | 20 MiB |
| 1 entrada de 256 MiB (tope por entrada) | 268,5 MB | 0,23 s | 0,68 s | 1 MiB |

### Lectura

- La validación recorre todo el paquete descomprimiendo de verdad y no pasa de 20 MiB de heap. Los topes no comprometen la memoria.
- Extraer 20 000 entradas tarda unos 30 s. El coste lo pone crear archivos en NTFS con el antivirus activo, cerca de 1,5 ms por archivo, no la validación ni la descompresión. Las cifras de R-004 se confirman. Recomendación para la interfaz (sin cambio de requisitos): mostrar progreso al abrir paquetes con muchas entradas.
- Sin medir: el tope de 2 GiB descomprimidos en total. Generarlo exige escribir 2 GiB en el disco temporal. La validación es lineal, como muestra el caso de 256 MiB (0,9 s por GiB entre validar y extraer), así que se espera en torno a 2 s más la creación de archivos.
- La medición en bruto queda en la salida de las pruebas; no se guarda en Git.
