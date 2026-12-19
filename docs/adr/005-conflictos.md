# ADR-005 · Conflictos al guardar

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 002, 004 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Git, otra aplicación o el usuario pueden cambiar archivos abiertos.

## Decisión

Comparar la revisión leída con el destino al guardar. Ofrecer sobrescribir con confirmación, recargar o cancelar. Volver a comprobar antes de sustituir.

## Alternativas consideradas

Se descartaron la vigilancia permanente y la fusión automática.

## Consecuencias y comprobación

La cancelación conserva cambios locales. Validar destino borrado, dos escritores y cambio durante la confirmación. Identificar las garantías reales del sistema de archivos.
