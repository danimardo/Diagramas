# Inventario de paridad · estado preliminar para 017 T019

**Preliminar, 21-12-2026. T019 sigue sin marcar y T020 (reserva humana) sin pedir.** Este documento solo recoge el estado del inventario de [001](../001-infraestructura/spec.md#inventario-preliminar-de-referencia) tal como está en esta base. No verifica nada ni cambia estados: el estado «Verificada» exige una ejecución sobre el paquete instalado (T018) y su enlace.

**Superado el 26-12-2026** por la [verificación del inventario](ejecucion.md#verificación-del-inventario-par-26-12-2026). Lo que sigue es el estado del 21-12-2026.

## Resumen

- Filas: 38 (PAR-001 a PAR-038). La especificación de 017 y su plan citan 31: el inventario creció con PAR-032 a PAR-038 y hay que actualizar esas referencias.
- Estados hoy: Contrastada: 38.
- Ninguna fila está «Verificada». Ninguna «Excluida». Ninguna «Propuesta».
- Filas «Contrastada» con alguna evidencia ejecutada citada en su fila (pruebas e2e de 001, T028): PAR-024, PAR-025, PAR-026, PAR-027, PAR-028. Siguen «Contrastada» hasta que 017 las ejecute sobre el paquete instalado.
- **HALL-001** consta como abierto en `specs/001-infraestructura/intent.md` y `spec.md`; lo resuelve RF-001a. No se ha comprobado que esté resuelto: RF-133 lo exige antes de declarar la paridad.
- **PAR-031 (privacidad)** requiere monitor de red sobre el paquete instalado (T018, reserva humana).

## Filas

| ID | Responsable | Capacidad | Estado hoy | Evidencia ejecutada citada | Falta para «Verificada» |
|---|---|---|---|---|---|
| PAR-001 | HU-006 | Cardinalidad ER | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-002 | HU-005 | Distribución automática | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-003 | HU-007 | Secuencias | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-004 | HU-007 | Activaciones | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-005 | HU-007 | Notas | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-006 | HU-007 | Fragmentos | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-007 | HU-008 | BPMN textual | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-008 | HU-008 | Flujo BPMN | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-009 | HU-004 | Resaltado de sintaxis | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-010 | HU-004 | Errores en línea | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-011 | HU-004 | Vista previa | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-012 | HU-005 | Desplazamiento | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-013 | HU-005 | Zoom | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-014 | HU-005 | Encuadre | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-015 | HU-005 | Minimapa | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-016 | HU-005 | Relaciones bajo el puntero | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-017 | HU-005 | Selección de conexiones | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-018 | HU-005 | Animación de selección | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-019 | HU-011 | Importación SQL | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-020 | HU-011 | Salida SQL desde DBML | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-021 | HU-011 | SVG | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-022 | HU-011 | PNG | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-023 | HU-011 | PDF | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-024 | HU-002 | Pestañas | Contrastada | Diagramas, T028 (19-12-2026): e2e `tests/e2e/proyectos/proyectos.spec.ts` «PAR-024» (selección recuperada al volver a la pestaña)… | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-025 | HU-002 | Recientes | Contrastada | Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` UI-TEST-011 (reciente movido: motivo con Quitar y Relocalizar) | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-026 | HU-002 | Autoguardado | Contrastada | Diagramas, T028 (19-12-2026): e2e `tests/e2e/proyectos/guardado.spec.ts` «PAR-026» (desactivado no guarda; activado guarda tras el intervalo… | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-027 | HU-002 | Cierre con cambios | Contrastada | Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` «PAR-027» (Cancelar conserva texto y estado) y UI-TEST-007 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-028 | HU-002 | Sesión | Contrastada | Diagramas, T028 (19-12-2026): e2e `proyectos.spec.ts` UI-TEST-013 y PAR-028 (pestañas, activa, selección y «Sin título» tras recargar) y Go… | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-029 | HU-001 | Temas | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-030 | HU-001 | Uso local | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-031 | HU-017 | Privacidad | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada; monitor de red (T018) |
| PAR-032 | HU-007 | Fragmentos opt y par | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-033 | HU-006 | Grupos de tablas | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-034 | HU-006 | Enumeraciones | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-035 | HU-006 | Notas adhesivas | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-036 | HU-004 | Búsqueda de tablas | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-037 | HU-004 | Autocompletado DBML | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
| PAR-038 | HU-004 | Plegado DBML | Contrastada | Solo lectura estática de v0.0.4 | Ejecución sobre el paquete instalado con evidencia enlazada |
