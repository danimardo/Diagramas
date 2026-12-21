# Revisión de equivalencias · 015 T002 (reserva humana, D-015-1)

Preparada el 21-12-2026 para el promotor. Nada de lo que usa estas tablas (T006, T007, T010, T018) está implementado ni lo estará hasta que las apruebes. T002 sigue sin marcar.

## Qué se aprueba

Los datos de [`data/equivalencias/`](../../data/equivalencias/README.md), con su contrato en [equivalencias.md](contracts/equivalencias.md):

| Archivo | Filas | Qué decide |
|---|---|---|
| `pares.csv` | 480 (20 pares de motores) | Qué tipo recibe cada tipo de origen y si es `equivalente`, `con-perdida` o `sin-correspondencia` |
| `transaccional.csv` | 23 | Qué DDL admite transacción por motor y versión |
| `tipos.csv` y `fuentes.csv` | 103 y 60 | Apoyo: atributos de cada tipo y fuente oficial con URL, versión y fecha |

Resultado: 371 `equivalente`, 75 `con-perdida` y 34 `sin-correspondencia`. De las 480 filas, 269 se apoyan solo en datos comprobados hoy en la documentación oficial y 211 contienen algún dato `sin verificar` (sobre todo MariaDB, cuya documentación no distingue versiones, y cifras que las páginas no daban).

## Lo que debes mirar (filas con pérdida o ambiguas)

1. **Fecha y hora con zona.** `timestamptz` (PostgreSQL), `TIMESTAMP` (MySQL, MariaDB) y `datetimeoffset` (SQL Server) no son lo mismo: los tres primeros no guardan el desplazamiento. De `datetimeoffset` a los otros hay pérdida. En sentido contrario hay que decidir qué desplazamiento poner. `TIMESTAMP` de MySQL solo llega a 2038 y el de MariaDB a 2038 (10.11 y 11.4) o 2106 (11.8 en adelante); la página dice que 11.4 es del límite antiguo solo en la edición comunitaria, y es lo que he supuesto.
   *Recomendación:* mantener las filas como están (pérdida o ambigua) y que la migración pida confirmar el desplazamiento.
2. **Fechas en SQLite.** No tiene tipo de fecha. Propongo `TEXT` ISO 8601, marcado ambiguo, porque la documentación admite también `REAL` e `INTEGER`. Origen SQLite: no se puede deducir el formato, así que es `con-perdida` hasta confirmar.
   *Recomendación:* aprobar `TEXT` como valor por defecto.
3. **`BOOLEAN` de MySQL y MariaDB.** Es `TINYINT(1)` y acepta cualquier entero. Hacia `boolean` o `bit` lo marco `con-perdida` (se perdería el entero original).
   *Recomendación:* aprobar. Evita convertir en silencio un 2 en verdadero.
4. **`TIME` de MySQL y MariaDB.** Admite negativos y más de 24 horas; el `time` de PostgreSQL y SQL Server no. Pérdida hacia ellos. *Los datos de MariaDB están sin verificar.*
5. **Decimales.** El tope de escala difiere: SQL Server 38, MariaDB 38, MySQL 30, PostgreSQL 1000. `numeric` sin precisión en PostgreSQL no tiene equivalente exacto fuera. Hacia SQLite siempre hay pérdida (guarda REAL de 8 bytes).
6. **JSON.** `json` (PostgreSQL) y `JSON` de MariaDB conservan el texto; `jsonb` y `JSON` de MySQL lo normalizan (espacios, orden y claves duplicadas). Pasar de texto a normalizado es `con-perdida`. SQL Server solo tiene `json` nativo desde la versión 2025: su comportamiento de conservación está sin verificar.
7. **Texto.** SQL Server mide `varchar` en bytes y `nvarchar` en pares de bytes (UTF-16). Se propone `nchar`/`nvarchar` como destino, marcado ambiguo. Las intercalaciones no se tratan.
   *Recomendación:* aceptar el destino Unicode y dejar la intercalación fuera de 015.
