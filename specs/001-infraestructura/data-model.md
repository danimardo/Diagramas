# Modelo de datos · 001 Infraestructura

Fase 1 del [plan](plan.md). Entidades de la ventana base y de los servicios transversales. Los tipos Go viven en `internal/`; los DTO expuestos están en [contratos](contracts/servicios.md).

## Preferencias

Dueño: `internal/preferences`. Escritor único: el caso de uso `ActualizarPreferencia`. Almacén: base interna SQLite propia, `preferencias.db` en la carpeta de datos del usuario (D-001-1). El historial de 002 usa otra base, `historial.db`, para que restablecer unas preferencias ilegibles nunca afecte al historial (T052, R1-05).

| Campo | Tipo | Valores | Inicial | Requisito |
|---|---|---|---|---|
| idioma | texto | `sistema`, `es`, `en`, `pt`, `fr` | `sistema` | RF-069 |
| apariencia | texto | `sistema`, `claro`, `oscuro` | `sistema` | RF-092 |
| efectos | texto | `automatico`, `reducidos`, `sin-efectos` | `automatico` | RF-093 |
| autoguardado | texto | `desactivado`, `activado` | `desactivado` | RF-002 de 002 (añadido con T041 de 002, 19-12-2026) |
| intervaloGuardado | entero (s) | `5`, `10`, `30`, `60`, `120` | `30` | RF-004 de 002 (añadido con T041 de 002, 19-12-2026) |
| recalculoModo | texto | `predeterminado`, `automatico`, `manual` | `predeterminado` | RF-018a de 002 y RF-063o de 015: ajuste general de recálculo de simulaciones; una excepción local del proyecto prevalece (añadido el 21-12-2026) |
| recalculoUmbral | entero (s) | `3`, `5`, `10`, `15`, `30`, `60` | `10` | RF-018a de 002 y RF-063q de 015: aviso de recálculo lento (añadido el 21-12-2026) |
| inicio | texto | `restaurar`, `bienvenida` | `restaurar` | RF-006 de 002 (T084, 23-12-2026) |
| cierre | texto | `preguntar`, `silencioso` | `preguntar` | RF-007 de 002 (T084, 23-12-2026) |

Las reglas de calidad desactivadas (RF-050, 004 T062) ocupan una fila cada una, con clave `regla:<lenguaje>/<código>` y valor `desactivada`; una regla sin fila está activa. No forman parte de `PreferenciasDTO` y `Restablecer` las borra.

- **Invariantes.** Un valor fuera del conjunto se rechaza con `PRF-VALOR-NO-ADMITIDO` y no se guarda (UI-TEST-005). Las claves desconocidas se conservan al reescribir (VAL-002). Clave de hasta 64 caracteres y valor de hasta 4 KiB (VAL-003).
- **Resolución.** `idioma = sistema` se resuelve con el idioma de Windows si es es, en, pt o fr; si no, `es`. `apariencia = sistema` sigue al tema de Windows y cambia con él.
- **Estados.** *Normal*, *Ilegible* (la base no abre o el esquema no es válido): se usan los valores iniciales en memoria, no se escribe y se ofrece restablecer. Al restablecer solo se renombra `preferencias.db` a `preferencias.db.ilegible-<instante UTC>`; ningún otro archivo de la carpeta cambia (prueba `TestIlegibleNoEscribeYRestablece`).

## Esquema interno

Dueño: `internal/storage`. Tabla `esquema(version INTEGER)`. Versión 1 en 001. Cada funcionalidad que añade tablas sube la versión con una migración del esquema interno, probada desde cada versión anterior. Una versión mayor que la conocida abre en solo lectura y avisa.

## Evento de registro

Dueño: `internal/logging`. Productores: cualquier paquete por medio del envoltorio y el frontend por `RegistroService`.

| Campo | Tipo | Regla |
|---|---|---|
| instante | UTC RFC 3339 | Lo pone el envoltorio con el reloj inyectado (VAL-004). |
| codigo | texto | Debe existir en el [catálogo](contracts/catalogo-de-eventos.md). |
| nivel | texto | Fijado por el catálogo, no por el productor. |
| operacion | identificador opaco | Opcional; cruza los bindings. |
| campos | mapa | Solo los permitidos para ese código: identificadores, códigos y recuentos. |

- **Invariantes.** Un código desconocido o un campo no permitido se sustituye por `REG-EVENTO-INVALIDO` con el código recibido y se descarta lo demás. Ninguna ruta sin normalizar (LOG-005). Escribir nunca condiciona el éxito de la operación (LOG-002).

## Archivo de registro

Dueño: `internal/logging`. Carpeta de registros del usuario. Tamaño máximo 10 MB por archivo, 200 MB en total y 14 días. Al superar un límite se borra primero el más antiguo. Estados: *Activo*, *Suspendido* (sin espacio o permiso; un aviso único) y *Recuperado* (se anota la interrupción con su duración).

## Nivel de depuración

Antes de 1.0.0 el nivel inicial es depuración (LOG-001) y la barra de estado muestra el indicador. Dato derivado de la versión del producto; no es una preferencia en 001.

## Operación

Identificador opaco generado en Go para cada llamada cancelable o registrable. Permite distinguir aceptación y finalización y descartar respuestas tardías. En 001 solo lo usan el registro y las pruebas de respuestas fuera de orden de TESTING (área 001 y 004).

## Error estable

| Campo | Regla |
|---|---|
| codigo | Texto estable, por ejemplo `PRF-VALOR-NO-ADMITIDO`. El frontend lo traduce. |
| parametros | Mapa de valores sin contenido de usuario. |
| operacion | Opcional. |

## Argumentos de otra instancia

Dueño: `internal/instance`. Entrada no confiable (VAL-006): hasta 64 argumentos de hasta 32 KiB cada uno. Resultado: lista de rutas aceptadas y recuento de descartados por motivo. En 001 la lista de tipos admitidos está vacía.

## Fila de paridad

Dueño: [especificación](spec.md), tabla PAR. Campos: ID, responsable, capacidad, comprobación, evidencia, estado y exclusión. Transiciones: Propuesta → Contrastada (con evidencia) o Excluida (con motivo y aprobación) → Verificada (en 017). Al cerrar 001 ninguna fila sigue en Propuesta (CA-001a).

## Estado de foco de la ventana

Dueño: frontend, `frontend/src/shared/focus`. Último control activo por ventana y región. Se restaura al volver a la ventana y al cerrar un diálogo o la paleta (RF-094). No se persiste.
