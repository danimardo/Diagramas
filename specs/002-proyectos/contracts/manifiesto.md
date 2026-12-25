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

**Etiquetas (011 RF-034, 26-12-2026).** Cada documento admite `etiquetas`, una lista opcional de hasta 20 textos de 1 a 64 caracteres, sin comas ni caracteres de control y sin repetidos (sin distinguir mayúsculas). Se omite si está vacía. El formato sigue siendo 1: una versión anterior conserva la propiedad como desconocida. `ProyectosService.EtiquetarDocumento(proyectoId, documentoId, etiquetas)` las normaliza, escribe el manifiesto y devuelve el proyecto. Error: `PRY-ETIQUETA-NO-VALIDA`.

## Reglas

- **Versión.** `formato` es un entero. Un formato mayor que el conocido abre en solo lectura si la lectura es viable. Migrar a un formato nuevo exige respaldo previo y aviso del efecto (RF-080).
- **Desconocidos.** Toda propiedad desconocida, en cualquier nivel, se conserva al reescribir (VAL-002).
- **Rutas.** Relativas, con `/`, sin `..`, sin unidad ni raíz, únicas sin distinguir mayúsculas.
- **Prohibido.** Rutas absolutas, nombre de usuario, confianza, credenciales y rutas de vínculos.
- **Topes.** Según D-002-2.
- **Topes.** La relación 100:1 se aplica a entradas de más de 1 MiB descomprimido, para no rechazar archivos pequeños y repetitivos (decidido por delegación en T013; se revisa con la medición de T034). Los bytes se cuentan al descomprimir, sin fiarse del encabezado (T036).
- **Nombres de Windows.** También se rechazan flujos alternativos (`archivo:flujo`), nombres acabados en punto o espacio, nombres reservados con o sin extensión (`con.txt`), nombres cortos con `~` seguido de cifra, el prefijo `\\?\` y las letras de unidad (T036).
- **Errores.** `PRY-MANIFIESTO-ILEGIBLE`, `PRY-FORMATO-POSTERIOR`, `PRY-RUTA-NO-VALIDA`, `PRY-DUPLICADO`, `PRY-TOPE-SUPERADO`, `PRY-PAQUETE-ILEGIBLE` (ZIP dañado o datos que no coinciden con el encabezado) y `PRY-COMPLEMENTO-ILEGIBLE` (complemento visual no válido).
