# Investigación · 002 Persistencia, proyectos e historial

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md), ADR-002 a ADR-005 y ADR-008, PRO-001, PRO-002 y HALL-005 de [Historias](../../Historias.md), M-2 y L-2 de la [revisión independiente](../revision-independiente.md) y el [plan de 001](../001-infraestructura/plan.md).

Las entradas marcadas **Pendiente del promotor** se resuelven en la revisión del lote.

## R-001 · Contraste de PRO-001 y PRO-002 (HALL-005)

- **Decisión.** Adoptar PRO-001 con cuatro ajustes, contrastados con los casos de conflicto (CA-005, RF-ACL-074), interrupción (CA-090) y migración (CA-080):
  1. El contenido de los puntos se guarda una vez por huella en `contenido(hash, datos)`. Así los puntos no duplican contenido (RF-010) y un punto puede referirse a un contenido ya existente.
  2. `punto.clase` toma uno de estos valores: `borrador`, `automatico`, `manual`, `previo-a-operacion` y `emergencia`. Solo `automatico` y `previo-a-operacion` se purgan (RF-009).
  3. `vista` no guarda la ruta ni datos portables. Su estado de navegación es local (A-11).
  4. `operacion` añade `tipo`, `creada` (UTC) y `proyecto_id`. `elemento` añade `ruta_relativa` para poder verificar sin el estado en memoria.
- **PRO-002.** Se aplica en la estructura de paquetes del plan: `documents`, `history`, `projects`, `storage`, `recovery` y adaptadores de sistema de archivos y llavero.
- **Conflicto.** El caso «cambia otra vez mientras se decide» obliga a guardar en el documento la huella leída, no solo la revisión interna. Se añade `documento.huella_base`.
- **Interrupción.** Los estados de PRO-001 cubren CA-090 si cada `elemento` guarda la huella previa y la final, y si el arranque contrasta cada destino antes de ofrecer una acción.

## R-002 · Historial de deshacer persistente (M-2)

- **Decisión propuesta. Pendiente del promotor (D-002-1).** El deshacer se guarda como una lista de grupos de operación por documento en `deshacer(documento_id, secuencia, grupo, origen, contenido_hash)`. Cada grupo apunta al contenido resultante en `contenido`, así que deshacer y rehacer son cambios de puntero. Retención: los últimos 500 grupos por documento y nunca más de 90 días desde el último uso del documento. La purga del deshacer no toca los puntos de RF-009. Restaurar un punto añade un grupo nuevo y no borra la rama abandonada, que queda como punto `previo-a-operacion` (UI-DEC-013 de 010).
- **Alternativa.** Guardar diferencias en lugar de contenidos completos: ocupa menos, pero una diferencia dañada rompe toda la cadena y complica la purga. La deduplicación por huella reduce casi todo el coste.

## R-003 · Formato del contenedor `.diagramas` (ADR-003, RF-096, RF-097)

- **Decisión.** Archivo ZIP con `archive/zip` de la biblioteca estándar. `manifest.json` en la raíz y el resto con la misma disposición que la carpeta. Para conservar identificadores, convertir entre carpeta y paquete es copiar entradas.
- **Validación antes de extraer.** Se rechazan:
  - rutas absolutas, `..`, separadores invertidos y nombres reservados de Windows;
  - enlaces simbólicos;
  - duplicados, también los que solo difieren en mayúsculas;
  - entradas que superen los topes de R-004.

  Se extrae en una carpeta temporal propia y solo se sustituye tras validar.
- **Alternativa descartada.** Un formato propio o tar: no aporta nada a ZIP y reduce la compatibilidad con herramientas comunes.

## R-004 · Topes de apertura (VAL-003)

- **Propuesta. Pendiente del promotor (D-002-2).** Cifras de partida, a medir con los escenarios de RNF-071 antes de fijarlas:

| Tope | Valor propuesto |
|---|---|
| Entradas por proyecto | 20.000 |
| Tamaño de una entrada descomprimida | 256 MiB |
| Tamaño total descomprimido | 2 GiB |
| Relación de compresión de una entrada | 100:1 |
| Profundidad de carpetas | 32 |
| Longitud de ruta relativa | 240 caracteres |
| `manifest.json` | 16 MiB |

## R-005 · Escritura segura y conflicto (ADR-005, RF-005, RF-014)

- **Decisión.** Al abrir, guardar la huella SHA-256, el tamaño y la fecha de modificación de lo leído. Al guardar:
  1. comparar tamaño y fecha y, si coinciden, la huella;
  2. escribir en un temporal del mismo directorio y forzarlo a disco;
  3. volver a comprobar el destino;
  4. sustituir con `os.Rename`, que en Windows reemplaza el destino.

  Un cambio entre los pasos 1 y 4 detiene la sustitución y abre el conflicto. Sin vigilancia permanente de archivos (RF-005).
