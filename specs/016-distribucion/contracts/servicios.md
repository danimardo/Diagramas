# Contrato · Distribución y mantenimiento

Versión 1 · 016 · [Modelo de datos](../data-model.md)

## PoliticaService

| Método | Salida | Errores |
|---|---|---|
| `Estado()` | `EstadoPoliticaDTO` con las operaciones bloqueadas y su motivo | — |
| `Importar(ruta)` | `EstadoPoliticaDTO` | `POL-FIRMA-NO-VALIDA`, `POL-ANTERIOR`, `POL-TAMAÑO`, `POL-FORMATO` |
| `Actualizar()` | `EstadoPoliticaDTO`; solo accede a la red para la política | `POL-SIN-RED` (no cambia la mínima) |

Evento `politica:estado`. La CLI usa la misma guarda y devuelve el código 4 de RF-118.

## ActualizacionService

| Método | Salida | Errores |
|---|---|---|
| `Estado()` | `EstadoActualizacionDTO` | — |
| `Buscar()` | — (reinicia el contador de intentos) | — |
| `Descargar()`, `Cancelar()` y `Instalar()` | — | `ACT-BLOQUEADA` (con los bloqueos), `ACT-ESPACIO`, `ACT-FIRMA`, `ACT-RED` |

Evento `actualizacion:estado`, como máximo cada 250 ms.

## DiagnosticoService

| Método | Salida |
|---|---|
| `Registros(filtro)` | Entradas paginadas del registro de 001 |
| `VistaPreviaPaquete()` | Contenido sanitizado |
| `GenerarPaquete(ruta)` | Archivo ZIP local; nunca se envía |
| `AcercaDe()` | Versión, novedades hasta la instalada y licencias |
