# Investigación · 007 Secuencias de Diagrams, Mermaid y PlantUML

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-012), constitución (principios I y IV), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Modelo común y analizadores

- **Decisión propuesta. Pendiente del promotor (D-007-1).** El modelo de secuencia vive en Go (`internal/languages/sequence`) y es de 007. Tres analizadores y tres emisores propios en Go, uno por sintaxis: Diagrams, Mermaid `sequenceDiagram` y PlantUML. Todos producen el mismo modelo con rangos de fuente. La escena se calcula en Go desde el modelo, con la misma geometría para las tres sintaxis y sin Java ni motor JS.
- **Motivo.** PlantUML debe funcionar sin Java (RF-110) y la conversión necesita un modelo común con rangos (RF-108). Un analizador propio controla las directivas hostiles antes de interpretar (RF-111).
- **Alternativa.** Analizar Mermaid con mermaid 13.0.0 en el anfitrión JS: más fiel a mermaid, pero mezcla dos modelos para una misma familia y no resuelve PlantUML. Se puede usar mermaid como referencia de fidelidad en las pruebas.

## R-002 · Corpus y clasificación (RF-109)

- **Decisión.** `tests/corpus/secuencias/` con al menos un ejemplo por construcción de la tabla de RF-108 y por sintaxis. Las versiones de referencia son Diagrams v0.0.4 (093a4f9), mermaid 13.0.0 y PlantUML 1.2026.10. Antes de cerrar 007, una prueba de tabla genera la matriz de clasificación de cada construcción en cada una de las seis direcciones. Cada celda «a confirmar» se resuelve con su caso y se presenta al promotor. La sintaxis de Diagrams depende de HALL-001 (inventario de 001).

## R-003 · Conversión (RF-108, RF-108a)

- **Decisión.** `Convertir(modelo, destino)` devuelve el texto y un informe con cada construcción `degradada` o `perdida`, su línea de origen y su efecto. Las construcciones sin clasificar se tratan como perdidas y se marcan «sin clasificar todavía» (ui-spec).
  - **Escritorio.** El informe alimenta la pestaña de revisión (UI-DEC-012) y crear el documento nuevo usa `Nuevo` y `GuardarComo` de 002.
  - **CLI (012).** Usa el mismo informe para su código de salida y su JSON.

## R-004 · Directivas hostiles (RF-111, RF-112)

- **Decisión.** El analizador PlantUML reconoce y rechaza, con un diagnóstico por directiva y sin ejecutarlas:
  - `!include`, `!includeurl`, `!includesub` e `!import`;
  - `%getenv` y `%load_json`;
  - `!theme` remoto;
  - imágenes y recursos con URL;
  - cualquier directiva de preprocesador que lea archivos, el entorno o la red.

  Un `@startuml` sin secuencia recibe `SEQ-TIPO-NO-ADMITIDO`. El analizador no tiene acceso a archivos ni a red por construcción: solo recibe el texto.

## R-005 · Motor oficial opcional (RF-110)

- **Decisión.**
  - **Configuración.** Las rutas de `java.exe` y del motor se guardan en el almacén local de 001, nunca en el proyecto.
  - **Ejecución.** Proceso hijo con `os/exec` sin shell, `-DPLANTUML_SECURITY_PROFILE=SANDBOX`, `-Xmx512m`, entrada y salida estándar, sin argumentos de archivo y tiempo máximo de 30 s.
  - **Contención.** En Windows, el proceso entra en un Job Object con límite de memoria y se termina el árbol al cancelar. Requiere golang.org/x/sys, previsto en TESTING.
  - **Filtrado previo.** La fuente pasa antes por el filtro de R-004, de modo que una directiva hostil nunca llega al motor.
  - **Disponibilidad.** Si falta Java o el motor, la opción aparece no disponible con su motivo.
- **Pendiente del promotor (D-007-2).** Aprobar golang.org/x/sys para el Job Object en producción, no solo en el ayudante de pruebas.

## R-006 · Matriz de edición (RF-116)

- **Propuesta. Pendiente del promotor (D-007-3).** Común a las tres sintaxis:

| Operación | Estado |
|---|---|
| Mover y redimensionar (separación y anchura) y estilos | Admitida, en el complemento sin tocar la fuente |
| Reordenar participantes | Admitida, con edición mínima de las declaraciones; no toca los mensajes |
| Cambiar etiqueta de participante, mensaje o nota | Admitida, con edición mínima |
| Cambiar el tipo de mensaje | Admitida, con edición de la flecha |
| Crear participante, mensaje o nota | Admitida, con inserción en la posición elegida |
| Borrar | Admitida con diferencias |
| Mover mensajes entre fragmentos | No admitida; motivo: «Cambia la estructura: edítalo en el código» |

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-007-1 | Analizadores y emisores propios en Go para las tres sintaxis | Sí |
| D-007-2 | golang.org/x/sys para contener el motor PlantUML | Sí, solo en el adaptador de Windows |
| D-007-3 | Matriz de edición de secuencias | Tabla de R-006 |
