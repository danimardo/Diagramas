# ADR-006 · Renderizado híbrido intercambiable

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 003, 006–009, 011, 012 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Los lenguajes ofrecen capacidades distintas y la CLI debe funcionar sin pantalla.

## Decisión

Mantener en Go la selección de motor y los contratos de entrada, escena, diagnóstico y cancelación. Usar motores nativos o web según evidencia por lenguaje.

## Alternativas consideradas

Todo nativo obligaría a reimplementar lenguajes. Imponer Chromium añadiría peso y mantenimiento a todos los casos.

## Consecuencias y comprobación

No dar por disponible un navegador. Probar sin red, pantalla ni Node de desarrollo, con fuentes incluidas y contenido hostil. Medir tamaño y equivalencia antes de elegir motores.
