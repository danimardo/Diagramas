# Plan de implementación · 003 Núcleo y motores de renderizado

**Rama**: `003-renderizado` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 1 de planes

Documentos de la fase: [investigación](research.md), [modelo de datos](data-model.md), [contrato de escena](contracts/escena.md) y [guía de validación](quickstart.md). Interfaz de nivel 1 en [ui-spec.md](ui-spec.md).

## Resumen

003 publica el contrato común de escena, diagnósticos y renderizado:
- **Contrato.** Solicitud con revisión, escena con identificadores estables y rangos de fuente, y diagnósticos sin texto libre.
- **Planificador.** Cancela, descarta los resultados tardíos y conserva la última escena válida como obsoleta.
- **Serialización canónica.** Demuestra que el escritorio y la CLI producen la misma escena.
- **Piloto HALL-003.** Decide el motor JavaScript y es su condición de salida.

Los lenguajes concretos son de 006 a 009.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5; TypeScript y Svelte para los estados del lienzo.

**Dependencias principales**: ninguna nueva en el contrato. Piloto: github.com/fastschema/qjs v0.0.6, aprobado como piloto, frente a Node.js 24.22.2 empaquetado (D-003-2).

**Almacenamiento**: ninguno propio. La caché de renderizado de 500 MB (RF-088) pertenece a 002 y se alimenta con la serialización canónica.

**Pruebas**: `go test -race` con `testing/synctest` para la vigencia; pruebas de ida y vuelta de la serialización; banco de pruebas de escala; fuzzing de la solicitud; Playwright en interfaz aislada para los estados; Gremlins sobre el planificador.

**Plataforma**: Windows 11 x64; el núcleo no depende del sistema.

**Tipo de proyecto**: biblioteca interna compartida por el escritorio y la CLI.

**Objetivos de rendimiento**: D-003-1 (p95 de 2 s y 300 MB con 1.000 tablas y 3.000 relaciones), a confirmar con el piloto.

**Restricciones**:
- El dominio sin Wails (ADR-001).
- Motores sin red, archivos ni puente (principio IV).
- Sin escena truncada sin aviso (VAL-003).

**Escala y alcance**: 6 requisitos (RF-099 a RF-104); 10 funcionalidades consumidoras.

## Comprobación constitucional

| Principio | Comprobación | Antes | Después |
|---|---|---|---|
| I · Integridad | Un error del motor conserva el texto y la última escena válida. | Cumple | Cumple |
| II · Restricciones | CON-008 sin red; CON-009 la CLI produce escenas sin ventana. | Cumple | Cumple |
| III · Contratos | Un contrato para escritorio y CLI; cancelación, limpieza y resultados obsoletos definidos; validación de la solicitud en Go. | Cumple | Cumple: [contrato](contracts/escena.md). |
| IV · Seguridad | El motor JS se aísla de red, archivos y puente, con tiempo y memoria limitados. | Cumple, pendiente de verificar en el piloto | Cumple |
| V · Evidencia | Prueba primero en el contrato (TST-002); equivalencia por serialización, no por captura. | Cumple | Cumple |
| VI · Experiencia | Estados del ui-spec, con obsoleta indicada con texto e icono. | Cumple | Cumple |

## Estructura del proyecto

```text
specs/003-renderizado/  plan.md  research.md  data-model.md  quickstart.md  contracts/escena.md

internal/
├── diagrams/            # tipos del contrato y capacidades
│   └── canonico/        # serialización canónica
├── rendering/           # planificador, selección de motor, vigencia y topes
└── engines/js/          # anfitrión del motor JS elegido en el piloto (D-003-2)
services/renderizado.go
frontend/src/features/escena/   # estados de progreso, obsoleta y cancelada
tests/corpus/            # corpus por lenguaje, compartido con 006–009 y 012
tests/piloto-motor-js/   # piloto HALL-003, desechable tras la decisión (retirado con T017; ver commit 5dedb95)
```

**Decisión de estructura.** `internal/engines/js` solo existe si el piloto lo justifica. Los adaptadores de lenguaje viven en `internal/languages/<lenguaje>` y pertenecen a 006 a 009.

## Entregas por orden

1. Tipos del contrato y serialización canónica, con prueba primero.
2. Planificador con vigencia y cancelación, con un motor de prueba.
3. Piloto HALL-003 e informe para D-003-2.
4. Servicio, bindings y estados del lienzo.
5. Banco de pruebas de escala y propuesta definitiva de D-003-1.
6. Equivalencia entre el escritorio y un binario sin Wails.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente (análisis global del paso 7). Base documental: `main` sobre 0c0c731, 19-12-2026.

| Punto | Evidencia o motivo |
|---|---|
| Fuentes | ADR-001, ADR-006, B-01 de la revisión independiente, HALL-003 y RNF-071. |
| Trazabilidad | OBJ-004 → OUT-004; OBJ-014 → OUT-016. Sin ampliaciones. |
| Dueño del estado | Escena vigente: el planificador por documento. Revisión: 002. Aceptación y finalización separadas. |
| Dependencias | `rendering` → `diagrams`; motores → `diagrams`. `diagrams` no depende de nada del proyecto. |
| Contratos | Productores 006–009, consumidores 004, 005, 010, 011, 012, 015 y 017. Un cambio del contrato sube su versión y avisa a sus planes. |
| Seguridad | Aislamiento del motor JS, topes y diagnósticos sin contenido en el registro. |
| Dependencias nuevas | Ninguna fuera del piloto ya aprobado. |
| Controles | Todos se crean en 003. |
| Impacto | 006–009 dependen del resultado de D-003-2 para sus planes. 012 decide si expone la escena canónica. |
| Intención | Revisión en solo lectura en el análisis global. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-003-1 aprobada con la recomendación, a confirmar con el piloto; D-003-2 se decide con el informe de HALL-003. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-003-1 | Presupuesto y topes de escala | p95 de 2 s, 300 MB, 25.000 elementos y 16 MiB, a confirmar |
| D-003-2 | Motor JavaScript | Decidir con el informe del piloto |

## Seguimiento de complejidad

Sin infracciones constitucionales que justificar.
