# Tablas de métricas de Mermaid

009 T002 y T015. Tablas `fontTables` de mermaid 13.0.0 para medir el texto sin pantalla y con `deterministic: true` (R-003). Se generan en desarrollo, se versionan y se fijan con su hash; el paquete JS de `motores/js/entradas/mermaid.js` las incluye al construirse y `fuentes_test.go` comprueba el hash.

| Tabla | Familia | Origen | SHA-256 de la tabla |
|---|---|---|---|
| `inter.json` | Inter | `@fontsource/inter` 5.3.2: `inter-latin-400-normal.woff2` y, para la negrita, `inter-latin-700-normal.woff2` | `174a68371d6069f4553c3b49aa6b645113944752743135217d9555f44c3a3e93` |
| `jetbrains-mono.json` | JetBrains Mono | `@fontsource/jetbrains-mono` 5.3.1: `jetbrains-mono-latin-400-normal.woff2` y `jetbrains-mono-latin-700-normal.woff2` | `7bcb5da8b46b91feaba15a600a3223fbe401a4ded742195e2564f34de166c664` |

Órdenes usadas el 20-12-2026, desde la raíz del repositorio, con Node 24.22.2 y el `mermaid` 13.0.0 de `motores/js`:

```text
node motores/js/node_modules/mermaid/dist/cli.js font-table frontend/node_modules/@fontsource/inter/files/inter-latin-400-normal.woff2 --bold frontend/node_modules/@fontsource/inter/files/inter-latin-700-normal.woff2 --family Inter -o internal/languages/mermaid/fuentes/inter.json
node motores/js/node_modules/mermaid/dist/cli.js font-table frontend/node_modules/@fontsource/jetbrains-mono/files/jetbrains-mono-latin-400-normal.woff2 --bold frontend/node_modules/@fontsource/jetbrains-mono/files/jetbrains-mono-latin-700-normal.woff2 --family "JetBrains Mono" -o internal/languages/mermaid/fuentes/jetbrains-mono.json
```

Los archivos WOFF2 de origen son el subconjunto latino de las tipografías del sistema de diseño (001 T031); un carácter fuera de él se mide con la media de a-z, como documenta `mermaid font-table --help`. Regenerar solo al cambiar la versión de mermaid o de las tipografías, y actualizar entonces esta tabla y el hash de la prueba.
