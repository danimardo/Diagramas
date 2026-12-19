# Esquema · Comparación de esquemas (UI-SCR-003)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────────┤
│ Comparación: modelo local ↔ ventas-prod (instantánea 19-12 07:00) ✕ │
│ Solo estructura · [Paralelo | Superpuesto] · Filtro [Todos ▾]        │
├─────────────────────────────┬────────────────────────────────────────┤
│ DIFERENCIAS (7)             │  LOCAL            │  CATÁLOGO          │
│ ▾ pedidos                   │  ┌──────────┐     │  ┌──────────┐      │
│   ~ total numeric(10,2→12,2)│  │ pedidos  │     │  │ pedidos ~│      │
│   + fecha_envio date        │  └──────────┘     │  └──────────┘      │
│ ▾ clientes → cuentas        │                   │                    │
│   ? Renombrado probable     │                   │                    │
│     Confianza: alta         │                   │                    │
│     [Confirmar] [Rechazar]  │                   │                    │
│     [Dejar pendiente]       │                   │                    │
│ − auditoria_tmp (baja)      │                   │                    │
├─────────────────────────────┴────────────────────────────────────────┤
│ [Correspondencias…]  [Incorporar al modelo…]  [Crear migración…]     │
└──────────────────────────────────────────────────────────────────────┘
```

`+` alta, `~` cambio, `−` baja y `?` correspondencia por confirmar, siempre con texto.
