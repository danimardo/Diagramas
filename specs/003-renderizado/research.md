# Investigación · 003 Núcleo y motores de renderizado

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), ADR-001 y ADR-006, HALL-003 de [Historias](../../Historias.md), RNF-071 y [versiones](../../docs/versiones.md).

## R-001 · Forma física del contrato (RF-099 a RF-101)

- **Decisión.** Tipos Go en `internal/diagrams`, sin dependencias de Wails ni de motores: `SolicitudEscena`, `Escena`, `Elemento`, `Relacion`, `Diagnostico` y `ResultadoEscena`. Los motores implementan una interfaz pequeña del consumidor, `Motor.Renderizar(ctx, SolicitudEscena) (ResultadoEscena, error)`, y declaran sus capacidades: lenguajes, si dan rangos de fuente y su versión.
- **Serialización.** JSON canónico para comparar escritorio y CLI (RF-103):
  - claves en orden fijo;
  - números con un máximo de 3 decimales y sin `-0`;
  - elementos ordenados por identificador;
  - sin campos vacíos.

  El codificador vive en `internal/diagrams/canonico` y una prueba de ida y vuelta lo protege.
- **Alternativa descartada.** Protocol Buffers: añade una dependencia y una generación de código para un contrato interno que ya tiene tipos Go y bindings generados.

## R-002 · Identificadores estables (RF-100)

- **Decisión.** Cada lenguaje deriva el identificador de su identidad estructural, nunca de la geometría ni de la etiqueta:
  - DBML: esquema y nombre de la tabla;
  - secuencias: alias del participante;
  - BPMN: atributo `id`;
  - Mermaid: identificador del nodo.

  Un elemento anónimo usa la ruta del padre y su ordinal entre hermanos del mismo tipo. El identificador es una cadena con prefijo de tipo, por ejemplo `tabla:ventas.pedidos`. Cambiar una etiqueta lo conserva; renombrar la identidad lo cambia, y 010 lo trata como renombrado.

## R-003 · Planificador de escenas y vigencia (RF-102)

- **Decisión.** Un planificador por documento en `internal/rendering`:
  - una sola operación activa por documento y vista;
  - una solicitud nueva cancela la anterior por `context`;
  - el resultado se aplica solo si su revisión coincide con la vigente que publica 002 (`documento:revision`);
  - los resultados tardíos, duplicados o de otra revisión se descartan y registran por código;
  - sin interpretación válida, se conserva la última escena válida con estado `obsoleta`.

  La aceptación devuelve el identificador de operación y la finalización llega como resultado consultable. El evento solo avisa.
- **Limpieza.** Cancelar libera el contexto del motor, cierra temporales con `defer` y termina con estado `cancelada` (UI-EST-009).

## R-004 · Motor híbrido y piloto HALL-003

- **Hallazgo.** Mermaid (009), @dbml/core (006) y bpmn-moddle (008) son JavaScript. github.com/fastschema/qjs v0.0.6 está aprobado como piloto para ejecutarlos en Go con QuickJS, y Node.js empaquetado es la alternativa.
- **Decisión.** El piloto es la condición de salida de 003. Mide con el corpus de cada lenguaje y con 1.000 tablas y 3.000 relaciones:
  - fidelidad frente a la biblioteca de referencia;
  - duración y memoria;
  - texto accesible en SVG;
  - exportación parcial con errores.

  Ejecución sin red, sin sesión gráfica y sin Node instalado. Mientras no haya resultado, las aristas de 003 hacia 004–009 no se acotan (especificación).
- **Aislamiento.** El motor JS no tiene acceso a red, archivos ni al puente nativo. Se le pasa solo la fuente y se limitan memoria y tiempo por operación.

## R-005 · Presupuesto de escala (RF-104)

- **Propuesta. Pendiente del promotor (D-003-1).** Partir de RNF-071 en el equipo de referencia (cuatro núcleos, 16 GB y SSD). Con 1.000 tablas, 10.000 columnas y 3.000 relaciones:
  - escena producida en 2 s o menos en el percentil 95 de 20 ejecuciones;
  - 300 MB de memoria del motor como máximo;
  - por encima de 25.000 elementos o 16 MiB de fuente, diagnóstico `REN-TOPE-SUPERADO` sin escena truncada (VAL-003).

  Las cifras se confirman o corrigen con la medición del piloto antes de cerrar 003.

## R-006 · Diagnósticos sin texto libre (RF-101)

- **Decisión.** `Diagnostico{codigo, gravedad, clase, rango?, parametros, documentoId}`. Las gravedades son `error`, `advertencia`, `recomendacion` e `informacion`, y la clase es `sintaxis` o `semantica`. Los textos viven en el catálogo i18n de 001 (`frontend/src/shared/i18n/diagnosticos/`). Una prueba comprueba que cada código emitido por un motor tiene texto en los cuatro idiomas.

## R-007 · Equivalencia sin pantalla (RF-103)

- **Decisión.** El escritorio y la CLI llaman al mismo caso de uso `ProducirEscena` de `internal/rendering`. La prueba compara la serialización canónica de un corpus por lenguaje generado desde la *server build* y desde un binario de prueba sin Wails. En Windows, una sesión sin escritorio se simula con un proceso sin consola ni ventana y se registra como límite.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-003-1 | Presupuesto y topes de escala | p95 de 2 s y 300 MB con 1.000 tablas; tope de 25.000 elementos o 16 MiB, a confirmar con el piloto |
| D-003-2 | Motor JS tras el piloto | Decidir con los datos de HALL-003: QuickJS si cumple fidelidad y presupuesto; si no, Node.js empaquetado |
