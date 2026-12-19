# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-007
- **Funcionalidad:** `007-secuencias`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-003`, `OBJ-011`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Los programadores tienen diagramas de secuencia escritos en tres sintaxis: la original de Diagrams, Mermaid y PlantUML. Quieren reutilizarlos sin reescribirlos y sin instalar Java. Una conversión que pierde información sin avisar es peor que no convertir, porque el diagrama resultante parece correcto y no lo es. Además, PlantUML permite directivas que leen archivos, variables de entorno o URL, lo que convierte abrir un diagrama ajeno en un riesgo. 007 resuelve las tres cosas: un modelo común, conversiones con pérdidas explícitas y una interpretación segura de PlantUML.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-003):** Una secuencia en cualquiera de las tres sintaxis se importa, edita, exporta y reabre, también PlantUML sin Java.
- **FOBJ-002 (→ OBJ-003):** Las seis conversiones dirigidas conservan participantes y orden de los mensajes compatibles, y enumeran cada degradación o pérdida antes de confirmar.
- **FOBJ-003 (→ OBJ-003):** Desde la CLI, una conversión con pérdida nunca ocurre sin `--aceptar-perdidas` escrito en el comando.
- **FOBJ-004 (→ OBJ-011):** Abrir un PlantUML ajeno no lee archivos, entorno ni red, ni con el adaptador Go ni con el motor oficial.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Tipos de diagrama de PlantUML distintos de secuencia y Graphviz (NOBJ-010).
- **FNOBJ-002:** Instalar o distribuir Java o el motor oficial: es la persona quien los aporta.
- **FNOBJ-003:** Conversión silenciosa con pérdida en cualquier canal.
- **FNOBJ-004:** Conversiones entre secuencias y otros lenguajes, como BPMN.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** El modelo de secuencia vive en Go y es propiedad de 007. La conversión escribe siempre un documento nuevo. El motor oficial se ejecuta en SANDBOX, sin red y con recursos acotados. La selección del motor es local y no viaja con el proyecto.
- **Preferencias (`FPREF`):** El adaptador Go es el camino principal; el motor oficial es un complemento para quien necesite su fidelidad.
- **Supuestos (`FASM`):** La sintaxis original de Diagrams v0.0.4 puede caracterizarse con un corpus (HALL-001). Mermaid 13.0.0 y PlantUML 1.2026.10 son las versiones de referencia. Las celdas «a confirmar» de la matriz se resuelven con el corpus.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Para cada dirección, el corpus de referencia se convierte y cada construcción se comporta como dice la matriz, con su caso enlazado.
- **FOUT-002:** Cancelar una conversión con pérdida deja la fuente idéntica byte a byte.
- **FOUT-003:** En un equipo sin Java, el recorrido completo de una secuencia PlantUML funciona.
- **FOUT-004:** Con un monitor de accesos, abrir un diagrama con cada directiva hostil no produce ninguna lectura de archivos, entorno ni red.

---

## 6. Prioridades específicas y desempates

- **Honestidad sobre fidelidad:** ante la duda entre «conservada» y «degradada», se clasifica como degradada y se advierte.
- **Seguridad sobre compatibilidad:** una directiva que podría leer recursos se rechaza aunque el diagrama original dependa de ella.
- **Funcionar sin Java sobre fidelidad máxima:** el adaptador Go debe bastar para el uso normal.
- **Orden de mensajes sobre presentación:** si algo debe perderse, que sea estilo antes que estructura.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Alcance de PlantUML | Solo secuencias, adaptador Go y motor oficial opcional en SANDBOX (DEC-021) | Aprobado por el promotor en PI-001 1.1.0. |
| **FDEC-002** | Pérdidas en la CLI | Detener por defecto; `--aceptar-perdidas` explícito (REV-002) | Permite automatizar sin pérdidas silenciosas. |
| **FDEC-003** | Propietario del modelo de secuencia | 007; 009 lo consume (A-8) | Una sola fuente de verdad para las conversiones. |
| **FDEC-004** | Verificación de conversiones | En 007 (CA-108); 011 deja de tener esa responsabilidad | Cierra la cadena rota de B-02. |

## 8. Dudas pendientes o riesgos

- **HALL-001, sintaxis original de Diagrams sin corpus:** bloquea cerrar la columna «Con Diagrams» de la matriz; no bloquea el plan.
- **Tipos de participante en mermaid 13.0.0:** sin confirmar; afecta a una fila de la matriz.
- **Fidelidad del adaptador Go frente al motor oficial:** se mide con el corpus; si diverge, se presenta al promotor.
- **Aislamiento real del motor oficial con Java:** debe demostrarse con monitor de accesos en Windows antes de ofrecer la opción.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
