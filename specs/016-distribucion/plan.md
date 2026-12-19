# Plan de implementación · 016 Distribución y mantenimiento

**Rama**: `016-distribucion` (sin crear) | **Fecha**: 2026-12-19 | **Especificación**: [spec.md](spec.md) | **Estado**: Aprobado por el promotor el 19-12-2026 («si») · Lote 3 de planes

Documentos: [investigación](research.md), [modelo de datos](data-model.md), [contrato](contracts/servicios.md) y [guía de validación](quickstart.md). Interfaz en [ui-spec.md](ui-spec.md) (UI-DEC-016).

## Resumen

016 entrega e instala Diagramas en Windows x64:
- **Instalador.** NSIS por usuario, completo o solo CLI, con la política incluida.
- **Actualizador.** El de Wails v3 con proveedor `endpoint`, firma Ed25519 y diferimiento ante trabajo activo.
- **Procesos en uso.** Se detectan mediante archivos bloqueados.
- **Política firmada.** Monótona, con dos claves durante la rotación, y una guarda única para el modo restringido en el escritorio y la CLI.
- **Diagnóstico y licencias.** Visor de registros, paquete de diagnóstico local, novedades y licencias sin red.

## Contexto técnico

**Lenguaje y versión**: Go 1.27.5, TypeScript con Svelte y el guion NSIS generado por Wails.

**Dependencias principales**: el actualizador de Wails v3 3.1.0; `crypto/ed25519` de la biblioteca estándar; el registro y el almacén de 001.

**Almacenamiento**: la política y las preferencias de actualización en el almacén de 001; la copia del ejecutable anterior junto a la instalación.

**Pruebas**: unidad de la guarda y la política; integración del actualizador con un servidor local de pruebas; instalación real guiada.

**Plataforma**: Windows 11 x64, instalación por usuario.

**Tipo de proyecto**: distribución y mantenimiento.

**Objetivos de rendimiento**: progreso cada 250 ms o menos; comprobación sin bloquear la interfaz.

**Restricciones**: CON-013; la mínima nunca baja; sin envío automático de datos.

**Escala y alcance**: 14 requisitos e historias y los UI-TEST de actualización, registros, diagnóstico y novedades.

## Comprobación constitucional

| Principio | Comprobación | Antes y después |
|---|---|---|
| I · Integridad | Instalación diferida ante trabajo; ejecutable anterior restaurable; desinstalar no borra proyectos. | Cumple |
| II · CON-008 | Red solo para la política y las actualizaciones; sin telemetría. | Cumple |
| IV · Seguridad | Firma Ed25519, monotonía y clave privada fuera del producto. | Cumple |
| V · Evidencia | Instalación real; las pruebas de navegador no sustituyen a las nativas. | Cumple |

## Estructura

```text
internal/policy/          # política, verificación, SemVer y GuardaPolitica (sin Wails)
internal/update/          # máquina de estados y diferimiento
internal/inuse/           # archivos en uso
internal/platform/windows/ # bloqueo de archivos y ayudas del instalador
build/windows/nsis/       # componentes y desinstalación selectiva
services/politica.go, services/actualizacion.go, services/diagnostico.go
frontend/src/features/actualizacion/   # indicador y panel
frontend/src/features/diagnostico/     # UI-SCR-023, UI-SCR-024 y UI-SCR-025
```

## Entregas por orden

1. Política y guarda, con prueba primero; se usa ya en 012.
2. Archivos en uso.
3. Instalador con componentes y desinstalación selectiva.
4. Piloto del actualizador con un servidor local.
5. Diagnóstico, novedades y licencias.
6. Validación nativa guiada.

## Revisión de arquitectura

Autor: Claude Code. Revisor: pendiente. Base: `main` sobre 0c0c731.

| Punto | Evidencia |
|---|---|
| Trazabilidad | OBJ-012 y OBJ-014 → OUT-013, OUT-014 y OUT-016. ADR-010. |
| Fuentes | Context7: `updater.Config`, `endpoint.New` y órdenes `wails3 updater`. |
| Dueño del estado | Política: 016, en el almacén de 001. Guarda: `internal/policy`, consultada por 001 a 015. |
| Seguridad | La clave privada nunca entra en el repositorio; la publicación es humana. |
| Impacto | Todas las funcionalidades con operaciones bloqueables consultan la guarda. |

**Dictamen**: aprobado por el promotor el 19-12-2026. D-016-1 aprobada; D-016-2 se resuelve en el arranque acompañado y D-016-3 en el paso 8. Queda la revisión independiente de solo lectura del análisis global.

## Decisiones pendientes del promotor

| ID | Decisión | Recomendación |
|---|---|---|
| D-016-1 | Detección de procesos en uso | Archivos bloqueados por proceso (R-002) |
| D-016-2 | Herramienta de licencias de terceros | Elegirla en el arranque acompañado, con su versión fijada |
| D-016-3 | Control de ausencia de la vigilancia | Decidirlo en el paso 8 con el arnés; hasta entonces, revisión manual semanal del responsable |

## Seguimiento de complejidad

Sin infracciones.
