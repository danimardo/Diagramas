# Esquema · Paneles divididos y reorganización (RF-017, UI-DEC-011)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────┤
│ ventas.dbml ✕ │                    ║ ventas.dbml · lienzo ✕ │     │  dos grupos de pestañas
├───────────────────────────────────╫──────────────────────────────┤
│ [Código]          [Reorganizar ▾] ║ [Lienzo] [Alinear ▾] [Reorg ▾]│
│  1 Table clientes {               ║   ┌────────┐   ┌────────┐ 📌  │
│  2   id int [pk]                  ║   │clientes│───│pedidos │     │
│  …                                ║   └────────┘   └────────┘     │
│                                   ║                ┌──────┐       │
│                                   ║  [−] 80 % [+]  │▢ mini│       │
├───────────────────────────────────╨──────────────────────────────┤
│            ┌ ✓ Reorganizado · Ctrl+Z para deshacer ┐              │  confirmación transitoria
└──────────────────────────────────────────────────────────────────┘
```

Reorganizar ▾: Automática (todo) · Automática (selección) · Inteligente (todo) · Inteligente (selección). 📌 indica una tabla fijada, también anunciada como texto.
