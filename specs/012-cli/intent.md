# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-012
- **Funcionalidad:** `012-cli`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-005`, `OBJ-012`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Quien automatiza la documentación necesita convertir carpetas completas en un servidor sin pantalla y saber con certeza qué resultados puede publicar. Un código de salida ambiguo o una salida desactualizada que parece buena hacen que una canalización publique algo incorrecto. 012 ofrece una CLI sin interacción, con estados y códigos inequívocos, que nunca sobrescribe por sorpresa y respeta la versión mínima.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-005):** Un servidor sin entorno gráfico, red ni Java convierte una carpeta completa sin intervención.
- **FOBJ-002 (→ OBJ-005):** Cada resultado tiene un estado en el JSON, y el código global permite decidir si publicar.
- **FOBJ-003 (→ OBJ-005):** Ningún destino existente ni salida ajena se sobrescribe sin una política explícita.
- **FOBJ-004 (→ OBJ-012):** Por debajo de la mínima firmada, la CLI rechaza el trabajo con un código específico y sigue ofreciendo ayuda, versión y diagnóstico.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Conexiones, ingeniería inversa, comparación y migraciones (RF-066).
- **FNOBJ-002:** Importar SQL o Draw.io como entrada en la primera versión.
- **FNOBJ-003:** Descargar o instalar actualizaciones.
- **FNOBJ-004:** Autorizaciones de automatización (REV-001).

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Nunca abrir diálogos ni esperar respuesta. La salida estándar solo contiene resultados. No leer ajustes de variables de entorno. Una conversión con pérdida exige --aceptar-perdidas.
- **Preferencias (`FPREF`):** Continuar el lote por defecto y resumir al final.
- **Supuestos (`FASM`):** Los números de código de RF-118 son una propuesta que el plan confirma.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Con 100 entradas y seis errores, el JSON identifica 94 completos y seis fallidos, y el código es 1.
- **FOUT-002:** Una canalización que solo publica con código 0 nunca publica una salida en conflicto ni incompleta.
- **FOUT-003:** Dos ejecuciones idénticas en equipos distintos producen nombres y contenidos equivalentes.

---

## 6. Prioridades específicas y desempates

- La claridad del resultado prevalece sobre la tolerancia: ante la duda, el código no es 0.
- Conservar el destino anterior prevalece sobre producir una salida dudosa.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Pérdidas en conversiones | Detener por defecto; --aceptar-perdidas (REV-002) | Automatizable sin pérdidas silenciosas. |
| **FDEC-002** | Por debajo de la mínima | Solo ayuda, versión y diagnóstico (REV-004) | Diagnosticar sin eludir la política. |
| **FDEC-003** | Orden de configuración | Seis fuentes en el orden de VAL-005 | Reproducibilidad entre equipos. |
| **FDEC-004** | Estados y códigos | Tabla de RF-118 | Cierra A-3 y A-4. |

## 8. Dudas pendientes o riesgos

- **Ruta de la configuración externa administrada:** la fija el plan.
- **Topes de entrada y memoria:** cifras del plan (VAL-003).

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
