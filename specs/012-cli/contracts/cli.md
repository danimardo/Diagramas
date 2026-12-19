# Contrato · Interfaz de línea de órdenes

Versión 1 · 012 · [Modelo de datos](../data-model.md)

## Sinopsis

```text
diagramas-cli export <entradas…> --out <carpeta> [--format png,svg,pdf,…] [--profile <nombre>]
              [--recursive] [--include <patrón>] [--exclude <patrón>] [--max-depth <n>] [--flatten]
              [--combine] [--group-by format] [--name-template <plantilla>] [--collision error|number|folder|hash]
              [--overwrite | --skip-existing | --rename | --update] [--on-conflict rename|overwrite]
              [--page-size …] [--orientation …] [--fit | --tile] [--scale …] [--min-font-size 7–14]
              [--width …] [--height …] [--dpi …] [--quality …] [--background …] [--theme …]
              [--include-source] [--allow-partial] [--strict] [--fail-fast] [--dry-run]
              [--allow-read <ruta>]… [--use-local-settings] [--json] [--verbose] [--log-format json] [--log-file <ruta>]
diagramas-cli convert <entrada> --to <sintaxis|dialecto> --out <ruta> [--aceptar-perdidas] [--json]
diagramas-cli policy check | policy refresh | policy import <archivo>
diagramas-cli version | help [orden] | diagnostico --out <ruta>
```

## Reglas

- **Exclusiones mutuas.** `--fit` con `--tile` o `--scale`, `--strict` con `--allow-partial`, más de una política de destino, `--on-conflict` sin `--update` y el tema `actual`: código 2 antes de leer entradas.
- **Entradas no admitidas.** Una entrada SQL o Draw.io produce un resultado fallido que remite al escritorio (RF-119).
- **Órdenes reservadas.** `db`, `compare` y `migrate` devuelven el código 2 con el mensaje «Disponible solo en la aplicación de escritorio».
- **Variables de entorno.** No se leen (RF-047).

## Salida JSON

Esquema del `InformeLote`, versionado con `version`. Los campos solo se añaden; un consumidor debe ignorar los que no conoce.

## Códigos de salida

Tabla de RF-118, confirmada el 19-12-2026 (D-012-2): 0 completo u omitido, 1 fallido, incompleto o en conflicto, 2 parámetros, 3 requiere decisión y 4 versión inferior a la mínima.
