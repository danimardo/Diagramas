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
| `AvisoRestauracion()` | `AvisoRestauracionDTO` (`hay`, `versionFallida`, `versionRestaurada`); se da **una sola vez** y se borra al leerlo (T026) | — |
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

## Instalador · orden interna del PATH (RF-132)

No es una API de la aplicación: la invoca el instalador NSIS y no figura en la ayuda de `diagramas-cli`.

| Orden | Efecto | Salida |
|---|---|---|
| `diagramas-cli.exe --instalador-path anadir --carpeta <ruta>` | Añade la carpeta al PATH del usuario si no estaba y registra en `HKCU\Software\Diagramas` que la añadió el instalador (`PathAnadido`). Si había otra entrada añadida antes por el instalador, la sustituye. | Código 0; 1 si no pudo escribir; 2 si la carpeta no es válida |
| `diagramas-cli.exe --instalador-path quitar` | Retira solo la entrada registrada en `PathAnadido`, si la añadió el instalador. | Código 0 también si no había nada que retirar |

Opcional: `--clave-pruebas <subclave>` redirige a `HKCU\Software\<subclave>` (solo prefijo `Software\DiagramasPruebas\`); el PATH real no se toca en las pruebas. El instalador y el desinstalador no abortan si la orden falla: lo registran y continúan.

