---
description: "Tareas de 014 Ingeniería inversa"
---

# Tareas · 014 Ingeniería inversa

**Entrada**: [plan](plan.md) aprobado el 19-12-2026, [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-018 y UI-DEC-019), [investigación](research.md), [modelo de datos](data-model.md), [servicios](contracts/servicios.md) y [guía de validación](quickstart.md).

**Pruebas**: obligatorias, con prueba primero (TST-002). Catálogos sintéticos y reloj simulado con cambios de hora.

**Organización**: una historia, HU-014 (US1). **Requisitos previos**:
- `Catalogo` y planificador de 013 (T007 y T008);
- modelo y relaciones de 006 (T005 y T008);
- vistas de 005.

## Formato: `[ID] [P?] [Historia] Descripción`

- **[P]**: se puede ejecutar en paralelo.
- **[US1]**: HU-014.
- **Reserva humana**: requiere autorización expresa.

---

## Fase 1: Base de la funcionalidad

- [x] T001 [P] Crear catálogos sintéticos con todos los tipos de objeto, permisos parciales y versiones sucesivas en `tests/fixtures/catalogos/`.
- [x] T002 Escribir en rojo en `internal/schema/diff/diff_test.go` las pruebas del motor de diferencias:
  - altas, cambios y bajas por identificador;
  - renombrados propuestos con confianza (`Diferencia.tipo` y `Diferencia.confianza` de `data-model.md`);
  - una parte no leída nunca produce bajas (RF-ACL-064).
- [x] T003 Implementar `internal/schema/diff/` hasta pasar T002. Lo reutiliza 015.

---

## Fase 2: Historia 1. Importar, comparar y vigilar bases de datos (P1) 🎯 MVP

**Objetivo**: catálogo convertido en modelo, linaje, comparación, vistas y agrupaciones, programación y avisos.

**Comprobación independiente**: escenarios 1 a 8 de la [guía](quickstart.md).

### Importación (RF-056, RF-058, RF-061)

- [x] T004 [P] [US1] Escribir en rojo en `internal/reverse/reverse_test.go` las pruebas de conversión y selección:
  - categorías visibles u ocultas por soporte y permisos;
  - dependencias por sentido y profundidad;
  - exclusiones aplicadas antes de crear nada;
  - `Importacion.definicionesConservadas` falso por defecto (`data-model.md`).
- [x] T005 [US1] Implementar `internal/reverse/` con los perfiles de importación sin credenciales (`PerfilImportacion`), hasta pasar T004.

### Linaje (RF-057, D-014-1)

- [x] T006 [P] [US1] Escribir en rojo en `internal/reverse/linaje_test.go` las pruebas de linaje:
  - vistas con agregación, unión y conversión;
  - `Linaje.transformacion` según `data-model.md`;
  - rutinas y triggers solo a nivel de objeto, con columnas `indeterminado`;
  - ningún texto de expresión guardado.
- [x] T007 [US1] Implementar el analizador de `SELECT` de vistas y las dependencias entre objetos del catálogo, hasta pasar T006.

### Comparación y aplicación (RF-059)

- [x] T008 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `IngenieriaInversaService.Comparar` y `AplicarDiferencias`: renombrados confirmados, personalizaciones afectadas listadas y un punto previo como operación de 002.

### Vistas y agrupaciones (RF-061a, RF-061b, D-014-2)

- [x] T009 [US1] Escribir en rojo y después implementar en `internal/reverse/agrupacion.go` la agrupación determinista:
  - componentes conexos;
  - propagación de etiquetas con orden fijo por encima de 50 tablas;
  - nombre de cada grupo tomado de la tabla con más relaciones.

  Más la vista general y por esquema sin duplicar entidades.

### Programación (RF-059a a RF-059d, RF-ACL-061, RF-ACL-061a, RF-ACL-062)

