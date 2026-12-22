# Investigación · 008 BPMN

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), [plan de 003](../003-renderizado/plan.md) y [versiones](../../docs/versiones.md).

## R-001 · Analizador XML seguro

- **Decisión.** Go revisa el XML con `encoding/xml` en modo de tokens antes de pasarlo a bpmn-moddle 10.4.0 en el anfitrión JS:
  - **Rechazo.** Declaraciones `DOCTYPE` y `ENTITY`, de modo que nunca se resuelven entidades externas.
  - **Topes (VAL-003).** 16 MiB de fuente, 64 niveles de profundidad y 25.000 elementos.
  - **Desconocidos (VAL-002).** Los elementos de extensión se conservan, porque bpmn-moddle mantiene los atributos y elementos que no conoce.
  - **Piloto.** Comprueba que guardar sin cambios devuelve el mismo XML semántico y que los rangos están disponibles.

## R-002 · Sintaxis textual

- **Decisión.** La fuente textual de BPMN de Diagrams v0.0.4 (PAR-007) se trata como una sintaxis más, con su analizador y emisor en Go, si el inventario de HALL-001 confirma que existe. Si no existe, PAR-007 se propone como exclusión en el inventario de 001.

## R-003 · Contenido ejecutable (RF-113)

- **Decisión.** `scriptTask`, `conditionExpression` con lenguaje de script, `import`, manejadores y URL `javascript:` se conservan como texto. Cada uno recibe el diagnóstico informativo `BPMN-NO-SE-EJECUTA` y el inspector muestra «No se ejecuta» (ui-spec). Ni el anfitrión JS ni el frontend cargan recursos remotos.

## R-004 · Geometría

- **Decisión.** Si el XML trae BPMN DI, se usan sus coordenadas. Si no, se distribuye con elkjs por capas mediante el `Distribuidor` de 005, con los carriles como contenedores.

## R-005 · Matriz de edición (RF-116)

- **Propuesta. Pendiente del promotor (D-008-1).**

| Operación | Estado |
|---|---|
| Mover, redimensionar y estilos | Admitida en el complemento; con BPMN DI, la geometría se escribe en el DI, que es parte de la fuente, tras confirmar |
| Cambiar el nombre de un elemento | Admitida, con edición mínima del atributo `name` |
| Crear tarea, evento, compuerta o flujo | Admitida, con inserción en el proceso o carril elegido |
| Borrar | Admitida con diferencias |
| Editar scripts o expresiones | No admitida; motivo: «Contenido ejecutable: edítalo en el código» |

## R-002 · Resultado de HALL-001 para PAR-007 (T010)

**Confirmado por delegación del promotor (19-12-2026); pendiente de revisión independiente.** Lectura estática, sin compilar ni ejecutar, de un clon de solo lectura de `https://github.com/dquinteros/diagrams` en la etiqueta `v0.0.4` (`git rev-parse --short HEAD` = `093a4f9`), en una carpeta temporal fuera del repositorio. Contrastado el 20-12-2026.

- **La sintaxis textual existe.** `src/lib/bpmn/parse.ts:22-23` declara `parseBpmn`, «Parse the BPMN DSL into an IR (TS-only, no XML)».
  - Carriles: `parse.ts:51-58`, `lane <nombre>` con comillas opcionales; los nodos siguientes pertenecen al carril y los carriles se guardan en orden de declaración (`types.ts:32`).
  - Flujos: `parse.ts:12` (`FLOW_RE`) y `parse.ts:60-74`, `origen -> destino [: etiqueta]`; los extremos no declarados se crean como tareas sin carril (`parse.ts:64-66`).
  - Nodos: `parse.ts:11` (`NODE_RE`) y `parse.ts:76-93`, `<tipo> <id> [etiqueta]`, sin distinguir mayúsculas en el tipo; una declaración posterior cambia tipo, etiqueta y carril.
  - Tipos: `types.ts:3-12`, `start`, `end`, `task`, `user`, `service`, `script`, `xor`, `and` y `event`.
  - Comentarios: `parse.ts:49`, líneas que empiezan por `#` o `//`.
  - Errores: `parse.ts:95-97`, solo la primera línea no reconocida, con su número de línea.
  - Archivo: `src/lib/diagramTypes.ts:113-140`, extensión `.bpmn` con contenido textual y detección por contenido (`diagramTypes.ts:139`).
- **La referencia no lee BPMN XML.** No hay analizador XML en `src/lib/bpmn/` ni en `src/components/Bpmn/`; el comentario de `types.ts:1` habla de compilar a XML, pero no hay código que lo haga. La extensión `.bpmn` contiene la sintaxis textual.
- **Consecuencia en Diagramas.** Una fuente `.bpmn` cuyo primer carácter significativo es `<` es XML; en otro caso es la sintaxis textual (`FormatoDe`). El analizador y el emisor viven en `internal/languages/bpmn/textual/` y siguen la semántica anterior. Diferencias decididas por delegación: se informa de todas las líneas no reconocidas (`BPMN-TEXTO-NO-RECONOCIDO`, con su rango y su línea), y una rama sin destino (`a -> : etiqueta`) da `BPMN-RAMA-SIN-DESTINO`. Las tareas `script` reciben `BPMN-NO-SE-EJECUTA` aunque la sintaxis no lleve guion.

## R-006 · Piloto de ida y vuelta con bpmn-moddle (T005, T015)

Resultado del 20-12-2026 (`TestPilotoIdaYVuelta` y `TestPilotoFormato` en `internal/languages/bpmn/piloto_test.go`, con bpmn-moddle 10.4.0 en el anfitrión JS real):

- **XML semántico.** `fromXML` seguido de `toXML` sin cambios devuelve el mismo XML semántico (elementos, atributos sin declaraciones de espacios de nombres y texto) en `pedido.bpmn`, `di.bpmn`, `colaboracion.bpmn`, `ejecutable.bpmn` y `rama-sin-destino.bpmn`. En `extensiones.bpmn` **no**: el elemento BPMN desconocido `bpmn:elementoInventado` se descarta (bpmn-moddle lo lee en modo laxo y lo deja en un aviso). Los elementos y atributos de extensión en otros espacios de nombres sí se conservan.
- **Comentarios y formato (R1-09, R2-36).** Se pierden los comentarios, los tabuladores, las comillas simples y el orden de los atributos; el formato coincide byte a byte solo cuando la fuente ya tenía el formato de bpmn-moddle.
- **Rangos.** bpmn-moddle no da desplazamientos de los elementos: sus avisos solo traen línea y columna contadas desde 0, que el paquete pasa a base 1. Los rangos salen de la pasada de tokens de Go (`internal/xmlsafe`, con `InputOffset`), por identificador; los elementos sin identificador (importaciones, guiones, condiciones, extensiones) se localizan en ese mismo árbol.
- **Decisión.** Diagramas **nunca reescribe la fuente con bpmn-moddle**: guardar sin cambios guarda la fuente tal cual, y las ediciones de la matriz D-008-1 son cambios mínimos del texto (`matriz.go`). bpmn-moddle solo valida y modela. Así se conservan comentarios, formato y elementos no admitidos (principio I).
