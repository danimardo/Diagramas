# Contrato · Intercambio y exportación

Versión 1 · 011 · [Modelo de datos](../data-model.md). Los casos de uso los comparte la CLI de 012.

## ExportacionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Planificar(solicitud)` | documentos o perfil, formatos y opciones | `PlanExportacionDTO`: páginas, avisos de legibilidad y memoria, y destinos | `EXP-COMBINACION-INVALIDA`, `EXP-PERFIL-EXCLUYE`, `EXP-TOPE-SUPERADO` |
| `Exportar(planId, confirmaciones)` | autorización de resultados parciales | `{tareaId}` y eventos `exportacion:progreso` | `EXP-PLAN-CADUCADO` |
| `Previsualizar(documentoId, opciones, pagina)` | — | imagen de la página | — |
| `Dimensiones(documentoId, opciones)` | antes de elegir destino | ancho, alto, memoria estimada en MB y avisos (CA-041) | `EXP-OPCION-NO-VALIDA`, `EXP-COMBINACION-INVALIDA`, `EXP-TOPE-SUPERADO` |
| `Perfiles()`, `GuardarPerfil(perfil)` y `BorrarPerfil(nombre)` | — | — | `EXP-PERFIL-NO-VALIDO` |
| `Seleccion(proyectoId, perfil)` | proyecto y perfil o borrador sin nombre | documentos elegidos y excluidos (identificadores), sin escribir | `EXP-PERFIL-NO-VALIDO` |
| `Plantillas()` | — | `PlantillaDTO[]` | — |

**Opciones de imagen.** `ancho`, `alto`, `dpi` y `escalaImagen`: solo una; sin ninguna, 2x. `calidad` de 1 a 100 (JPEG). `fondo`: `transparente` o `#rrggbb`; vacío, el del tema y el formato. `EntradaPlanDTO` lleva `anchoPx` y `altoPx` en PNG, JPEG y WebP. El tema «actual» no llega a Go: la interfaz lo resuelve a `claro` u `oscuro`.

**Exportación incompleta (RF-053).** Un gráfico con errores figura en `incompletos` y no se escribe sin `permitirParcial`. Con `incompleto: true` en la solicitud, un PDF sin gráfico se planifica y, confirmado, se escribe con su sección de error. Los demás formatos necesitan un gráfico.

Estados de resultado de RF-118. Con `strict`, cada salida afectada conserva su destino anterior: escritura en temporal y renombrado.

**Identidad de la plantilla (RF-036).** `opciones.identidad` y `salida.identidad` del perfil: `logotipo` (ruta relativa al proyecto, PNG o JPEG, máximo 2 MiB y 4096 píxeles por lado), `colorPrimario`, `colorAcento`, `colorTexto`, `colorFondo` (`#rrggbb`), `tipografiaTitulos` y `tipografiaTexto` (`Inter` o `JetBrains Mono`), `encabezado` y `pie` (200 caracteres, con los marcadores de la plantilla), `titulo` (200), `descripcion` (2000) y `autor` (120). Todos opcionales: vacío es el de la plantilla. Errores: `EXP-IDENTIDAD-NO-VALIDA` (parámetro `campo`) y `EXP-LOGOTIPO-NO-VALIDO` (parámetro `motivo`: `ruta`, `tipo`, `tamano`, `dimensiones`, `contenido` o `no-encontrado`). Contraste insuficiente: aviso `EXP-CONTRASTE` (parámetros `campo`, `ratio`, `minimo`).

**Gráfico parcial.** La salida de un gráfico con errores lleva la marca visible «Incompleto» en PNG, JPEG, WebP, SVG, PDF, HTML y Markdown, en el idioma resuelto de la interfaz (`export.Opciones.Idioma`: `es`, `en`, `pt` o `fr`; vacío es `es`). El servicio lo toma de las preferencias; la solicitud no lo lleva. La CLI no tiene hoy ajuste de idioma y escribe en español.

**Etiquetas (RF-034).** Se editan con `ProyectosService.EtiquetarDocumento` (contrato de 002).

## ImportacionService

| Método | Entrada | Salida | Errores |
|---|---|---|---|
| `Analizar(ruta, dialecto?)` | `.drawio`, `.xml` o `.sql` | `ImportacionPropuestaDTO` | `IMP-DIALECTO-AMBIGUO` (con candidatos), `IMP-XML-NO-VALIDO`, `IMP-TOPE-SUPERADO` |
| `Confirmar(propuestaId, seleccion, destino)` | objetos elegidos | documentos nuevos en el proyecto | `IMP-PROPUESTA-CADUCADA` |
| `ExportarDDL(documentoId, dialecto, ruta)` | — | avisos de construcciones sin equivalente | `DDL-DIALECTO-NO-ADMITIDO` |
| `ExportarDrawio(documentoId, ruta)` | — | pérdidas declaradas | — |

Ninguna operación ejecuta SQL ni abre conexiones.

`Planificar` admite `incluirDefiniciones` (falso por omisión): escribe en PDF, HTML y Markdown las definiciones SQL completas que el proyecto conserva (014 RF-058).

**Nivel de detalle** (26-12-2026). `OpcionesExportacionDTO.nivel`: vacío o `completo`, `titulos` o `claves`; otro valor da `EXP-OPCION-NO-VALIDA`. Solo cambia la escena de los documentos DBML; «como se ve» lo resuelve la interfaz a uno de los tres.
