# Piloto HALL-003 · Motor JavaScript

Desechable (003 T002 y T003). Se retira con T017 una vez registrada D-003-2. No forma parte de ninguna puerta ni del binario.

Compara QuickJS, con `github.com/fastschema/qjs` v0.0.6 sobre wazero, frente a Node.js 24 con un contexto `vm` limpio. Las dos rutas ejecutan los mismos paquetes de @dbml/core 13.1.1, bpmn-moddle 10.4.0 y mermaid 13.0.0 sobre `tests/corpus` y un corpus de escala generado. Ninguna de las dos tiene DOM ni red. QuickJS además se ejecuta con una carpeta vacía como sistema de archivos.

```text
wails3 task piloto:motor-js
```

| Archivo | Uso |
|---|---|
| `entradas/*.js` | Qué ejecuta cada caso: modelo y etiquetas; en Mermaid, SVG determinista; en dagre y elkjs, distribución (T019) |
| `construir.mjs` | Empaqueta con el rolldown de `frontend/`, escapa los NUL y genera la escala |
| `referencia.mjs` | Ejecutor Node (un caso por proceso con `l caso`) |
| `main.go` | Ejecutor QuickJS (un caso por proceso) |
| `informe.mjs` | Ejecuta todo y escribe `resultados/informe.json` |
| `sonda/` | Sondas de compatibilidad de QuickJS |

El módulo Go está anidado (`go.mod` propio) para que qjs no entre en el módulo principal. El informe está en [research.md](../../specs/003-renderizado/research.md#r-008--informe-del-piloto-hall-003).
Variables: `PILOTO_REPETICIONES` (ejecuciones medidas, mínimo 1; 5 por omisión). dagre con 1.000 nodos tarda unos 4 minutos por ejecución.
