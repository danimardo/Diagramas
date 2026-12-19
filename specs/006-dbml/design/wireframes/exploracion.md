# Esquema · Exploración de relaciones (UI-SCR-017, UI-DEC-009)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────┬────────────────────┤
│         ┌──────────┐   PREVISUALIZACIÓN       │ EXPLORAR DESDE     │
│         │ clientes │◀ ─ ─ ─ ┐                 │ pedidos            │
│         └──────────┘        ┆                 │                    │
│   ┏━━━━━━━━━━┓         ┌ ─ ─ ─ ─ ┐            │ Profundidad [2 ▾]  │
│   ┃ pedidos  ┃━━━━━━━━▶  pagos                │ Dirección          │
│   ┃ +2 rel.  ┃         └ ─ ─ ─ ─ ┘            │ (•) Ambas          │
│   ┗━━━━━━━━━━┛                                │ ( ) Ascendente     │
│        ┃              ┌ ─ ─ ─ ─ ┐             │ ( ) Descendente    │
│        ┗━━━━━━━━━━━━━▶  lineas                │ Tipos [x] Física   │
│                       └ ─ ─ ─ ─ ┘             │       [x] Lógica   │
│                                               │       [ ] Sugerida │
│ ━ física  ─ ─ lógica  ┄┄ sugerida             │ Esquemas [Todos ▾] │
│                                               │                    │
│                                               │ 3 tablas nuevas    │
│                                               │ [Incorporar]       │
│                                               │ [Cancelar]  Esc    │
│                                               │ [Guardar como      │
│                                               │  vista…]           │
└──────────────────────────────────────────────┴────────────────────┘
```

Las candidatas se dibujan atenuadas y con borde discontinuo, nunca solo con un color distinto.
