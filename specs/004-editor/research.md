# Investigación · 004 Editor de código y previsualización

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-007 y UI-DEC-008), planes aprobados de [002](../002-proyectos/plan.md) y [003](../003-renderizado/plan.md), y [versiones](../../docs/versiones.md).

## R-001 · Editor

- **Decisión.** Usar CodeMirror 6.0.2, ya aprobado, con las extensiones de estado, vista, búsqueda en documento, autocompletado e integración de diagnósticos. Fijar en el arranque acompañado la versión exacta de cada extensión y registrarla en versiones.md, igual que D-001-4 (**D-004-1**).
- **Integración.** El texto que muestra CodeMirror es una vista de la fuente de 002. Cada transacción de CodeMirror se traduce a `AplicarCambios` con la revisión base. Una respuesta `DOC-REVISION-OBSOLETA` vuelve a sincronizar la vista sin perder el cursor.

## R-002 · Resaltado por lenguaje (RF-106)

- **Decisión.**
  - **BPMN XML.** El modo XML de CodeMirror.
  - **Mermaid.** Las gramáticas de resaltado que mermaid 13.0.0 genera para cada familia y publica en sus paquetes de lenguaje. La versión exacta del paquete se verifica en el arranque.
  - **DBML y PlantUML.** Un tokenizador propio en modo flujo, sin dependencias, con palabras clave, identificadores, literales y comentarios.
  - **Colores.** Todos los tokens de resaltado salen del sistema de diseño, y una prueba mide su contraste de 4,5:1 en ambos temas.

## R-003 · Diagnósticos en el editor

- **Decisión.** Los diagnósticos llegan con el resultado de escena de 003 (RF-101) y se muestran en su rango, con un subrayado distinto por gravedad y un icono en el margen. Se retiran cuando la revisión vigente ya no los produce, comparando por código y rango. El texto sale del catálogo i18n.
- **Reglas configurables (RF-050).** Cada adaptador de lenguaje publica sus reglas de calidad con código, gravedad por defecto y si se pueden desactivar. La activación vive en Preferencias › Editor (UI-DEC-004), guardada con el almacén de 001 por lenguaje y regla.

## R-004 · Búsqueda (RF-048, UI-DEC-007)

- **Decisión.** La búsqueda en archivos abiertos y en el proyecto se hace en Go (`internal/search`). Las expresiones regulares usan `regexp` (RE2), que garantiza tiempo lineal y evita las expresiones catastróficas. Go valida la expresión y Zod solo da el mensaje inmediato (VAL-001).
- **Búsqueda estructural.** Cada adaptador publica un índice de símbolos (definiciones y referencias con rango). La búsqueda los usa para «definición» y «referencias», sin IA.
- **Topes propuestos (D-004-2).** 10.000 resultados y 2 s por búsqueda. Al superarlos, resultado parcial marcado, cancelable y sin bloquear la edición (VAL-003).

## R-005 · Correcciones (RF-051, UI-DEC-008)

- **Decisión.** Un adaptador solo propone una corrección si es determinista: un único texto resultante. Con varias interpretaciones de negocio no la propone y el diagnóstico pide decisión humana. Una corrección es una lista de cambios de texto con la revisión base. Aplicar varias crea un único grupo de deshacer en 002.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-004-1 | Versiones exactas de las extensiones de CodeMirror y de los paquetes de lenguaje de mermaid | Fijarlas en el arranque acompañado antes de instalar |
| D-004-2 | Topes de búsqueda | 10.000 resultados y 2 s, con resultado parcial marcado |
