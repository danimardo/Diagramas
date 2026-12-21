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
diagramas-cli convert <entrada>… --to <sintaxis|dialecto> --out <ruta|carpeta> [--aceptar-perdidas] [--fail-fast] [--json]
diagramas-cli policy check | policy refresh | policy import <archivo>
diagramas-cli version | help [orden] | diagnostico --out <ruta>
```

## Reglas

- **Exclusiones mutuas.** `--fit` con `--tile` o `--scale`, `--strict` con `--allow-partial`, más de una política de destino, `--on-conflict` sin `--update` y el tema `actual`: código 2 antes de leer entradas.
- **Entradas no admitidas.** Una entrada SQL o Draw.io produce un resultado fallido que remite al escritorio (RF-119).
- **Órdenes reservadas.** `db`, `compare` y `migrate` devuelven el código 2 con el mensaje «Disponible solo en la aplicación de escritorio».
- **Variables de entorno.** No se leen (RF-047). La única excepción es `DIAGRAMAS_NODE`, que solo existe en desarrollo y pruebas: la CLI y el escritorio publicados (compilados con `-tags production`) la ignoran y usan solo el Node incluido junto al ejecutable.
- **`convert` con varias entradas** (decisión del promotor, 21-12-2026). Con una entrada, `--out` es el archivo. Con varias (o si `--out` es una carpeta existente), `--out` es la carpeta y cada entrada produce `<nombre><extensión del destino>` (`.seq`, `.mmd`, `.puml` o `.sql`). Un fallo no impide convertir las demás salvo con `--fail-fast`, y el informe trae un resultado por entrada. Dos entradas que darían el mismo archivo no se pisan: la segunda es `conflicto` (`CLI-DESTINO-DUPLICADO`).
- **`--combine`** solo admite `pdf`, `html` y `markdown` (código 2 con otro formato); sin `--format` produce `pdf`. Escribe un consolidado por carpeta de entrada y formato, con el nombre de la carpeta, sin fecha (la salida es reproducible).
- **`--profile`** lee `perfiles/<nombre>.json` de la carpeta de la entrada, dentro de las raíces de lectura. Aporta formatos (si no hay `--format`), tema, página, escala, umbral de texto y plantilla; las exclusiones de documentos dejan el par `omitido` (`CLI-PERFIL-EXCLUIDO`) y pedir la fuente excluida es un conflicto (`CLI-PERFIL-CONFLICTO`). Un perfil ausente o no válido falla cerrado. La selección del perfil no se aplica: las entradas las elige quien invoca.
- **Proyectos.** Una carpeta con `manifest.json` se recorre entera; un `.diagramas` se extrae a una carpeta temporal con las mismas validaciones y topes que el escritorio.

## Salida JSON

Esquema del `InformeLote`, versionado con `version`. Los campos solo se añaden; un consumidor debe ignorar los que no conoce.

## Códigos de salida

Tabla de RF-118, confirmada el 19-12-2026 (D-012-2): 0 completo u omitido, 1 fallido, incompleto o en conflicto, 2 parámetros, 3 requiere decisión y 4 versión inferior a la mínima.
