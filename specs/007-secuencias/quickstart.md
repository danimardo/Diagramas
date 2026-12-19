# Guía de validación · 007 Secuencias

Fase 1 del [plan](plan.md).

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Analizadores | `go test ./internal/languages/sequence/...` y fuzzing por sintaxis | Corpus de las tres sintaxis con rangos. | CA-BASE-007 |
| 2 | Seis direcciones | Prueba de tabla sobre el corpus | Participantes, orden y construcciones conservadas coinciden; cada degradación o pérdida figura en el informe. | CA-108 |
| 3 | Matriz | Generación de la clasificación | Ninguna celda «a confirmar»; cada una enlaza su caso. | CA-109 |
| 4 | Cancelar | Integración | La fuente queda idéntica byte a byte. | CA-108 |
| 5 | Directivas | Unidad y monitor de accesos (Process Monitor) en Windows | Ninguna lectura de archivo, entorno ni red; un diagnóstico por directiva. | CA-111 |
| 6 | Tipo no admitido | Unidad | Diagramas de clases y de actividad: diagnóstico y fuente intacta. | CA-112 |
| 7 | Sin Java | Recorrido en un equipo sin Java | Abrir, editar, exportar y reabrir PlantUML; la configuración del motor no viaja. | CA-110 |
| 8 | Mutación | Gremlins sobre los emisores y el clasificador | Informe sin bloquear. | TST-003 |
| 9 | Interfaz | Playwright y Narrador | UI-TEST-035 a UI-TEST-039. | ui-spec |
