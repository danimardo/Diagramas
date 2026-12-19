# Protocolo de coordinación de Claude Code

Aplicar al trabajo autorizado tras la preparación global. [AGENTS.md](../../AGENTS.md) reúne las reglas comunes. No hay un equipo activo por el hecho de documentarlo.

## Preparación y autoridad

1. Comprobar Git, la integración de Spec Kit, la versión y capacidades de Claude Code, los comandos instalados y la importación efectiva de [AGENTS.md](../../AGENTS.md) desde [CLAUDE.md](../../CLAUDE.md). En sesión limpia comprobar que el agente identifica la regla de revisión crítica y las rutas correctas. [Referencia de importación](https://code.claude.com/docs/en/memory).
2. Antes de habilitar el arnés, contrastar y fijar la política común de modelos v2.0.0. La copia canónica está en `S:\Manuales\Spec Kit\_comun\modelos\v2.0.0\politica.md`, localizada el 19-12-2026; al montar el arnés se copia una versión fijada a `docs/arnes/modelos/`. Comprobar disponibilidad de roles y esfuerzo. En la configuración autorizada revisar la extensión oficial bug e instalar mediante `specify extension add bug` solo si falta y corresponde a la integración verificada. Probar invocación y permisos de cada fase por separado.
3. Configurar modo automático de Claude Code en el ámbito de usuario o invocación compatible, nunca confiar en que el proyecto lo active. No modificar configuración en esta fase. Verificar reglas con recursos ficticios y sin operaciones reales de publicación.
4. Registrar una vez en el seguimiento la persona, fecha, cita breve, plan y tareas autorizadas. El OK documental del 18-12-2026 no autoriza implementación. Hacer el arranque acompañado antes de pasar a trabajo autónomo.

## Cuatro grupos de confirmación

- Push, apertura de PR y publicación.
- Constitución, intención global y por funcionalidad, AGENTS.md, CLAUDE.md, configuración de Claude, hooks y permisos.
- Instalación de dependencias. Respetar el plan aprobado y cualquier confirmación efectiva del arnés. Dependencias fuera del plan requieren autorización específica.
- Acciones destructivas fuera de la recuperación normal de Git, limpieza agresiva, claves reales de pago o elevación.

Denegar acceso a `.env` y proteger claves. Reservar al humano cambios de versión, propósito, aprobación de riesgos y excepciones. No eludir una negativa mediante otra herramienta. Registrar el bloqueo y avanzar en tareas independientes.

## Asignación y reserva

En implementación, el coordinador es Sonnet: distribuye, revisa e integra. Durante el resto de la preparación rige la excepción AGT-003, en la que Opus coordina; termina en el arranque acompañado. Hasta cuatro escritores fijos y dos plazas de lectura para revisión y búsqueda. Sin delegación anidada ni orquestador externo. Referencia del manual a contrastar antes de activar: Haiku alto solo para alcance pequeño, contrato cerrado y oráculo automático. Sonnet medio para integración, UI, disco y trabajo multifichero. Sonnet alto revisa. Reservar revisión crítica adicional de solo lectura y escalado conforme a la política vigente. Informar modelo y esfuerzo efectivos por plaza.

| Campo del encargo | Contenido obligatorio |
|---|---|
| Identidad | Funcionalidad, tarea, criterio de aceptación y fuentes vigentes |
| Base | Commit integrado, rama, ruta absoluta y agente |
| Dependencias | Productor, consumidor, versión de contrato y evidencia de integración |
| Reserva | Una zona de escritura, rutas permitidas, puertos, perfil, procesos, datos y salidas |
| Entrega | Comandos focalizados, resultado esperado, pruebas, diff, commit y riesgos |

Una tarea es elegible solo con alcance autorizado, contratos disponibles, dependencias integradas y verificadas y recursos libres. La etiqueta de paralelo no acredita independencia. Al terminar un agente y antes de cerrar turno, contrastar plazas reales y llenar las libres con tareas elegibles o registrar el impedimento en una línea. No inventar tareas. El futuro hook Stop solo lo recordará.

## Aislamiento, integración y recuperación

- Crear cada worktree fijo en `.local/worktrees/<plaza>/` desde la base integrada. Comprobar ruta, rama y HEAD en cada encargo. Preparar copias físicas de dependencias locales y recursos necesarios sin pisar cambios. Un dist vacío solo permite comprobaciones parciales, nunca valida el paquete.
- Aislar rutas de bindings, informes, SQLite, llaveros de prueba, puertos y temporales. Confirmar que el ejecutor usa la copia asignada. Mantener cachés Go del usuario. Congelar la revisión que se valida. No cambiar una rama ocupada.
- El escritor prueba solo su paquete y deja commits pequeños. El coordinador revisa toda entrega y exige revisión adicional de credenciales, seguridad, concurrencia, migraciones, contratos y resultados de modelo económico. Integrar de uno en uno por rutas explícitas. Registrar el commit integrado, comprobar tipos, lint y consumidores en raíz y marcar la casilla después. Máximo tres entregas de desarrollo sin integrar.
- Antes de esperar, anotar revisión, trabajo disponible y reserva. El coordinador lanza una sola validación pesada en segundo plano sobre una base estable. Reunir formato y auditorías previas. Ante cambios de riesgo, ejecutar de inmediato el control mínimo que desbloquee consumidores.
- Tras interrupción, conservar el trabajo. Comprobar lista de agentes, PID, archivos, estado Git, informes y efectos parciales antes de reasignar. Continuar el mismo agente con `SendMessage` si sigue disponible o la sesión con `claude --resume <id>`. No repetir efectos ya confirmados. Retirar worktrees solo con confirmación.
- Dos fallos iguales sin hipótesis nueva dejan la tarea BLOQUEADA. Agrupar motivos y acciones pendientes para el responsable. Los dependientes esperan. El resto continúa.

## Evidencia y ensayo

Cada `tasks.md` mantiene el trabajo pendiente. Cada `ejecucion.md` enlaza asignación, autorización, resultado, revisión y evidencia. El registro de verificaciones usa EN_CURSO, PASA, FALLA, INTERRUMPIDO o DESCONOCIDO con fecha, base, comando y evidencia. Solo PASA acredita éxito. Registrar en `aprendizajes.md` problema, hipótesis, prueba, resultado y regla confirmada. No duplicar el backlog.

Antes de habilitar autonomía, ensayar dos tareas independientes, colisión de contrato, reserva pesada única, interrupción con cambios sin commit y fallo que bloquee solo dependientes. Verificar la recuperación en la copia correcta y registrar el resultado.

## Decisiones de preparación (19-12-2026)

Decisiones del promotor tomadas en el chat al aplicar el prompt de agentes del manual de preparación (`Agents.md`).

| ID | Decisión | Estado |
|---|---|---|
| AGT-001 | El gobierno de Spec Kit, Claude Code y Antigravity se versiona en Git: `.specify/`, `.claude/settings.json`, `.claude/skills/`, scripts de hooks y `.agents/`. Quedan fuera `.claude/settings.local.json`, `.local/`, `.env*`, claves, `.codex/` y `.aws/`. | Aplicada en `.gitignore`. El primer commit de esos archivos queda a petición del promotor. |
| AGT-002 | Preparar el perfil de Antigravity (`agy`) sin activarlo. Habilitarlo solo tras una tarea inocua en el arranque acompañado que demuestre la carga de `AGENTS.md`, el respeto de reglas y un worktree válido. Después recibe solo tareas no críticas, con un máximo de dos plazas, y queda excluido de 002, 007, 010, 013 a 016 y de los validadores de frontera. Revisa siempre el coordinador. | Arnés. |
| AGT-003 | Excepción a la política de modelos v2.0.0: Opus coordina el resto de la preparación, que incluye propagación, cierre de hallazgos, contrato visual, planes, tareas y análisis. En implementación rige la política: Sonnet coordina y Opus solo revisa lo crítico y el cierre acotado. | Vigente hasta el arranque acompañado. |

### Diseño del arnés pendiente de aplicar

Se aplica en la fase de arnés, después de las tareas, con aprobación concreta del contenido y pruebas inocuas. Hasta entonces nada de lo siguiente está activo.

- **`.claude/settings.json`.** Contiene las reglas `ask` de los cuatro grupos de este protocolo, cada patrón en `Bash(...)` y en `PowerShell(...)`, más `deny` de `Read(./.env)` y `Read(./.env.*)`. Registra los hooks de registro, nunca de aprobación: `PreToolUse` sobre `Agent` exige modelo y esfuerzo explícitos, `Stop` avisa de plazas libres, `SubagentStart` y `SubagentStop` registran subagentes y consumo, y `PreCompact` y `PostCompact` registran compactaciones. Fija `autoCompactWindow` en 200.000.
- **Modo automático.** Va en `~/.claude/settings.json` del promotor o en `--permission-mode auto`, nunca en el proyecto. Se entregan los pasos y se comprueba con `claude auto-mode config`.
- **Seguimiento.** Vive en `.local/spec-kit-execution/seguimiento.md`, excluido de Git. «Continúa» o el comando de implementación activan la ejecución autónoma por defecto, que debe constar en `AGENTS.md`.
- **Extensión `bug`.** Se instala con `specify extension add bug` solo si falta y se comprueban `speckit-bug-assess`, `speckit-bug-fix` y `speckit-bug-test`.
- **Regla de versiones** del prompt `Actualizaciones_y_versiones.md`, para `AGENTS.md`. El agente propone la versión con su motivo y pregunta. Nunca la sube por su cuenta y se detiene si coincide con la última publicada.
