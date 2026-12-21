# Recorridos manuales de Diagramas

Guía única de las pruebas que necesitan a una persona. Reúne las reservas humanas de 001 a 017 en el orden más corto de hacer: se agrupan por lo que hay que preparar, no por funcionalidad. Las tareas siguen abiertas hasta que anotes el resultado.

**Cómo anotar.** En cada fila escribe `Bien`, `Mal` o `No hecho` y una nota breve de lo que has visto u oído. Si algo va mal, no hace falta que lo investigues: apunta qué hiciste y qué ocurrió. No incluyas nombres de personas, contraseñas ni datos reales.

## Antes de empezar

1. Usa la aplicación **instalada**, no la de desarrollo, y anota su versión («Acerca de»).
2. Prepara los archivos de prueba. Se crean en una carpeta nueva dentro de Documentos:

   ```powershell
   pwsh tests/recorridos/preparar.ps1
   ```

3. Crea en la aplicación un proyecto vacío y añade los archivos según los pidan los pasos.

| Bloque | Qué hace falta |
|---|---|
| A. Ventana y sistema | Solo el equipo |
| B. Dos monitores | Dos monitores que puedas desconectar |
| C. Lector de pantalla | Narrador (`Ctrl+Win+Enter`) y [NVDA](https://www.nvaccess.org/) |
| D. Avisos y bases de datos | Una base de prueba que puedas modificar |
| E. Vigilar el equipo | [Process Monitor](https://learn.microsoft.com/sysinternals/downloads/procmon) y un monitor de red |
| F. Otro equipo y papel | Un equipo sin Java y una impresora |

## A. Ventana y sistema

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| A1 | Desconecta la red. Abre la aplicación y, solo con teclado, cambia idioma, tema y efectos, y vuelve al documento. | Funciona sin red. El foco se ve siempre. | 001 T041 (CA-094) | |
| A2 | Elige el tema «Sistema» y cambia el tema de Windows. Después elige «Oscuro» y reinicia la aplicación. | Cambia al momento sin perder el foco. Tras reiniciar sigue oscura. | 001 T041 (CA-092) | |
| A3 | Desactiva «Efectos de transparencia» en Windows. | Los paneles quedan opacos y se usan igual. | 001 T041 (CA-093) | |
| A4 | Con la aplicación abierta, ábrela otra vez desde el menú Inicio y con un archivo. | No aparece otra: se enfoca la que había. | 001 T041, 002 T027 | |
| A5 | Cierra la aplicación. Sigue el escenario 13 de la [guía de 001](../specs/001-infraestructura/quickstart.md) para dañar las preferencias y ábrela. | Un aviso, valores iniciales y la opción de restablecer. El archivo original se conserva. | 001 T041 | |
| A6 | Abre `cincuenta-tablas.dbml`, cambia algo y, justo al guardar, termina el proceso desde el Administrador de tareas. Vuelve a abrir. | El archivo está entero, con el texto anterior o el nuevo, y se ofrece recuperar lo pendiente. | 002 T027 | |
| A7 | En Preferencias pon Efectos en «Sin efectos» y selecciona tablas en el lienzo. | La selección se señala sin animación. | 005 T015 (PAR-018) | |
| A8 | Prueba cada opción de la barra de menú nativa. F2 dentro de un campo de texto. | Cada una hace lo que dice y está gris cuando no procede. F2 no interrumpe la escritura. | 001 T041 | |

## B. Dos monitores

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| B1 | Abre el mismo documento en dos ventanas. Edita en una y guarda en la otra. | Las dos muestran el mismo texto y estado. Ningún cursor se mueve. | 002 T027 (CA-016) | |
| B2 | Pon el código en un monitor y el lienzo en otro. Maximiza y restaura. Repítelo solo con teclado. | Cada ventana vuelve a su sitio. | 005 T015 (CA-017) | |
| B3 | Cierra, desconecta un monitor y abre. Después reconéctalo y abre otra vez. | Nada queda fuera de la pantalla. Al reconectar vuelve la distribución. | 002 T027 (CA-018) | |

## C. Lector de pantalla, sin ratón

Haz el bloque entero con Narrador y repítelo con NVDA. Anota los dos resultados, por ejemplo `Narrador: Bien. NVDA: Mal, no dice el nivel`.

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| C1 | Recorre la ventana con `Tab` y `Mayús+Tab`. Entra y sal del editor, el lienzo, los paneles y un diálogo. | Cada control dice qué es. Se puede salir de todos y el foco vuelve a donde estaba. | 017 T017, 001 T041 | |
| C2 | Escribe en el editor un error de sintaxis y corrígelo. Busca un texto. | Se anuncia el problema y el número de resultados. | 004 T017 | |
| C3 | Abre `cincuenta-tablas.dbml`. En la vista de estructura llega a una relación y selecciónala. | Se oyen sus dos tablas y la cardinalidad. El lienzo la destaca. | 005 T015 (CA-105), 017 T017 (CA-070) | |
| C4 | Abre `colaboracion.bpmn` y recorre la estructura. | Se oye cada proceso, carril y elemento, con su tipo y su nivel. | 008 T013 | |
| C5 | Abre `rama-sin-destino.bpmn` y ve a Problemas. | Se anuncia el error y lleva a su línea. | 008 T013 | |
| C6 | Abre `ejecutable.bpmn` y selecciona la tarea de script. | Se oye «No se ejecuta». | 008 T013 | |
| C7 | Renombra una tabla con F2, revisa los cambios y aplícalos. Abre el historial y deshaz. | Se entiende qué va a cambiar antes de aplicar, y que se ha deshecho. | 010 T016 | |
| C8 | Desactiva las notificaciones de Windows. Llega al centro de avisos, abre un aviso y su comparación. | Se oye la importancia del aviso. Se llega a la comparación. | 017 T017 (CA-070a) | |
| C9 | Cambia de conexión con teclado, entre una de preproducción y otra de producción. Repite con un tema de contraste alto de Windows. | Se oye el entorno activo y se distinguen sin depender del color. | 017 T017 (CA-070b) | |

## D. Avisos y bases de datos

Usa solo bases de prueba. Diagramas las lee; no las modifica.

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| D1 | Programa la revisión de una conexión, minimiza la aplicación y añade una columna con otra herramienta. | Windows muestra una notificación. Al pulsarla se abre el aviso. No aparecen contraseñas. | 014 T018 | |
| D2 | Repite con el Asistente de concentración activado. | No hay notificación, pero el aviso está en la aplicación. | 014 T018 | |
| D3 | Conecta con cada motor que tengas: PostgreSQL, SQL Server, MySQL, MariaDB y SQLite. Importa un esquema. | Se importa. Anota los que no puedas probar. | 017 T018 | |

## E. Vigilar el equipo

En Process Monitor filtra por `Process Name` = `diagramas.exe`, y añade también su `node.exe`.

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| E1 | Abre `incluye-cebo.puml` y los archivos `hostil-*.puml`. Filtra `Path` por `cebo.txt`. | Nadie lee `cebo.txt`. Cada archivo muestra su aviso. No hay conexiones de red. | 007 T019, 017 T018 (CA-111) | |
| E2 | Abre `clases.puml` y `actividad.puml`. | Los dos dicen que no se admiten. El texto se conserva. | 017 T018 (CA-112) | |
| E3 | Desactiva la búsqueda de actualizaciones. Edita, guarda y exporta con el monitor de red activo. | No hay ninguna conexión. | 017 T018 (PAR-031) | |
| E4 | Genera el diagnóstico desde Ayuda y ábrelo. Busca en él tu usuario, tus carpetas y textos de tus diagramas. | No aparece nada de eso. | 017 T018 (CA-077) | |

## F. Otro equipo y papel

| Paso | Qué hacer | Qué debe ocurrir | Tarea | Resultado |
|---|---|---|---|---|
| F1 | En un equipo sin Java abre `pedido.puml`, edítalo, expórtalo y vuelve a abrirlo. | Todo funciona sin instalar Java. | 007 T019 (CA-110) | |
| F2 | Configura el motor oficial de PlantUML en tu equipo y abre el proyecto en el otro. | La configuración del motor no viaja con el proyecto. | 007 T019 (CA-110) | |
| F3 | Exporta `cincuenta-tablas.dbml` a PDF en A4 con el texto mínimo en 10 puntos. Exporta otra vez ajustado a una sola página. Imprime los dos sin escalar. | El primero se lee en papel. En el segundo la aplicación avisa del tamaño y ofrece alternativas antes de exportar. | 011 T024 (CA-039) | |
| F4 | Con una cuenta de Windows estándar, distinta de la tuya, instala, actualiza y desinstala. | No pide permisos de administrador. Los proyectos se conservan. | 016 T019 | |

## Cierre

| Decisión | Tarea | Resultado |
|---|---|---|
| He revisado el inventario de paridad y doy por cerradas sus filas. | 017 T020 (CA-133) | |

Fecha: · Versión: · Windows: · Narrador: · NVDA:
