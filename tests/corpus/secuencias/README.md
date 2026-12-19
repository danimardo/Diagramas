# Corpus de secuencias (007)

Casos por construcción y por sintaxis (RF-109). Cada archivo es pequeño y está escrito para este repositorio.

| Extensión | Sintaxis | Referencia |
|---|---|---|
| `.seq` | Diagrams v0.0.4 | Inventario R-007 de [research.md](../../../specs/007-secuencias/research.md) |
| `.mmd` | Mermaid `sequenceDiagram` | mermaid 13.0.0 |
| `.puml` | PlantUML | PlantUML 1.2026.10 |

- Una construcción por nombre: `participantes`, `mensajes`, `activaciones`, `notas`, `fragmentos`, `opt-par`, `critico-break`, `numeracion`, `cajas`, `tipos-participante`, `grupo-ref`, `divisor-retardo`, `estilos` y `comentarios`. No todas existen en las tres sintaxis.
- `error-linea.*`: línea no reconocida y recuperación.
- `hostil-*.puml`: una directiva hostil por archivo (RF-111). Las rutas citadas no se leen nunca.
- `tipo-*.puml`: diagramas PlantUML que no son de secuencia (RF-112).
- `clasificacion.md`: matriz generada por la prueba de conversión (CA-109).
