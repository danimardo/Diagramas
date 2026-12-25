# Modelo de datos · 011 Intercambio y exportación

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| PerfilExportacion | formato, nombre, seleccion {manual[], dinamica {carpetas, nombres, tipos, etiquetas}}, exclusiones {documentos, fuente, sql}, salida {formatos[], plantilla, identidad?, tema, pagina, escala, umbralTexto} (`salida.identidad`: ver el contrato), version | En el proyecto; campos desconocidos rechazados; sin credenciales ni rutas absolutas. |
| Plantilla | id, nombre, logotipo? (ruta relativa), colores, tipografia, encabezado, pie, autor? | Incluida en el paquete; el autor lo escribe la persona. |
| OpcionesPagina | tamaño (A4…A0, Carta, automático), orientacion, modo (`ajuste`, `adaptativa` o `mosaico`), escala?, solape (10 mm), umbralTexto (7–14 pt; 10 por defecto) | `ajuste` es incompatible con `mosaico` y con `escala`. |
| PlanExportacion | entradas[], paginas por salida, avisos[], destinos[] | Calculado antes de escribir; base de `--dry-run`. |
| ResultadoExportacion | documento, formato, estado (de RF-118), motivo?, omisiones[] | Compartido con 012. |
| ImportacionPropuesta | origen (`drawio` o `sql`), dialecto?, objetos[{id, tipo, seleccionado, perdidas[]}], sentenciasNoInterpretadas[{linea, texto}], errores[] | No crea nada hasta confirmar. |
