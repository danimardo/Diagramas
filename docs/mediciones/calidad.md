# Mediciones de calidad

Mediciones de las herramientas de calidad de Diagramas. No son puertas: sirven para decidir cuándo una herramienta pasa a bloquear y con qué umbral (TST-003). Cada fila indica fecha, base, comando, sistema y resultado.

## Mutaciones (piloto no bloqueante, 001 T029)

| Fecha | Base | Herramienta y alcance | Duración | Resultado | Ruido observado |
|---|---|---|---|---|---|
| 19-12-2026 | `001-infraestructura` sobre d21812b, sin confirmar | Gremlins v0.9.2, `gremlins unleash ./internal/validation`, Windows 11 x64, Go 1.27.5 | 1 min 12 s | Eficacia 50 % (9 de 18 mutantes muertos); cobertura de mutadores 94,74 % (18 de 19) | Los 9 supervivientes están en `acotar` (validation.go:119-122): las pruebas no fijan los extremos de la longitud acotada. Uno sin cubrir en `Comprobar` (validation.go:133). Ningún falso positivo. |
| 19-12-2026 | ídem | StrykerJS 10.2.0 con vitest-runner, `src/shared/contratos.ts` y `src/shared/apariencia.ts`, `inPlace` | 1 min 53 s | Puntuación 80,20 % (81 muertos, 15 supervivientes, 5 sin cubrir) | contratos.ts 73,21 %: sobreviven las anclas `^` y `$` de las expresiones regulares de los códigos. apariencia.ts 88,89 %: 5 mutantes sin cubrir. Ningún falso positivo. |

### Lectura

- Los supervivientes señalan pruebas que faltan, no errores del código: extremos de `acotar` en Go y anclas de los patrones Zod. Se añadirán casos a `tests/validation/casos-001.json` cuando se toque esa validación, para que Go y Zod los compartan.
- Coste: unos 3 minutos para dos paquetes pequeños. Ampliarlo a todo el dominio en cada entrega no compensa todavía. Queda como tarea manual `wails3 task mutacion`, fuera de `verify`.
- Stryker usa `inPlace` porque las pruebas leen `../tests/validation`, fuera de la copia aislada que crea. Restaura los archivos al terminar. Si se interrumpe, revisar `git status` antes de seguir.

## Arranque

Ver [arranque.md](arranque.md) (001 T042).
