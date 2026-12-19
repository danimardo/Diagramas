# ADR-008 · Historial persistente y restauración

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 002, 010 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Una sesión puede interrumpirse y el usuario necesita comparar versiones anteriores.

## Decisión

Guardar en SQLite local deshacer y rehacer entre sesiones, recuperación, puntos de restauración y diferencias con retención configurable.

## Alternativas consideradas

La memoria se pierde al cerrar. Depender de Git excluye proyectos sin repositorio.

## Consecuencias y comprobación

Separar borradores recuperables de la última revisión guardada. Restaurar como cambio revisable y comprobar conflictos antes de guardar. Definir retención y consumo en 002 sin fijar todavía valores.
