# ADR-002 · Persistencia híbrida

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 002 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Los proyectos deben viajar sin la sesión privada del autor.

## Decisión

Los archivos son la fuente de verdad del proyecto. Usar SQLite local con SQL directo parametrizado para sesión, preferencias, recientes, historial, índices y recuperación. Sin ORM.

## Alternativas consideradas

Una base única dificulta Git. Solo archivos complica actualizaciones transaccionales del historial.

## Consecuencias y comprobación

Versionar el esquema interno. Un fallo del índice tras guardar no invalida el archivo. Reconstruir derivados y avisar si quedó pendiente una copia de recuperación.
