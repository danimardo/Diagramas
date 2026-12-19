# Esquema · Renombrado multidocumento (UI-SCR-008)

Referencia: [ui-spec](../../ui-spec.md)

```text
┌ Renombrar clientes → cuentas ────────────────────────────────┐
│ 5 ocurrencias en 3 documentos. Revisa antes de aplicar.      │
│                                                              │
│ ▾ ventas.dbml (2)                                            │
│   [x] línea 1   Table clientes {                             │
│   [x] línea 10  cliente_id int [ref: > clientes.id]          │
│ ▾ informes.mmd (2)                                           │
│   [x] línea 4   clientes --> pedidos                         │
│   [ ] línea 9   "clientes" en un comentario                  │
│         No se cambia: texto libre, no es una referencia.     │
│ ▾ notas.puml (1)                                             │
│   [-] línea 3   participant clientes                         │
│         Ambigua: también es un participante. Revisa a mano.  │
│                                                              │
│ Se creará un punto recuperable.                              │
│                           [Cancelar]  [Aplicar 3 cambios]    │
└──────────────────────────────────────────────────────────────┘
```

Al elegir una ocurrencia se muestra su diferencia en una línea. El foco inicial está en la primera casilla.
