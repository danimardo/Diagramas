# Arquitectura visual de Diagramas

Aprobado por el promotor el 19-12-2026 (DS-006). Vinculante según el principio VI; cambiarlo exige revisión (UX §33.4 y §33.9). según [DS-006](../../Historias.md#cambio-006--experiencia-de-uso-y-sistema-de-diseño) · [Contrato formal](arquitectura-visual.yaml) · [Decisiones](decisiones.md) · [Deuda](deuda.md) · [UXEF 1.0.0](uxef/CORE.md)

Este documento explica qué contiene cada región de la ventana y por qué. Los identificadores, el contenido admitido y prohibido y las referencias viven en el [YAML](arquitectura-visual.yaml), que manda si ambos difieren. Cómo se dibuja cada elemento lo decide el sistema de diseño de [RF-091](../../specs/001-infraestructura/spec.md). Lo que hace cada funcionalidad lo deciden sus especificaciones.

Cada región y pantalla del YAML indica su origen: **observado** si existía en el prototipo anterior a este contrato, **propuesto** si se introdujo con él. El [prototipo regenerado](../ux/index.html) ya muestra todas las regiones salvo los diálogos nativos. El prototipo no es evidencia de comportamiento nativo.

## 1. Perfil de uso

Según la plantilla [UX-CONTEXT-PROFILE](uxef/templates/UX-CONTEXT-PROFILE.md).

| Campo | Valor |
|---|---|
| Personas | USR-001 arquitectos y USR-002 programadores: editan a diario, sesiones largas y uso intensivo del teclado. USR-003 BI y USR-004 DBA: consultan, comparan y revisan avisos con menos frecuencia, pero con más riesgo. USR-005 no usa la interfaz. |
| Tareas frecuentes | Escribir una fuente y ver el diagrama, recolocar elementos, cambiar de documento, guardar y exportar. |
| Tareas ocasionales y de riesgo | Conectar, revisar cambios del catálogo, comparar, simular y generar migraciones. Actualizar la aplicación. |
| Entorno | Windows x64 en la primera versión. Teclado y ratón, monitor de 1280 a 2560 px de ancho, escalado del 100 al 200 %. Español, inglés, portugués y francés (RF-069). Temas Sistema, Claro y Oscuro. |
| Volumen | Hasta 1.000 tablas, 10.000 columnas y 3.000 relaciones (RNF-071), con modo de rendimiento por encima. Nombres largos y textos de error extensos. |
| Unidad de guardado | El documento. Guardar todo, proyecto o ventana según RF-019. Borradores automáticos de RF-004. |
| Accesibilidad | WCAG 2.2 AA mediante WCAG2ICT (RF-134), teclado completo (RF-094), vista estructurada (RF-105), Narrador y NVDA. |
| Evidencia | Ninguna ejecutada. El prototipo solo sirve para revisar recorridos. |

## 2. Estructura de la ventana

La aplicación es un espacio de trabajo de documentos, no una colección de pantallas. El documento activo permanece visible mientras se consultan proyectos, conexiones o avisos. Las comparaciones se abren como pestañas junto a los diagramas. Así el DBA puede pasar de un aviso del catálogo a su comparación y volver al modelo sin perder la posición. Esta es la decisión [UI-DEC-001](decisiones.md#ui-dec-001--espacio-de-trabajo-de-documentos), que sustituye la navegación por módulos a pantalla completa del prototipo.

```text
┌────────────────────────────────────────────────────────────────────┐
│ UI-REG-001  Diagramas — Comercio — ventas.dbml     Archivo Editar … │
├──┬─────────────┬───────────────────────────────────────┬───────────┤
│  │             │ UI-REG-011  banda de avisos (si hay)  │           │
│U │ UI-REG-003  ├───────────────────────────────────────┤ UI-REG-008│
│I │ panel       │ UI-REG-004  pestañas                  │ inspector │
│- │ lateral     ├───────────────────────────────────────┤           │
│R │             │ UI-REG-005  barra del documento       │           │
│E │ explorador  ├───────────────────────────────────────┤           │
│G │ estructura  │ UI-REG-006  área de documento         │           │
│- │ conexiones  │   código │ lienzo  + UI-REG-007       │           │
│0 │ buscar      │                                       │           │
│0 │ cambios     ├───────────────────────────────────────┤           │
│0 │             │ UI-REG-009  panel inferior            │           │
│2 │             │                                       │           │
├──┴─────────────┴───────────────────────────────────────┴───────────┤
│ UI-REG-010  barra de estado                                        │
└────────────────────────────────────────────────────────────────────┘
```

**Cinta (UI-REG-005).** Aprobado por el promotor el 27-12-2026: la barra del documento es una sola cinta a todo el ancho del área de documento, por encima del código y del lienzo, sin pestañas. Agrupa las acciones en Navegar, Vista guardada, Mostrar, Organizar, Ventana y Convertir; se pliega a una fila de iconos, a petición o por falta de ancho, y lo que aun así no cabe pasa a «Más» ([005, UI-DEC-040](../../specs/005-lienzo/ui-spec.md)).

**Material.** Según DS-004, los paneles y superposiciones usan vidrio. El área de documento, el editor de código, el lienzo, las tablas del diagrama, la banda de avisos y la barra de estado son siempre opacos, porque su contenido se lee con precisión. Con Efectos en Reducidos o Sin efectos, o si Windows pide reducir la transparencia, todo es opaco sin pérdida de función (RF-093).

**Marco nativo.** La primera versión usa el marco y el menú nativos de Windows ([UI-DEC-002](decisiones.md#ui-dec-002--marco-y-menú-nativos)). El título muestra proyecto y documento activo. Las órdenes globales viven en el menú y en la paleta de órdenes, no en una cabecera propia.

## 3. Navegación

```mermaid
flowchart LR
  A[Barra de actividades] --> E[Explorador]
  A --> B[Buscar]
  B -->|elegir resultado| T
  A --> S[Estructura del diagrama]
  A --> C[Conexiones]
  A --> K[Cambios del catálogo]
  A --> P[Preferencias]
  E -->|abrir| T[Pestaña de documento]
  S -->|seleccionar| T
  C -->|leer catálogo| K
  K -->|ver diferencias| X[Pestaña de comparación]
  N[Centro de notificaciones] -->|ver diferencias| X
  X -->|generar| D[Diálogo de migración]
  T -->|exportar| Y[Diálogo de exportación]
  P --> Q[Pestaña de preferencias]
  M[Menú y paleta de órdenes] --> T
  M --> Y
  M --> Q
```

- La barra de actividades cambia solo el contenido del panel lateral. Pulsar la actividad activa pliega el panel.
- Todo lo que se edita o se revisa con detalle se abre como pestaña: documentos, comparaciones, bienvenida y preferencias. Las pestañas se acoplan, dividen y mueven entre ventanas según RF-017, y se restauran según RF-006.
- Las decisiones se toman en diálogos modales: exportar, cerrar con cambios, sustituir con pérdidas, conectar y autorizar producción.
- La paleta de órdenes (Ctrl+Mayús+P) da acceso por teclado a todas las órdenes del menú, incluida Guardar como (RF-013).
- Acerca de está en el menú Ayuda.

## 4. Reglas de composición

1. **Un sitio para cada cosa.** Un aviso que exige atención va en la banda de avisos. Una confirmación sin decisión pendiente va en una confirmación transitoria. Un error de la fuente va en el panel inferior y en su rango del editor. Nunca se usa una confirmación transitoria como única vía para un error.
2. **El documento no se tapa.** Ningún panel se superpone al área de documento salvo superposiciones modales y menús. Los paneles laterales e inferior empujan el área, no la cubren.
3. **Ventana mínima de 1024 × 640 px lógicos.** Por debajo de 1280 px de ancho, el inspector se pliega a un botón y el panel lateral se muestra plegado. No existe distribución de móvil. Escalado del 100 al 200 % sin desbordamiento horizontal ni texto cortado ([UI-DEC-003](decisiones.md#ui-dec-003--ventana-mínima-y-reorganización)).
4. **Entorno siempre visible.** Con una conexión activa, la barra de estado muestra el entorno con texto e icono, no solo con color (RF-CONEX-02, CA-070b).
5. **Acciones deshabilitadas con motivo.** Un control no disponible explica por qué, también en modo restringido (RF-130).
6. **Solo tokens y componentes** del sistema de diseño, sin valores literales (principio VI).

## 5. Comportamientos globales

| Situación | Comportamiento |
|---|---|
| Foco | Orden lógico entre regiones con F6 y Mayús+F6. Al volver a la ventana se restaura el último foco (RF-094). Al cerrar un diálogo, el foco vuelve al control que lo abrió. |
| Cambios sin guardar | Punto en la pestaña y en el título. Cerrar abre el diálogo de RF-007. |
| Fuente inválida | El lienzo conserva la última escena válida marcada como obsoleta (RF-102). El panel inferior lista los problemas. |
| Operación larga | Progreso y cancelación en el panel inferior. La interfaz sigue respondiendo. |
| Sin conexión o sin permiso | Se indica en la conexión afectada del panel lateral. El modelo local no cambia. |
| Conflicto externo o fallo del almacén local | Banda de avisos persistente con las acciones de RF-005 o RF-008. |
| Modo restringido | Banda de avisos y barra de estado. Los proyectos se abren en solo lectura. |
| Cambio de tema del sistema | Con Sistema elegido, la interfaz cambia sin perder trabajo (RF-092). |
| Depuración activa | Indicador en la barra de estado mientras la versión sea inferior a 1.0.0 (LOG-002). |

Los estados comunes UI-EST-001 a UI-EST-013 se definen en el YAML con la región donde se muestran. Cada `ui-spec.md` los cita por su identificador y solo documenta sus particularidades.

## 6. Cambios respecto al prototipo actual

| Prototipo | Contrato | Motivo |
|---|---|---|
| Módulos a pantalla completa en la barra lateral | La barra elige el panel lateral; documentos y comparaciones en pestañas | RF-015, RF-017, RF-006 y la tarea del DBA. |
| Cabecera propia oscura con logotipo y acciones | Marco y menú nativos | UI-DEC-002. |
| Distribución de móvil por debajo de 741 px | Ventana mínima de 1024 × 640 | Producto de escritorio. |
| Sin pestañas, explorador, inspector ni panel inferior | Regiones propuestas | RF-013, RF-015, RF-044, RF-101, RF-105. |
| Paleta azul noche e índigo, Segoe UI y Consolas | DS-002 y DS-003 | CAMBIO-006. |

## 7. Comprobación

Hasta que exista el validador del YAML que el plan de 001 debe incluir, la coherencia se comprueba a mano: identificadores únicos, referencias existentes y contenido admitido por región. La comprobación visual de cada funcionalidad sigue UX §33.10 y [QUALITY-GATE](uxef/QUALITY-GATE.md), con la ventana real de Wails para lo nativo.
