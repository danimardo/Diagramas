# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-016
- **Funcionalidad:** `016-distribucion`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-012`, `OBJ-014`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Quien usa Diagramas necesita instalarlo, mantenerlo al día y confiar en que una actualización no le interrumpe ni le hace perder trabajo, y en que nadie puede colarle un paquete falso. El promotor necesita poder exigir una versión mínima cuando hay un fallo grave, sin dejar a nadie sin acceso a sus diagramas y sin poder equivocarse de forma irreversible. 016 distribuye, actualiza y aplica la política firmada, y ofrece diagnóstico local sin telemetría.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-012):** Una actualización con firma inválida se rechaza y el trabajo activo queda protegido.
- **FOBJ-002 (→ OBJ-012):** Por debajo de la mínima, la persona puede abrir en solo lectura y exportar sus proyectos, y actualizar cuando pueda.
- **FOBJ-003 (→ OBJ-014):** El instalador NSIS por usuario instala el escritorio completo o solo la CLI en Windows x64, sin elevación.
- **FOBJ-004 (→ OBJ-012):** Un equipo de solo CLI conoce la mínima desde la instalación, sin red.
- **FOBJ-005 (→ OBJ-012):** El paquete de diagnóstico se genera a petición, con vista previa y sin datos sensibles.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Instaladores para macOS y Linux (DEC-022).
- **FNOBJ-002:** Paquetes portables y CLI distribuida por separado.
- **FNOBJ-003:** Certificados oficiales de firma del sistema operativo.
- **FNOBJ-004:** Bajar la versión mínima mediante una política.
- **FNOBJ-005:** Telemetría y envío automático de diagnósticos.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Firma Ed25519 con clave privada fuera del repositorio y del producto. La mínima nunca baja. La CLI no descarga ni instala. El agente propone la versión y solo el humano la aprueba (CON-014). Registros según LOG-001 y LOG-002.
- **Preferencias (`FPREF`):** Preguntar antes de instalar y reiniciar, con instalación automática opcional.
- **Supuestos (`FASM`):** El actualizador de Wails 3.1.0 funciona como describe su documentación con proveedor endpoint y clave Ed25519; lo confirma el piloto HALL-004.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Una actualización con firma incorrecta durante un guardado se rechaza, el guardado termina y la versión instalada sigue funcionando.
- **FOUT-002:** Sin red y por debajo de la mínima, la persona exporta una copia de su proyecto.
- **FOUT-003:** Una actualización iniciada mientras la CLI convierte espera a que termine.
- **FOUT-004:** Una política más antigua que la conocida o firmada con una clave desconocida se ignora.

---

## 6. Prioridades específicas y desempates

- **Proteger el trabajo sobre aplicar la actualización:** la instalación espera.
- **Acceso a los datos sobre el bloqueo:** la mínima restringe acciones, nunca el acceso de lectura y exportación.
- **Irreversibilidad controlada:** como la mínima no baja, se prefiere una política conservadora al publicarla.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Plataformas | Solo Windows x64 con NSIS por usuario (DEC-022) | Decisión del promotor. |
| **FDEC-002** | Por debajo de la mínima | Modo restringido y la mínima nunca baja (REV-004) | Nadie queda sin acceso y no hay vía para eludir la política. |
| **FDEC-003** | Valores de registro | LOG-001 y LOG-002 sustituyen RNF-078 | Decisión del promotor más reciente. |
| **FDEC-004** | Rotación de clave | Clave nueva y anterior en la versión de transición (RF-131) | Concreción de CON-013 para A-7. |

## 8. Dudas pendientes o riesgos

- **Enmienda del principio IV:** RF-130 requiere aplicarla antes del plan de 016.
- **Control independiente de la vigilancia:** sigue pendiente decidir entre control externo y revisión manual del responsable (security-maintenance, punto 4).
- **Piloto HALL-004:** permisos del instalador, firma, recuperación y umbrales con paquetes reales.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
