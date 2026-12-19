# Feature Intent — Intención de funcionalidad

## Metadatos

- **Identificador:** INT-013
- **Funcionalidad:** `013-conectores`
- **Modalidad:** Extended
- **Versión:** 1.0.0
- **Estado:** Approved (aprobada por el promotor con su lote del paso 5 y confirmada el 19-12-2026)
- **Intención superior:** `.specify/memory/product-intent.md` (objetivos relacionados: `OBJ-009`, `OBJ-011`)
- **Responsable de aprobación:** Promotor de Diagramas
- **Fecha:** 2026-12-19

---

## 1. Problema concreto y motivación

Un administrador de bases de datos quiere leer el catálogo de SQL Server, PostgreSQL, MySQL, MariaDB o SQLite para documentar y vigilar sus esquemas, pero no puede aceptar una herramienta que deje contraseñas en un proyecto compartido, que escriba en una base de producción o que la consulte sin permiso. 013 conecta en solo lectura, guarda credenciales solo si se pide y solo en el almacén del sistema, y controla qué comprobaciones automáticas pueden tocar producción.

## 2. Resultados esperados (`FOBJ`)

- **FOBJ-001 (→ OBJ-009):** Los cinco motores iniciales entregan su catálogo con controladores nativos u ODBC.
- **FOBJ-002 (→ OBJ-011):** Ningún secreto aparece en el proyecto, los registros, los avisos ni las exportaciones.
- **FOBJ-003 (→ OBJ-009):** Solo se ejecutan consultas de catálogo de un conjunto fijo; nunca SQL proporcionado.
- **FOBJ-004 (→ OBJ-011):** Una conexión de producción no se consulta automáticamente sin una aceptación explícita para ese proyecto, y un cambio de destino la invalida.

## 3. Fuera del alcance de esta entrega (`FNOBJ`)

- **FNOBJ-001:** Leer o modificar datos de las tablas (NOBJ-008).
- **FNOBJ-002:** Ejecutar migraciones (NOBJ-007, CON-012).
- **FNOBJ-003:** Los ocho motores posteriores de PI-001.
- **FNOBJ-004:** Comprobaciones con la aplicación cerrada, en la bandeja o al iniciar el sistema.

## 4. Restricciones, preferencias y supuestos específicos

- **Restricciones (`FCON`):** Solo lectura (CON-011). Credenciales solo con consentimiento y en el almacén seguro (ADR-004). Consultas parametrizadas. SQLite sin crear ni modificar archivos auxiliares. Registro de actividad separado sin secretos (LOG-004).
- **Preferencias (`FPREF`):** Recomendar usuarios de solo lectura sin impedir el uso de otros.
- **Supuestos (`FASM`):** Los tiempos de espera iniciales (15 s y 120 s) y el escalonado de 30 s son razonables; el plan los mide. Docker Desktop permite probar los cuatro motores de servidor en local (TST-006).

## 5. Criterios de éxito observables (`FOUT`)

- **FOUT-001:** La auditoría de cada servidor de prueba muestra solo consultas del conjunto fijo tras una lectura completa.
- **FOUT-002:** Una búsqueda de la contraseña de prueba en el proyecto, los registros y el paquete de diagnóstico no la encuentra.
- **FOUT-003:** Renombrar la categoría «Producción» o cambiar el servidor de una conexión nunca permite una comprobación automática sin nueva aceptación.

---

## 6. Prioridades específicas y desempates

- **Seguridad de la base sobre la frescura del modelo:** ante la duda, no se consulta y se avisa.
- **No reenviar credenciales rechazadas:** prevalece sobre la recuperación automática.
- **Una sola lectura por conexión:** prevalece sobre la rapidez de varios proyectos a la vez.

## 7. Decisiones humanas y aclaraciones

| ID | Pregunta aclarada | Decisión | Motivo |
| :--- | :--- | :--- | :--- |
| **FDEC-001** | Reintentos | Tres reintentos a 1, 5 y 15 minutos, configurables (ACL-052) | Elegido por el promotor. |
| **FDEC-002** | Producción | Comprobaciones automáticas desactivadas por defecto y aceptación por conexión (ACL-058) | Elegido por el promotor. |
| **FDEC-003** | Ámbito de la aceptación | Por par proyecto y conexión; clase producción fija (RF-124) | Concreción de A-15. |
| **FDEC-004** | Lecturas compartidas | Sin caché común persistente; estado por conexión (A-18, ACL-063 ratificada) | Evita filtrar metadatos entre proyectos. |

## 8. Dudas pendientes o riesgos

- **Modo de solo lectura por motor:** no todos lo imponen igual; el plan documenta qué hace cada uno.
- **SQLite en modo WAL:** abrirlo sin crear archivos auxiliares puede no ser posible en todos los casos; entonces se informa y no se abre.
- **Controladores ODBC en Windows:** dependen de lo instalado en el equipo; el plan fija los admitidos.

## 9. Validación

- [x] Alineada con `.specify/memory/product-intent.md` y `.specify/memory/constitution.md` (revisión de alineación del 19-12-2026).
- [x] Interpretación validada expresamente por la persona responsable (aprobación del lote del paso 5, confirmada el 19-12-2026).
