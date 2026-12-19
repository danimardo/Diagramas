# ADR-001 · Núcleo Go compartido

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 001, 003, 012 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

La CLI funciona sin sesión gráfica y el escritorio incorpora Wails.

## Decisión

Alojar casos de uso y reglas en Go sin importar Wails. Los servicios y la CLI convierten entradas y presentan resultados. La composición elige adaptadores.

## Alternativas consideradas

Duplicar el procesamiento en Svelte y Go separaría los resultados. Un servidor local añadiría red y gestión de procesos.

## Consecuencias y comprobación

Compilar la CLI por separado. Verificar el grafo de imports y comparar escenas con iguales entradas en ambos clientes.
