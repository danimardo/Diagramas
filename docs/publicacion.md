# Publicación, soporte y actualización de la CLI

Resume cómo se publica Diagramas y qué cubre cada garantía. Las decisiones de versión, claves y publicación son **reservas humanas** (CON-014): ningún agente las ejecuta. Fuente: [016 · especificación](../specs/016-distribucion/spec.md) y [plan](../specs/016-distribucion/plan.md).

## Versión y publicación

1. `wails3 task version:check` comprueba que `build/config.yml`, `build/windows/info.json`, `main.go`, `cmd/diagramas-cli/main.go`, `frontend/package.json` y `CHANGELOG.md` llevan la misma versión SemVer, y con `PUBLICADA=<archivo>` que no es la ya publicada.
2. `wails3 task version:set VERSION=x.y.z` fija la versión. Exige `DIAGRAMAS_AUTORIZA_VERSION=x.y.z`: lo ejecuta una persona. Después, esa persona escribe la sección `## [x.y.z]` de `CHANGELOG.md`.
3. `wails3 task instalador NODE=<node.exe oficial> [POLITICA=<carpeta>]` compila los dos ejecutables con la etiqueta `production` y el instalador NSIS por usuario en `bin/`. No lo ejecuta ni lo publica.
4. `wails3 task publicacion:manifiesto` genera y verifica el manifiesto en `.local/publicacion/`, fuera de Git. Necesita la clave privada de actualización (`actualizador.key`, T001), que no tiene ningún agente. Ver [Claves de firma](#claves-de-firma-t001-y-t027).
5. Publicar el instalador y el manifiesto es una reserva humana (T020).

La etiqueta `production` es la de Wails. Con ella, `DIAGRAMAS_NODE` deja de tener efecto: el producto publicado usa solo el Node que lleva incluido ([012 · D-24](../specs/012-cli/ejecucion.md)).

## Claves de firma (T001 y T027)

Hay **dos pares Ed25519 separados**: el de la **política** (firma `diagramas-policy.json`) y el del **actualizador** (firma los instaladores). Quien tenga una clave privada puede publicar algo que los equipos aceptarán como tuyo: la generas y la guardas tú, nunca un agente. Esta tarea (T001) sigue **abierta** hasta que lo hagas.

### Generarlas

En un equipo de confianza, con una carpeta **fuera de cualquier repositorio Git** (por ejemplo, en una unidad cifrada o un gestor de secretos):

```text
wails3 task claves:generar CARPETA=D:\Secretos\diagramas-claves
```

Equivale a `go run ./cmd/diagramas-claves generar --carpeta D:\Secretos\diagramas-claves`. El comando:

- se niega a escribir dentro de un repositorio Git (comprueba la carpeta y todos sus ancestros) y a sobrescribir claves que ya existan;
- crea `politica.key` y `actualizador.key` (privadas, PEM PKCS#8) solo con permisos del usuario actual, sin herencia, y `politica.pub` y `actualizador.pub` (públicas);
- muestra **solo las claves públicas** y dónde ponerlas. Nunca imprime ni registra una clave privada.

`actualizador.key` es la que acepta `wails3 updater manifest -key`. Haz una copia cifrada de los dos `.key` fuera del equipo: perder la privada obliga a publicar una versión nueva con otra pública.

### Dónde van las claves públicas

Se incrustan al compilar. La tarea `instalador` las comprueba antes y rechaza las de prueba:

```text
wails3 task instalador NODE=<node.exe> CLAVES_POLITICA=<id>:<base64> CLAVE_ACTUALIZADOR=<base64> URL_POLITICA=<https://…/diagramas-policy.json> URL_ACTUALIZACIONES=<https://…/@platform@/@arch@/@channel@.json>
```

Son `-X main.clavesPolitica`, `-X main.claveActualizador`, `-X main.urlPolitica` y `-X main.urlActualizaciones`. Sin claves de política se permite el uso local (RF-131); sin clave de actualizador no se busca ninguna actualización. Un binario compilado con `-tags production` **no arranca** (código 70) si lleva claves de prueba, por su identificador (`prueba…`), por ser las deterministas del proyecto o por repetir la misma clave en los dos papeles. `wails3 task claves:comprobar CLAVES_POLITICA=… CLAVE_ACTUALIZADOR=…` hace la misma comprobación sin compilar.

### Firmar la política

```text
wails3 task claves:firmar-politica CLAVE=D:\Secretos\diagramas-claves\politica.key POLITICA=<diagramas-policy.json>
```

Escribe `diagramas-policy.json.sig`. Antes comprueba que la política es válida y que la firma verifica. La mínima nunca baja (RF-130).

### Rotación (solo la política)

La rotación con dos claves **solo existe para la política** (RF-131, T027); el actualizador usa una clave única, y cambiarla exige que una versión publicada con la antigua instale otra que ya lleve la nueva.

1. Genera el par nuevo en otra carpeta con `--id-politica` distinto (`wails3 task claves:generar CARPETA=…` usa `politica-AAAA-MM`).
2. Compila la versión de transición con las dos públicas: `CLAVES_POLITICA=<nueva>:<base64>,<anterior>:<base64>`. Acepta políticas firmadas por cualquiera de las dos.
3. Pasa a firmar con la nueva. Una política firmada con una clave desconocida se rechaza.
4. En la siguiente versión mayor, retira la anterior del valor de `CLAVES_POLITICA`.

## Línea de órdenes en el PATH (RF-132)

El instalador ofrece una casilla **sin marcar** para añadir la carpeta de `diagramas-cli` al PATH **del usuario**. Nunca toca el PATH del sistema ni pide elevación. Conserva el tipo del valor y su contenido, no duplica la entrada, no trunca valores largos, avisa del cambio a Windows y, al desinstalar, retira solo lo que añadió. La instalación silenciosa no la activa salvo `/PATH=1` (`instalador.exe /S /PATH=1`).

## Instalación silenciosa

`instalador.exe /S` instala el tipo completo en la carpeta por defecto del usuario, sin elevación y sin tocar el PATH. Parámetros: `/TIPO=SOLOCLI` instala solo `diagramas-cli` (sin el escritorio), `/PATH=1` activa la casilla del PATH y `/D=<carpeta>` (siempre el último) cambia la carpeta; admite espacios. Si `Diagramas` o `diagramas-cli` se están ejecutando desde la instalación, el instalador silencioso **se cancela sin tocar nada (código 2)** en lugar de esperar: no sustituye nunca un ejecutable en uso (RF-073). El desinstalador silencioso conserva los datos locales; el borrado selectivo solo se elige en su pantalla. Si ya había una entrada igual que no puso el instalador, no se retira.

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
