# Esquema · Cierre con cambios (UI-SCR-007)

Referencia: [ui-spec](../../ui-spec.md)

```text
┌ ¿Guardar los cambios antes de cerrar? ───────────────────┐
│ 3 documentos tienen cambios sin guardar.                 │
│                                                          │
│ [x] ventas.dbml           Comercio                       │
│ [x] pedidos.dbml          Facturación                    │
│ [x] Sin título 1          sin ubicación · se pedirá      │
│                                                          │
│ Los borradores se conservan si eliges mantenerlos.       │
│                                                          │
│ [Descartar…] [Mantener como borradores] [Cancelar]       │
│                               [Guardar seleccionados]    │
└──────────────────────────────────────────────────────────┘
```

Foco inicial en «Guardar seleccionados». Escape equivale a Cancelar. «Descartar…» abre una segunda confirmación que nombra los documentos. Si el almacén local ha fallado, «Mantener como borradores» está deshabilitado y explica el motivo (RF-008).
