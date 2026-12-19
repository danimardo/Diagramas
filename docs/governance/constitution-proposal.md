# Propuesta de constitución de Diagramas

> **Superada.** Este documento conserva la entrada preparatoria de la primera constitución, basada en PI-001 v1.0.0. La constitución vigente es la [2.0.0](../../.specify/memory/constitution.md), enmendada el 19-12-2026 sobre PI-001 v1.2.0. No usar este texto como fuente.

Entrada preparada para Spec Kit. No es la constitución vigente. Tras inicializar la integración de Claude Code, confirmar en la lista de comandos cuál está disponible. Si se registra `/speckit-constitution`, usarlo con el bloque siguiente. Si se registra otro nombre, usar la invocación instalada con el mismo contenido. Revisar la propuesta generada con el responsable antes de ratificarla.

## Texto exacto para el comando

~~~text
Redacta en español la constitución de Diagramas conforme a .specify/memory/product-intent.md, PI-001 v1.0.0. Conserva los identificadores y la trazabilidad con Historias.md. Usa MUST para obligación, MUST NOT para prohibición, SHOULD para recomendación con excepción motivada y MAY para opciones. Aplica Español Técnico Simplificado y UNE-ISO 24495-1:2024.

I. Propósito e integridad. MUST respetar OBJ-001 a OBJ-014, OUT-001 a OUT-016 y las exclusiones NOBJ-001 a NOBJ-011. Resolver conflictos en este orden de prioridad decreciente: integridad, seguridad, usabilidad, rendimiento, funcionalidad y estética. MUST NOT perder información silenciosamente. Toda regeneración destructiva requiere vista de diferencias y consentimiento. La política de conflictos debe proteger el original.

II. Restricciones vinculantes. Cada fila es obligatoria y las prohibiciones son MUST NOT.
CON-001 — Wails v3 como framework de escritorio.
CON-002 — Go ≥ 1.26 para la capa nativa.
CON-003 — Svelte 5 con runes y TypeScript.
CON-004 — Vite y Tailwind CSS v4.
CON-005 — Construcción mediante `wails3` y Taskfile.
CON-006 — Sin SvelteKit, SSR ni Server Actions para la interfaz empaquetada.
CON-007 — Compatibilidad con Windows, macOS y Linux.
CON-008 — Funcionamiento local sin conexión para las operaciones que utilizan recursos locales.
CON-009 — CLI funcional sin entorno gráfico.
CON-010 — Ausencia de cuentas propias y telemetría.
CON-011 — Acceso de solo lectura a las bases de datos conectadas.
CON-012 — Prohibición de ejecutar migraciones.
CON-013 — Actualizaciones firmadas criptográficamente mediante Ed25519.
CON-014 — Gestión de versiones con aprobación humana explícita.
CON-015 — Licencia Apache-2.0 para el código propio y cumplimiento de las licencias de terceros.
CON-016 — Identidad independiente de BeCall.
CON-017 — Desarrollo incremental mediante Spec Kit.

III. Modularidad. El dominio MUST funcionar sin Wails. Escritorio y CLI MUST compartir las reglas de procesamiento. El acceso nativo MUST pasar por adaptadores con contratos tipados, validados y comprobables. MUST NOT duplicar tipos generados a mano. Toda capa, dependencia transversal o servicio nuevo MUST justificar un problema observado.

IV. Seguridad y privacidad. MUST minimizar métodos expuestos y validar entradas, permisos, rutas y contenido externo en la frontera nativa. MUST NOT exponer credenciales en proyectos, registros o frontend. MUST preservar el trabajo activo y aplicar la política mínima firmada conocida. La CLI MUST NOT descargar ni instalar actualizaciones automáticamente ni abrir diálogos. Las conexiones externas MUST limitarse a operaciones autorizadas.

V. Calidad. Cada entrega MUST enlazar requisitos, contratos y evidencia reproducible proporcional al riesgo. MUST comprobar fallos, recuperación, arquitectura y compatibilidad en destinos reales antes de declarar soporte. MUST NOT publicar con vulnerabilidades altas o críticas sin resolver. Las dependencias MUST justificar seguridad, mantenimiento y licencia. Los registros MUST excluir datos sensibles.

VI. Gobierno. Preparar para el conjunto aprobado todas las especificaciones, después todos los planes y finalmente las tareas, con revisiones globales. MUST obtener aprobación explícita del alcance antes de implementar. El coordinador MUST comprobar la integración. Los agentes MUST NOT ampliar alcance, cambiar gobierno o permisos, aceptar riesgos, publicar o realizar acciones reservadas sin autorización. Mantener una fuente vigente por decisión.

VII. Evolución. Documentar motivo, impacto, alternativas, transición y aprobación de toda enmienda. Revisar compatibilidad de especificaciones, planes, contratos y pruebas. Una excepción no modifica la constitución por sí sola. MUST NOT convertir preferencias, supuestos, proveedores, calendarios o detalles temporales del arnés en restricciones permanentes. Mostrar discrepancias antes de resolverlas. No iniciar especificaciones ni implementación.
~~~
