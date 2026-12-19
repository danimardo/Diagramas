# Esquema · Búsqueda en proyecto (UI-SCR-015, UI-DEC-007)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──┬────────────────────────┬──────────────────────────────────────┤
│▣ │ BUSCAR                 │ ventas.dbml ✕ │ pedidos.dbml ✕ │      │
│⌕ │ [IdCliente          ]  ├──────────────────────────────────────┤
│≡ │ Ámbito [Proyecto ▾]    │ 22   Table pedidos {                 │
│◫ │ Tipo   [Todos ▾]       │ 23     id int [pk]                   │
│  │ [ ] Exacta [ ] Aa      │ 24     IdCliente int [ref: > …]  ◀── │ resaltado
│  │ [ ] Expresión regular  │                                      │
│  │                        │        lienzo: tabla pedidos         │
│  │ 7 resultados en 3      │        seleccionada                  │
│  │ documentos             │                                      │
│  │ ▾ Comercio             │                                      │
│  │   ▾ ventas.dbml (3)    │                                      │
│  │     ▸ pedidos.IdCliente│                                      │
│  │       facturas.IdCli…  │                                      │
│  │   ▾ informes.mmd (1)   │                                      │
│  │ ▾ Facturación          │                                      │
│  │   ▸ clientes.dbml (3)  │                                      │
└──┴────────────────────────┴──────────────────────────────────────┘
```

Expresión inválida: «La expresión no es válida: falta cerrar un paréntesis» bajo el campo y lista sin cambios. Truncado: «Se muestran los primeros 1.000 resultados. Acota el ámbito o el tipo».
