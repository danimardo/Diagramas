# Esquema · Ventana base sin pestañas

Referencia: [contrato visual](../../../../docs/ui/arquitectura-visual.md) · [ui-spec](../../ui-spec.md)

```text
┌─ Diagramas ───────────────────────────────────────────── — ▢ ✕ ┐  marco nativo
│ Archivo  Editar  Ver  Diagrama  Datos  Ayuda                   │  menú nativo
├──┬──────────────┬───────────────────────────────────────────────┤
│▣ │ EXPLORADOR   │                                               │
│≡ │ (sin         │        No hay pestañas abiertas               │
│◫ │  proyectos)  │                                               │
│🔔│              │   [Bienvenida]  [Abrir…]  [Paleta de órdenes] │
│  │ [Abrir       │                                               │
│  │  proyecto…]  │   Ctrl+Mayús+P muestra todas las órdenes      │
│⚙ │              │                                               │
├──┴──────────────┴───────────────────────────────────────────────┤
│                                       Depuración activa · Avisos │  barra de estado
└─────────────────────────────────────────────────────────────────┘
```

Foco inicial en «Bienvenida». F6: actividades → panel lateral → área → barra de estado.
