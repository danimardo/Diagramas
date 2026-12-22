# Contrato · Relaciones lógicas, decisiones y vistas guardadas en el proyecto

Formato 1 · 006 T016 (R1-26) · RF-055 y RF-055c · [Modelo de datos](../data-model.md) · [Manifiesto de 002](../../002-proyectos/contracts/manifiesto.md)

Definido por delegación del promotor el 19-12-2026. Lo implementa `internal/models` (lectura, validación y escritura); T012 lo conecta con el proyecto y la interfaz.

## Archivos

Dos archivos JSON en UTF-8 sin BOM dentro de la carpeta o del paquete `.diagramas`, con las rutas relativas y las reglas de rutas de 002.

| Archivo | Contenido | Referencia |
|---|---|---|
| `vistas/<nombre>.json` | Una vista guardada (RF-055c) | Entrada de `vistas[]` del manifiesto, con el mismo `id` y `documento` |
| `relaciones/<documento>.json` | Relaciones lógicas y decisiones sobre sugerencias de un documento (RF-055) | Por convención, el identificador del documento del manifiesto |

### Vista guardada

```json
{
  "formato": 1,
  "id": "UUID",
  "documento": "UUID",
  "nombre": "Pedidos y clientes",
  "modalidad": "estatica",
  "exploracion": {
    "origen": "tabla:ventas.pedidos",
    "profundidad": 2,
    "direccion": "ambas",
    "tipos": ["fisica", "logica"],
    "esquemas": ["ventas"]
  },
  "tablas": ["tabla:ventas.pedidos", "tabla:ventas.clientes"],
  "distribucion": { "tabla:ventas.pedidos": { "x": 0, "y": 0 } },
  "personalizaciones": { "tabla:ventas.pedidos": { "nivel": "completo", "fijada": true, "camposOcultos": [] } }
}
```

- `modalidad`: `estatica` conserva la lista `tablas` capturada; `dinamica` recalcula la exploración sobre el modelo actual y `tablas` guarda la última composición aceptada, para previsualizar altas y bajas antes de incorporarlas.
- `exploracion`: los parámetros de `relations.Exploracion` (`direccion` es `ascendente`, `descendente` o `ambas`; `tipos`, de `fisica`, `logica` y `sugerida`).
- `distribucion`: posición de cada tabla de la vista, en unidades de la escena.
- `personalizaciones`: por tabla, `nivel` de detalle (`esquematico`, `relaciones`, `compacto`, `completo` o `detallado`, RF-054), si está `fijada` y sus `camposOcultos` (ACL-010).

### Relaciones del documento

```json
{
  "formato": 1,
  "documento": "UUID",
  "logicas": [
    { "id": "logica:tabla:public.pedidos.cliente_id->tabla:public.clientes.id",
      "origen": { "tabla": "tabla:public.pedidos", "columnas": ["cliente_id"] },
      "destino": { "tabla": "tabla:public.clientes", "columnas": ["id"] } }
  ],
  "decisiones": [
    { "sugerencia": "sugerencia:tabla:public.pedidos.id_clientes->tabla:public.clientes.id", "estado": "rechazada" }
  ]
}
```

- Una relación lógica nunca es una clave foránea: 011 y 015 no la convierten en DDL ni en migración salvo conversión explícita de la persona (CA-055).
- `estado` es `aceptada`, `rechazada` u `oculta`. Las rechazadas y ocultas se guardan para no volver a proponerlas.

## Reglas

- **Versión.** `formato` es un entero. Un formato mayor que 1 devuelve `PRY-FORMATO-POSTERIOR` y no se reescribe.
- **Desconocidos.** Toda propiedad desconocida del objeto raíz y de cada objeto anidado conocido (`exploracion`, cada posición de `distribucion`, cada entrada de `personalizaciones`, cada relación lógica con sus extremos y cada decisión) se conserva al reescribir (VAL-002).
- **Identificadores.** Los de tablas, relaciones y sugerencias siguen RF-100 y no superan 256 bytes; `id` y `documento` son UUID.
- **Topes.** Archivo de hasta 16 MiB; hasta 5.000 tablas por vista (las de 006); hasta 25.000 relaciones lógicas y 25.000 decisiones por documento (D-003-1); profundidad de 1 a 10; nombre de hasta 256 bytes. Superarlos devuelve `PRY-TOPE-SUPERADO` con `campo`.
- **Errores.** `PRY-VISTA-ILEGIBLE` y `PRY-RELACIONES-ILEGIBLE` con `motivo` (el campo que no cumple), `PRY-FORMATO-POSTERIOR` y `PRY-TOPE-SUPERADO`.
- **Escritura.** Claves en orden fijo, sangría de dos espacios y salto de línea final, para diferencias legibles en Git.
