# Guía de validación · 001 Infraestructura

Fase 1 del [plan](plan.md). Escenarios que demuestran 001 de extremo a extremo. Ningún comando existe todavía: se crean en las tareas de 001. No ejecutar antes de la autorización del arranque acompañado (D-001-5).

## Requisitos previos

- Windows 11 x64, Go 1.27.5 y wails3 3.1.0 instalados con autorización. Node.js 24.22.2 y npm 11.19.1.
- Perfil de usuario de prueba o directorio de datos temporal. Nunca el perfil real.
- Red desconectada para los escenarios sin red.

## Escenarios

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Comprobación rápida | `wails3 task verify:quick` | Formato, análisis estático, prueba de exclusiones de watchers y pruebas focalizadas en verde. | ARCHITECTURE |
| 2 | Bindings estables | `wails3 generate bindings -ts` en copia limpia y `git status` | Árbol sin cambios. | Contratos |
| 3 | Superficie expuesta | `go test ./services/...` | Los métodos registrados coinciden con [servicios](contracts/servicios.md). | VAL-002 |
| 4 | Casos compartidos Zod y Go | `go test ./internal/preferences/...` y `npm run test -- validacion` | Mismo veredicto en ambos para `tests/validation/casos-001.json`. | VAL-001 |
| 5 | Registro | `go test ./internal/logging/...` | Límites de 10 MB, 200 MB y 14 días; disco lleno simulado sin fallo de la operación; rutas sembradas normalizadas. | LOG-002, LOG-005 |
| 6 | Extremo a extremo | `wails3 task test:e2e` contra la *server build* | Cambiar idioma, apariencia y efectos con servicios Go reales; las preferencias persisten en el directorio temporal. | TST-001 |
| 7 | Paquete sin servidor | `wails3 task verify:paquete` | El binario de escritorio no contiene el modo servidor. | TST-001 |
| 8 | Marca y contraste | `npm run test -- design-system` | Ningún recurso de BeCall; todos los pares de tokens cumplen 4,5:1 o 3:1; ningún literal fuera del sistema. | CA-091 |
| 9 | Ventana nativa | Recorrido manual guiado | Sin red ni ratón: arrancar, cambiar idioma, tema y efectos, volver al documento con foco visible. Narrador lee cada control. | CA-094, FOUT-001 |
| 10 | Tema del sistema | Recorrido manual guiado | Con Sistema elegido, cambiar el tema de Windows: la ventana cambia sin perder foco. Con Oscuro elegido y reinicio, sigue oscuro. | CA-092, UI-TEST-001 |
| 11 | Transparencia | Recorrido manual guiado | Desactivar «Efectos de transparencia» en Windows: paneles opacos y operativos. | CA-093, UI-TEST-002 |
| 12 | Instancia única | Recorrido manual guiado | Abrir una segunda instancia con argumentos: la primera se enfoca, registra recuentos y no ejecuta nada. | VAL-006 |
| 13 | Preferencias ilegibles | Dañar la base de preferencias en el directorio de prueba y arrancar | Banda de avisos, valores iniciales y opción de restablecer; el original se conserva. | ui-spec |
| 14 | Primera medición | `wails3 task arrancar` | Se registran escucha, primera petición, compilación y ventana útil. | ARCHITECTURE |

## Evidencia

Registrar cada ejecución con base, comando, sistema, resultado y límites en `.local/verification/runs.jsonl`. Los recorridos manuales se anotan con fecha, versión de Windows, escala y tema. Una prueba de navegador no sustituye a los escenarios 9 a 12.
