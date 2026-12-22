# Investigación · 014 Ingeniería inversa

Fase 0 del [plan](plan.md) · 19-12-2026 · Fuentes: [especificación](spec.md), [ui-spec](ui-spec.md) (UI-DEC-018 y UI-DEC-019), [plan de 013](../013-conectores/plan.md) (catálogo y planificador), [plan de 006](../006-dbml/plan.md) (modelo y `internal/schema/relations`) y [plan de 005](../005-lienzo/plan.md) (vistas).

## R-001 · Del catálogo al modelo (RF-056 y RF-061)

- **Decisión.** El `Catalogo` de 013 se convierte en el modelo semántico de 006, ampliado con vistas, vistas materializadas, rutinas, triggers y secuencias.
  - **Identificadores.** Estables, con prefijo de tipo y nombre calificado, como `tabla:ventas.pedidos`.
  - **Selección.** Jerárquica, por esquema, nombre y tipo, con dependencias ascendentes o descendentes hasta la profundidad elegida. Las exclusiones se aplican antes de crear nada.
  - **Perfiles de importación.** Se guardan en el proyecto, sin credenciales.
  - **Revisión.** La importación se revisa en la pestaña UI-SCR-028 (UI-DEC-018).

## R-002 · Linaje (RF-057)

- **Problema.** El catálogo da dependencias entre objetos, pero no entre columnas. Rastrear columnas exige analizar las definiciones de cada dialecto.
- **Pendiente del promotor (D-014-1).**
  - **Dependencias entre objetos.** Se leen de las vistas de dependencias del catálogo de cada motor.
  - **Linaje de columnas.** Analizador propio en Go limitado a la consulta `SELECT` de vistas y vistas materializadas: proyecciones, agregaciones, conversiones, filtros y uniones.
  - **Rutinas y triggers.** Solo a nivel de objeto, con el linaje de columnas marcado como `indeterminado`.
  - **Sin texto.** El linaje guarda referencias y el tipo de transformación, nunca el texto. La definición completa se descarta tras analizarla, salvo permiso (RF-058).
- **Alternativa.** Analizar también el cuerpo de las rutinas, con un coste mucho mayor por cada dialecto procedural.

## R-003 · Comparación con la importación anterior (RF-059 y RF-ACL-064)

- **Decisión.** `internal/schema/diff` es un motor de diferencias estructurales compartido con 015.
  - **Resultado.** Altas, cambios y bajas por identificador.
  - **Renombrados.** Se proponen por similitud estructural, con el grado de confianza, y se confirman.
  - **Partes no leídas.** Una parte del catálogo que no pudo leerse conserva su última referencia y nunca produce bajas.
  - **Aplicación.** Los cambios elegidos se aplican como operación de 002, con un punto recuperable previo y las personalizaciones afectadas listadas.

## R-004 · Vistas y agrupaciones (RF-061a y RF-061b)

- **Decisión.** Vista general, un diagrama por esquema y agrupaciones automáticas, todas sobre las mismas entidades del modelo, sin duplicarlas (vistas de 005).
- **Pendiente del promotor (D-014-2) · agrupación.**
  - **Primer nivel.** Componentes conexos del grafo de claves foráneas.
  - **Componentes de más de 50 tablas.** Propagación de etiquetas con orden fijo, para que el resultado sea determinista.
  - **Nombre de cada grupo.** La tabla con más relaciones.

## R-005 · Comprobaciones programadas (RF-059a a RF-059d, RF-ACL-061 y RF-ACL-062)

- **Decisión.** El planificador de 013:
  - **Intervalos.** De 15 minutos a una semana, con días y horarios.
  - **Zona.** Zona IANA por conexión, con `time/tzdata` incluido en el binario para no depender de la base de zonas del sistema.
  - **Cambio de hora.** Una hora repetida se ejecuta una vez y una hora inexistente queda pendiente. Los intervalos se miden en tiempo transcurrido.
  - **Ciclo de vida.** Solo con la aplicación y el proyecto abiertos. Al reabrir, los intervalos vencidos se agrupan en una comprobación pendiente por conexión, con un escalonado de 30 s entre conexiones.
  - **Al abrir el proyecto.** Si coincide con una pendiente, se atiende con una sola lectura.
  - **Próximas ejecuciones.** Se muestran en hora local con fecha y zona.

## R-006 · Avisos (RF-059e a RF-059m y RF-ACL-065)

- **Decisión.** Avisos, historial y exclusiones en el almacén local de la cuenta del sistema, nunca en el proyecto.
  - **Identidad del cambio.** Huella de (proyecto, conexión, objeto, tipo de cambio, valor anterior, valor posterior). Repetir la huella agrupa: primera y última detección y número de repeticiones.
  - **Importancia.** Reglas por ámbito: tabla, después esquema y después proyecto; dentro del mismo ámbito, gana la limitada al tipo de cambio. Ante empate, se muestran las reglas que lo sustentan.
  - **Resolución.** Tres motivos: `desaparecido`, `incorporado` y `descartado`. Un aviso resuelto se conserva 30 días; los pendientes, siempre.
  - **Exclusiones (UI-DEC-019).** Por plazo, mientras la diferencia sea idéntica o por regla permanente. No ocultan nada en la comparación manual.
  - **Notificaciones del sistema.** Se envían mediante un adaptador de Windows. El piloto comprueba el mecanismo de Wails v3 con la documentación vigente antes de elegirlo.
  - **Elección (T014, 21-12-2026).** El mecanismo vigente es el servicio `notifications.New()` de Wails v3.1.0 (`pkg/services/notifications`): `SendNotification` con `NotificationOptions` (ID, título, cuerpo y datos); en Windows la autorización siempre es verdadera. Se descarta crear el toast por otra vía. **Bloqueo:** su implementación de Windows importa `git.sr.ht/~jackmordaunt/go-toast/v2`, que no figura en `docs/versiones.md` ni en `go.sum`; registrarla exige autorizar esa dependencia, así que el adaptador de Wails queda **pendiente del promotor**. Mientras tanto, `services/notificaciones_sistema.go` implementa `notices.Notificador` sobre una interfaz propia (`EnviadorNotificaciones`), con contenido mínimo (tipo de cambio y de elemento, sin nombres, valores ni definiciones) y error tipado `ErrNotificacionSistema`: el centro integrado y los indicadores siguen disponibles si el sistema no entrega la notificación (CA-059h).
  - **Dependencia del instalador (T021, R2-31).** El toast de Windows solo sale con la identidad de la aplicación si existen el AppUserModelID y el acceso directo del menú Inicio que crea el instalador de 016 (T012). Esta funcionalidad depende de ese entregable; hasta entonces el centro integrado es la vía fiable y la recomendación es no basar el flujo en la notificación.
- **Pendiente del promotor (D-014-3) · clasificación predeterminada.**

| Importancia | Cambios |
|---|---|
| Alta | Borrar una tabla o columna; quitar una clave primaria o foránea; cambio de tipo con posible pérdida |
| Media | Cambio de tipo sin pérdida; cambiar la nulabilidad; índices únicos |
| Baja | Columnas nuevas que admiten nulos; índices no únicos; tablas nuevas |
| Informativa | Vistas, rutinas, triggers y secuencias cuya definición cambia sin afectar a las columnas |
