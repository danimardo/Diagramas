# Esquema · Revisión de importación (UI-SCR-022, UI-DEC-015)

Referencia: [ui-spec](../../ui-spec.md)

```text
├──────────────────────────────────────────────────────────────────┤
│ Importar: esquema.sql (PostgreSQL) ✕ │                            │
├───────────────────────────────┬──────────────────────────────────┤
│ ORIGEN                        │ OBJETOS DETECTADOS (14)          │
│ 12 CREATE TABLE pedidos (     │ [x] tabla clientes               │
│ 13   id serial PRIMARY KEY,   │ [x] tabla pedidos                │
│✕14   total numric(10,2)       │ [x] índice pedidos_fecha_idx     │
│       ~~~~~~ tipo desconocido │ [ ] vista resumen (sin columnas) │
│ 15 );                         │                                  │
├───────────────────────────────┴──────────────────────────────────┤
│ 2 sentencias sin interpretar: línea 40 (CREATE FUNCTION),        │
│ línea 58 (DO $$ … $$). No se importan.                           │
│                               [Cancelar]  [Crear documento]      │
└──────────────────────────────────────────────────────────────────┘
```
