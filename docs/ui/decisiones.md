# Decisiones de arquitectura visual

Registro de decisiones `UI-DEC`. Cada una indica motivo, alternativas descartadas y contrato afectado. UI-DEC-001 a UI-DEC-003 **aprobadas** por el promotor en el chat el 19-12-2026 («si»).

## UI-DEC-001 · Espacio de trabajo de documentos

- **Tarea comparada.** Frecuente: editar un diagrama y consultar su proyecto. De riesgo: un DBA recibe un aviso del catálogo, revisa la comparación y vuelve al modelo. Caso de error: la lectura del catálogo falla a mitad.
- **A · Módulos a pantalla completa** (prototipo anterior). La barra lateral sustituye toda el área: Inicio, Editor, Datos, Cambios y Ajustes. Es sencilla y cada módulo tiene todo el espacio. Pero al consultar Datos o Cambios desaparece el documento, no admite varias pestañas ni la jerarquía lateral de RF-015, y obliga a recordar el estado del editor al volver.
- **B · Espacio de trabajo con panel lateral y pestañas** (elegida). La barra lateral elige el panel lateral. Documentos, comparaciones y preferencias son pestañas. Cumple RF-013, RF-015, RF-016, RF-017 y RF-006. El aviso abre su comparación en una pestaña junto al modelo, y el error de lectura se muestra en la conexión sin tocar el documento. Su coste es más densidad visual, que se mitiga plegando paneles.
- **Contrato afectado.** UI-REG-002 a UI-REG-009 y todos los módulos.

## UI-DEC-002 · Marco y menú nativos

- **A · Marco propio** con cabecera personalizada, como el prototipo anterior. Permite identidad visual y vidrio en la cabecera, pero hay que reimplementar arrastre, ajuste de Windows, botones de ventana y accesibilidad del menú, y comprobarlo a mano.
- **B · Marco y menú nativos de Windows** (elegida). Accesibles por defecto, con atajos Alt estándar y menos riesgo en la primera versión. La identidad queda en el contenido.
- **Contrato afectado.** UI-REG-001. Revisable al incorporar macOS y Linux.

## UI-DEC-003 · Ventana mínima y reorganización

- **A · Distribución adaptable hasta tamaños de móvil**, como el prototipo anterior. No corresponde a un producto de escritorio y duplica pruebas.
- **B · Mínimo de 1024 × 640 px lógicos**, con paneles plegados por debajo de 1280 px (elegida). Cubre portátiles con escalado del 150 % y ventanas divididas en monitores de 2560 px.
- **Contrato afectado.** `window_rules` del YAML.

## Decisiones de las funcionalidades

Se definen en el `ui-spec.md` de cada funcionalidad. Este índice solo las localiza. Aprobadas por el promotor el 19-12-2026 (lotes 1 a 4).

| ID | Decisión | Dónde |
|---|---|---|
| UI-DEC-004 | Preferencias por categorías con buscador y guardado inmediato | [001](../../specs/001-infraestructura/ui-spec.md) |
| UI-DEC-005 | Recuperación al arrancar con banda de avisos y pestaña | [002](../../specs/002-proyectos/ui-spec.md) |
| UI-DEC-006 | Conflicto externo en banda persistente | [002](../../specs/002-proyectos/ui-spec.md) |
| UI-DEC-007 | Búsqueda en proyecto como actividad del panel lateral (amplía el contrato) | [004](../../specs/004-editor/ui-spec.md) |
| UI-DEC-008 | Correcciones desde el editor y el panel de problemas | [004](../../specs/004-editor/ui-spec.md) |
| UI-DEC-009 | Exploración de relaciones en el lienzo con parámetros en el inspector (amplía el contrato) | [006](../../specs/006-dbml/ui-spec.md) |
| UI-DEC-010 | Estilos en el inspector con origen por propiedad | [005](../../specs/005-lienzo/ui-spec.md) |
| UI-DEC-011 | Reorganizar al momento con deshacer en un paso | [005](../../specs/005-lienzo/ui-spec.md) |
| UI-DEC-012 | Revisión de conversión con pérdidas en una pestaña | [007](../../specs/007-secuencias/ui-spec.md) |
| UI-DEC-013 | Historial como pestaña del panel inferior (amplía el contrato) | [010](../../specs/010-edicion-bidireccional/ui-spec.md) |
| UI-DEC-014 | Diálogo para exportar el documento activo y pestaña para publicar | [011](../../specs/011-intercambio/ui-spec.md) |
| UI-DEC-015 | Importación en pestaña de revisión | [011](../../specs/011-intercambio/ui-spec.md) |
| UI-DEC-016 | Actualización lista como indicador y aviso, sin interrumpir (amplía el contrato) | [016](../../specs/016-distribucion/ui-spec.md) |
| UI-DEC-017 | Autorización de comprobaciones en producción en diálogo propio | [013](../../specs/013-conectores/ui-spec.md) |
| UI-DEC-018 | Importación de catálogo en pestaña | [014](../../specs/014-ingenieria-inversa/ui-spec.md) |
| UI-DEC-019 | Descartar un aviso con alcance | [014](../../specs/014-ingenieria-inversa/ui-spec.md) |
| UI-DEC-020 | Migración en pestaña por secciones con estado (amplía el contrato) | [015](../../specs/015-migraciones/ui-spec.md) |
