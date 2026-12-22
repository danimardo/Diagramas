# Revisión de equivalencias · 015 T002 (reserva humana, D-015-1)

Preparada el 21-12-2026 para el promotor. **Aprobada por el promotor el 21-12-2026** (ver «Decisión del promotor» al final). Los recuentos de abajo son los de la preparación; los vigentes tras la verificación contra la documentación oficial constan en «Verificación posterior».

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

## Decisión del promotor (21-12-2026)

El promotor respondió «Aprobar mis propuestas» a la pregunta sobre esta revisión: **los 10 puntos de arriba quedan aprobados tal como están propuestos**, con sus recomendaciones (puntos 1, 2, 3, 7 y 10 incluidas) y la estrategia transaccional recomendada para MySQL, MariaDB y SQL Server. T002 se marca. La regla no cambia: una fila con pérdida o ambigua exige una decisión explícita de la persona; una fila `sin verificar` bloquea la operación.

## Verificación posterior contra la documentación oficial (21-12-2026)

Se contrastó con las páginas oficiales lo que la sección «Qué falta para cerrar sin reservas» pedía. Solo se pasó a `verificado` lo que la página dice expresamente; cada página consta en `fuentes.csv` con URL, versión y fecha. Regenerado con `derivar_pares.py`.

| Recuento | Antes | Después |
|---|---|---|
| Fuentes | 60 | 75 |
| Tipos (filas / `sin verificar`) | 103 / 31 | 104 / 11 |
| Pares (filas) | 480 | 484 |
| Pares `equivalente` / `con-perdida` / `sin-correspondencia` | 371 / 75 / 34 | 371 / 75 / 38 |
| Pares con algún dato `sin verificar` | 211 | 79 |
| DDL transaccional (filas / `sin verificar`) | 23 / 6 | 23 / 5 |

Las 4 filas nuevas de pares y las 4 de `sin-correspondencia` salen de dividir la fila de SQLite «UUID, JSON y otros nombres declarados» en «JSON declarado» (verificada) y «UUID y otros nombres declarados» (sigue sin verificar). No cambia ninguna clase de las demás filas.

**Pasan a verificado**

- **MariaDB** (páginas de cada tipo; no indican versión, como ya ocurría con `MA-IMPLICIT`): `TINYINT`, `SMALLINT`, `MEDIUMINT`, `INT` y `BIGINT`, con y sin signo; `FLOAT` (4 bytes) y `DOUBLE` (8 bytes); `DATE`; `TIME` (−838:59:59.999999 a 838:59:59.999999, precisión 0 a 6); `CHAR` (M de 0 a 255); `TINYTEXT`, `TEXT`, `MEDIUMTEXT` y `LONGTEXT` (255, 65.535, 16.777.215 y 4.294.967.295 caracteres).
- **SQL Server**: rangos de `tinyint`, `smallint` e `int`; `real` (4 bytes); `varbinary(max)` (2^31−1 bytes). Aplican a los monikers 2017 a 17.x de la página.
- **PostgreSQL 15 a 19**: `ALTER TYPE … ADD VALUE`. Las páginas de 15, 16, 17, 18 y 19 dicen lo mismo: se admite en un bloque de transacción, pero el valor nuevo no puede usarse hasta confirmar.
- **SQLite**: el JSON es texto corriente; «no es posible añadir un tipo JSON» (JSONB, como BLOB, desde 3.45.0; funciones integradas desde 3.38.0).
- **SQL Server**: `CREATE DATABASE` y `ALTER DATABASE` ya constaban verificadas.

**Contradicciones con lo propuesto (para el promotor; no se han cambiado en silencio)**

1. **`json` de SQL Server 2025** sigue `sin verificar` y bloqueado. La página dice que lo guarda en binario, que al convertirlo a texto devuelve el JSON «sin espacios no significativos», que con claves duplicadas conserva la primera y que solo admite objeto o matriz (no escalares); para conservar el texto recomienda un tipo de cadena. La propuesta lo tenía como «conserva el texto» (`json-texto`). Parece más cercano a `json-normal`. **Decisión pendiente.**
2. **`DATE` de MariaDB**: se había supuesto igual que el de MySQL (desde 1000); la página dice 0001-01-01 a 9999-12-31. Se corrigió el dato de partida (era una hipótesis `sin verificar`, no una fila aprobada). **Corrección conservadora (a petición del coordinador, 21-12-2026):** `MariaDB DATE → MySQL DATE` y `SQL Server date → MySQL DATE` dejan de ser «equivalente» sin condición: ahora son dos filas, «fechas dentro de 1000–9999» (equivalente) y «fechas fuera de 1000–9999» (con pérdida), de modo que la decide la persona, igual que `DATETIME(p)` y `PostgreSQL date → MariaDB`. Se cambió la regla del generador (`fechas()` en `derivar_pares.py`: rango del destino que no cubre el del origen), no el CSV a mano. La prueba `TestRangoMenorDelDestinoNuncaEsEquivalenteSinCondicionNiPerdida` falla si algún par con `lo`/`hi` de destino menor no tiene fila con pérdida; la misma omisión no afectaba a ningún otro par (enteros, fechas y horas con `lo`/`hi`); decimales y longitudes ya tenían filas condicionadas. El promotor lo verá aquí.

**Siguen `sin verificar` (la página no lo dice o no se pudo localizar)**

- **SQL Server, DDL transaccional** salvo `CREATE/ALTER DATABASE` y `RESUMABLE`: la página «Transactions (Transact-SQL)» y la de sentencias no contienen una lista de sentencias excluidas de una transacción; la única lista localizada es de SQL Server 2005 a 2008 R2, que no cubre las versiones 2017 a 2025. Se mantiene el aviso y la recomendación de comprobarlo en una base desechable.
  - **Actualización (21-12-2026):** en SQL Server 2022 (16.0.4335.5, RTM, Developer) se comprobó con el arnés `tests/bases` que las 16 operaciones DDL de tabla, columna, índice y restricciones que genera la aplicación admiten `BEGIN TRANSACTION … ROLLBACK` con el catálogo intacto. Es evidencia propia y de una sola versión: hay una fila nueva `SQL Server,2022` (`EV-MSSQL-2022`); vistas, procedimientos y desencadenantes y las versiones 2017 a 2025 siguen `sin verificar`.
- **MariaDB**: `BINARY(M)` y `VARBINARY(M)` (la página no da el rango de M), `TINYBLOB`, `MEDIUMBLOB`, `LONGBLOB`, `ENUM`, `SET`, `SEQUENCE` y geométricos. `BLOB` consta en 65.535 bytes.
- **SQLite**: «UUID y otros nombres declarados».
- **PostgreSQL**: `bytea` (la página no da el máximo), los tipos específicos y las dos filas de DDL que citan la wiki.
- **SQL Server**: los tipos específicos y `json` (arriba). **MySQL**: `TEXT`/`BLOB`/`BINARY` y los tipos específicos.
- PostgreSQL: DDL de catálogo basado solo en la wiki.
- Sigue sin haber comprobación contra servidores reales de las tablas de tipos.
