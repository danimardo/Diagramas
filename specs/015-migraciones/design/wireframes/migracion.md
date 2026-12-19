# Esquema · Migración (UI-SCR-030, UI-DEC-020)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────────┤
│ Migración: local → ventas-prod ✕ │                                    │
├──────────────────┬───────────────────────────────┬───────────────────┤
│ ✓ Destino        │ OPERACIONES (18)              │ INSPECTOR         │
│   PostgreSQL 16  │ ▾ Crítico (1)                 │ Excluir           │
│ ● Operaciones    │   [ ] DROP TABLE auditoria_tmp│ clientes afecta a:│
│   2 excluidas    │       destructiva · excluida  │ ▾ pedidos.fk_cli  │
│ ✓ Estrategia     │ ▾ Alto (2)                    │   falta: clientes │
│   Por bloques    │   [x] ALTER pedidos.total     │   [Reconsiderar]  │
│ ⚠ Simulación     │ ▾ Bajo (15)                   │   [Dejar pendiente]│
│   Desactualizada │   [x] CREATE INDEX …          │                   │
│   [Recalcular]   │                               │                   │
│ ⊘ Generación     │                               │                   │
│   Requiere una   │                               │                   │
│   simulación     │                               │                   │
│   vigente        │                               │                   │
├──────────────────┴───────────────────────────────┴───────────────────┤
│ Nunca se ejecuta SQL sobre la base de datos.       [Generar…] (inactivo)│
└──────────────────────────────────────────────────────────────────────┘
```
