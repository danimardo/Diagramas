# Esquema · Recuperación (UI-SCR-011, UI-DEC-005)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────┤
│ ⚠ Una operación en Comercio se interrumpió. Sus documentos están │  banda de avisos
│   en solo lectura hasta resolverla.        [Revisar recuperación]│
├──────────────────────────────────────────────────────────────────┤
│ Recuperación ✕ │                                                 │
│ Reorganizar todo · Comercio · 30 archivos · interrumpida 10:42   │
│                                                                  │
│ Estado verificado                                                │
│  18 escritos y verificados                                       │
│  11 pendientes, respaldo disponible                              │
│   1 cambiado fuera de Diagramas: modelo.dbml   [Ver diferencias] │
│                                                                  │
│ Acciones posibles                                                │
│  [Completar sin tocar modelo.dbml]  [Revertir los 18]            │
│  [Rescate manual: abrir carpeta de respaldos]                    │
│                                                                  │
│ Los respaldos se conservan hasta verificar el resultado.         │
└──────────────────────────────────────────────────────────────────┘
```

Solo aparecen acciones cuya seguridad se ha verificado. Si ninguna lo es, solo se ofrece el rescate manual con explicación.
