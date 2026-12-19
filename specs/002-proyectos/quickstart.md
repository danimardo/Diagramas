# Guía de validación · 002 Persistencia, proyectos e historial

Fase 1 del [plan](plan.md). Requiere 001 integrada. Perfiles y proyectos sintéticos en directorios temporales; nunca datos reales.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Reglas del núcleo | `go test -race ./internal/documents/... ./internal/history/... ./internal/projects/... ./internal/recovery/...` | Éxito, fallo y recuperación de cada caso de uso con reloj inyectado. | TST-002 |
| 2 | Paquetes hostiles | `go test ./internal/projects/... -run Paquete` y `go test -fuzz=FuzzPaquete` en tarea separada | Los cinco paquetes de CA-097 se rechazan con su código y nada se escribe fuera del temporal. | CA-097 |
| 3 | Carpeta y paquete | Prueba de integración de conversión de ida y vuelta | Manifiestos y fuentes equivalentes, sin rutas absolutas ni nombre de usuario. | CA-096 |
| 4 | Conflicto | Integración con cambio externo entre lectura y guardado, y otro cambio durante la decisión | Ninguna sobrescritura silenciosa; dos vistas mantienen la misma revisión al cancelar. | CA-005, CA-ACL-074 |
| 5 | Interrupción | Integración que interrumpe tras 18 de 30 escrituras y cambia un destino | Solo se ofrecen opciones verificables; los 30 resultados se verifican y otro proyecto sigue disponible. | CA-090 |
| 6 | Disco lleno y base caída | Integración con sistema de archivos simulado y SQLite bloqueada | El indicador no afirma «Guardado»; copia de emergencia; cierre silencioso deshabilitado. | CA-008 |
| 7 | Temporizadores | Unidad con reloj controlado | Límites de 30 s y 5 s; sin cambios no se escribe. | CA-004 |
| 8 | Retención | Unidad con historial sintético | Se purgan primero los automáticos; los protegidos se conservan con aviso. | CA-009 |
| 9 | Copias cifradas | Integración | Restauración con contraseña en otro perfil; clave errónea o copia manipulada rechazadas, sin salida en claro. | CA-083 |
| 10 | Extremo a extremo | `wails3 task test:e2e -- proyectos` | Abrir, editar, guardar, cerrar con cambios y reabrir la sesión con servicios reales. | CA-BASE-002 |
| 11 | Ventana nativa | Recorrido guiado | Dos ventanas con el mismo documento; dos monitores desconectados y reconectados (CA-018). | CA-016, CA-018 |
| 12 | Paridad | Recorridos de PAR-024 a PAR-028 | Evidencia en la fila de 001. | RF-001a |
