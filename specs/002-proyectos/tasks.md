---
description: "Tareas de 002 Persistencia, proyectos e historial"
---

# Tareas · 002 Persistencia, proyectos e historial

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md), [investigación](research.md), [modelo de datos](data-model.md), [manifiesto](contracts/manifiesto.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero en el núcleo Go y en los contratos (TST-002). Las de integración usan proyectos sintéticos de `tests/fixtures/proyectos/`.

**Organización**: una historia, HU-002 (US1), entregada en bloques que se pueden probar por separado. **Requisito previo**: fase 2 de [001](../001-infraestructura/tasks.md) cerrada.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-002.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Preparación

- [x] T001 Añadir golang.org/x/crypto (Argon2id, D-002-3) y github.com/zalando/go-keyring v0.2.9 (D-002-4) a `go.mod` con las versiones de `docs/versiones.md`.
- [x] T002 [P] Crear los proyectos sintéticos y los cinco paquetes hostiles de CA-097 en `tests/fixtures/proyectos/`.

---

## Fase 2: Base de la funcionalidad

- [x] T003 Escribir en rojo la prueba de migración del esquema interno 1 → 2 en `internal/storage/migracion_002_test.go`, desde cada versión anterior, según `data-model.md` (Local: base interna, esquema 2).
- [x] T004 Implementar la migración y las tablas `documento`, `vista`, `contenido`, `punto`, `deshacer`, `operacion`, `elemento`, `sesion`, `reciente`, `confianza`, `vinculo`, `copia` y `preferencia_proyecto` en `internal/storage/esquema_002.go`, hasta pasar T003.
- [x] T005 [P] Escribir en rojo las pruebas del almacén de contenidos deduplicados y de las clases de punto en `internal/history/history_test.go`:
  - `contenido.hash` SHA-256 inmutable;
  - `punto.clase` según `data-model.md`;
  - `borrador`, `manual` y `emergencia` nunca se purgan automáticamente.

---

## Fase 3: Historia 1. Abrir, guardar, recuperar y restaurar proyectos (P1) 🎯 MVP

**Objetivo**: abrir carpetas y `.diagramas`, editar con una fuente única por documento, guardar con seguridad, detectar conflictos y restaurar versiones.

**Comprobación independiente**: CA-BASE-002.

### Documentos y guardado (RF-002 a RF-005, RF-013, RF-014, RF-016, RF-019, RF-020, RF-ACL-074)

- [x] T006 [P] [US1] Escribir en rojo las pruebas de `AplicarCambios` y de las revisiones en `internal/documents/documents_test.go`: fuente única por documento con varias vistas; `documento.revision` y `documento.huella_base` según `data-model.md`.
- [x] T007 [P] [US1] Escribir en rojo las pruebas del guardado seguro (R-005) en `internal/documents/guardado_test.go`:
  - hash, temporal, nueva comprobación y `os.Rename`;
  - cambio externo entre la lectura y el guardado;
  - disco lleno;
  - conflicto resuelto una sola vez por documento con varias vistas.
- [x] T008 [P] [US1] Escribir en rojo las pruebas de temporizadores con reloj controlado en `internal/documents/temporizadores_test.go`: guardado automático de 5 a 120 s (30 por defecto), borrador cada 5 s y suspensión con errores de sintaxis (CA-004).
- [x] T009 [US1] Implementar `internal/documents/` hasta pasar T006 a T008:
  - fuente en memoria, `AplicarCambios`, revisiones y estados del documento de `data-model.md`;
  - guardado seguro, conflicto, ámbitos de guardado (documento, todo, proyecto y ventana) y documento nuevo sin ruta.

### Historial y deshacer persistente (RF-009, RF-010, RF-088)

- [x] T010 [US1] Implementar `internal/history/` hasta pasar T005:
  - creación de puntos según RF-010;
  - deshacer persistente con `deshacer.origen` y retención de 500 grupos y 90 días (D-002-1);
  - retención de 90 días, 100 versiones y 1 GB, purgando primero los automáticos;
  - consumo y limpieza selectiva.
- [x] T011 [P] [US1] Escribir y pasar la prueba de retención con historial sintético en `internal/history/retencion_test.go` (CA-009).

### Proyectos, manifiesto y paquetes (RF-015, RF-021, RF-045, RF-080, RF-096, RF-097, RF-098)

- [x] T012 [P] [US1] Escribir en rojo las pruebas del manifiesto en `internal/projects/manifiesto_test.go` según [manifiesto.md](contracts/manifiesto.md):
  - propiedades desconocidas conservadas;
  - `Documento.id` estable;
  - `Documento.vinculado` sin ruta en el manifiesto.
  - `Documento del proyecto.tipo` según `data-model.md`.
- [x] T013 [P] [US1] Escribir en rojo las pruebas y el fuzzing `FuzzPaquete` de la validación de paquetes con los límites de D-002-2 en `internal/projects/paquete_test.go`: 20.000 entradas, 256 MiB por entrada, 2 GiB en total, proporción 100:1, 32 niveles, 240 caracteres y manifiesto de 16 MiB.
- [x] T014 [US1] Implementar en `internal/projects/` el manifiesto, la carpeta, el paquete ZIP (R-003), la validación previa a extraer, la conversión entre carpeta y paquete, el complemento visual y los vínculos locales, hasta pasar T012 y T013.

### Recuperación de operaciones (RF-008, RF-090)

- [x] T015 [P] [US1] Escribir en rojo en `internal/recovery/recovery_test.go` la prueba de interrupción tras 18 de 30 escrituras con un destino cambiado. Debe seguir los estados de operación de `data-model.md`: `preparada`, `aplicando`, `verificando`, `cerrada`, `revirtiendo` y `manual`.
- [x] T016 [US1] Implementar en `internal/recovery/` el diario previo a la primera escritura, la verificación al arrancar, las opciones verificables y la copia de emergencia si falla SQLite, hasta pasar T015.

### Sesión, confianza y recientes (RF-006, RF-018, RF-018a, RF-022, RF-046, RF-095)

- [x] T017 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar en `internal/session/` las ventanas, pestañas y monitores, con reescritura al cerrar y cada 30 s con cambios, y en `internal/platform/windows/monitores.go` la lectura de monitores.
- [x] T018 [P] [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar en `internal/trust/` la confianza separada de lectura y escritura que nunca viaja, los recientes sin rutas en registros y las preferencias locales por proyecto con su comparación entre local y compartido.

### Copias y cifrado (RF-081 a RF-083)

- [x] T019 [P] [US1] Escribir en rojo las pruebas de copias cifradas en `internal/backups/backups_test.go`: restaurar en otro perfil, clave errónea y copia manipulada rechazadas sin salida en claro (CA-083).
- [x] T020 [US1] Implementar en `internal/backups/` las copias manuales y programadas (diez por proyecto), Argon2id con AES-256-GCM por bloques de 1 MiB (R-008) y la clave voluntaria en el llavero mediante `internal/credentials/` (D-002-4), hasta pasar T019.

### Servicios e interfaz

- [x] T021 [US1] Escribir en rojo la prueba de superficie y de contrato de [servicios.md](contracts/servicios.md) en `services/proyectos_test.go`.
- [x] T022 [US1] Implementar `services/documentos.go`, `proyectos.go`, `historial.go`, `recuperacion.go` y `copias.go`, con los eventos `documento:revision`, `documento:estado`, `almacen:estado` y `recuperacion:pendiente`, hasta pasar T021, y regenerar los bindings.
- [x] T023 [P] [US1] Implementar en `frontend/src/features/proyectos/` la Bienvenida, el explorador, Nuevo documento, Acceso y Propiedades del ui-spec.
- [x] T024 [P] [US1] Implementar en `frontend/src/features/guardado/` las marcas de estado, el cierre con cambios agrupados en un diálogo (RF-007) y la banda de conflicto.
- [x] T025 [P] [US1] Implementar en `frontend/src/features/recuperacion/` la pestaña Recuperación.
- [x] T026 [US1] Escribir y pasar UI-TEST-007 a UI-TEST-013 y el escenario 10 de la guía en `tests/e2e/proyectos/`.

**Punto de control**: escenarios 1 a 10 de la [guía](quickstart.md) en verde.

---

## Fase 4: Cierre

- [ ] T027 Reserva humana: recorrido nativo guiado del escenario 11 (dos ventanas y dos monitores desconectados y reconectados) y registro de la evidencia (CA-016, CA-018), y comprobación del corte real del proceso a mitad de un guardado (UI-TEST-009 nativa: la server build solo simula la operación interrumpida) y de la segunda instancia real (T039; la detección por el sistema se recorre también en 001 T041).
- [x] T028 Recorrer PAR-024 a PAR-028 y anotar la evidencia en la tabla PAR de `specs/001-infraestructura/spec.md` (RF-001a).
- [x] T029 Ejecutar `wails3 task verify` y registrar base, comando, sistema, resultado, evidencia y límites.

---

## Dependencias y orden

- **Fases.** La fase 1 va antes que la fase 2, y esta antes que la fase 3.
- **Dentro de la fase 3.**
  - Cada implementación depende de sus pruebas: T009←T006 a T008, T014←T012 y T013, T016←T015 y T020←T019.
  - T010 depende de T009. T022 depende de T009, T010, T014, T016 y T020.
  - La interfaz (T023 a T025) depende de T022.
- **Consumidores.** 003, 004, 005 y 010 dependen de `AplicarCambios` y de las revisiones (T009). 010 depende también del deshacer persistente (T010).

## Ejecución en paralelo

```text
T006, T007, T008, T012, T013, T015 y T019: pruebas en rojo a la vez.
T017 y T018 a la vez, sin depender del resto del núcleo.
T023, T024 y T025 a la vez, tras T022.
```

## Estrategia

1. **MVP.** Documentos y guardado (T006 a T009) con proyectos (T012 a T014): abrir, editar y guardar sin pérdida.
2. **Incrementos.** Historial, recuperación, sesión, copias e interfaz, en este orden.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T030 Antes de T010: ampliar el deshacer persistente con `grupo_id` global por operación, `origen` (`codigo`, `lienzo` o `refactor`), `ambito` (`documento` o `complemento`) y huella del complemento, y con una operación multidocumento en `internal/documents` que aplica o revierte todos los documentos de un grupo o ninguno; prueba primero con mover 20 tablas del complemento y con un renombrado en tres documentos; actualizar `data-model.md` (R1-02).
- [x] T031 Antes de T009: los rangos de todos los contratos se expresan en unidades de código UTF-16, como CodeMirror y los analizadores JS. Crear `internal/text` con la conversión entre UTF-16 y bytes UTF-8; prueba primero con tildes, ñ, emoji y pares sustitutos; declarar la unidad en los contratos de 002 y 003 (R1-04).
- [x] T032 Con T009: `AplicarCambios` devuelve en `DOC-REVISION-OBSOLETA` los cambios desde la revisión base (`CambiosDesde`) para que la vista rebase sus cambios pendientes; Go sigue decidiendo. Prueba primero con dos vistas que editan a la vez sin perder pulsaciones (R1-03; la cola vive en 004 T019).
- [x] T033 Con T007: un destino bloqueado (antivirus, OneDrive u otro editor) se reintenta tres veces en 1 s y después falla conservando el temporal y el original; declarar en `research.md` la ventana residual entre la comprobación y la sustitución; pruebas de destino bloqueado (R1-10).
- [x] T034 Antes de cerrar 002: conservar los 20 borradores más recientes por documento, contar el deshacer dentro del tope de 1 GB y medir D-002-1 y D-002-2 con un corpus; registrar la medición en `docs/mediciones/historial.md` y ajustar las cifras si no se cumplen (R1-11, R1-18).
- [x] T035 Con T019: el nonce de cada fragmento es un prefijo aleatorio de 8 bytes por copia más el índice de 32 bits, y el AAD incluye la bandera de último fragmento; pruebas de truncamiento en un límite, reordenación y fragmento final borrado (R1-15).
- [x] T036 Con T013: rechazar flujos alternativos (`archivo:flujo`), nombres con punto o espacio final, nombres reservados con extensión (`con.txt`), nombres cortos con `~`, prefijos `\\?\` y letras de unidad; contar los bytes realmente descomprimidos en streaming; fixtures en el corpus de CA-097 (R1-16).
- [x] T037 Con T003: copiar `historial.db` a `historial.db.antes-v<N>` antes de migrar y restaurarlo al arrancar si la migración quedó a medias; prueba de interrupción (R1-17).
- [x] T038 Antes de T020: crear `internal/credentials` con la interfaz `Almacen` (`Guardar`, `Leer`, `Olvidar`), un adaptador del Administrador de credenciales de Windows y otro en memoria para pruebas; prueba primero de guardar, leer, olvidar que elimina el secreto, rechazo y revocación (ADR-004). La consumen 002 T020 y 013 T017 (R1-18, R2-23).
- [x] T039 Con T022: conectar las rutas que envía otra instancia (evento de 001) al flujo de apertura; prueba e2e (R1-18).
- [x] T040 Antes de T022: `TextoDeRevision(documento, revision)` en `internal/documents` devuelve la revisión vigente o `REN-REVISION-DESCONOCIDA`; prueba primero. 003, 004 y 005 citan además 002 T022 como requisito previo (R1-22).

## Decisiones del promotor (19-12-2026)

- [x] T041 Prueba primero (TST-002). Hacer configurable el guardado automático según RF-002 y RF-004, en la sección «Guardado y recuperación» de Preferencias (UI-DEC-004 del ui-spec de 001).
  - Se compone de un interruptor, desactivado por omisión (RF-002), y un intervalo de 5, 10, 30, 60 o 120 s, con 30 s por omisión.
  - El valor se valida en Go y se rechaza si está fuera de rango.
  - El borrador cada 5 s (RF-004) y la recuperación siguen activos aunque el guardado automático esté desactivado.
  - Hoy el guardado automático está siempre activo cada 30 s; esta tarea lo corrige.
  - Pruebas: Go del planificador (activado, desactivado e intervalo), preferencias en Go y Zod, y Vitest de la sección. Además, la e2e de PAR-026 en `tests/e2e/proyectos/`.
- [x] T042 Prueba primero (TST-002). Implementar RF-015a y CA-015a: detectar en Go un proyecto ya abierto con el mismo identificador desde otra ruta, mostrar el aviso con «Abrir en solo lectura» o «Cancelar», y aislar la copia en solo lectura. Pruebas en Go y e2e.
- [x] T043 Prueba primero (TST-002). Tipo de documento `diagrams` para los archivos `.seq` (sintaxis de secuencias propia de Diagramas; decisión del promotor, 21-12-2026): admitirlo en `documents.TiposAdmitidos`, en la extensión de los archivos sueltos, en la segunda instancia, en la conversión de 007 (origen y destino), en la búsqueda y en la exportación; ofrecerlo en «Nuevo documento», en el filtro de «Abrir» y en el resaltado del editor. Pruebas en Go, Vitest y e2e (`tests/e2e/seq.spec.ts`) y comprobación de accesibilidad.
- [x] T044 Prueba primero (TST-002). Vistas guardadas en el explorador (decisión del promotor, 21-12-2026): bajo cada modelo DBML del explorador, sus vistas guardadas (RF-055c), con el patrón de árbol accesible (teclado completo, foco único, estado anunciado). Se leen al expandir el modelo con `ModeloService.VistasGuardadas`, que solo lee los archivos de las vistas (no analiza ni abre la fuente), y se actualizan al crear una. Abrirlas desde ahí las deja como vista de trabajo. Pruebas en Go, Vitest, e2e (UI-TEST-046) y accesibilidad. Queda fuera: renombrar y eliminar vistas, que el servicio no ofrece (véase `ejecucion.md`).

## Huecos de RF-006 y RF-007 (revisión del 23-12-2026)

- [x] T084 Prueba primero (TST-002). Completar la sesión y el cierre: restaurar zoom y desplazamiento del lienzo (RF-006); ofrecer inicio en Bienvenida (RF-006) y cierre silencioso con borradores (RF-007), ambos en Preferencias, en los cuatro idiomas y desactivados por omisión; recuperar al reabrir el borrador de un documento con archivo sin alterar el original (CA-007), y no cerrar en silencio ni con borradores sin protección (RF-008). La comprobación del cierre de la ventana nativa es del recorrido humano.

## Huecos detectados en la revisión (23-12-2026)

- [x] T045 Prueba primero (TST-002). RF-010: crear versión al guardar a mano con cambios (Guardar, Guardar como, por alcance, al cerrar guardando y al sobrescribir un conflicto; el guardado automático no) y antes de «Recargar» tras un conflicto; permitir crear un punto manual desde la pestaña Historial y listar en ella los puntos manuales y las versiones. Pruebas en Go, Vitest y e2e (`tests/e2e/proyectos/alcances.spec.ts`).
- [x] T046 Prueba primero (TST-002). RF-013 y RF-020: Ctrl+Mayús+S guarda todo; «Guardar como» sin atajo en el menú Archivo; el primer guardado de un documento sin ruta pide la ubicación. Pruebas en Go, Vitest y e2e.
- [x] T047 Prueba primero (TST-002). RF-019: «Guardar proyecto», «Guardar ventana» y «Guardar todo» en el menú Archivo; el botón «Guardar proyecto» del explorador guarda solo su proyecto. Pruebas en Go, Vitest y e2e.
- [x] T048 RF-013 y RF-094: paleta de órdenes (Ctrl+Mayús+P) con todas las órdenes del menú, incluida «Guardar como» (diseño aprobado por el promotor el 25-12-2026).

## Huecos de interfaz frente a la especificación (23-12-2026)

Numeración a partir de T064 para no chocar con otras ramas; no se renumera ninguna tarea anterior.

- [x] T064 Prueba primero (TST-002). RF-096 y CA-096: convertir carpeta ↔ paquete desde Propiedades (UI-SCR-014), con los documentos abiertos reabiertos en la forma nueva y rechazo con cambios sin guardar.
- [x] T065 Prueba primero (TST-002). RF-082 y RF-083 (CA-082, CA-083): crear copias cifradas y con archivos vinculados desde Propiedades, con confirmación de contraseña, indicador de fortaleza, aviso de pérdida de clave y aviso de dependencias externas.
- [x] T066 Prueba primero (TST-002). RF-083: verificar y restaurar una copia cifrada desde Propiedades pidiendo la contraseña.

## Aviso de retención (24-12-2026)

- [x] T085 Prueba primero (TST-002). RF-009 y CA-009: cuando se supera un límite del historial y solo quedan objetos protegidos, avisar en la banda de avisos sin borrarlos. Pruebas en Go y Vitest.
- [x] T086 Prueba primero (TST-002). RF-088: en Preferencias › Almacenamiento, consumo del historial por proyecto y tipo, liberación de puntos automáticos con vista previa y límites editables, sin borrar borradores, puntos manuales ni copias; el aviso de límite enlaza allí. Pruebas en Go, Vitest, e2e y accesibilidad. Las cachés de CA-088 quedan en T093.
- [x] T093 RF-088 y CA-088, parte no cubierta por T086: consumo y limpieza de cachés de renderizado y miniaturas, y regeneración de índices, con sus topes (500 MB y 100 MB).
  - **Cerrada (decisión del promotor, 26-12-2026).** Demostrado: consumo (número de elementos) y vaciado, desde Preferencias › Almacenamiento, de los análisis de dibujo de DBML, BPMN y Mermaid y del índice de símbolos de la búsqueda, en memoria y reconstruidos bajo demanda, sin tocar originales, borradores, puntos ni copias (filas de T093 en [ejecucion.md](ejecucion.md)). No existen caché en disco, miniaturas ni índices persistentes: según la concreción de RF-088, los topes de 500 MB (dibujo) y 100 MB (miniaturas) se aplicarán cuando existan.


## Crear y ampliar proyectos (24-12-2026)

Numeración a partir de T087; no se renumera ninguna tarea anterior. Contrato en [servicios](contracts/servicios.md) y pantallas en el [ui-spec](ui-spec.md).

- [x] T087 Prueba primero (TST-002). RF-020a y CA-020a: «Nuevo proyecto…» en Bienvenida, menú y explorador, con nombre y carpeta vacía. Pruebas en Go, Vitest y e2e.
- [x] T088 Prueba primero (TST-002). RF-020b y CA-020b: ofrecer convertir una carpeta con diagramas y sin manifiesto, mostrando antes qué entra y qué se omite, sin modificar archivos. Pruebas en Go (incluidas uniones de Windows), Vitest y e2e.
- [x] T089 Prueba primero (TST-002). RF-020c y CA-020c: «Añadir al proyecto…» para documentos sueltos o nuevos, a un proyecto abierto o nuevo, sin sobrescribir sin confirmación. Pruebas en Go, Vitest y e2e.
- [x] T090 Textos en es, en, pt y fr, recorrido con teclado y comprobación automática de accesibilidad de los tres diálogos. La comprobación con Narrador y del menú nativo es del recorrido humano.
## Copias automáticas (25-12-2026)

- [x] T091 Prueba primero (TST-002). RF-081 y CA-081: hacer la copia diaria de cada proyecto abierto y modificado, en `Documentos\Diagramas\Copias\<proyecto>` por omisión, con retención que solo borra copias propias sin cambios y aviso si falla.
- [x] T092 Prueba primero (TST-002). RF-081 y RF-083: configurar desde Propiedades la desactivación, la carpeta y el cifrado con la contraseña en el llavero; la desinstalación olvida esas contraseñas.

## Complemento visual local o compartible (26-12-2026)

- [x] T094 Prueba primero (TST-002). RF-045a: tabla local, preferencia y cambio de modo sin pérdida.

## Decisiones del 26-12-2026

- [x] T095 Prueba primero (TST-002). RF-020b y CA-020b: casillas «Conceder lectura» y «Conceder escritura», desmarcadas, al convertir una carpeta; Go valida y aplica la concesión.
- [x] T096 Prueba primero (TST-002). RF-081 y CA-081a: detectar en Go una carpeta de copias dentro de OneDrive, indicarlo en Propiedades y avisar la primera vez con acceso a cambiarla o cifrar.
- [x] T097 Prueba primero (TST-002). RF-082 y CA-082a: «Incluir definiciones completas en las copias», desmarcada, para copias manuales y automáticas, con verificación y restauración.
- [x] T098 Prueba primero (TST-002). RF-082 y CA-082b: copia manual y automática que excluye solo la referencia de ingeniería ilegible, con informe y aviso.
- [x] T099 Prueba primero (TST-002). RF-014 y CA-014a: carpetas de cambios apartados en Preferencias › Almacenamiento, con «Abrir carpeta» y «Eliminar» validados en Go.
- [x] T100 Prueba primero (TST-002). RF-081, RF-082 y CA-082c: conservar la última copia con la referencia mientras las copias la omitan.
- [x] T101 Prueba primero (TST-002). Defecto de RF-081: si falta la carpeta del proyecto, el aviso de la copia lo dice (`COP-ORIGEN-NO-DISPONIBLE`) y se retira al abrirlo desde su nueva ruta.

## Inicio y cierre (27-12-2026)

- [x] T102 Prueba primero (TST-002). RF-020d y CA-020d: ejemplos de los cinco lenguajes en los cuatro idiomas en `internal/documents/ejemplos`, y `Nuevo` con `ejemplo`.
- [x] T103 Prueba primero (TST-002). RF-007b: `CerrarProyecto` en `services/proyectos.go`.
- [x] T104 Prueba primero (TST-002). RF-006a y RF-007a: «Cerrar», «Cerrar todo» e «Ir al inicio» en `internal/menu`, la paleta y la ventana.
- [x] T105 Prueba primero (TST-002). UI-DEC-044, RF-020d y RF-095a: pantalla Inicio y diálogo Nuevo documento con fichas.
