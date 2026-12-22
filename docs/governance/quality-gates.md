# Puertas de calidad y definición de terminado

Diseño para [17 funcionalidades](feature-map.md). Las tareas de Taskfile y los flujos de GitHub Actions se crearán en una fase posterior. La [estrategia de pruebas](../../TESTING.md) especifica escenarios.

## Cadencia prevista

| Invocación prevista | Cuándo | Alcance |
|---|---|---|
| `wails3 task verify:quick` | Cambio local | Formato, análisis estático y pruebas focalizadas del paquete o componente modificado. |
| `wails3 task verify:impact` | Integración de una entrega | Diferencia frente a la base, consumidores transitivos, pruebas de contratos e integración y tipos en la raíz. |
| `wails3 task verify` | Cierre, cambios transversales o publicación | Conjunto completo aplicable al host, compilación e inventario de controles pendientes por destino. |

Contenido de `wails3 task verify` desde el 21-12-2026, por decisión del promotor. Se ejecuta en este orden y se detiene en el primer fallo:

| Paso | Qué comprueba |
|---|---|
| `verify:impact` | Formato, análisis estático, pruebas de Go, componentes del frontend y bindings sin cambios |
| `test:integracion` | Integración, CLI con el binario real, tokens, versión e instalador NSIS, sin instalar nada |
| `test:e2e` | Recorridos de extremo a extremo contra la *server build* |
| `test:aislado` | Interfaz con servicios simulados |
| `test:accesibilidad` | axe-core en los dos temas. No sustituye los recorridos con Narrador y NVDA |
| `test:equivalencia` | Mismas escenas en el escritorio y sin Wails |
| `test:licencias` | Licencias compatibles, avisos completos e inventario al día |
| `verify:paquete` | El ejecutable publicado no contiene el modo servidor ni la compilación de medida |

Quedan fuera, y hay que ejecutarlas aparte: `test:bases` (Docker), `rendimiento` (equipo en reposo), Gremlins, `govulncheck` y las pruebas nativas o manuales. Un `verify` en verde no las acredita.

Calcular impacto contra la base integrada e incluir altas, bajas y renombrados. Si cambia un contrato compartido, generador, lockfile, configuración global o se desconoce la base, ampliar al conjunto afectado o completo. Los controles rápidos no sustituyen el cierre. Prever medición de duración y costes de caché antes de optimizar.

## Matriz de verificación prevista

| Regla y fuente | Comprobación | Herramienta o evidencia |
|---|---|---|
| Go sin Wails en dominio, ADR-001 | Inspeccionar imports y dependencias de la CLI | Prueba del grafo Go y compilación sin escritorio |
| Frontera TS, ARCHITECTURE | Prohibir imports profundos y runtime fuera del adaptador | ESLint con restricciones de imports y HTML sin filtrar |
| DTO tipados, ARCHITECTURE | Regenerar en copia limpia y comparar cambios y archivos nuevos | `wails3 generate bindings -ts`, Git, Svelte Check |
| Estilo y tipos, AGENTS | Comprobar formato y tipado estricto | gofmt, go vet, golangci-lint, ESLint, TypeScript |
| Equivalencia y recuperación, ADR-002 a 009 | Casos de referencia, fallos y carreras | go test, detector de carreras, Vitest y pruebas integradas |
| UX y rendimiento, OUT-004 y OUT-015 | Escenas grandes, temas, foco y teclado | Playwright, mediciones y recorrido Wails real |
| Servicios y datos, CON-011 y CON-012 | Comparar métodos registrados con inventario, comprobar SQL | Test de superficie, auditoría de catálogo y revisión crítica |
| Seguridad y licencia, ADR-011 | Analizar código, secretos, dependencias y licencias | CodeQL, Gitleaks, govulncheck, npm audit, Syft y revisión de licencias |
| Paquete, ADR-010 | Validar versión, firma, arranque y recuperación | Verificador del actualizador, hashes y pruebas por sistema |
| *Server build*, TST-001 | Comprobar que el paquete distribuido no contiene el servidor HTTP de pruebas | Inspección del binario y de las etiquetas de compilación en cada publicación |
| Motores, TST-006 | Introspección con catálogo conocido, permisos incompletos y desconexión | Suite de contenedores Docker al cerrar 013–015 y al cambiar un conector |
| Mutación, TST-003 | Piloto no bloqueante sobre el código cambiado de alto riesgo | Gremlins y StrykerJS. Puerta con umbral solo tras medir y aprobar |
| Prueba primero, TST-002 | Fallo previo de la prueba en el núcleo Go y contratos | Commit en rojo previo o registro en `ejecucion.md` |

## Flujo previsto de CI

1. En cambios y solicitudes de integración, obtener revisión exacta y entorno reproducible con permisos mínimos. Fijar acciones por SHA. No exponer secretos a contribuciones externas.
2. Comprobar formato, licencias, secretos, dependencias y tipos. Regenerar contratos. Compilar frontend y Go. Ejecutar pruebas unitarias, integración, controles de arquitectura y E2E según impacto. Revisar resultados de CodeQL.
3. En cierre, ejecutar la matriz de [distribución](security-maintenance.md). Conservar informes, escenarios omitidos, entorno y hashes. Una compilación cruzada no cubre el arranque en el destino.
4. Vincular SBOM y verificaciones al paquete exacto. Separar creación, firma y publicación. La CI no publica ni cambia versiones por su cuenta. La vigilancia diaria se evalúa aparte.

## Definición de terminado

- [ ] Requisito, escenario, contrato y tarea coinciden. El caso fallido o la limitación está documentado.
- [ ] Se comprobaron éxito, errores, cancelación y recuperación aplicables.
- [ ] Formato, tipos, arquitectura, compilación y controles de riesgo requeridos pasaron sobre el cambio integrado.
- [ ] El coordinador revisó el diff y los resultados. Hay revisión adicional si el cambio es crítico.
- [ ] Se actualizaron documentos afectados y evidencia reproducible, sin secretos ni artefactos accidentales.
- [ ] El coordinador identificó el commit integrado y actualizó el seguimiento. Un control obligatorio ausente, fallido, obsoleto o interrumpido impide cerrar el alcance afectado.