- [x] T010 [P] [US1] Escribir en rojo en `internal/scheduling/programacion_test.go` las pruebas con reloj simulado:
  - intervalos de 15 min a una semana;
  - zona IANA con `time/tzdata`;
  - una hora repetida se ejecuta una vez y una hora inexistente queda pendiente;
  - las vencidas se agrupan al reabrir, con escalonado de 30 s;
  - solo con el proyecto abierto;
  - un cambio de zona del equipo en producción cuenta como cambio sensible.
- [x] T011 [US1] Ampliar `internal/scheduling/` con `Programacion` (`data-model.md`), hasta pasar T010.

### Avisos (RF-059e a RF-059m, RF-ACL-065, D-014-3)

- [x] T012 [P] [US1] Escribir en rojo en `internal/notices/notices_test.go` las pruebas de avisos según `data-model.md`:
  - `Aviso.huella` agrupa las repeticiones;
  - precedencia de `ReglaImportancia.ambito` y `ReglaImportancia.tipoCambio`, con las reglas mostradas en caso de empate;
  - `Aviso.resolucion` y limpieza a los 30 días;
  - `Exclusion.modo` sin ocultar la comparación manual;
  - almacenamiento local por usuario.
- [x] T013 [US1] Implementar `internal/notices/` con la clasificación predeterminada de D-014-3, hasta pasar T012.
- [x] T014 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar las notificaciones del sistema mediante el adaptador de Windows, tras comprobar el mecanismo de Wails v3 con la documentación vigente. Registrar la elección en `specs/014-ingenieria-inversa/research.md`.

### Servicios e interfaz

- [x] T015 [US1] Prueba primero (TST-002): escribir en rojo la prueba de esta tarea, en el archivo `_test.go` del paquete o servicio indicado, y comprobar que falla por el motivo esperado; después, implementar `services/ingenieria_inversa.go` y `services/avisos.go`, con los eventos `avisos:cambio` y `comprobacion:estado`.
- [x] T016 [US1] Implementar la importación de catálogo (UI-SCR-028) en `frontend/src/features/ingenieria-inversa/`, y el centro de avisos con «Descartar ▾» y Reglas y exclusiones (UI-SCR-029) en `frontend/src/features/avisos/`.
- [x] T017 [US1] Escribir y pasar UI-TEST-071 a UI-TEST-076 en `tests/e2e/ingenieria-inversa.spec.ts`.

---

## Fase 3: Cierre

- [ ] T018 Reserva humana: recorrido de las notificaciones del sistema en Windows con evidencia.
- [x] T019 Ejecutar Gremlins sobre la precedencia de reglas y el diff (TST-003) y `wails3 task verify`.

## Dependencias y orden

- **Base.** T003←T002, antes que T008 y que 015.
- **Historia.** Cada implementación depende de su prueba: T005←T004, T007←T006, T011←T010 y T013←T012. T015 depende de T005, T008, T011 y T013.

## Ejecución en paralelo

```text
T004, T006, T010 y T012: pruebas en rojo a la vez.
```

## Estrategia

1. **MVP.** Importar y comparar (T002 a T005 y T008).
2. **Después.** Linaje, agrupaciones, programación y avisos.

## Correcciones de la revisión independiente de planes

Decididas por delegación del promotor el 19-12-2026 a partir del [informe](../revision-independiente-planes.md). Cada tarea indica antes de qué tarea se ejecuta; la verificación final de la funcionalidad las incluye. No se renumera ninguna tarea anterior.

**Convención de prueba primero (R1-21, R2-33, R1-38).** En las tareas con «Prueba primero (TST-002)» que no nombran el archivo, la prueba va en el `_test.go` homónimo del archivo de implementación citado (`internal/x/y.go` → `internal/x/y_test.go`; `services/z.go` → `services/z_test.go`). Sus casos son los RF, CA y UI-TEST que la tarea cita, con un caso de éxito, uno de fallo y uno de recuperación como mínimo. El fallo previo se registra en `ejecucion.md` de la funcionalidad con fecha, comando, salida y motivo esperado.

