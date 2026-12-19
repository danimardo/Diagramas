# Esquema · Revisión de conversión (UI-SCR-019, UI-DEC-012)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────┤
│ pedido.puml ✕ │ Conversión: pedido.puml → Mermaid ✕ │             │
├──────────────────────────────┬───────────────────────────────────┤
│ ORIGEN · PlantUML            │ RESULTADO · Mermaid (sin guardar) │
│ 12  Cliente -> Tienda: pedir │ 10  Cliente->>Tienda: pedir       │
│▶13  == Pago ==               │     (sin equivalente)             │
│ 14  group Validación         │ 11  rect                          │
├──────────────────────────────┴───────────────────────────────────┤
│ 12 avisos · La fuente no se modifica                              │
│ ▾ Perdidas (3)                                                    │
│   ▸ Divisor «== Pago ==»          línea 13   no se representa    │
│     Retardo «...»                 línea 27   no se representa    │
│     Tipo «queue» de Almacén       línea 4    sin clasificar aún  │
│ ▾ Degradadas (9)                                                  │
│     group Validación → rect       línea 14   sin título visible  │
│     …                                                             │
│                       [Cancelar]  [Crear documento convertido]    │
└──────────────────────────────────────────────────────────────────┘
```
