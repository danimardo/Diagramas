# Guía de validación · 015 Comparación y migraciones

Fase 1 del [plan](plan.md). Ninguna prueba ejecuta SQL contra una conexión externa. La validación sintáctica del SQL generado se hace en bases desechables locales y la ejecuta el arnés de pruebas, nunca la aplicación.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Tres bandas | Cambios locales y remotos en conflicto | Resolución por conflicto; compatibles aplicados. | CA-060 |
| 2 | Entre motores | SQL Server frente a PostgreSQL | Equivalencias, pérdidas y objetos sin correspondencia. | CA-062, CA-063 |
| 3 | Vistas | Dos vistas con cambios de estilo y estructura | Solo la estructura cuenta. | CA-062a, CA-062b |
| 4 | Correspondencias | Biblioteca vinculada y excepción local | Conflicto mostrado; vínculo conservado. | CA-062c a CA-062g, CA-ACL-068 |
| 5 | Riesgo | Borrar una columna y cambiar un tipo | Excluidas por defecto; autorización registrada. | CA-064 |
| 6 | Ciclos y exclusiones | Ciclo de claves foráneas y rama excluida | Ciclo resuelto o separado; árbol de dependencias. | CA-063f, CA-063g |
| 7 | Simulación | Operación destructiva sin simular; cambio visual; cambio de estrategia | Simulación exigida; la visual no invalida; la estrategia sí. | CA-063h a CA-063n, CA-127a |
| 8 | Recálculo | 1.001 tablas y un umbral de 3 s | Modo manual; oferta de cambio. | CA-063o a CA-063q, CA-ACL-066 |
| 9 | Nada generable | Solo una operación destructiva excluida | Informe; los archivos anteriores se conservan. | CA-ACL-067 |
| 10 | Reversión e instantánea | Generar y cambiar el catálogo | Reversión de las compatibles; migración marcada. | CA-065, CA-065a, CA-065b, CA-128 |
| 11 | Interfaz | Playwright | UI-TEST-077 a UI-TEST-082. | ui-spec |
