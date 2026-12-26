# Especificación UX/UI · 015 Migraciones

Propuesta del 19-12-2026 · Lote 4 de diseño · Aprobado por el promotor el 19-12-2026 · [Especificación](spec.md) · [Contrato visual](../../docs/ui/arquitectura-visual.md) · [UXEF](../../docs/ui/uxef/CORE.md)

## Impacto

**Nivel 2.** Define la comparación de esquemas, las correspondencias y su biblioteca, la resolución de conflictos, la preparación de la migración con riesgos y estrategia transaccional, la simulación y la generación de scripts. Nunca se ejecuta SQL sobre la base de datos (CON-012).

## Tareas

| Tarea | Persona y frecuencia | Entrada | Resultado |
|---|---|---|---|
| T1 · Comparar dos orígenes | USR-004 · semanal | Herramientas › Comparar… o un aviso | Altas, cambios y bajas en lista y en gráfico. |
| T2 · Confirmar correspondencias | USR-004 · ocasional | Comparación › Correspondencias | Renombrados confirmados, pendientes o rechazados y guardados. |
| T3 · Preparar una migración | USR-004 · ocasional | Comparación › Crear migración | Destino, operaciones autorizadas y estrategia. |
| T4 · Simular | USR-004 · ocasional | Migración › Simular | Errores estructurales y operaciones bloqueadas antes de generar. |
| T5 · Generar y revisar | USR-004 · ocasional | Migración › Generar | Scripts, reversión, archivo de revisión manual e informe. |

## Pantallas

| ID | Pantalla | Región | Motivo |
|---|---|---|---|
| UI-SCR-003 | Comparación de esquemas | UI-REG-006, pestaña | Contrato. Lista textual y gráfico en paralelo o superpuesto (RF-062a). |
| UI-SCR-030 | Migración | UI-REG-006, pestaña | Preparación por secciones, simulación y generación (UI-DEC-020). |
| UI-SCR-031 | Biblioteca de correspondencias | UI-REG-006, pestaña | Conjuntos copiados o vinculados y sus excepciones (RF-062e a RF-062g). |

Esquemas: [comparación](design/wireframes/comparacion.md) y [migración](design/wireframes/migracion.md).

## UI-DEC-020 · Preparación de la migración

- **Tarea comparada.** T3 a T5: preparar una migración a PostgreSQL 16 con dos operaciones destructivas y una que impide la transacción global. Caso de error: la simulación detecta una clave foránea hacia una tabla excluida.
- **A · Asistente modal por pasos.** Ordena el recorrido, pero la simulación puede tardar y bloquearía la ventana. Volver atrás tras simular obliga a rehacer pasos.
- **B · Pestaña con secciones y estado de preparación** (elegida). Una columna de secciones con su estado (Destino, Operaciones, Estrategia, Simulación, Generación) y el contenido de la sección elegida. Cada sección indica con icono y texto si está completa, pendiente o bloqueada. «Generar» se habilita solo cuando se cumplen los requisitos y, si no, explica cuál falta. La simulación corre en segundo plano y la edición sigue. La configuración se guarda como migración del proyecto (RF-127).

## Recorridos y foco

- **T1.** La comparación muestra arriba los orígenes y la fecha de la instantánea del catálogo (RF-128). Debajo, lista de diferencias agrupada por tabla con filtros por tipo de cambio, y el gráfico en paralelo o superpuesto con altas, cambios y bajas distinguidos por icono y texto. Elegir una diferencia la resalta en ambos lados. Solo se compara la estructura; un texto fijo lo recuerda (RF-062b). Si un origen es un modelo DBML, debajo aparece la lista «No se compara, porque un origen es un modelo DBML» (RF-062h; disposición y textos: propuesta sin aprobar).
- **T2.** Las correspondencias propuestas muestran su confianza como texto («alta», «media», «baja»). Se confirman, rechazan o dejan pendientes en la lista, o se enlazan arrastrando en el gráfico con alternativa de teclado: elegir origen, «Vincular con…» y elegir destino (RF-062d). Un conjunto vinculado con cambios disponibles muestra un aviso con sus diferencias (RF-062f).
- **Conflictos.** Si importación original, modelo local y catálogo actual difieren, cada conflicto ofrece valor local, remoto, manual o pendiente, también en selección múltiple (RF-060).
- **Resumen de tres versiones (RF-060a).** Debajo de los conflictos, «Resumen antes de preparar» agrupa los cambios en: generan operación, solo actualizan el modelo (se pueden escribir con «Actualizar el modelo», RF-060b), pendientes (quedan fuera) y sin operación con su motivo. «Preparar migración» va debajo del resumen.
- **Actualizar el modelo (RF-060b).** Disposición y textos: propuesta sin aprobar. Si el resumen tiene cambios de «solo actualizan el modelo», debajo aparece el botón «Actualizar el modelo». Abre en la misma pantalla el apartado «Cambios en el modelo» con cada cambio (objeto, «Antes» y «Después»), la lista «Hay que hacerlo a mano» con su motivo, «Aplicar al modelo» y «Cancelar». El foco pasa al título del apartado y vuelve al botón al cancelar. Tras aplicar: aviso con «Deshacer la actualización» y «Comparar de nuevo»; «Preparar migración» queda deshabilitado hasta volver a comparar, porque el modelo ha cambiado. El modelo debe estar abierto en una pestaña.
- **T3.** Operaciones: lista agrupada por riesgo (crítico, alto, indeterminado, medio, bajo) con icono y texto. Las destructivas aparecen excluidas; incluirlas exige marcarlas una a una (RF-064). Excluir una operación abre en el inspector el árbol de dependencias afectadas, con el requisito que falta en cada rama y las alternativas (RF-063f). Estrategia: la recomendada aparece preseleccionada con su explicación (RF-063d); si una operación impide la elegida, se explica y se ofrecen excluirla, separarla o cambiar de estrategia (RF-063c).
- **T4.** Simular muestra el progreso en Actividad. El resultado indica operaciones correctas, bloqueadas con causa y dependientes afectadas. Si queda desactualizado, se conserva con la etiqueta «Simulación desactualizada: cambió …» y las acciones Recalcular y Descartar simulación (RF-063j, RF-127a). En modelos grandes el recálculo es manual (RF-063o).
- **T5.** Generación: un archivo o varios por tipo, con previsualización de cada archivo antes de escribir. El informe distingue transacción, reversibilidad y necesidad de copia (RF-065b). Si todo está bloqueado, se explica que no hay SQL principal generable y se conservan los archivos anteriores (RF-ACL-067).

