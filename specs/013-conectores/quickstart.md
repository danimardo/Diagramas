# Guía de validación · 013 Conectores

Fase 1 del [plan](plan.md). Bases de prueba locales y desechables; nunca bases reales.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Solo lectura | Integración por motor con monitor de sentencias | Solo las consultas del contrato; SQLite sin cambios de contenido, fecha ni auxiliares. | CA-121 |
| 2 | Controlador ausente | Sin controlador ODBC | Se informa el controlador que falta y las demás conexiones siguen. | CA-122 |
| 3 | Clases de fallo | Fallos simulados por clase | Política de reintento correcta. | CA-123 |
| 4 | Producción | Renombrar la categoría; sacar la conexión; cambio sensible | Clase intacta; confirmación; autorización invalidada. | CA-124, CA-CONEX-03, CA-CONEX-04 |
| 5 | Reintentos | Reloj simulado | Esperas de 1, 5 y 15 min; coincidencia sin reinicio; manual inmediata. | CA-CRED-01 a CA-CRED-05 |
| 6 | Sin credenciales | Comprobación automática | Aviso sin diálogo ni foco. | CA-CRED-06 |
| 7 | Agrupación | Dos proyectos con permisos distintos | Sin ampliar el acceso; un solo ciclo de reintentos. | CA-CONEX-05, CA-ACL-063 |
| 8 | Secretos | Secretos sembrados | Ausentes en registros, errores, argumentos y proyecto. | ADR-004 |
| 9 | Interfaz | Playwright | UI-TEST-065 a UI-TEST-070. | ui-spec |
