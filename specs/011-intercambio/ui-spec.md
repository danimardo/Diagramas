# Especificación UX/UI · 011 Intercambio

Propuesta del 19-12-2026 · Lote 3 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define la exportación de imágenes y fuentes, la publicación de documentos PDF, HTML y Markdown con perfiles y paginación, la impresión y la importación de Draw.io y SQL. Añade dos pantallas al módulo de intercambio.

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Exportar el diagrama activo | Todas · frecuente | Botón Exportar o Ctrl+E | Imagen, fuente, DDL o Draw.io del documento activo. |
| T2 · Publicar documentación | USR-001, USR-003 · ocasional | Archivo › Publicar documentación… | PDF, HTML o Markdown de varios documentos, revisado antes de generar. |
| T3 · Imprimir | USR-003 · rara | Archivo › Imprimir… | Impresión con la misma paginación que el PDF. |
| T4 · Importar Draw.io o SQL | USR-001, USR-004 · ocasional | Archivo › Importar… | Documento nuevo con los objetos elegidos y los errores por línea. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-006 | Exportar | UI-REG-012, diálogo | Contrato. Exportación rápida del documento activo (T1). |
| UI-SCR-021 | Publicación | UI-REG-006, pestaña | Selección, perfil, plantilla y previsualización de páginas (T2 y T3). |
| UI-SCR-022 | Revisión de importación | UI-REG-006, pestaña | Previsualizar y seleccionar objetos con errores por línea (T4). |

Esquemas: [exportar](design/wireframes/exportar.md), [publicación](design/wireframes/publicacion.md) y [importación](design/wireframes/importacion.md).

## UI-DEC-014 · Exportar y publicar

- **Tarea comparada.** T1, exportar un PNG del diagrama activo, frente a T2, publicar un PDF de 12 documentos con un perfil. Caso de error: un gráfico con errores y un texto que quedaría por debajo de 10 puntos.
- **A · Solo diálogo.** Sirve para T1, pero no cabe la previsualización de páginas ni la selección de documentos de T2.
- **B · Solo pestaña.** Sirve para T2, pero convierte un PNG en un recorrido largo.
- **C · Diálogo para el documento activo y pestaña para publicar** (elegida). El diálogo cubre imágenes, fuente, DDL y Draw.io del documento activo con sus opciones básicas. La pestaña Publicación cubre los formatos de documento con selección, perfil, plantilla, paginación y previsualización. El diálogo ofrece «Publicar documentación…» para pasar a la pestaña.

### UI-DEC-014a · Nivel de detalle (26-12-2026, propuesta sin aprobar)

El diálogo Exportar añade «Nivel de detalle» en los formatos gráficos (no en Draw.io ni SQL) de un documento DBML: Como se ve, Solo títulos, Claves y Completo. «Como se ve» toma el nivel global del lienzo o, sin él, el del zoom actual (esquemático → solo títulos, relaciones → claves, el resto → completo); no traslada las posiciones ni los colores del lienzo. Por omisión está en «Completo». Publicación no cambia.

## UI-DEC-015 · Importación

- **A · Asistente modal por pasos.** Guía bien, pero oculta la fuente mientras se revisan los errores por línea.
- **B · Pestaña de revisión** (elegida, coherente con la conversión de 007). Origen a la izquierda con los errores en su línea, objetos detectados a la derecha con casillas y, debajo, las sentencias sin interpretar. Un dialecto ambiguo se pregunta al abrir, con la opción detectada preseleccionada (RF-068). «Crear documento» importa lo seleccionado; Cancelar no crea nada.

## Recorridos y foco

- **T1.** El diálogo recuerda el último formato. Opciones por formato: escala, anchura, altura y fondo para imágenes; calidad para JPEG; dialecto para DDL (RF-041, RF-117). Tema de exportación con Claro por defecto, independiente del editor (RF-042). Un gráfico con errores deshabilita los formatos gráficos con motivo, salvo «Exportar de todos modos (incompleto)», que pide confirmación (RF-053). Una construcción sin equivalente en el dialecto se lista antes de exportar.
- **T2.** Columna izquierda: perfil (manual por defecto), documentos con casillas, filtros por carpeta, nombre, tipo y etiquetas, e inclusión de la fuente desactivada por defecto. Las exclusiones del perfil prevalecen y se muestran marcadas con texto, sin casilla activable (RF-087). Centro: previsualización de páginas con número total antes de generar (RF-039). Derecha: plantilla, tamaño, orientación, ajuste, mosaico con solapamiento y tema. Si el ajuste deja texto por debajo del umbral, se avisa con el tamaño resultante y se ofrecen mosaico o vista general con detalles (RF-040). «Simular» muestra lo que se generaría sin escribir.
- **T3.** Imprimir abre la pestaña Publicación con el destino Impresora y después el diálogo de impresión de Windows.
- **T4.** Ver UI-DEC-015. Draw.io indica qué objetos se reconocen como tablas, relaciones o BPMN y cuáles se conservan como gráficos.

