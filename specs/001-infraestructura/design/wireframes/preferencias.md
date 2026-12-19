# Esquema · Preferencias (UI-SCR-004)

Referencia: [ui-spec](../../ui-spec.md) · UI-DEC-004

```text
┌ pestañas: … │ Preferencias ✕ │ ────────────────────────────────────┐
│ [🔍 Buscar ajustes…                     ]                           │
├────────────────────┬───────────────────────────────────────────────┤
│ General            │ APARIENCIA                                    │
│▸Apariencia         │                                               │
│ Guardado y         │ Tema                                          │
│  recuperación      │ (•) Sistema  ( ) Claro  ( ) Oscuro            │
│ Editor             │ Sistema sigue a Windows y cambia con él.      │
│ Rendimiento        │                                               │
│ Notificaciones     │ Efectos                                       │
│ Actualizaciones    │ (•) Automático ( ) Reducidos ( ) Sin efectos  │
│ Diagnóstico        │ Automático usa superficies opacas si Windows  │
│                    │ pide reducir transparencia o movimiento.      │
│                    │                                               │
│                    │ ✓ Los cambios se aplican y guardan al momento │
└────────────────────┴───────────────────────────────────────────────┘
```

Con búsqueda activa, la columna derecha lista los ajustes coincidentes con su categoría. Un error se muestra bajo su control, con el valor anterior conservado. Por debajo de 1280 px, las categorías pasan a un selector sobre el contenido.