8. **`BIGINT UNSIGNED` (MySQL, MariaDB).** Ningún entero de los otros cubre su rango: se propone `numeric(20,0)` o `DECIMAL(20,0)` (ambiguo) y, en SQLite, `con-perdida`.
9. **Sin correspondencia.** `interval` de PostgreSQL; `BIT(M)`; los tipos específicos de cada motor (arrays, enumerados, `xml`, geométricos, `hierarchyid`…); `UUID` hacia MySQL y SQLite (hay que elegir entre texto y binario).
   *Los tipos específicos no se comprobaron uno a uno en esta fecha: la ausencia de correspondencia es una propuesta prudente, no un hecho comprobado.*
10. **`money`.** PostgreSQL depende de `lc_monetary` (escala variable); se propone `DECIMAL(19,4)` en MySQL y MariaDB, ambiguo.

## DDL transaccional (resumen)

| Motor | Resultado |
|---|---|
| PostgreSQL 15–19 | DDL transaccional, salvo `CREATE/DROP INDEX CONCURRENTLY`, `CREATE DATABASE`, `VACUUM` y algunos `REINDEX`. `ALTER TYPE … ADD VALUE`: sin verificar para estas versiones |
| SQL Server 2017–2025 | `CREATE/ALTER DATABASE` no admiten transacción. El resto del DDL: `sin verificar` (solo evidencia indirecta; falta la lista oficial de sentencias excluidas) |
| MySQL 8.4 y 9.7 | Sin transacción de DDL: cada sentencia cierra la transacción (atómica por sentencia con InnoDB) |
| MariaDB 10.11–13.2 | Igual que MySQL (COMMIT implícito); atómico por sentencia desde 10.6.1 |
| SQLite 3.54.1 | DDL transaccional inferido del procedimiento oficial de ALTER TABLE; no declarado de forma explícita. `VACUUM` no admite transacción; `PRAGMA foreign_keys` no actúa dentro de una transacción |

*Recomendación:* para MySQL y MariaDB, la estrategia transaccional recomendada será siempre «sin transacción global» con el motivo; para SQL Server, tratar el DDL como transaccional solo tras confirmar la lista oficial (por ejemplo ejecutando la comprobación en una base desechable en T011/T020).

## Qué falta para cerrar sin reservas

- Consultar las páginas de MariaDB de enteros, `FLOAT`, `DATE`, `TIME`, `CHAR`, `TEXT` y `BLOB` (hoy supuestas).
- Consultar la lista de sentencias de SQL Server que no pueden ejecutarse en una transacción.
- Consultar las funciones JSON de SQLite y el tipo `json` de SQL Server 2025.
- No hay pruebas contra servidores reales: la documentación no sustituye a las bases desechables de T011.

## Decisión que se pide

Aprobar, aprobar con cambios o rechazar cada punto de arriba (basta responder con los números). Aprobado esto, T002 se marca y se desbloquean T006, T007, T010 y T018. T001 se marca como cumplida al preparar los datos y las fuentes; las filas `sin verificar` quedan señaladas y no se han inventado.

## Autorización del promotor para implementar antes de la revisión (21-12-2026)

El promotor autorizó implementar ya sobre estas tablas, antes de su revisión. **T002 sigue abierta**: esto no aprueba ninguna fila. Alcance:

- Solo las filas `verificado` se aplican de forma automática.
- Las filas `sin verificar` BLOQUEAN la operación: pasa a revisión manual con aviso y motivo visibles.
- Las filas ambiguas o con pérdida exigen una decisión explícita de la persona; nunca se eligen solas.
- Las tablas se leen como datos embebidos, de modo que una corrección del promotor no exige cambiar código.
- Sin ninguna comprobación contra servidores reales de las tablas de tipos. La sintaxis del DDL generado sí se ha validado en bases desechables (T011).
