# Esquema · Registros y paquete de diagnóstico (UI-SCR-023, UI-SCR-024)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────┤
│ Registros ✕ │                                                     │
│ Nivel [Todos ▾]  Desde [hoy ▾]  Código [        ]                 │
│ [Crear paquete de diagnóstico…]                                   │
├────────────┬─────────────┬───────────┬───────────────────────────┤
│ Fecha      │ Nivel       │ Código    │ Campos                    │
├────────────┼─────────────┼───────────┼───────────────────────────┤
│ 10:42:07   │ Error       │ PROJ-017  │ documento=d-3f2a, n=30    │
│ 10:41:55   │ Información │ REND-002  │ escena=s-81, ms=412       │
└────────────┴─────────────┴───────────┴───────────────────────────┘

┌ Paquete de diagnóstico ─────────────────────────────────┐
│ Se incluirá, sin datos de diagramas, SQL ni rutas:      │
│ [x] Versiones y sistema        [Ver]                    │
│ [x] Errores registrados (sanitizados)  [Ver]            │
│ [ ] Registros de depuración    [Ver]                    │
│                                                         │
│ El paquete se guarda en este equipo. No se envía.       │
│                          [Cancelar]  [Guardar en…]      │
└─────────────────────────────────────────────────────────┘
```

Los códigos y campos del ejemplo son ilustrativos; los reales los fija el catálogo de eventos de LOG-001.
