# Esquema · Bienvenida (UI-SCR-001) y explorador

Referencia: [ui-spec](../../ui-spec.md)

```text
├──┬──────────────────┬─────────────────────────────────────────────┤
│▣ │ EXPLORADOR       │ Bienvenida ✕ │ pedidos.dbml (Comercio) ● ✕ │
│  │ ▾ Comercio       ├─────────────────────────────────────────────┤
│  │   ventas.dbml ●  │ Bienvenida                                  │
│  │   pedidos.dbml   │ [Nuevo…  Ctrl+N]   [Abrir…]                 │
│  │   🔗 tarifas.sql │                                             │
│  │ ▾ Facturación    │ Recientes                                   │
│  │   pedidos.dbml   │  Comercio      5 documentos     [Abrir]     │
│  │   ⚠ precios.dbml │  Facturación   no se encuentra la carpeta   │
│  │     no encontrado│                [Relocalizar…]  [Quitar]     │
│  │ Sin proyecto     │  Inventario    sin permiso de lectura       │
│  │   Sin título 1 ● │                [Quitar]                     │
└──┴──────────────────┴─────────────────────────────────────────────┘
```

● cambios sin guardar · 🔗 vinculado · ⚠ destino roto. Cada marca tiene también texto en el nombre accesible.
