# Investigación · 012 CLI

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ARCHITECTURE](../../ARCHITECTURE.md) (`cmd/diagramas-cli/` arranca sin Wails), [plan de 011](../011-intercambio/plan.md) y [plan de 016](../016-distribucion/plan.md). 012 es de nivel 0 de interfaz: no tiene ui-spec.

## R-001 · Binario y análisis de argumentos

- **Decisión.**
  - **Binario.** `diagramas-cli.exe` es un ejecutable separado, distribuido en el mismo instalador (componente «solo CLI» de 016). No importa Wails ni abre ventanas.
  - **Casos de uso.** Llama a los mismos de 011, 003 y 007 que el escritorio.
- **Pendiente del promotor (D-012-1) · análisis de argumentos.**
  - **A (recomendada).** El paquete `flag` de la biblioteca estándar con un despachador de órdenes propio, sin dependencia nueva. La ayuda se genera desde una tabla de órdenes, lo que permite comprobar que cada opción documentada existe.
  - **B.** Una biblioteca de órdenes de terceros. Da más comodidades, pero añade una dependencia.

## R-002 · Órdenes

| Orden | Uso | Requisitos |
|---|---|---|
| `export` | Imágenes, PDF, HTML, Markdown, fuente y Draw.io; lotes, recorrido, nombres, colisiones e incrementales | RF-024 a RF-031 y RF-119 |
| `convert` | Secuencia a otra sintaxis (`--aceptar-perdidas`) y DDL desde DBML | RF-108a, RF-117 y RF-ACL-072 |
| `policy check`, `policy refresh` y `policy import` | Política de 016 | RF-075 y RF-120 |
| `version`, `help` y `diagnostico` | Siempre disponibles, incluso por debajo de la mínima | RF-120 |
| `db …`, `compare` y `migrate` | Rechazadas con un motivo que remite al escritorio, sin abrir conexiones ni pedir credenciales | RF-066 |

La CLI no interactúa nunca: lo que necesita una decisión devuelve «requiere decisión» (RF-ACL-072).

## R-003 · Permisos de lectura (RF-023)

- **Decisión.**
  - **Raíces de lectura.** Las entradas y sus carpetas son raíces de lectura. Una referencia externa (recurso vinculado, logotipo o perfil) solo se lee si su ruta real, ya resueltos los enlaces, está dentro de una raíz o de `--allow-read`.
  - **Configuración administrada.** Está en `%ProgramData%\Diagramas\cli.json`, que una cuenta estándar no puede escribir. Se valida con campos desconocidos rechazados y solo puede añadir raíces de lectura.
  - **Enlaces simbólicos.** No se siguen por defecto en el recorrido (RF-028).

## R-004 · Escritura de salidas

- **Decisión.**
  - **Destino.** Cada salida se escribe en un temporal del mismo directorio y se renombra; con `--strict` o con un fallo, el destino previo no cambia.
  - **Colisiones.** Se calculan antes de escribir: el lote completo de nombres se resuelve primero (RF-030 y RF-031).
  - **Manifiesto incremental.** `.diagramas-export.json` guarda por salida el SHA-256 de la fuente, los recursos, los estilos, la configuración, la versión del motor y la salida (RF-026). Una salida cuyo hash no coincide con el manifiesto es ajena y produce conflicto (RF-027).
  - **Fechas.** Los informes JSON usan UTC; `{date}` y `{time}` usan la hora local.

## R-005 · Códigos de salida (RF-118)

- **Pendiente del promotor (D-012-2).** Confirmar la tabla propuesta por la especificación:

| Código | Situación |
|---|---|
| 0 | Todos los resultados completos u omitidos |
| 1 | Algún resultado fallido, incompleto o en conflicto |
| 2 | Parámetros inválidos o incompatibles, detectados antes de procesar |
| 3 | Solo hay resultados que requieren decisión, además de completos u omitidos |
| 4 | Versión inferior a la mínima firmada |

## R-006 · Salida y registro (LOG-003)

- **Decisión.**
  - **Salida estándar.** Solo resultados: el resumen, o el JSON con `--json`.
  - **Salida de errores.** Diagnóstico, con `--verbose`, `--log-format json` y `--log-file`.
  - **Registro.** El de 001, en la carpeta de registros, con depuración completa hasta 1.0.0.
  - **Cancelación.** Ctrl+C termina el trabajo en curso, conserva los destinos y devuelve el código 1 con los resultados ya completos.
