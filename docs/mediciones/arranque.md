# Mediciones de arranque

Primera medición del arranque acompañado (001 T042, escenario 14 de la [guía](../../specs/001-infraestructura/quickstart.md), ARCHITECTURE «Desarrollo y distribución»). No es una puerta; 017 fija los objetivos de arranque en frío.

| Fecha | Base | Comando y sistema | Hasta la escucha de Vite | Vite listo | Primera petición | Proceso de la app (ARR-PROCESO) | Ventana útil (ARR-VENTANA-UTIL) |
|---|---|---|---|---|---|---|---|
| 19-12-2026 | `001-infraestructura` sobre d21812b, sin confirmar | `node scripts/arrancar.mjs` (equivale a `wails3 task arrancar`); Windows 11 Pro 26300, Go 1.27.5, Node 24.22.2, WebView2 155 | 45 404 ms | 1058 ms (salida de Vite) | 8 ms (`/src/main.ts`) | unos 49 s después de lanzar el script | 1682 ms desde el inicio del proceso |

## Lectura

- La escucha supera 10 s, así que se ha investigado como pide ARCHITECTURE. `wails3 dev` ejecuta primero `wails3 build DEV=true` (go mod tidy, generación de bindings, `npm install`, compilación de Vite y de Go) y solo después lanza Vite. Vite tarda 1058 ms en estar listo; el resto es esa compilación previa, en frío y con la caché de Go recién llenada en esta copia.
- La ventana útil, de 1682 ms desde el inicio del proceso, ya cumple de sobra la orientación de 017 en modo desarrollo. 017 la medirá en frío con el binario de producción.
- Acción: ninguna por ahora. Si en una segunda medición en caliente la compilación previa sigue por encima de 30 s, revisar qué pasos de `build` se repiten sin cambios (las tareas declaran `sources` y `generates`).
- La medición en bruto se guarda en `.local/mediciones/arranque.jsonl`, fuera de Git. La compilación y la ventana útil constan en el registro de la aplicación (`%LOCALAPPDATA%\Diagramas\Registros`).
