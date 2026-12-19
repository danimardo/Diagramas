# Esquema · Conexiones y autorización (UI-REG-003, UI-SCR-026)

Referencia: [ui-spec](../../ui-spec.md)

```text
┌ CONEXIONES ─────────────────────┐
│ [+ Nueva conexión]  Filtrar…    │
│ ★ Favoritas                     │
│   ● ventas-dev    [DES] Desarrollo   ✓ Leído 10:30          │
│ ▾ Producción                    │
│   ● ventas-prod   [PRO] Producción   ⟳ Reintento 2 de 3 · 10:42 │
│   ● facturas      [PRO] Producción   ⊘ Credenciales rechazadas  │
│                                      [Revisar credenciales]     │
└─────────────────────────────────┘

┌ Autorizar comprobaciones en producción ───────────────────┐
│ [PRO] Producción · ventas-prod                            │
│ Servidor sql01.interno · Base de datos ventas             │
│ Franjas: lunes a viernes, 07:00–08:00 (Europe/Madrid)     │
│ Próximas ejecuciones (hora de este equipo):               │
│   lun 21-12-2026 07:00 CET                                │
│   mar 22-12-2026 07:00 CET                                │
│   mié 23-12-2026 07:00 CET                                │
│ Solo se lee el catálogo. Nunca se modifican datos.        │
│ [ ] Entiendo que se leerá el catálogo de producción       │
│     en estos horarios.                                    │
│                         [Cancelar]  [Autorizar] (inactivo)│
└───────────────────────────────────────────────────────────┘
```

Las insignias de entorno combinan icono, abreviatura y color de la categoría.
