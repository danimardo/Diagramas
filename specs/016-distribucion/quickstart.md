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

## Guion de la prueba real del instalador (T019)

Preparado, **no ejecutado**: `tests/instalador/Probar-Instalador.ps1` (reserva humana; la ejecuta el coordinador con el promotor).

- Comprobar sin instalar: `pwsh -File tests/instalador/Probar-Instalador.ps1 -SoloPlan`. Aborta con código 3 si hay instalación, acceso directo, procesos o datos en `%APPDATA%\Diagramas` o `%LOCALAPPDATA%\Diagramas`.
- Ejecutar de verdad, desde una consola **sin elevar**: `pwsh -File tests/instalador/Probar-Instalador.ps1 -Confirmo EJECUTAR-PRUEBA-REAL` (compila dos instaladores con el NSIS portable; `-Instaladores <carpeta>` reutiliza una compilación).
- Cubre: instalación completa y solo CLI, casilla del PATH, actualización con una conversión larga, restauración del ejecutable anterior, desinstalación con borradores y reinstalación conservando los datos.
- Guarda el PATH del usuario (valor y tipo) y el estado antes de empezar, lo restaura al final aunque falle y escribe `.local/informes/instalador-<fecha>.md` sin nombre de usuario ni de equipo. Si queda algún residuo, sale con código 4 y conserva la carpeta de trabajo.
- Manual: pantalla del desinstalador, casilla del PATH en la ventana, aviso visible de restauración en los cuatro idiomas, y repetir con una cuenta estándar si la actual es administradora.

### Evidencia del 21-12-2026 (commit a52807b, este equipo)

- Windows 11 Pro 10.0.26300, cuenta estándar sin elevar, NSIS portable 3.13. Datos de prueba previos apartados y devueltos después con huellas, árbol y fechas idénticos.
- Resultado global **PASA**, siete pasos: compilación de los dos instaladores (143 s); instalación por usuario sin claves en HKLM y PATH intacto; actualización cancelada con una conversión de 2.400 salidas en curso y hecha al terminar; restauración del ejecutable anterior con el aviso pedido y consumido una sola vez; desinstalación y reinstalación con 2 borradores y 1 punto manual intactos; borrado selectivo con exportación previa; solo CLI con `/PATH=1` en una ruta con espacios y PATH idéntico al desinstalar.
- Estado final idéntico al inicial (PATH en valor y tipo, registro, carpetas, acceso directo y procesos). Informe privado en `.local/informes/instalador-20261221.md`.
- Queda abierto (T019): lo manual de la lista anterior, con la ventana del instalador y del desinstalador, y la repetición en otra cuenta estándar, que el promotor se reservó.
