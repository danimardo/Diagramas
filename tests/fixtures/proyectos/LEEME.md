# Proyectos de prueba de 002

Generados con `go run tests/fixtures/proyectos/generar.go` desde la raíz (002 T002). El generador es determinista; no se editan a mano.

| Ruta | Uso |
|---|---|
| `ventas/` | Proyecto en carpeta con un documento DBML, una vista y una propiedad desconocida en el manifiesto (VAL-002). |
| `hostiles/valido.diagramas` | Mismo proyecto como paquete, para contrastar con los hostiles. |
| `hostiles/ruta-relativa-fuera.diagramas` | Entrada `../fuera.txt` (CA-097). |
| `hostiles/ruta-absoluta.diagramas` | Entrada con unidad y raíz (CA-097). |
| `hostiles/enlace-simbolico.diagramas` | Entrada marcada como enlace simbólico (CA-097). |
| `hostiles/mayusculas-duplicadas.diagramas` | Dos rutas que solo difieren en mayúsculas (CA-097). |
| `hostiles/entrada-excesiva.diagramas` | 10 MiB de ceros comprimidos: supera la relación 100:1 de R-004 (CA-097). |
