# ADR-011 · Calidad y vigilancia continua

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 001–017 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

La aplicación procesa documentos externos y accede a credenciales y catálogos.

## Decisión

Combinar comprobaciones rápidas, por impacto y completas con inventario por versión, vigilancia diaria y avisos en GitHub y correo al responsable.

## Alternativas consideradas

Una revisión solo al publicar no descubre problemas posteriores. Ejecutar siempre toda la matriz ralentiza la edición.

## Consecuencias y comprobación

Bloquear publicaciones con vulnerabilidades altas o críticas pendientes. Vincular informes a artefactos y distinguir análisis incompleto de ausencia de hallazgos. No activar servicios en la preparación.
