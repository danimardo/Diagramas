# Esquema · Avisos del catálogo (UI-DEC-019)

Referencia: [ui-spec](../../ui-spec.md)

```text
┌ Notificaciones ───────────────────────────────────────────────┐
│ ▲ Alta · Comercio · ventas-prod                                │
│   Columna pedidos.total: numeric(10,2) → numeric(12,2)        │
│   Detectado 3 veces · primera 18-12 07:00 · última 19-12 07:00 │
│   [Ver comparación]  [Descartar ▾]                             │
│                       ├ Durante… (1 día, 1 semana, 1 mes)      │
│                       ├ Mientras no cambie                     │
│                       └ Siempre (crear regla)                  │
│ ● Informativa · Comercio · ventas-prod                         │
│   Índice nuevo pedidos_fecha_idx                               │
│ ⚠ Credenciales necesarias · facturas                           │
│   Se omitió la comprobación de las 07:00. [Introducir…]        │
└────────────────────────────────────────────────────────────────┘
```

La importancia se indica con icono y texto. Las exclusiones son personales de este equipo.
