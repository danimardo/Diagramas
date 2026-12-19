# Normas — DATA

Las reglas son redacción UXEF. Fuentes Sxx en ../SOURCES.md; P = política propia. Excepciones MUST requieren que el propio criterio las contemple o aprobación formal sin vulnerar obligaciones externas.

## UX-DATA-001 — Tabla o tarjeta (SHOULD)

**Regla:** Usa tabla para comparación estructurada y tarjetas para exploración de entidades con contenido variable.

**Motivo:** Adecua representación a la tarea.

**Aceptación:** Comparaciones importantes visibles; encabezados inequívocos.

**Verificación:** Prueba con datos reales anonimizados y extremos.

**Excepción / alcance:** Visualización alternativa justificada.

**Base:** S10,P.

## UX-DATA-002 — Filtros y resultados (MUST)

**Regla:** Muestra filtros activos, resultados y estados vacíos; distingue ausencia de datos de ausencia de coincidencias.

**Motivo:** Evita confusión.

**Aceptación:** Restablecer filtros y recuperar resultados es posible.

**Verificación:** Prueba filtros y error.

**Excepción / alcance:** Ninguna para pantallas con filtros.

**Base:** P.

## UX-DATA-003 — Tablas accesibles (MUST)

**Regla:** Usa encabezados semánticos, ordenación anunciada y controles accesibles; scroll horizontal localizado si necesario.

**Motivo:** Comparación accesible.

**Aceptación:** Lector y teclado alcanzan datos y acciones.

**Verificación:** DOM, axe, teclado.

**Excepción / alcance:** Grid interactivo con patrón APG completo.

**Base:** S08,S10.

## UX-DATA-004 — Dashboard accionable (SHOULD)

**Regla:** Prioriza indicadores vinculados a decisiones; muestra unidades, período, fuente, estado y comparación pertinente.

**Motivo:** Evita métricas decorativas.

**Aceptación:** Cada indicador tiene propósito, contexto y alternativa textual.

**Verificación:** Revisión de datos y usuario.

**Excepción / alcance:** Vista exploratoria justificada.

**Base:** P.

## UX-DATA-005 — Grandes volúmenes (SHOULD)

**Regla:** Usa paginación o virtualización cuando sea necesario; preserva selección y estado de acciones masivas.

**Motivo:** Rendimiento sin perder contexto.

**Aceptación:** Prueba volumen, teclado y selección entre páginas.

**Verificación:** Pruebas funcionales y rendimiento.

**Excepción / alcance:** Listado pequeño.

**Base:** P.
