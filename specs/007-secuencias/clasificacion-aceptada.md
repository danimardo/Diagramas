# Clasificación aceptada de conversiones de secuencias

El promotor aceptó el 21-12-2026, tal como están implementados, los cinco casos cuya clasificación cambió respecto de la tabla de RF-108 de [spec.md](spec.md). La matriz completa y generada está en [tests/corpus/secuencias/clasificacion.md](../../tests/corpus/secuencias/clasificacion.md); esta lista resume solo lo que cambió.

| Caso | Qué decía la tabla | Qué hace ahora | Qué se pierde |
|---|---|---|---|
| Estilos, colores y temas en línea (Mermaid ↔ PlantUML) | Degradada: se trasladan al complemento si existe equivalente. | **Perdida** (`SEQ-CNV-ESTILO-PERDIDO`, `SEQ-CNV-RESALTADO-SIN-FONDO`). | Colores, `skinparam`, temas y el fondo de un resaltado `rect`. El diagrama conserva su estructura. |
| Mensajes con flecha sin punta (Mermaid → PlantUML) | Conservada. | **Degradada** (`SEQ-CNV-PUNTA-CAMBIADA`). | La flecha sin punta se sustituye por otra; el mensaje, su orden y su texto se conservan. |
| Tipos de participante (Mermaid ↔ PlantUML) | Hacia Mermaid: actor se conserva, el resto a confirmar. | **Conservada** en las dos direcciones, con `@{ "type": … }` de mermaid 13. De Mermaid o PlantUML hacia Diagrams sigue **degradada** (`SEQ-CNV-TIPO-A-PARTICIPANTE`); desde Diagrams es conservada. | Nada entre Mermaid y PlantUML; hacia Diagrams el tipo pasa a participante genérico. |
| `group` de PlantUML (hacia Mermaid) | Degradada o perdida, a confirmar. | **Perdida** (`SEQ-CNV-GRUPO-SIN-MARCO`). | El marco del grupo y su título; se conserva el contenido. |
| `ref` de PlantUML (hacia Mermaid) | Degradada o perdida, a confirmar. | **Degradada** (`SEQ-CNV-REF-A-NOTA`). | La referencia se convierte en una nota sobre sus participantes; se pierde su semántica de referencia. |

La revisión de la interfaz (UI-SCR-019) muestra cada uno de estos avisos con su línea de origen antes de crear el documento convertido.
