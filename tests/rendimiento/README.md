# Medida de rendimiento (RNF-071)

`wails3 task rendimiento` compila la aplicación de escritorio con la etiqueta `medida`, la arranca 20 veces por escenario y guarda una `SerieMedida` por indicador en `resultados/`. Los cuatro escenarios tardan más de una hora. Durante la medida no uses el equipo: la ventana necesita estar visible.

| Indicador | Qué se cronometra |
|---|---|
| `arranque` | Del inicio del proceso a la ventana útil (`ARR-VENTANA-UTIL`). |
| `apertura` | Del lanzamiento del archivo, como un doble clic, al primer dibujo. Incluye el proceso que reenvía el archivo. |
| `editor` | De la pulsación a la respuesta de Go con la revisión aplicada. |
| `navegacion` | Media de FPS en 3 s de zoom y 3 s de desplazamiento. |
| `busqueda` | De Intro al resumen de coincidencias. |
| `memoria` | Memoria privada del proceso y de sus descendientes (WebView2 y Node). |
| `exportacionSvg` | De pulsar «Exportar» al aviso de archivo guardado. |

Se evalúa el percentil 95 y, en los FPS, el 5, por rango más cercano. `cumple` es `null` si faltan ejecuciones o alguna falló.

**Límites**

- El arnés no vacía la caché de disco de Windows. Solo la primera ejecución tras reiniciar es un arranque en frío estricto.
- La compilación de medida solo añade el puerto de depuración de WebView2. `verify:paquete` comprueba que el paquete normal no lo contiene.
- El cierre de CA-071 exige medir en el equipo de referencia (T012, reserva humana). Las medidas hechas en otro equipo son orientativas.

**Opciones y diagnóstico**

- `--puerto=` (o `DIAGRAMAS_PUERTO_MEDIDA`) cambia el puerto de depuración (34191 por omisión) y `--exe=` el ejecutable, para trabajar en paralelo con otros proyectos.
- `perfilar.mjs` es una herramienta de diagnóstico, no de aceptación: `node tests/rendimiento/perfilar.mjs --escenario=dbml --fase=navegacion|apertura|editor|experimentos [--traza] [--puerto=…] [--salida=…]`. Escribe un `.cpuprofile` y lista el tiempo propio por función. Con `DIAGRAMAS_SIN_MINIFICAR=1` al compilar el frontend los nombres son legibles. La fase `experimentos` alterna «sin cambio» y variantes CSS (`--variantes=archivo.json`) en la misma instancia.

