# UXEF para el Método Mardomingo · v1.0.0

Adaptación local de UXEF 1.0.0 del 13 de diciembre de 2026. Úsala desde UX.md §33 de la biblioteca de destino. Conserva su sistema de diseño, su perfil de plataforma, los niveles de impacto y la aprobación de §33.9. Mantén el selector de modelos, los presupuestos y la orquestación vigentes. CAPACIDADES.md es una guía para ese selector. Las recomendaciones de puntuación y tamaños son orientativas.

## Incorporación al proyecto

1. En la preparación global con UI, identifica primero el contrato de docs/ui/, la constitución, las instrucciones del agente y las extensiones del proyecto. Propón el cambio dentro de la aprobación habitual. En una auditoría de solo lectura utiliza esta biblioteca directamente.
2. En la implementación autorizada copia esta versión documental a `docs/ui/uxef/` manteniendo rutas relativas. Incluye los ocho estándares para trabajar sin la unidad S. Copiar no implica cargar todo en contexto. Deja fuera `tools/` salvo los recursos seleccionados. Mantén los ejemplos de pruebas fuera del descubrimiento automático. Si existe un contrato equivalente, registra la ruta real y adapta las referencias. No sobrescribas personalizaciones.
3. Crea `docs/ui/uxef.lock.json` desde [el ejemplo](templates/uxef.lock.example.json). Completa versión, módulos, masterRef, raíz, extensiones y SHA-256 real de CORE.md. Añade hashes relativos de los archivos copiados para detectar modificaciones. Guarda las extensiones locales aparte. En otra ejecución comprueba el registro y reutiliza lo instalado. Para actualizar compara origen, copia y cambios locales según [GOVERNANCE](GOVERNANCE.md).
4. Fusiona la referencia breve de [SPECKIT](SPECKIT.md) en la constitución y las instrucciones activas. Incluye el enlace a [COMPOSICION](COMPOSICION.md) en la fase de diseño. Verifica desde el repositorio que las referencias funcionan sin S: ni Downloads. Si falta la fuente, continúa con el contrato disponible e identifica lo pendiente, sin afirmar que se instaló.
5. Cada funcionalidad carga [CORE](CORE.md), [INDEX](INDEX.md) y solo los módulos pertinentes. Integra los campos de templates en los artefactos existentes. El perfil vive en arquitectura-visual.md, las decisiones propias en ui-spec.md, los criterios funcionales en spec.md y las evidencias en la revisión de §33.10. Evita informes duplicados.

## Adaptación y límites

Se conservan 45 reglas, 14 patrones, las fuentes y las plantillas. El esquema admite UX-A11Y. Contrasta también cada ID con el catálogo. Se han unificado las rutas, separado el diseño del plan y convertido el test de referencia en ejemplo inactivo. Los prompts de origen se integran en los de cada biblioteca. La selección de plataforma procede de la biblioteca activa. Los ejemplos, el caso práctico y las referencias externas no prueban resultados en tu producto.