- [x] T020 Con T010: los intervalos combinan reloj monótono y de pared, detectan saltos y se recalculan al reanudar; prueba con reloj simulado con salto (R2-30).
- [x] T021 Con T014: la notificación de Windows requiere AppUserModelID y acceso directo, que crea el instalador de 016 (T012); declarar la dependencia (R2-31).
- [x] T022 En `plan.md`: registrar como complejidad el analizador propio de `SELECT` por dialecto y su alternativa más simple descartada (R2-37).

## Renombrar y borrar vistas guardadas (promotor, 22-12-2026)

- [x] T023 Prueba primero (TST-002). `ModeloService.RenombrarVista` y `BorrarVista` según RF-061c, CA-061g, CA-061h y [el contrato de 006](../006-dbml/contracts/servicios.md): solo lectura, modo restringido, documento sin abrir y fallo de escritura sin pérdida (`services/modelo_vistas_gestion_test.go`).
- [x] T024 Prueba primero (TST-002). Explorador: F2, Supr, botones y diálogos de UI-DEC-021; actualización del árbol y del selector de vista; textos en es, en, pt y fr (Vitest).
- [x] T025 E2E de UI-TEST-083 contra la server build y revisión automática de accesibilidad de los dos diálogos.

## Retirada de definiciones, recordatorios y notificaciones (revisión del 23-12-2026)

- [x] T026 Prueba primero (TST-002). RF-058 y CA-058: `IngenieriaInversaService.Definiciones` y `RetirarDefiniciones`, y la retirada con confirmación en la actividad Cambios del catálogo (UI-DEC-024); estructura y linaje conservados sin red, proyecto de solo lectura sin cambios (`services/ingenieria_definiciones_test.go`, `features/ingenieria-inversa/definiciones.test.ts`).
- [x] T027 Prueba primero (TST-002). RF-059h y CA-059n: configurar y desactivar recordatorios por importancia desde UI-SCR-029 (`services/recordatorios_test.go`, `definiciones.test.ts`).
- [x] T028 Prueba primero (TST-002). RF-059e: ajuste de las notificaciones del sistema por importancia en Preferencias › Notificaciones (`internal/preferences/notificaciones_test.go`, `services/recordatorios_test.go`, `ajustes.test.ts`, `preferencias.spec.ts`).
- [x] T029 Prueba primero (TST-002). RF-058, «excluirlas al compartir» sin retirarlas del proyecto propio (decisión del promotor, 25-12-2026): casilla «Incluir definiciones completas», desmarcada, al exportar, publicar y convertir la carpeta en paquete; sin marcarla, las definiciones SQL completas no salen.
- [x] T030 Abrir la comparación al pulsar la notificación del sistema (RF-059e, CA-059h, UI-DEC-028): `OnNotificationResponse` de Wails v3.1.0, evento `aviso:abrir-comparacion` (`services/notificaciones_pulsacion_test.go`, `notificaciones_desktop_test.go`, `features/avisos/pulsacion.test.ts`, `ingenieria-inversa.spec.ts`). La pulsación real de una notificación de Windows queda para T018.

## Vistas de la base de datos en el diagrama

- [x] T031 Prueba primero (TST-002). RF-057a, RF-057b y CA-057a: `IngenieriaInversaService.VistasBase`, vistas como elementos del diagrama DBML sin escribirlas en la fuente y panel de linaje (`internal/reverse/vistas_base_test.go`, `services/ingenieria_vistas_test.go`, `features/dbml/vistas-bd.test.ts`). CA-057a queda cubierto por servicios y componentes; sin recorrido extremo a extremo (la server build no lleva conexiones) ni nativo. La comparación DBML–conexión no cambia: `TestCmpDbmlNoComparaLoQueNoExpresa`.