- **Varios documentos.** RF-014 y RF-019: comprobar todos antes de escribir ninguno; registrar la operación en `operacion` y `elemento` (R-001) antes de la primera escritura, y verificarla antes de cerrarla.
- **Limitación declarada.** No hay atomicidad entre archivos ni entre archivos y SQLite (ARCHITECTURE).

## R-006 · Una fuente en memoria por documento (RF-016, RF-ACL-074)

- **Decisión.** Go es el dueño de la fuente y de su revisión. Las vistas de cualquier ventana envían cambios con la revisión base y reciben la revisión nueva por evento. Un cambio sobre una revisión antigua se rechaza con `DOC-REVISION-OBSOLETA` y la vista se actualiza. El conflicto externo se resuelve una vez por documento y se propaga.
- **Consecuencia.** Fija el contrato `DocumentosService.AplicarCambios` que consumen 004, 005 y 010. Los cambios llegan como reemplazos de rangos de texto; 010 añade los cambios estructurales sobre este mismo método.

## R-007 · Temporizadores (RF-004, RF-010)

- **Decisión.** Un planificador por documento con reloj inyectado (`internal/clock` de 001):
  - borrador cada 5 s si hay cambios, también con escritura continua;
  - guardado automático tras el periodo de inactividad elegido;
  - punto automático cada 5 minutos de edición con cambios.

  Ninguno escribe si no hay cambios. Los errores de sintaxis (RF-003) suspenden solo el guardado automático del original.

## R-008 · Cifrado de copias (RF-083, L-2)

- **Decisión propuesta. Pendiente del promotor (D-002-3).**
  - **Derivación.** Argon2id (golang.org/x/crypto/argon2) con 64 MiB, 3 pasadas y sal aleatoria de 16 bytes, guardados en la cabecera de la copia.
  - **Cifrado.** AES-256-GCM de la biblioteca estándar, por fragmentos de 1 MiB con nonce derivado del índice, para no cargar la copia entera en memoria.
  - **Autenticación.** Una copia manipulada o una clave errónea fallan sin escribir nada en claro.
  - **Llavero.** La contraseña solo se guarda en el llavero con consentimiento, a través de `internal/credentials` (ADR-004), con go-keyring v0.2.9, ya aprobado para 013. 002 crea el adaptador mínimo y 013 lo amplía.
- **Alternativa.** PBKDF2-SHA256 de la biblioteca estándar con 600.000 iteraciones: no añade dependencias, pero ofrece menos resistencia a ataques con GPU que Argon2id. golang.org/x/crypto es del proyecto Go y tiene licencia BSD.

## R-009 · Copias (RF-081, RF-082)

- **Decisión.** Copia diaria de cada proyecto abierto y modificado, con la aplicación abierta, y conservación de las diez últimas. Cada copia es un paquete `.diagramas` con un manifiesto de incluidos, excluidos e inaccesibles y una huella SHA-256 propia. Se verifica al escribirla y antes de restaurar. Restaurar crea un proyecto independiente.

## R-010 · Base interna (ADR-002)

- **Decisión.** Ampliar la base creada en 001 (D-001-1) con las tablas de 002 mediante la migración del esquema interno 1 → 2. Modo WAL, un único escritor por goroutine dueña y consultas parametrizadas. Si la base falla, la edición sigue (RF-008): banda persistente, reintentos de 5 s a 5 min y copia de emergencia en la carpeta que elija la persona.

## R-011 · Confianza, vínculos y recientes (RF-021, RF-022, RF-095, RF-098)

- **Decisión.** La confianza, los vínculos externos y los recientes son tablas locales indexadas por identificador de proyecto. El manifiesto solo marca un documento como vinculado. La confianza nunca viaja. Por defecto, un proyecto abierto por primera vez es ajeno y se abre restringido.

## R-012 · Configuración visual portable (RF-045, RF-046)

- **Decisión.** El complemento `nombre.extensión.diagramas.json` guarda posiciones y estilos con versión de formato. La comparación entre local y compartido usa las mismas huellas. Si coinciden, no se abre diálogo.

## Decisiones pendientes del promotor

| ID | Pregunta | Recomendación |
|---|---|---|
| D-002-1 | Modelo y retención del deshacer persistente | 500 grupos por documento y 90 días sin uso, sobre contenidos deduplicados (R-002) |
| D-002-2 | Topes de apertura de proyectos | Tabla de R-004, a confirmar tras medir |
| D-002-3 | Esquema criptográfico de las copias | Argon2id y AES-256-GCM por fragmentos, con golang.org/x/crypto (R-008) |
| D-002-4 | Adelantar `internal/credentials` con go-keyring a 002 | Sí, con el adaptador mínimo para la contraseña de las copias (R-008) |
