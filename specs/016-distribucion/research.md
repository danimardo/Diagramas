# Investigación · 016 Distribución y mantenimiento

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes:
- [especificación](spec.md) y [ui-spec](ui-spec.md) (UI-DEC-016);
- [ADR-010](../../docs/adr/010-distribucion.md) y [seguridad y mantenimiento](../../docs/governance/security-maintenance.md);
- [plan de 001](../001-infraestructura/plan.md);
- documentación de Wails v3 consultada mediante Context7 el 19-12-2026: actualizador, proveedor `endpoint` y órdenes `wails3 updater`.

## R-001 · Instalador

- **Decisión.** NSIS por usuario, sin elevación, generado con las tareas de Wails v3:
  - **Componentes.** Completo (escritorio y CLI) o solo CLI.
  - **Instalación.** Admite rutas con espacios.
  - **Desinstalación (RF-079).** Ofrece un borrado selectivo o completo, confirmado, de los datos locales: preferencias, historial, borradores, puntos, conexiones, credenciales, confianza, cachés y registros. Nunca borra proyectos, originales ni exportaciones. Con borradores, ofrece antes exportarlos.
  - **Política incluida (RF-131).** El instalador incluye la última política firmada vigente.

## R-002 · Ejecutables en uso (RF-073, M-18)

- **Decisión.** Cada proceso de escritorio y de CLI abre al arrancar, con bloqueo exclusivo, un archivo `en-uso\<pid>` en la carpeta de datos de la instalación y lo mantiene durante su vida.
  - **Detección.** El instalador y el actualizador intentan borrar estos archivos: los que siguen bloqueados indican procesos vivos.
  - **Espera.** Esperan a que terminen o piden cerrarlos, y nunca sustituyen un ejecutable en uso.
  - **Restos.** Un archivo sin bloqueo es un resto de un cierre anómalo y se borra.
  - **Ventaja.** El mecanismo no depende de Windows más allá del adaptador de bloqueo.

## R-003 · Actualizador

- **Hallazgo (Context7).**
  - **Inicialización.** Wails v3 ofrece `app.Updater.Init(updater.Config{CurrentVersion, PublicKey, Providers})`.
  - **Proveedor.** `endpoint.New` acepta una URL con `{{platform}}`, `{{arch}}`, `{{version}}` y `{{channel}}`, y un filtro de canal.
  - **Firma.** Con `PublicKey` fijada, toda versión firmada debe verificarse con esa clave, y la fuente no puede sustituirla.
  - **Órdenes de publicación.** `wails3 updater genkey`, `manifest` y `verify`.
- **Decisión.**
  - **Proveedor.** `endpoint` con el patrón de [seguridad y mantenimiento](../../docs/governance/security-maintenance.md) y canales estable y preliminar. La clave pública Ed25519 va incrustada; la privada queda fuera de Git y del producto.
  - **Estados en Go.** Inactivo, comprobando, al día, disponible, descargando, verificando, lista, instalando y fallo. El progreso se publica como máximo cada 250 ms.
  - **Tiempos y reintentos.** 30 s hasta el primer byte y 30 s sin datos. Dos intentos automáticos por versión, separados 60 s. Espacio libre: el paquete más 50 MB.
  - **Diferir.** Con trabajo activo (RF-073), la descarga y la instalación esperan.
  - **Presentación.** Indicador en la barra de estado y panel UI-REG-012, nunca un diálogo que interrumpa (UI-DEC-016).
  - **Recuperación.** Copia del ejecutable anterior y restauración si el nuevo no arranca (CA-016-A).
- **Piloto.** Actualización real por usuario sin elevación, cancelación efectiva y restauración.

## R-004 · Política firmada (RF-074, RF-120, RF-130, RF-131 y RF-ACL-073)

- **Decisión.**
  - **Formato.** `diagramas-policy.json` con `.sig` Ed25519 separada y campos `formato`, `emitida`, `min_version` y `avisos[]`. Los campos nuevos se ignoran (VAL-002). Máximo 256 KB y 15 s.
  - **Verificación.** Con `crypto/ed25519` de la biblioteca estándar. Durante la rotación se aceptan dos claves públicas incrustadas, la vigente y la anterior, hasta la siguiente versión mayor.
  - **Monotonía.** Una política con `emitida` anterior a la última válida se ignora. La mínima nunca baja.
  - **Comparación de versiones.** Según SemVer: `1.2.0-beta` es inferior a `1.2.0`.
  - **Copia local.** La última política válida se guarda en el almacén de 001 y se usa sin red.
  - **Modo restringido (RF-130).** Un único `GuardaPolitica` en Go decide qué operaciones admite el estado actual. El escritorio y la CLI consultan la misma guarda; la interfaz deshabilita las acciones con su motivo.
  - **Mínima durante un trabajo (RF-ACL-073).** El trabajo en curso termina o se cancela de forma segura. La guarda bloquea solo los trabajos nuevos.
- **Publicación.** El orden de [seguridad y mantenimiento](../../docs/governance/security-maintenance.md) es responsabilidad humana; el plan solo prepara las tareas.

## R-005 · Registros, diagnóstico y «Acerca de» (RF-077, RNF-078, HU-016-B)

- **Decisión.**
  - **Registros.** El registro y la rotación son de 001 (LOG-001 y LOG-002). 016 añade el visor con filtros (UI-SCR-023) y el paquete de diagnóstico (UI-SCR-024).
  - **Paquete de diagnóstico.** Se genera con vista previa, versiones, sistema, arquitectura y errores sanitizados, y nunca se envía de forma automática.
  - **Prueba de sanitización.** Se siembran secretos sintéticos y se comprueba que no aparecen en el registro ni en el paquete (CA-077).
  - **Novedades y licencias (UI-SCR-025).** Las novedades se leen de `CHANGELOG.md`, incluido en el paquete, hasta la versión instalada. Las licencias de terceros se generan durante la compilación desde `go.mod` y el archivo de bloqueo del frontend. La herramienta que las genera se decide en el arranque acompañado (D-016-2).

## R-006 · Vigilancia (RNF-086)

- **Decisión.** El plan documenta la vigilancia, pero no la activa:
  - **Programación.** Dependabot y un flujo programado de GitHub Actions a las 05:17 y 06:17 UTC; solo se ejecuta el que coincide con las 07:17 de Madrid.
  - **Bloqueo.** Los riesgos altos o críticos pendientes bloquean la publicación.
  - **Control de ausencia.** Lo pendiente de [seguridad y mantenimiento](../../docs/governance/security-maintenance.md) se decide en el paso 8 (D-016-3).

## Decisión del promotor sobre R2-26 (19-12-2026)

CA-086 y CA-VIGILANCIA-01 se marcan como **no verificables mientras D-016-3 siga aplazada**. No se simula el control. Vuelven a ser verificables cuando se implemente el control de ausencia.
