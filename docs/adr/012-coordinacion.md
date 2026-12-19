# ADR-012 · Coordinación en Claude Code

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 001–017 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

El trabajo paralelo puede contaminar pruebas y modificar contratos compartidos.

## Decisión

Un coordinador integra, hasta cuatro escritores usan worktrees fijos y dos plazas de lectura revisan o investigan. Una sola validación pesada en todo el proyecto.

## Alternativas consideradas

Una copia compartida dificulta atribuir cambios. Asignar por número de funcionalidad ignora dependencias reales.

## Consecuencias y comprobación

Registrar base, alcance, evidencia y reserva de recursos por tarea. Ensayar aislamiento y recuperación antes de habilitar trabajo autónomo. Sin delegación anidada.
