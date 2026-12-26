# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-001
- **Funcionalidad:** `001-infraestructura`
- **Modalidad:** Standard
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-013`, `OBJ-014`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Las 16 funcionalidades restantes necesitan una base común antes de construir nada: una ventana Wails que arranca sin red, un enlace Go probado, un sistema de diseño propio y accesible, registro con catálogo y una forma de probar de extremo a extremo con servicios reales. Si cada funcionalidad resolviera esto por su cuenta, aparecerían colores literales, registros con datos sensibles y pruebas que no se pueden repetir. 001 también fija la referencia de paridad con Diagrams v0.0.4, para que la primera versión no prometa capacidades que nadie ha contrastado.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-013):** La aplicación abre en el idioma del sistema, con el tema elegido o el del sistema, y es operable por completo con teclado.
- **FOBJ-002 (→ OBJ-013):** Toda la interfaz usa `@diagramas/design-system` con la paleta «D · Pizarra y teja», sin ningún rastro de la identidad de BeCall.
- **FOBJ-003 (→ OBJ-014):** El esqueleto Wails, el envoltorio de registro, la validación en Go y la *server build* quedan listos para que las demás funcionalidades los usen sin rehacerlos.
- **FOBJ-004 (→ OBJ-014):** El inventario de paridad tiene cada fila contrastada con la versión de referencia o excluida con aprobación.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Ninguna funcionalidad de diagramas, proyectos ni exportación: solo la ventana base y sus servicios transversales.
- **FNOBJ-002:** Distribución e instaladores, que corresponden a 016.
- **FNOBJ-003:** Soporte declarado de macOS y Linux. El código queda portable, pero solo se verifica Windows x64 (DEC-022).
- **FNOBJ-004:** Material de marca de BeCall o de cualquier tercero (NOBJ-011).

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Wails v3 con `application.New` y Svelte 5 sin SvelteKit. Go ≥1.26 fijado en el módulo. Fuentes Inter y JetBrains Mono dentro del paquete. Ningún servicio remoto ni telemetría (CON-010). Depuración por defecto antes de 1.0.0 con indicador visible (LOG-001).
- **Preferencias (`FPREF`):** Reutilizar componentes, API y vidrio del sistema de diseño de origen en lugar de crearlos de nuevo.
- **Supuestos (`FASM`):** Wails 3.1.0 permite instancia única, decodificación estricta y *server build* como describe su documentación (sin verificar en piloto). Go instalado en el equipo (1.25.3) debe actualizarse antes de construir.

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** Sin red y sin ratón, una persona arranca la aplicación, cambia idioma, tema y efectos, y vuelve al documento con el foco visible en todo momento.
- **FOUT-002:** Una búsqueda en el repositorio y en el paquete instalado no encuentra recursos de BeCall, y la comprobación de contraste pasa en ambos temas.
- **FOUT-003:** Una prueba de extremo a extremo de la ventana base se ejecuta contra la *server build* con servicios Go reales, y el paquete no contiene ese servidor.

---

## 6. Prioridades específicas y desempates

- La accesibilidad y el contraste prevalecen sobre la fidelidad visual al vidrio del sistema de origen: si un efecto compromete el contraste, se usa la variante opaca.
- Una base pequeña y probada prevalece sobre adelantar utilidades que solo usará una funcionalidad posterior.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Origen del sistema de diseño | Derivar de `@becall/design-system` 1.14.0 sin material de marca (DS-001) | Conserva componentes probados y respeta NOBJ-011. |
| **FDEC-002** | Paleta y tipografía | Paleta D, Inter y JetBrains Mono (DS-002, DS-003) | Elegidas por el promotor entre ocho propuestas con contraste medido. |
| **FDEC-003** | Plataformas de la primera versión | Solo Windows x64 (DEC-022) | Decisión del promotor del 19-12-2026. |
| **FDEC-004** | Pruebas de extremo a extremo | *Server build* de Wails con Playwright (TST-001) | Servicios Go reales sin depender de la ventana nativa. |

## 8. Dudas pendientes o riesgos

- **Versión de Go del equipo (1.25.3) inferior a CON-002:** bloquea `/speckit.implement`, no el plan.
- **Comportamiento de Wails 3.1.0 con campos desconocidos e instancia única:** sin verificar; el plan debe comprobarlo antes de fijar contratos.
- **HALL-001 cerrado (26-12-2026):** el promotor aprueba el cierre; la comparación con `main` no encontró diferencias ([detalle](paridad-v0.0.4.md#comparación-con-main-incidencias-y-solicitudes-de-cambio-hall-001)).

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
