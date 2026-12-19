# Guía de validación · 016 Distribución y mantenimiento

Fase 1 del [plan](plan.md). La instalación y la actualización se prueban en Windows 11 real con una cuenta estándar.

| # | Escenario | Comando o recorrido previsto | Resultado esperado | Criterio |
|---|---|---|---|---|
| 1 | Procesos en uso | Conversión larga de la CLI y actualización | Espera; el ejecutable no se sustituye. | CA-073 |
| 2 | Política | Anterior, inválida, alterada y de 300 KB | Se mantiene la válida. | CA-074 |
| 3 | Soporte | Fechas antes y después del aniversario | El fin de soporte no bloquea. | CA-076 |
| 4 | Sanitización | Secretos sintéticos sembrados | Ausentes en registros y paquete; sin envío. | CA-077 |
| 5 | Rotación de registros | Antes de 1.0.0 | Depuración activa con indicador; LOG-002 respetado. | CA-078 |
| 6 | Desinstalar | Con borradores; reinstalar conservando | Aviso y exportación; datos intactos. | CA-079 |
| 7 | Plataforma | Windows 11 x64 | Instalación y ejecución verificadas; los demás sistemas no se afirman. | CA-084, CA-085 |
| 8 | Descarga | Sin red, espera, poco espacio y firma errónea | Rechazo explicado; dos intentos; restauración del anterior. | CA-016-A |
| 9 | Acerca de | Sin red | Versión y novedades hasta la instalada. | CA-016-B |
| 10 | Modo restringido | Mínima superior sin red | Solo lectura, exportar copia y diagnóstico; el resto deshabilitado con motivo. | CA-130, CA-ACL-073 |
| 11 | Solo CLI | Instalación sin red; versión beta; dos claves | Política incluida; código 4; rotación aceptada. | CA-131 |
| 12 | Vigilancia | Simulación documentada | Alerta, repetición y ausencia detectadas. | CA-086 |
| 13 | Interfaz | Playwright | UI-TEST de actualización, registros, diagnóstico y novedades. | ui-spec |
