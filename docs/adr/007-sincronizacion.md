# ADR-007 · Sincronización bidireccional

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 004, 005, 010 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Una regeneración puede borrar formato, comentarios o construcciones no reconocidas.

## Decisión

Aplicar cambios selectivos sobre la revisión original y validar el resultado. Si se requiere regenerar, mostrar diferencias y esperar confirmación. Cancelar conserva íntegra la fuente.

## Alternativas consideradas

Regenerar siempre arriesga pérdidas. Prohibir toda regeneración limita operaciones válidas.

## Consecuencias y comprobación

El adaptador declara qué admite. Bloquear resultados obsoletos. Si no puede representar el cambio, explicarlo sin guardar una aproximación silenciosa. Probar deshacer y referencias cruzadas.
