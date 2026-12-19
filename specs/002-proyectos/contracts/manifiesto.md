# Contrato · Manifiesto del proyecto

Formato 1 · ADR-003 · RF-080 y RF-096 · [Modelo de datos](../data-model.md)

Archivo `manifest.json` en UTF-8 sin BOM, en la raíz de la carpeta y del paquete `.diagramas`.

```json
{
  "formato": 1,
  "producto": "0.1.0",
  "proyecto": { "id": "UUID", "nombre": "texto" },
  "documentos": [
    { "id": "UUID", "ruta": "modelos/ventas.dbml", "tipo": "dbml", "vinculado": false }
  ],
  "vistas": [
    { "id": "UUID", "documento": "UUID", "ruta": "vistas/ventas-resumen.json" }
  ]
}
```

## Reglas

- **Versión.** `formato` es un entero. Un formato mayor que el conocido abre en solo lectura si la lectura es viable. Migrar a un formato nuevo exige respaldo previo y aviso del efecto (RF-080).
- **Desconocidos.** Toda propiedad desconocida, en cualquier nivel, se conserva al reescribir (VAL-002).
- **Rutas.** Relativas, con `/`, sin `..`, sin unidad ni raíz, únicas sin distinguir mayúsculas.
- **Prohibido.** Rutas absolutas, nombre de usuario, confianza, credenciales y rutas de vínculos.
- **Topes.** Según D-002-2.
- **Errores.** `PRY-MANIFIESTO-ILEGIBLE`, `PRY-FORMATO-POSTERIOR`, `PRY-RUTA-NO-VALIDA`, `PRY-DUPLICADO`, `PRY-TOPE-SUPERADO`.