## Gráfico en paralelo (RF-062i)

Disposición, tamaños y atajos: propuesta sin aprobar.

- Izquierda, el estado actual (a tres versiones, la base de datos; entre vistas, la vista A). Derecha, el modelo (o la vista B).
- Cada tabla es una caja con sus columnas, clave, índices, únicas y relaciones, enfrente de su pareja; las claves foráneas llevan además una línea. Orden por nombre, hasta tres columnas de cajas.
- Marcas: `+ Alta`, `− Baja`, `~ Cambio`, `↔ Renombrado`, `! Conflicto`, con trazo distinto y color de estado. La marca es un botón: elegirla resalta la diferencia en la lista, y elegirla en la lista lleva el gráfico hasta ella y añade «Resaltada».
- «Acercar», «Alejar» y «Restablecer vista». Con el foco en un lado: flechas para desplazar, `+` y `−` para la escala (25 % a 200 %) y `0` para restablecer. Arrastrar desplaza; Ctrl con la rueda cambia la escala. Siempre en los dos lados a la vez.
- Con un filtro, solo quedan las tablas con alguna marca de ese tipo.
- El modo superpuesto (RF-062a) sigue sin construir.

## Comparaciones guardadas (RF-062j)

Disposición y textos: propuesta sin aprobar.

- Debajo de las diferencias, «Nombre de la comparación» y «Guardar comparación».
- Las guardadas del proyecto aparecen sobre el resultado, la más reciente primero, como botones con nombre y fecha.
- Al reabrir: aviso «Solo consulta», lista, filtro, gráfico, conflictos y resumen; sin resolver, vincular, preparar ni exportar. No se pueden renombrar ni borrar desde la interfaz.

## Componentes

Comparación lado a lado o superpuesta compartida con 007 y 010, lista de diferencias con filtros, confianza como texto, vínculo por teclado, columna de secciones con estado, lista agrupada por riesgo, árbol de dependencias en el inspector, previsualización de archivos.

## Estados

| Estado | Activación | Comportamiento |
|---|---|---|
| Comparando o simulando | Cálculo en curso | Progreso en Actividad; la edición sigue. |
| Sin diferencias | Estructuras iguales | «No hay diferencias estructurales» con los orígenes comparados. |
| Correspondencia pendiente | Ambigüedad | Marcada y excluida de la migración hasta resolverla. |
| Simulación desactualizada | RF-063l | Resultado visible con etiqueta y acciones; generación bloqueada si se exige vigente. |
| Simulación con errores | RF-063n | Operaciones bloqueadas con causa y dependientes. |
| Catálogo cambiado tras generar | RF-128 | La migración se marca como basada en una instantánea anterior. |
| Modo restringido | RF-130 | Comparar y generar deshabilitados con motivo. |

## Criterios de aceptación visuales

| ID | Requisito | Criterio |
|---|---|---|
| UI-TEST-077 | RF-062a | Comparar dos vistas: la lista y el gráfico muestran las mismas diferencias, distinguibles sin color, y elegir una la resalta en ambos. |
| UI-TEST-078 | RF-062d | Vincular dos columnas solo con teclado y con Narrador. |
| UI-TEST-079 | RF-064 | Las operaciones destructivas aparecen excluidas; incluir una exige marcarla y queda registrada en el informe. |
| UI-TEST-080 | RF-063f | Excluir una tabla con dependientes muestra el árbol con el requisito que falta en cada rama. |
| UI-TEST-081 | RF-063m, RF-063j | Con una operación de riesgo alto, «Generar» está deshabilitado con motivo hasta simular; cambiar el destino marca la simulación como desactualizada. |
| UI-TEST-082 | RF-ACL-067 | Con todo bloqueado, el informe explica que no hay SQL principal y los archivos anteriores siguen en su sitio. |
| UI-TEST-095 | RF-060b | «Actualizar el modelo» muestra antes y después, no escribe al cancelar, escribe al confirmar y se deshace; todo solo con teclado. |
| UI-TEST-092 | RF-062i | Los dos lados del gráfico conservan la misma escala y desplazamiento, con botones, teclado y arrastre. |

## Reglas UXEF aplicadas

UX-NAV-004, UX-INT-002, UX-INT-003, UX-INT-005, UX-DATA-001, UX-DATA-002, UX-A11Y-002, UX-A11Y-003.

## Aprobaciones

Aprobadas por el promotor en el chat el 19-12-2026 («si»), junto con los cambios de contrato del lote 4.

## Aprobación de propuestas (26-12-2026)

El promotor aprobó en bloque los detalles de este documento marcados como «propuesta sin aprobar» y presentes en la revisión `c5e8e24`, salvo lo que cambien las decisiones del 26-12-2026. Lo añadido después sigue sin aprobar.
