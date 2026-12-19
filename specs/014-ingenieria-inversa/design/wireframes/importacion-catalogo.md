# Esquema · Importación de catálogo (UI-SCR-028, UI-DEC-018)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────────┤
│ Importar catálogo · ventas-dev ✕ │                                    │
├────────────────────────────┬─────────────────────────┬───────────────┤
│ Filtrar [fac_*] Tipo [▾]   │ DEPENDENCIAS            │ Perfil        │
│ ▾ [-] ventas               │ (•) Ascendentes         │ [Sin perfil ▾]│
│   ▾ [x] Tablas (12)        │ ( ) Descendentes        │ [Guardar…]    │
│       [x] fac_cabecera     │ ( ) Ambas               │               │
│       [x] fac_linea        │ Profundidad [2 ▾]       │ [ ] Conservar │
│   ▸ [ ] Vistas (4)         │                         │   definiciones│
│ ▸ [ ] compras              │ Se importarán:          │   completas   │
│ ⊘ auditoria                │  14 tablas, 3 vistas,   │ ⚠ Pueden tener│
│   Sin permiso de lectura   │  21 relaciones          │ datos sensibles│
├────────────────────────────┴─────────────────────────┴───────────────┤
│                                      [Cancelar]  [Importar 17 objetos]│
└──────────────────────────────────────────────────────────────────────┘
```
