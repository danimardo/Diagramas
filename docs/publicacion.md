# Publicación, soporte y actualización de la CLI

Resume cómo se publica Diagramas y qué cubre cada garantía. Las decisiones de versión, claves y publicación son **reservas humanas** (CON-014): ningún agente las ejecuta. Fuente: [016 · especificación](../specs/016-distribucion/spec.md) y [plan](../specs/016-distribucion/plan.md).

## Versión y publicación

1. `wails3 task version:check` comprueba que `build/config.yml`, `build/windows/info.json`, `main.go`, `cmd/diagramas-cli/main.go`, `frontend/package.json` y `CHANGELOG.md` llevan la misma versión SemVer, y con `PUBLICADA=<archivo>` que no es la ya publicada.
2. `wails3 task version:set VERSION=x.y.z` fija la versión. Exige `DIAGRAMAS_AUTORIZA_VERSION=x.y.z`: lo ejecuta una persona. Después, esa persona escribe la sección `## [x.y.z]` de `CHANGELOG.md`.
3. `wails3 task instalador NODE=<node.exe oficial> [POLITICA=<carpeta>]` compila los dos ejecutables con la etiqueta `production` y el instalador NSIS por usuario en `bin/`. No lo ejecuta ni lo publica.
4. `wails3 task publicacion:manifiesto` genera y verifica el manifiesto en `.local/publicacion/`, fuera de Git. Necesita la clave privada de actualización (T001), que no tiene ningún agente.
5. Publicar el instalador y el manifiesto es una reserva humana (T020).

La etiqueta `production` es la de Wails. Con ella, `DIAGRAMAS_NODE` deja de tener efecto: el producto publicado usa solo el Node que lleva incluido ([012 · D-24](../specs/012-cli/ejecucion.md)).

## Ventana de soporte (RNF-076)

La línea mayor anterior recibe correcciones de seguridad y de defectos críticos durante **12 meses** desde la publicación de su sucesora (`policy.FinSoporte`). El fin de soporte **no bloquea por sí solo** el uso (CA-076): solo bloquea la versión mínima firmada de la política (RF-130). La prueba de fechas está en `internal/policy/soporte_test.go`.

## Plataformas (RNF-084 y RNF-085)

Solo se acredita Windows x64. La acreditación llega únicamente con la instalación y la actualización reales de T019 en un equipo Windows x64; las pruebas automáticas y el navegador no la sustituyen.

## Actualización del escritorio

El actualizador de Wails descarga el paquete firmado, verifica la firma y sustituye el ejecutable. Antes de reiniciar:

- `Recuperador.Preparar` guarda una copia del ejecutable anterior con su huella y toma un **bloqueo exclusivo** (`Datos\actualizacion\intercambio.lock`): una segunda instancia no puede intercambiar a la vez (`ACT-INTERCAMBIO-EN-CURSO`). Windows libera el bloqueo al terminar el proceso, también si cae.
- Si hay una marca de `diagramas-cli` en uso con proceso vivo, la actualización espera (RF-073).
- La versión nueva confirma su arranque al tener la ventana lista. Si no lo confirma en 2 minutos, el siguiente arranque restaura la copia (`ACT-RESTAURACION`) sin tocar proyectos, borradores ni preferencias.

## Actualización de la CLI (T032, R2-17)

`diagramas-cli` **no se actualiza a sí misma**: no tiene red ni servicios remotos (frontera de 012). Se actualiza así:

- **Equipo con escritorio.** Al instalar una versión nueva, el instalador (tipo «Completa») sustituye también `diagramas-cli.exe`. El aviso en el escritorio de que la CLI quedó atrás es una propuesta pendiente de 001 (no existe aún).
- **Equipo sin escritorio.** El instalador del tipo «Solo línea de órdenes» se descarga a mano, de la misma publicación, y se ejecuta de nuevo. El instalador conserva la política firmada que lleva incluida.
- **Versión mínima.** La CLI lee la política firmada local (`diagramas-policy.json` con su `.sig`, junto al ejecutable). Por debajo de la mínima se bloquean las órdenes de escritura y se informa la versión a instalar; sin política se permite el uso local (RF-130).
- El instalador no sustituye ningún ejecutable en uso: espera a que terminen (marcas de `en-uso`).

Dependencias declaradas: [001](../specs/001-fundacion-ux/spec.md) (instalación por usuario) y [012](../specs/012-cli/spec.md) (la CLI no actualiza ni accede a la red).
