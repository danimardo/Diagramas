# ADR-010 · Instalación y actualización firmada

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 012, 016 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

La aplicación pública necesita distribución para escritorio y servidores con políticas verificables.

## Decisión

Usar instaladores convencionales con selección completa o solo CLI. Firmar inicialmente con Ed25519 y prever certificados oficiales posteriores. Aplicar la mínima firmada conocida también desconectado.

## Alternativas consideradas

Se descartaron paquetes portables y una distribución independiente de la CLI. La firma propia no sustituye la confianza del sistema operativo.

## Consecuencias y comprobación

Validar el modo sin pantalla en cada destino declarado. La CLI no instala, descarga ni abre ventanas. Probar actualización manual y automática en escritorio, rollback y conservación de datos.

## Actualización del 19-12-2026 · Destinos por fases

Por DEC-022 (PI-001 1.2.0 y constitución 2.0.0), la primera versión se distribuye y verifica solo en Windows x64, con instalador NSIS por usuario. macOS Apple Silicon ARM64 y Linux x64 se incorporan cuando la primera versión esté construida, aprobada y en funcionamiento. macOS Intel no está planificado. La decisión de formato, firma y actualizador no cambia. Los adaptadores por sistema se mantienen portables para no tener que reescribir al incorporarlos. La [matriz de destinos](../governance/security-maintenance.md) refleja este reparto.
