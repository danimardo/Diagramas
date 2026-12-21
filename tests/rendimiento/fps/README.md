# Banco de FPS · Motor de dibujo (HALL-005)

Banco reutilizable (005 T016; nació como el piloto desechable de T002 y T003). No forma parte de ninguna puerta ni del binario. Hay que repetirlo con la máquina en reposo para cerrar T003 y cada vez que cambie el motor de dibujo o el tamaño de escena (RNF-072, 017). Mide los fotogramas por segundo (FPS) de desplazamiento y zoom con 1.000 tablas y 3.000 relaciones, con @xyflow/svelte 2.1.0 y con konva 10.14.0, en Microsoft Edge (el motor de WebView2).

```text
wails3 task rendimiento:fps
```

Las dos páginas compilan con el `vite` de `frontend/` y resuelven svelte, @xyflow/svelte y konva en `frontend/node_modules` (una unión local `node_modules`, fuera de Git). No añade dependencias. No usa red: sirve `dist/` en `127.0.0.1:34137`.

| Archivo | Uso |
|---|---|
| `datos.js` | Escena determinista: 1.000 tablas de 4 campos en una cuadrícula de 40 columnas y 3.000 relaciones. Sin distribución automática |
| `xyflow/` | Página con `<SvelteFlow>`, tabla como nodo personalizado y `bind:viewport` |
| `konva/` | Página con dos capas: relaciones (bezier) y tablas (grupo de rectángulos y textos) |
| `construir.mjs` | Compila las dos páginas en `dist/` |
| `medir.mjs` | Playwright con `channel: "msedge"`, con ventana (headed) por omisión; `--headless` y `--segundos=N` opcionales |
| `resultados/fps.json` | Última medición; `consola.txt` es su salida |

Método: por cada variante y escenario, un fotograma de `requestAnimationFrame` fija el viewport (desplazamiento senoidal o zoom exponencial, periodo de 2,5 s). Se descarta 1 s de calentamiento y se miden 5 s. FPS medio = fotogramas / tiempo. También se registran el peor segundo y los percentiles del tiempo de fotograma. El FPS está limitado por la frecuencia de refresco de la pantalla. Informe y decisión: [research.md](../../../specs/005-lienzo/research.md#r-008--informe-del-piloto-hall-005-t002).