**Pestaña Publicación (25-12-2026, propuesta sin aprobar).** La pestaña se titula «Publicación · proyecto» y queda ligada al proyecto con el que se abrió. Conserva la selección y las opciones al cambiar de pestaña; al volver, el plan y la vista previa se calculan de nuevo porque los documentos pueden haber cambiado. «Cancelar» cierra la pestaña. En una ventana estrecha las tres columnas se apilan.

## UI-DEC-025 · Etiquetas, identidad y marca de incompleto (26-12-2026)

Comportamiento aprobado por el promotor. Los detalles de interacción marcados son **propuesta sin aprobar**.

- **Etiquetas.** Cada documento del explorador ofrece «Propiedades del documento»: un diálogo con un campo de etiquetas separadas por comas (propuesta sin aprobar: icono en la fila y Alt+Intro sobre ella). En modo restringido el campo queda en solo lectura con su motivo. La pestaña Publicación muestra las etiquetas existentes como casillas en «Filtros».
- **Identidad.** En la columna de opciones, el grupo «Identidad» reúne logotipo (ruta dentro del proyecto), cuatro colores `#rrggbb`, tipografía de títulos y de texto, encabezado, pie, descripción y autor (propuesta sin aprobar: campo vacío significa «el de la plantilla»; el encabezado y el pie escritos van a la izquierda y el pie conserva la numeración). El título es el campo «Título» del consolidado. Se guarda con el perfil (propuesta sin aprobar).
- **Contraste.** Al calcular el plan se avisa si el texto o el color primario quedan por debajo de 4,5:1 sobre el fondo, o el acento por debajo de 3:1. Es un aviso, no bloquea (propuesta sin aprobar).
- **Incompleto.** La marca es, en el idioma de la interfaz, «Incompleto» (es, pt), «Incomplete» (en) o «Incomplet» (fr) en un recuadro, arriba: en imágenes y SVG en una franja propia sobre el dibujo, en PDF en el margen de cada página y en HTML y Markdown junto al gráfico (colocación: propuesta sin aprobar).

## Componentes

Diálogo con formato y opciones dependientes, lista de documentos con casillas y filtros, previsualización de páginas con miniaturas y número, panel de opciones de página, comparación origen y resultado compartida con 007, lista de errores por línea.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Generando | Exportación o publicación | Progreso en Actividad con Cancelar; la edición sigue. |
| Resultado incompleto | Gráficos fallidos aceptados | Informe con lo omitido y documento marcado como incompleto (RF-033). |
| Texto ilegible | Ajuste por debajo del umbral | Aviso con tamaño y alternativas. |
| Excluido por perfil | Exclusión del perfil | Elemento visible, marcado y no seleccionable, con motivo. |
| Sin selección | Ningún documento | «Generar» deshabilitado con motivo. |
| Dialecto ambiguo | Varias coincidencias | Pregunta inicial con la opción detectada. |
| Modo restringido | RF-130 | Exportar una copia disponible; importar deshabilitado con motivo. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-053 | RF-041 | Exportar PNG del documento activo en tres pasos o menos desde Ctrl+E, con escala 2x por defecto. |
| UI-TEST-054 | RF-053 | Con un gráfico con errores, los formatos gráficos aparecen deshabilitados con motivo y la exportación incompleta pide confirmación. |
| UI-TEST-055 | RF-039, RF-040 | Publicar un diagrama grande en A4 con ajuste: se avisa del tamaño de texto y se ofrece mosaico; el número de páginas se ve antes de generar. |
| UI-TEST-056 | RF-087 | Un documento excluido por el perfil aparece marcado y no se puede seleccionar. |
| UI-TEST-057 | RF-068 | Importar un SQL ambiguo: se pregunta el dialecto; los errores aparecen en su línea y Cancelar no crea nada. |
| UI-TEST-058 | RF-042 | Con el editor en oscuro, la exportación sale en claro salvo que se elija otro tema. |
| UI-TEST-092 | RF-034 | Poner una etiqueta desde las propiedades del documento, filtrar por ella en Publicación y guardar el perfil. La etiqueta queda en el manifiesto. |
| UI-TEST-093 | RF-036 | Personalizar logotipo, colores, encabezado y autor, generar y comprobarlo en el resultado. Un logotipo SVG se rechaza con su motivo y un contraste bajo se avisa. |
| UI-TEST-094 | RF-053 | Exportar un gráfico parcial confirmado: la imagen lleva la marca «Incompleto» en el idioma de la interfaz. |

## Reglas UXEF aplicadas

UX-NAV-002, UX-INT-003, UX-INT-004, UX-INT-005, UX-FORM-003, UX-FORM-008, UX-DATA-002.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 3.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
