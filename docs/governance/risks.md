# Riesgos y decisiones pendientes

Registro inicial del 18-12-2026. La [intención](../../.specify/memory/product-intent.md) identifica supuestos. Todos permanecen abiertos hasta disponer de evidencia. Los números remiten al [mapa](feature-map.md).

| Supuesto | Responsable y momento | Experimento y criterio de salida |
|---|---|---|
| ASM-001 · Diseño | 001, antes de extender componentes | Compilar una selección Svelte 5 sin Tauri, medir foco, contraste y temas en Wails. Adaptar o reemplazar piezas incompatibles. |
| ASM-002 · Derechos | 001 y 016, antes de incorporar o distribuir | Inventariar procedencia, permisos, avisos y activos. Excluir logos y cualquier recurso sin derecho acreditado. |
| ASM-003 · Motor sin pantalla | 003 y 012, antes de fijar motor | Renderizar los mismos casos con red bloqueada y sin sesión gráfica. Comparar geometría y contenido con escritorio. Medir peso, fuentes y dependencias de navegador. |
| ASM-004 · Fidelidad | 006–010, antes de cerrar cada adaptador | Renombrar, insertar y eliminar en fuentes comentadas. Comprobar fragmentos, referencias y cancelación ante regeneración. Exponer límites por lenguaje. |
| ASM-005 · Escala | 003, 005 y 017 | Medir interacción, memoria y exportación con 1.000 elementos o más y miles de relaciones. Acordar umbrales sobre equipos registrados. |
| ASM-006 · Actualización | 016, antes de publicar | Validar endpoint y canales con entorno controlado, política antigua o inválida, desconexión y actualización interrumpida. |
| ASM-007 · Instalación | 012 y 016 | Comprobar permisos, modo solo CLI sin pantalla, mínima local, actualización, recuperación y desinstalación por destino. |
| ASM-008 · Distribución de terceros | 013 y 016 | Revisar licencias y redistribución de controladores, gestor ODBC y motores. Probar cada combinación declarada en equipo limpio. |
| ASM-009 · Draw.io | 011 | Realizar ida y vuelta con estilos, grupos, conexiones y recursos. Documentar diferencias y advertir antes de una conversión con pérdidas. |

## Preferencias evaluadas

| Preferencia | Fundamento y condición de revisión |
|---|---|
| PREF-001 | El paquete 1.14.0 contiene Svelte 5 y tokens separados de Tauri. Su carácter privado obliga a revisar derechos y compilación antes de incorporarlo. |
| PREF-002 | Compartir temas y flujos reduce divergencias. Probar en cada WebView y admitir convenciones nativas de foco y menús. |
| PREF-003 | Un mismo caso de uso para CLI y escritorio permite cotejar salidas. Separar adaptadores si un motor necesita servicios gráficos. |
| PREF-004 | Cuatro lenguajes y cinco motores justifican adaptadores. Evitar un sistema de plugins dinámicos sin necesidad demostrada. |
| PREF-005 | La carpeta permite diferencias legibles en Git. El paquete conserva el mismo manifiesto. Verificar portabilidad entre sistemas. |
| PREF-006 | Exigir evidencia de mantenimiento, licencias y compatibilidad en el plan. Sustituir bibliotecas sin soporte con una evaluación documentada. |
| PREF-007 | Las conversiones sin red favorecen dependencias locales mínimas. Medir el coste de cada motor y separar requisitos ODBC opcionales. |

## Antes de cada hito

- **Configuración**. Se encontraron Claude Code y Spec Kit CLI, pero no un repositorio Git inicializado ni la integración local de comandos. Go y wails3 no aparecían en PATH. Revisar versiones y permisos antes del arranque. Localizar plantillas comunes de intención, política de modelos y UXEF canónico. No asumir que los materiales del panel de licencias equivalen a los del producto.
- **Especificación**. Inventariar la referencia funcional y determinar cobertura por lenguaje, tipos de Mermaid, conversiones con pérdida, retención local y tratamiento de lotes con colisiones. Mantener el alcance de PI-001.
- **Plan**. Concretar formato físico del contenedor, migraciones de SQLite local, recuperación ante escrituras parciales, límites de recursos, controladores por destino, versiones mínimas y presupuestos de rendimiento. Separar credenciales de los datos de proyecto.
- **Publicación**. Resolver nombre y firma pública independiente, titularidad, soporte de versiones, matriz real del instalador, aprovisionamiento de política en modo CLI, retención de SBOM, horario de vigilancia y prueba de correo. La disponibilidad del nombre como marca sigue pendiente.

Si un riesgo afecta a una garantía, bloquear únicamente el cierre dependiente. Cambiar diseño mediante ADR si procede. No rebajar una garantía sin la decisión humana correspondiente.
