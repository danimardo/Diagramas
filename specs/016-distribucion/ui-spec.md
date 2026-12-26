# Especificación UX/UI · 016 Distribución

Propuesta del 19-12-2026 · Lote 3 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define las actualizaciones, el aviso de versión mínima, el modo restringido, Acerca de con novedades y licencias, el visor de registros y el paquete de diagnóstico. Las páginas del instalador y del desinstalador NSIS son nativas y quedan fuera del contrato de regiones; aquí solo se fijan sus textos y opciones.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Actualizar | Todas · mensual | Aviso o «Buscar actualizaciones» | Versión nueva instalada sin perder trabajo. |
| T2 · Seguir trabajando por debajo de la mínima | Todas · rara | Arranque o política nueva | Lectura y exportación disponibles; motivo de cada bloqueo. |
| T3 · Consultar versión y novedades | Todas · rara | Ayuda › Acerca de | Versión, novedades y licencias sin red. |
| T4 · Preparar un diagnóstico | Todas · rara | Ayuda › Diagnóstico | Paquete revisado antes de guardarlo, sin envío. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-005 | Acerca de | UI-REG-012, diálogo | Contrato. Versión y accesos a novedades y licencias. |
| UI-SCR-023 | Registros | UI-REG-006, pestaña | Tabla filtrable de eventos (RF-077). |
| UI-SCR-024 | Paquete de diagnóstico | UI-REG-012, diálogo | Vista previa del contenido antes de guardar. |
| UI-SCR-025 | Novedades y licencias | UI-REG-006, pestaña de solo lectura | Textos largos (HU-016-B). |
| UI-SCR-004 | Preferencias › Actualizaciones y Diagnóstico | UI-REG-006 | Contrato. |

Esquemas: [actualización](design/wireframes/actualizacion.md) y [diagnóstico](design/wireframes/diagnostico.md).

## UI-DEC-016 · Aviso de actualización disponible

- **Tarea comparada.** T1 mientras se edita y una conversión de la CLI está en marcha. Caso de error: la firma del paquete no es válida.
- **A · Diálogo al terminar la descarga.** Visible, pero interrumpe el trabajo, en contra de RF-073.
- **B · Indicador en la barra de estado y notificación** (elegida). Al quedar descargada y verificada, la barra de estado muestra «Actualización 1.3.0 lista» y el centro de notificaciones añade un aviso informativo. Pulsar abre un panel con novedades y «Reiniciar e instalar». Antes de reiniciar se comprueban los bloqueos: documentos sin guardar, conflictos y procesos de la CLI. Si los hay, se listan con su acción y la instalación espera. Una firma inválida descarta el paquete y lo explica en el aviso, sin indicador de «lista».

## Recorridos y foco

- **T1.** Ver UI-DEC-016. Preferencias › Actualizaciones muestra la versión instalada, la última comprobación, el canal (estable o preliminar), la instalación automática opcional y «Buscar actualizaciones». Sin red: «No se pudo comprobar · se reintentará en 10 minutos».
- **T2.** Si una política eleva la mínima durante un trabajo, la banda de avisos dice «Se requiere actualizar a 1.3.0. Puedes terminar o cancelar lo que estás haciendo; no se podrán iniciar operaciones nuevas» (RF-ACL-073). Al terminar, se entra en modo restringido (RF-130): banda persistente, candado en las pestañas y acciones bloqueadas deshabilitadas con el motivo «No disponible por debajo de la versión mínima».
- **T3.** Acerca de muestra producto, versión exacta, licencia del producto y dos enlaces: Novedades y Licencias de terceros, que abren UI-SCR-025. Novedades llega hasta la versión instalada y no anuncia posteriores.
- **T4.** Ayuda › Diagnóstico › Ver registros abre UI-SCR-023: tabla con fecha, nivel, código y campos permitidos, con filtros por nivel, fecha y código. «Crear paquete de diagnóstico» abre UI-SCR-024 con la lista de lo incluido (versiones, sistema, arquitectura y errores sanitizados) y una vista previa de cada archivo. «Guardar en…» usa el diálogo nativo. No existe ninguna acción de enviar.

## Instalador y desinstalador NSIS

- Instalación por usuario, sin elevación, con dos opciones: aplicación completa o solo CLI.
- El desinstalador conserva por defecto todos los datos locales. Una casilla desmarcada «Eliminar también mis datos locales» abre la lista seleccionable de RF-079. Los proyectos, originales y exportaciones nunca aparecen en la lista. Con borradores, el texto advierte y recomienda abrir la aplicación para exportarlos antes.

## Componentes

Indicador de barra de estado, panel flotante de actualización, banda de avisos, tabla accesible con filtros, diálogo con lista y vista previa, documento de solo lectura.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Comprobando o descargando | En segundo plano | Sin indicador salvo en Preferencias. |
| Actualización lista | Paquete verificado | Indicador y aviso informativo. |
| Firma inválida | Verificación fallida | Paquete descartado, aviso con explicación, versión actual intacta. |
| Bloqueos de instalación | Trabajo activo | Lista de bloqueos con acción; la instalación espera y se reanuda sola. |
| Mínima elevada en curso | Política nueva | Banda de avisos (RF-ACL-073). |
| UI-EST-012 modo restringido | Por debajo de la mínima | Banda, candados y motivo en cada acción bloqueada. |
| Sin registros | Registro vacío o ilegible | «No hay eventos para estos filtros». |
| Depuración activa | Versión < 1.0.0 | Indicador permanente en la barra de estado (LOG-002). |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-059 | RF-073 | Con una conversión de la CLI en curso, «Reiniciar e instalar» lista el proceso como bloqueo y espera; al terminar, continúa. |
| UI-TEST-060 | HU-016-A | Simular una firma inválida: aviso con explicación y ningún indicador de «lista». |
| UI-TEST-061 | RF-ACL-073, RF-130 | Recibir una mínima superior durante un trabajo en curso (RF-073, decisión del 26-12-2026; por ejemplo, una exportación) y un guardado: ambos terminan, la banda se ve mientras dura el trabajo y después el modo restringido, con exportar disponible y editar deshabilitado con motivo. |
| UI-TEST-062 | HU-016-B | Sin red, Acerca de muestra la versión del paquete y Novedades termina en la versión instalada. |
| UI-TEST-063 | RF-077 | Filtrar registros por nivel con teclado; Narrador anuncia encabezados de columna. El paquete se guarda localmente y no existe acción de envío. |
| UI-TEST-064 | RF-079 | Desinstalar sin marcar nada conserva los datos; marcar la casilla muestra la lista sin proyectos ni exportaciones. Manual, en T019 (decisión del promotor, 26-12-2026). |

## Reglas UXEF aplicadas

UX-INT-001, UX-INT-002, UX-INT-003, UX-INT-007, UX-DATA-002, UX-DATA-003, UX-A11Y-005.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 3.
