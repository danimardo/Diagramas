# ADR-003 · Dos representaciones de proyecto

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 002, 011 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Git necesita archivos independientes y el intercambio necesita un único paquete.

## Decisión

Compartir un manifiesto JSON versionado entre carpeta y contenedor comprimido .diagramas. Separar fuentes, layouts y recursos mediante rutas relativas.

## Alternativas consideradas

Un JSON monolítico dificulta diferencias. Dos formatos lógicos introducirían migraciones divergentes.

## Consecuencias y comprobación

Probar carpeta → paquete → carpeta sin SQLite, conservando contenido y referencias. Rechazar rutas externas y validar recursos antes de reemplazar el destino. El códec queda pendiente.
