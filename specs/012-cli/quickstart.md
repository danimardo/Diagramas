# Guía de validación · 012 CLI

Fase 1 del [plan](plan.md). Todas las pruebas se ejecutan sin sesión gráfica.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Lectura fuera de raíz | Integración con un enlace a otra carpeta | No se lee ni se modifica el destino. | CA-023 |
| 2 | Lote | 100 entradas y 6 errores; después `--fail-fast` | 94 y 6 identificados; parada tras el primero. | CA-024 |
| 3 | Destinos | Fallo al sobrescribir y políticas simultáneas | Destino conservado; código 2. | CA-025 |
| 4 | Incremental y ajeno | Recurso cambiado y SVG editado | Solo regenera lo afectado; conflicto conservado. | CA-026, CA-027 |
| 5 | Recorrido | Carpetas homónimas, borrador excluido y enlace | Sin ramas excluidas ni enlace seguido. | CA-028 |
| 6 | Multiformato | Fallo simulado de PDF | PNG y SVG válidos y tres resultados. | CA-029 |
| 7 | Nombres y colisiones | Tres `modelo.dbml` con `--flatten` | Nombres deterministas por estrategia; ningún destino compartido. | CA-030, CA-031 |
| 8 | Reproducibilidad | Dos perfiles y servidor limpio; la misma propiedad en seis fuentes | Equivalencia y orden de precedencia; las variables de entorno no influyen. | CA-047 |
| 9 | Frontera | `db inspect`, `compare` y `migrate` | Rechazo sin conexiones. | CA-066 |
| 10 | Política | Sin red: importar firmada, mínima inferior, versión beta | Códigos y salidas conservadas. | CA-075, CA-POLITICA-01, CA-131 |
| 11 | Estados y códigos | Un resultado de cada estado | Códigos 1, 3 y 0, y `--strict` con `--allow-partial` da 2. | CA-118, CA-ACL-071, CA-ACL-072 |
| 12 | Entradas y salidas | Caso de referencia por par | Todas sin pantalla; SQL y Draw.io de entrada, fallidos con motivo. | CA-119 |
