# Modelo de datos · 003 Núcleo y motores de renderizado

Fase 1 del [plan](plan.md). Tipos de `internal/diagrams`. Contrato completo en [escena y diagnósticos](contracts/escena.md).

| Entidad | Campos | Reglas |
|---|---|---|
| SolicitudEscena | documentoId, revision, lenguaje, fuente, opciones, operacionId | Sin revisión o con lenguaje no admitido se rechaza antes de invocar un motor (CA-099). Fuente hasta 16 MiB (D-003-1). |
| Opciones | tema (tokens), detalle, vistaGuardadaId? | Solo referencias a tokens; nunca colores literales. |
| Escena | documentoId, revision, estado (`vigente` u `obsoleta`), motor {nombre, version}, elementos[], relaciones[], limites | Ordenada por identificador. |
| Elemento | id, tipo, geometria {x, y, ancho, alto}, estilo (token), etiqueta?, rango? {desde, hasta}, padre? | id estable según [R-002](research.md#r-002--identificadores-estables-rf-100). |
| Relacion | id, tipo, origen, destino, puntos[], estilo, cardinalidad?, rango? | Origen y destino existen en la escena. |
| Diagnostico | codigo, gravedad, clase, rango?, parametros, documentoId | Sin texto libre. |
| ResultadoEscena | operacionId, estado (`terminada`, `cancelada` o `fallida`), escena?, diagnosticos[] | Una escena `obsoleta` solo procede de la última válida. |
| Operacion de renderizado | id, documentoId, revision, aceptada, terminada? | Aceptada ≠ terminada. |

## Estados de la escena de un documento

```text
sin escena ──solicitud──▶ produciendo ──ok, revisión vigente──▶ vigente
                              │  ├──resultado de revisión antigua──▶ (se descarta)
                              │  └──cancelada──▶ estado anterior
vigente ──error de sintaxis en revisión nueva──▶ obsoleta (última válida)
obsoleta ──revisión nueva válida──▶ produciendo
```
