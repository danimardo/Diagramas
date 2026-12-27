# Esquema · Inicio (UI-SCR-001) y explorador

Referencia: [ui-spec](../../ui-spec.md)

Desde el 27-12-2026, Inicio sigue la propuesta C de UI-DEC-044. El nombre del archivo se conserva para no romper enlaces.

```text
├──┬──────────────────┬───────────────────────────────────────────────────────┤
│▣ │ EXPLORADOR       │ Inicio ✕ │ pedidos.dbml (Comercio) ● ✕               │
│  │ ▾ Comercio       ├───────────────────────────────────────────────────────┤
│  │   ventas.dbml ●  │ ¿Qué quieres hacer?                                   │
│  │   pedidos.dbml   │ Crear algo nuevo            Continuar con lo que tienes│
│  │   🔗 tarifas.sql │ ┌───────┬───────────────┐   ┌───────────────────────┐ │
│  │ ▾ Facturación    │ │dibujo │Nuevo documento│   │ Comercio            ✕ │ │
│  │   pedidos.dbml   │ ├────┬──┴─┬────┬────┬───┤   │ Facturación         ✕ │ │
│  │   ⚠ precios.dbml │ │DBML│Mmd │Puml│.seq│BPM│   │  No encontrado        │ │
│  │     no encontrado│ └────┴────┴────┴────┴───┘   │  [Relocalizar…]       │ │
│  │ Sin proyecto     │ ┌───────┬───────────────┐   └───────────────────────┘ │
│  │   Sin título 1 ● │ │dibujo │Nuevo proyecto │   [Abrir archivo o paquete] │
│  │                  │ └───────┴───────────────┘   [Abrir carpeta…]          │
└──┴──────────────────┴───────────────────────────────────────────────────────┘
```

● cambios sin guardar · 🔗 vinculado · ⚠ destino roto. Cada marca tiene también texto en el nombre accesible.
