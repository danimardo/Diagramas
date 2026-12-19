# Esquema · Editor y diagnósticos (UI-SCR-002, UI-DEC-008)

Referencia: [ui-spec](../../ui-spec.md)

```text
├───────────────────────────────────────────────────────────────────┤
│  7                                         ┌ Buscar ─────────────┐│  Ctrl+F
│  8  Table pedidos {                        │ cliente   3 de 12 ↑↓ ✕││
│  9    id int [pk]                          └─────────────────────┘│
│ 10 ✕  cliente_id int [ref: > clientez.id]                          │
│         ~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~                          │
│         ┌ Error ────────────────────────────────────────┐         │
│         │ La referencia clientez.id no existe.          │         │
│         │ Correcciones (Ctrl+.)                         │         │
│         │  › Cambiar a clientes.id                      │         │
│         └───────────────────────────────────────────────┘         │
│ 11 ⚠  fecha date                                                  │
│ 14 💡 }                                                           │
├───────────────────────────────────────────────────────────────────┤
│ PROBLEMAS (3)  ACTIVIDAD          [Todas las gravedades ▾]     ✕  │
│ ▾ ventas.dbml (3)                                                 │
│   ✕ Error · La referencia clientez.id no existe.    línea 10  [⚡]│
│   ⚠ Advertencia · Tabla pedidos sin índice en fecha línea 11      │
│   💡 Recomendación · Nombre en singular            línea 14       │
└───────────────────────────────────────────────────────────────────┘
```

✕ error · ⚠ advertencia · 💡 recomendación · ⓘ información. Cada icono va acompañado del nombre de la gravedad en el panel y en el nombre accesible. [⚡] abre las correcciones de ese problema.
