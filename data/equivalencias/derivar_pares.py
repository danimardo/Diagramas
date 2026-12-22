#!/usr/bin/env python3
"""Deriva fuentes.csv, tipos.csv y pares.csv (015 T001).

Ayuda de edición de los datos. No forma parte del producto ni de la
compilación. Uso, desde esta carpeta:  python derivar_pares.py
Los CSV generados son lo que revisa el promotor (T002); este archivo documenta
cómo se obtuvo cada fila de pares a partir de los atributos de cada tipo.
"""
import csv
import io
import os
import sys

AQUI = os.path.dirname(os.path.abspath(__file__))
FECHA = "2026-12-21"
MOTORES = ["sqlserver", "postgresql", "mysql", "mariadb", "sqlite"]
NOMBRE = {"sqlserver": "SQL Server", "postgresql": "PostgreSQL", "mysql": "MySQL", "mariadb": "MariaDB", "sqlite": "SQLite"}

MS = "https://learn.microsoft.com/en-us/sql/t-sql/"
PG = "https://www.postgresql.org/docs/18/"
MY = "https://dev.mysql.com/doc/refman/8.4/en/"
MA = "https://mariadb.com/kb/en/"
SL = "https://www.sqlite.org/"
V_MS = "SQL Server 2017 a 2025 (monikers de la página)"
V_SL = "SQLite, documentación vigente el 21-12-2026"

FUENTES = [
    ("PG-NUM", PG + "datatype-numeric.html", "PostgreSQL 18 (límites de numeric comprobados también en 19)"),
    ("PG-DT", PG + "datatype-datetime.html", "PostgreSQL 18"),
    ("PG-CHAR", PG + "datatype-character.html", "PostgreSQL 18"),
    ("PG-BIN", PG + "datatype-binary.html", "PostgreSQL 18"),
    ("PG-BOOL", PG + "datatype-boolean.html", "PostgreSQL 18"),
    ("PG-UUID", PG + "datatype-uuid.html", "PostgreSQL 18"),
    ("PG-JSON", PG + "datatype-json.html", "PostgreSQL 18"),
    ("PG-MONEY", PG + "datatype-money.html", "PostgreSQL 18"),
    ("PG-CREATEINDEX", PG + "sql-createindex.html", "PostgreSQL 18"),
    ("PG-DROPINDEX", PG + "sql-dropindex.html", "PostgreSQL 18"),
    ("PG-REINDEX", PG + "sql-reindex.html", "PostgreSQL 18"),
    ("PG-CREATEDB", PG + "sql-createdatabase.html", "PostgreSQL 18"),
    ("PG-VACUUM", PG + "sql-vacuum.html", "PostgreSQL 18"),
    ("PG-ALTERTYPE", PG + "sql-altertype.html", "PostgreSQL 18; la misma frase de Notas figura en las páginas de 15, 16, 17 y 19 (consultadas por separado)"),
    ("PG-WIKI-DDL", "https://wiki.postgresql.org/wiki/Transactional_DDL_in_PostgreSQL:_A_Competitive_Analysis", "Wiki oficial de PostgreSQL, no el manual (ejemplo con la 8.3)"),
    ("MS-TIPOS", MS + "data-types/data-types-transact-sql", V_MS),
    ("MS-INT", MS + "data-types/int-bigint-smallint-and-tinyint-transact-sql", V_MS),
    ("MS-DEC", MS + "data-types/decimal-and-numeric-transact-sql", V_MS),
    ("MS-FLOAT", MS + "data-types/float-and-real-transact-sql", V_MS),
    ("MS-CHAR", MS + "data-types/char-and-varchar-transact-sql", V_MS),
    ("MS-NCHAR", MS + "data-types/nchar-and-nvarchar-transact-sql", V_MS),
    ("MS-BIN", MS + "data-types/binary-and-varbinary-transact-sql", V_MS),
    ("MS-BIT", MS + "data-types/bit-transact-sql", V_MS),
    ("MS-DATE", MS + "data-types/date-transact-sql", V_MS),
    ("MS-TIME", MS + "data-types/time-transact-sql", V_MS),
    ("MS-DT2", MS + "data-types/datetime2-transact-sql", V_MS),
    ("MS-DTO", MS + "data-types/datetimeoffset-transact-sql", V_MS),
    ("MS-DT", MS + "data-types/datetime-transact-sql", V_MS),
    ("MS-GUID", MS + "data-types/uniqueidentifier-transact-sql", V_MS),
    ("MS-MONEY", MS + "data-types/money-and-smallmoney-transact-sql", V_MS),
    ("MS-JSON", MS + "data-types/json-data-type", "La página sitúa el tipo json en SQL Server 2025 (17.x) y dice que lo guarda en binario"),
    ("MS-CREATEDB", MS + "statements/create-database-transact-sql", V_MS),
    ("MS-ALTERDB", MS + "statements/alter-database-transact-sql", V_MS),
    ("MS-ALTERTABLE", MS + "statements/alter-table-transact-sql", V_MS + "; ejemplo oficial de ALTER TABLE dentro de una transacción"),
    ("MS-CREATEINDEX", MS + "statements/create-index-transact-sql", V_MS),
    ("MY-INT", MY + "integer-types.html", "MySQL 8.4"),
    ("MY-NUMSYN", MY + "numeric-type-syntax.html", "MySQL 8.4"),
    ("MY-DT", MY + "datetime.html", "MySQL 8.4"),
    ("MY-DTSYN", MY + "date-and-time-type-syntax.html", "MySQL 8.4"),
    ("MY-CHAR", MY + "char.html", "MySQL 8.4"),
    ("MY-BLOB", MY + "blob.html", "MySQL 8.4 (la página no da las longitudes máximas)"),
    ("MY-JSON", MY + "json.html", "MySQL 8.4"),
    ("MY-IMPLICIT", MY + "implicit-commit.html", "MySQL 8.4"),
    ("MY97-IMPLICIT", "https://dev.mysql.com/doc/refman/9.7/en/implicit-commit.html", "MySQL 9.7"),
    ("MY-ATOMIC", MY + "atomic-ddl.html", "MySQL 8.4 (solo InnoDB)"),
    ("MA-IMPLICIT", MA + "sql-statements-that-cause-an-implicit-commit/", "Base de conocimiento de MariaDB; la página no indica versión"),
    ("MA-ATOMIC", MA + "atomic-ddl/", "MariaDB 10.6.1 y posteriores, según la página"),
    ("MA-DEC", MA + "decimal/", "MariaDB (escala 38 desde 10.2.1)"),
    ("MA-UUID", MA + "uuid-data-type/", "MariaDB 10.7 y posteriores"),
    ("MA-JSON", MA + "json-data-type/", "MariaDB"),
    ("MA-TS", MA + "timestamp/", "MariaDB (límite 2106 desde 11.5 comunidad; 11.4 solo Enterprise)"),
    ("MA-DATETIME", MA + "datetime/", "MariaDB"),
    ("MA-BOOL", MA + "boolean/", "MariaDB"),
    ("MA-VARCHAR", MA + "varchar/", "MariaDB"),
    ("MA-TIPOS", MA + "data-types/", "MariaDB (lista de categorías, sin versiones)"),
    ("MA-TINYINT", MA + "tinyint/", "MariaDB (la página no indica versión)"),
    ("MA-SMALLINT", MA + "smallint/", "MariaDB (la página no indica versión)"),
    ("MA-MEDIUMINT", MA + "mediumint/", "MariaDB (la página no indica versión)"),
    ("MA-INT", MA + "int/", "MariaDB (la página no indica versión)"),
    ("MA-BIGINT", MA + "bigint/", "MariaDB (la página no indica versión)"),
    ("MA-FLOAT", MA + "float/", "MariaDB (la página no indica versión)"),
    ("MA-DOUBLE", MA + "double/", "MariaDB (la página no indica versión)"),
    ("MA-DATE", MA + "date/", "MariaDB (la página no indica versión)"),
    ("MA-TIME", MA + "time/", "MariaDB (la página no indica versión; solo menciona el formato temporal de MySQL 5.6)"),
    ("MA-CHAR", MA + "char/", "MariaDB (la página no indica versión)"),
    ("MA-TINYTEXT", MA + "tinytext/", "MariaDB (la página no indica versión)"),
    ("MA-TEXT", MA + "text/", "MariaDB (la página no indica versión para la longitud máxima)"),
    ("MA-MEDIUMTEXT", MA + "mediumtext/", "MariaDB (la página no indica versión)"),
    ("MA-LONGTEXT", MA + "longtext/", "MariaDB (la página no indica versión)"),
    ("SL-DT3", SL + "datatype3.html", V_SL),
    ("SL-ALTER", SL + "lang_altertable.html", V_SL),
    ("SL-TX", SL + "lang_transaction.html", V_SL),
    ("SL-VACUUM", SL + "lang_vacuum.html", V_SL),
    ("SL-PRAGMA", SL + "pragma.html", V_SL),
    ("SL-JSON", SL + "json1.html", "SQLite 3.38.0 en adelante (funciones JSON integradas); JSONB desde 3.45.0"),
    ("EV-MSSQL-2022", "tests/bases/transaccion_sqlserver_test.go", "Evidencia propia: SQL Server 16.0.4335.5 (2022, RTM, Developer) en la base desechable del arnés, 21-12-2026; no es documentación del fabricante"),
]

V, S = "verificado", "sin verificar"
T = []


def t(motor, tipo, fam, at, fuentes, estado, nota="", versiones="todas las admitidas"):
    T.append(dict(motor=motor, tipo=tipo, fam=fam, at=at, fuentes=fuentes, estado=estado, nota=nota, versiones=versiones))


def ent(m, nombre, lo, hi, f, e, nota=""):
    t(m, nombre, "entero", dict(lo=lo, hi=hi), f, e, nota)


P = lambda n: 2**n

# PostgreSQL 15 a 19
ent("postgresql", "smallint", -P(15), P(15) - 1, "PG-NUM", V)
ent("postgresql", "integer", -P(31), P(31) - 1, "PG-NUM", V)
ent("postgresql", "bigint", -P(63), P(63) - 1, "PG-NUM", V)
t("postgresql", "numeric(p,s)", "decimal", dict(p=1000, s=1000), "PG-NUM", V, "Precisión declarable hasta 1000; escala de -1000 a 1000.")
t("postgresql", "numeric (sin precisión)", "decimal-libre", dict(), "PG-NUM", V, "Sin tope declarado: hasta 131072 dígitos enteros y 16383 decimales.")
t("postgresql", "real", "float", dict(bits=32), "PG-NUM", V, "Admite NaN e infinitos.")
t("postgresql", "double precision", "float", dict(bits=64), "PG-NUM", V, "Admite NaN e infinitos.")
t("postgresql", "boolean", "bool", dict(), "PG-BOOL", V, "1 byte; verdadero, falso o NULL.")
t("postgresql", "date", "fecha", dict(lo="-4713", hi="5874897"), "PG-DT", V, "Años 4713 a. C. a 5874897 d. C.")
t("postgresql", "time(p)", "hora", dict(p=6, dur=False), "PG-DT", V, "Resolución de 1 µs; admite 24:00:00.")
t("postgresql", "timestamp(p)", "fechahora", dict(p=6, lo="-4713", hi="294276"), "PG-DT", V, "Sin zona. Años 4713 a. C. a 294276 d. C.")
t("postgresql", "timestamptz(p)", "instante", dict(p=6, offset=False), "PG-DT", V, "Se guarda en UTC y no conserva la zona indicada.")
t("postgresql", "interval", "intervalo", dict(), "PG-DT", V, "Sin equivalente en los otros motores consultados.")
t("postgresql", "char(n)", "texto-fijo", dict(n=10485760, unit="caracteres"), "PG-CHAR", V, "Relleno con espacios; los finales no son significativos.")
t("postgresql", "varchar(n)", "texto-var", dict(n=10485760, unit="caracteres"), "PG-CHAR", V)
t("postgresql", "varchar / text", "texto-libre", dict(max="1 GB"), "PG-CHAR", V, "Sin límite declarado; unos 1 GB almacenables. No admite el carácter NUL.")
t("postgresql", "bytea", "binario-libre", dict(max="1 GB"), "PG-BIN", S, "La página no da el máximo; 1 GB por conocimiento general.")
t("postgresql", "uuid", "uuid", dict(), "PG-UUID", V, "128 bits.")
t("postgresql", "json", "json-texto", dict(), "PG-JSON", V, "Copia exacta del texto: conserva espacios, orden y claves duplicadas.")
t("postgresql", "jsonb", "json-normal", dict(), "PG-JSON", V, "Binario descompuesto: no conserva espacios ni orden; conserva solo la última clave duplicada.")
t("postgresql", "money", "dinero", dict(), "PG-MONEY", V, "8 bytes; la precisión fraccionaria depende de lc_monetary de la base.")
t("postgresql", "arrays, enumerados, rangos, xml, geométricos y de red", "especifico", dict(), "", S, "No comprobados contra la documentación en esta fecha; se asume sin correspondencia.")

# SQL Server 2017 a 2025
ent("sqlserver", "tinyint", 0, 255, "MS-INT", V, "Sin signo, 0 a 255.")
ent("sqlserver", "smallint", -P(15), P(15) - 1, "MS-INT", V)
ent("sqlserver", "int", -P(31), P(31) - 1, "MS-INT", V)
ent("sqlserver", "bigint", -P(63), P(63) - 1, "MS-INT", V)
t("sqlserver", "decimal(p,s) / numeric(p,s)", "decimal", dict(p=38, s=38), "MS-DEC", V, "Precisión máxima 38 (rango ±10^38 − 1).")
t("sqlserver", "real", "float", dict(bits=32), "MS-FLOAT", V, "4 bytes; sinónimo ISO float(24).")
t("sqlserver", "float(n)", "float", dict(bits=64), "MS-FLOAT", V, "float(53) es de doble precisión; NaN e infinitos sin verificar.")
t("sqlserver", "bit", "bool", dict(), "MS-BIT", V, "1, 0 o NULL.")
t("sqlserver", "date", "fecha", dict(lo="0001", hi="9999"), "MS-DATE", V)
t("sqlserver", "time(p)", "hora", dict(p=7, dur=False), "MS-TIME", V, "00:00:00.0000000 a 23:59:59.9999999.")
t("sqlserver", "datetime2(p)", "fechahora", dict(p=7, lo="0001", hi="9999"), "MS-DT2", V, "Precisión 0 a 7 dígitos (100 ns).")
t("sqlserver", "datetime", "fechahora-obsoleto", dict(p=3, lo="1753", hi="9999"), "MS-DT", V, "Microsoft recomienda no usarlo en trabajo nuevo; redondea a .000, .003 o .007 s.")
t("sqlserver", "datetimeoffset(p)", "instante", dict(p=7, offset=True), "MS-DTO", V, "Conserva el desplazamiento de -14:00 a +14:00; se procesa como UTC.")
t("sqlserver", "char(n)", "texto-fijo", dict(n=8000, unit="bytes"), "MS-CHAR", V, "n es tamaño en bytes (1 a 8.000).")
t("sqlserver", "varchar(n | max)", "texto-var", dict(n=8000, unit="bytes", max="2 GB"), "MS-CHAR", V)
t("sqlserver", "nchar(n)", "texto-fijo", dict(n=4000, unit="pares de bytes"), "MS-NCHAR", V, "Con UTF-16 puede almacenar menos de n caracteres.")
t("sqlserver", "nvarchar(n | max)", "texto-var", dict(n=4000, unit="pares de bytes", max="2 GB"), "MS-NCHAR", V, "max: 2^31-1 caracteres según la página.")
t("sqlserver", "binary(n)", "binario-fijo", dict(n=8000), "MS-BIN", V)
t("sqlserver", "varbinary(n | max)", "binario-var", dict(n=8000, max="2 GB"), "MS-BIN", V, "n de 1 a 8.000; max guarda hasta 2^31-1 bytes.")
t("sqlserver", "uniqueidentifier", "uuid", dict(), "MS-GUID", V, "GUID de 16 bytes.")
t("sqlserver", "json", "json-texto", dict(), "MS-JSON", S, "Nativo solo desde SQL Server 2025 (17.x); antes, nvarchar(max) con ISJSON. CONTRADICE la propuesta (json-texto): la página dice que lo guarda en binario, que al convertir a texto devuelve el JSON sin espacios no significativos, que con claves duplicadas conserva la primera y que solo admite objeto o matriz (no escalares); para conservar el texto recomienda un tipo de cadena. Se deja sin verificar y bloqueado hasta que el promotor decida (probablemente json-normal).", versiones="solo 2025")
t("sqlserver", "money / smallmoney", "dinero", dict(), "MS-MONEY", V, "money: ±922.337.203.685.477,5808 (4 decimales).")
t("sqlserver", "xml, geography, geometry, hierarchyid, rowversion, sql_variant", "especifico", dict(), "MS-TIPOS", S, "La página los lista como tipos propios; la ausencia de correspondencia en otros motores no está comprobada.")

# MySQL 8.4 y 9.7 (comprobado en 8.4)
for n, lo, hi in [("TINYINT", -128, 127), ("SMALLINT", -P(15), P(15) - 1), ("MEDIUMINT", -8388608, 8388607), ("INT", -P(31), P(31) - 1), ("BIGINT", -P(63), P(63) - 1)]:
    ent("mysql", n, lo, hi, "MY-INT", V)
for n, hi in [("TINYINT UNSIGNED", 255), ("SMALLINT UNSIGNED", 65535), ("MEDIUMINT UNSIGNED", 16777215), ("INT UNSIGNED", 4294967295), ("BIGINT UNSIGNED", P(64) - 1)]:
    ent("mysql", n, 0, hi, "MY-INT", V, "Sin signo.")
t("mysql", "DECIMAL(M,D)", "decimal", dict(p=65, s=30), "MY-NUMSYN", V)
t("mysql", "FLOAT", "float", dict(bits=32), "MY-NUMSYN", V)
t("mysql", "DOUBLE", "float", dict(bits=64), "MY-NUMSYN", V)
t("mysql", "BOOLEAN / BOOL", "bool-entero", dict(), "MY-NUMSYN", V, "Sinónimo de TINYINT(1): acepta cualquier entero; cero es falso y no cero, verdadero.")
t("mysql", "BIT(M)", "bits", dict(m=64), "MY-NUMSYN", V, "M de 1 a 64.")
t("mysql", "DATE", "fecha", dict(lo="1000", hi="9999"), "MY-DTSYN", V, "Rango admitido de 1000-01-01 a 9999-12-31.")
t("mysql", "TIME(fsp)", "hora", dict(p=6, dur=True), "MY-DTSYN", V, "-838:59:59 a 838:59:59: admite negativos y más de 24 h (duración).")
t("mysql", "DATETIME(fsp)", "fechahora", dict(p=6, lo="1000", hi="9999"), "MY-DT", V, "Sin conversión de zona.")
t("mysql", "TIMESTAMP(fsp)", "instante", dict(p=6, offset=False), "MY-DT", V, "Se convierte de la zona de la sesión a UTC al guardar; rango 1970-01-01 a 2038-01-19.")
t("mysql", "YEAR, ENUM, SET, geométricos", "especifico", dict(), "MY-DTSYN", S, "YEAR (1901 a 2155 o 0000) comprobado; el resto no.")
t("mysql", "CHAR(M)", "texto-fijo", dict(n=255, unit="caracteres"), "MY-CHAR", V, "Relleno al guardar; recorta los espacios finales al leer.")
t("mysql", "VARCHAR(M)", "texto-var", dict(n=65535, unit="caracteres"), "MY-CHAR", V, "Tope práctico menor: 65.535 bytes de fila compartidos y juego de caracteres.")
t("mysql", "TINYTEXT / TEXT / MEDIUMTEXT / LONGTEXT", "texto-libre", dict(max="255 B / 64 KB / 16 MB / 4 GB"), "MY-BLOB", S, "La página no lista las longitudes; cifras por conocimiento general.")
t("mysql", "BINARY(M) / VARBINARY(M)", "binario-var", dict(n=65535), "MY-BLOB", S, "255 y 65.535 por conocimiento general.")
t("mysql", "TINYBLOB / BLOB / MEDIUMBLOB / LONGBLOB", "binario-libre", dict(max="4 GB"), "MY-BLOB", S, "Longitudes por conocimiento general.")
t("mysql", "JSON", "json-normal", dict(), "MY-JSON", V, "Normaliza: descarta espacios sobrantes, ordena claves y conserva la última duplicada.")

# MariaDB 10.11, 11.4, 11.8, 12.3, 13.1 y 13.2
for n, lo, hi in [("TINYINT", -128, 127), ("SMALLINT", -P(15), P(15) - 1), ("MEDIUMINT", -8388608, 8388607), ("INT", -P(31), P(31) - 1), ("BIGINT", -P(63), P(63) - 1)]:
    ent("mariadb", n, lo, hi, "MA-" + n, V)
for n, hi in [("TINYINT UNSIGNED", 255), ("SMALLINT UNSIGNED", 65535), ("MEDIUMINT UNSIGNED", 16777215), ("INT UNSIGNED", 4294967295), ("BIGINT UNSIGNED", P(64) - 1)]:
    ent("mariadb", n, 0, hi, "MA-" + n.split()[0], V, "Sin signo.")
t("mariadb", "DECIMAL(M,D)", "decimal", dict(p=65, s=38), "MA-DEC", V, "Escala máxima 38 desde 10.2.1.")
t("mariadb", "FLOAT / DOUBLE", "float", dict(bits=64), "MA-FLOAT;MA-DOUBLE", V, "FLOAT usa 4 bytes y DOUBLE 8 bytes.")
t("mariadb", "BOOLEAN", "bool-entero", dict(), "MA-BOOL", V, "Sinónimo de TINYINT(1); cero es falso y no cero, verdadero.")
t("mariadb", "DATE", "fecha", dict(lo="0001", hi="9999"), "MA-DATE", V, "Rango admitido de 0001-01-01 a 9999-12-31 (corrige la hipótesis anterior, que lo suponía igual al de MySQL: 1000).")
t("mariadb", "TIME(p)", "hora", dict(p=6, dur=True), "MA-TIME", V, "-838:59:59.999999 a 838:59:59.999999: admite negativos y más de 24 h; precisión de 0 a 6.")
t("mariadb", "DATETIME(p)", "fechahora", dict(p=6, lo="0001", hi="9999"), "MA-DATETIME", V, "0001-01-01 a 9999-12-31, precisión 0 a 6; sin zona.")
t("mariadb", "TIMESTAMP(p)", "instante", dict(p=6, offset=False), "MA-TS", V, "Convierte desde la zona de la sesión a UTC. Límite 2038 en 10.11 y 11.4; 2106 desde 11.5 (11.8, 12.3 y 13.x). La página dice 11.4 solo para Enterprise.")
t("mariadb", "CHAR(M)", "texto-fijo", dict(n=255, unit="caracteres"), "MA-CHAR", V, "M de 0 a 255; relleno con espacios al guardar y, salvo PAD_CHAR_TO_FULL_LENGTH, se quitan al leer.")
t("mariadb", "VARCHAR(M)", "texto-var", dict(n=65532, unit="caracteres"), "MA-VARCHAR", V, "M de 0 a 65.532; el tope práctico depende de la fila y del juego de caracteres.")
t("mariadb", "TINYTEXT / TEXT / MEDIUMTEXT / LONGTEXT", "texto-libre", dict(max="255 B / 64 KB / 16 MB / 4 GB"), "MA-TINYTEXT;MA-TEXT;MA-MEDIUMTEXT;MA-LONGTEXT", V, "255, 65.535, 16.777.215 y 4.294.967.295 caracteres; con caracteres multibyte el máximo efectivo es menor.")
t("mariadb", "BINARY / VARBINARY / BLOB", "binario-var", dict(n=65535), "MA-TIPOS", S, "BLOB: 65.535 bytes comprobado. BINARY(M) y VARBINARY(M): la página no da el rango de M; TINYBLOB, MEDIUMBLOB y LONGBLOB no se consultaron.")
t("mariadb", "UUID", "uuid", dict(), "MA-UUID", V, "Desde 10.7; almacenamiento reordenado internamente.")
t("mariadb", "JSON", "json-texto", dict(), "MA-JSON", V, "Alias de LONGTEXT COLLATE utf8mb4_bin con restricción JSON_VALID; conserva el texto.")
t("mariadb", "ENUM, SET, SEQUENCE, geométricos", "especifico", dict(), "", S, "No comprobados en esta fecha.")

# SQLite 3.54.1
t("sqlite", "INTEGER", "entero", dict(lo=-P(63), hi=P(63) - 1), "SL-DT3", V, "Hasta 8 bytes con signo («1, 2, 3, 4, 6 u 8 bytes»). No impone rango por columna.")
t("sqlite", "REAL", "float", dict(bits=64), "SL-DT3", V, "Coma flotante IEEE de 8 bytes.")
t("sqlite", "NUMERIC (afinidad)", "decimal-sqlite", dict(), "SL-DT3", V, "No hay decimal exacto: DECIMAL(10,5) tiene afinidad NUMERIC.")
t("sqlite", "TEXT", "texto-libre", dict(max="sin tope propio"), "SL-DT3", V, "Sin restricción de longitud salvo el tope global SQLITE_MAX_LENGTH; la longitud declarada no se aplica.")
t("sqlite", "BLOB", "binario-libre", dict(max="sin tope propio"), "SL-DT3", V)
t("sqlite", "BOOLEAN declarado", "bool-entero", dict(), "SL-DT3", V, "No hay clase booleana: se guardan los enteros 0 y 1.")
t("sqlite", "DATE/DATETIME/TIMESTAMP declarados", "fecha-sqlite", dict(), "SL-DT3", V, "Sin clase de fecha: TEXT ISO 8601, REAL (día juliano) o INTEGER (hora Unix) a elección de la aplicación.")
t("sqlite", "JSON declarado", "especifico-sqlite", dict(), "SL-JSON", V, "SQLite guarda el JSON como texto corriente: «no es posible añadir un tipo JSON»; JSONB (BLOB) existe desde 3.45.0. El nombre declarado no garantiza el contenido.")
t("sqlite", "UUID y otros nombres declarados", "especifico-sqlite", dict(), "SL-DT3", S, "El nombre declarado no garantiza el contenido (tipado dinámico). La ausencia de un tipo UUID u otros no se comprobó en la página.")

PAR = []


def de(m, f):
    return [x for x in T if x["motor"] == m and x["fam"] == f]


def buscar(m, ini):
    for x in T:
        if x["motor"] == m and x["tipo"].startswith(ini):
            return x
    raise KeyError((m, ini))


def estado(ts, td):
    return V if ts["estado"] == V and (td is None or td["estado"] == V) else S


def fila(s, d, ts, td, clase, cond="", motivo="", amb="no", texto=None):
    fu = [f for f in (ts["fuentes"], td["fuentes"] if td else "") if f]
    PAR.append(dict(origen=s, destino=d, tipo_origen=ts["tipo"], tipo_destino=texto or (td["tipo"] if td else "—"),
                    condicion=cond, clase=clase, ambigua=amb, motivo=motivo, estado=estado(ts, td), fuentes=";".join(dict.fromkeys(fu))))


def enteros(s, d):
    for ts in de(s, "entero"):
        lo, hi = ts["at"]["lo"], ts["at"]["hi"]
        cand = sorted([x for x in de(d, "entero") if x["at"]["lo"] <= lo and x["at"]["hi"] >= hi], key=lambda x: x["at"]["hi"] - x["at"]["lo"])
        amb = "sí" if s == "sqlite" else "no"
        din = "Tipado dinámico en el origen: la declaración no garantiza que todos los valores sean enteros." if s == "sqlite" else ""
        if cand:
            x = cand[0]
            base = "Mismo rango." if (x["at"]["lo"], x["at"]["hi"]) == (lo, hi) else "Destino de rango mayor: se amplía sin perder valores."
            if d == "sqlite":
                base += " SQLite no impone el rango por columna."
            fila(s, d, ts, x, "equivalente", "", (base + " " + din).strip(), amb)
        else:
            if d == "sqlite":
                fila(s, d, ts, buscar("sqlite", "NUMERIC"), "con-perdida", "valores > 2^63−1", "INTEGER de SQLite es de 64 bits con signo; un valor mayor se guarda como REAL y pierde precisión.", "sí")
                continue
            dec = de(d, "decimal")[0]
            fila(s, d, ts, dec, "equivalente", "", "Ningún entero del destino cubre 0 a 2^64−1: se usa un decimal de 20 dígitos y escala 0. Cambia la familia del tipo y la aritmética.", "sí")


def decimales(s, d):
    for ts in de(s, "decimal") + de(s, "decimal-libre") + de(s, "decimal-sqlite"):
        dec = de(d, "decimal")
        if d == "sqlite":
            fila(s, d, ts, buscar("sqlite", "NUMERIC"), "con-perdida", "", "SQLite no guarda decimales exactos: un valor no entero se guarda como REAL de 8 bytes y pierde precisión.", "no")
        elif ts["fam"] == "decimal-sqlite":
            fila(s, d, ts, dec[0], "con-perdida", "", "Los valores no tienen precisión ni escala declaradas; hay que elegirlas y pueden ser enteros o REAL.", "sí")
        elif ts["fam"] == "decimal-libre":
            x = dec[0]
            fila(s, d, ts, x, "con-perdida", "", "El origen no tiene tope declarado de dígitos; el destino exige precisión y escala (máximo %s,%s)." % (x["at"]["p"], x["at"]["s"]), "sí")
        else:
            x = dec[0]
            if ts["at"]["p"] <= x["at"]["p"] and ts["at"]["s"] <= x["at"]["s"]:
                fila(s, d, ts, x, "equivalente", "", "Los topes del origen caben en el destino.")
            else:
                fila(s, d, ts, x, "equivalente", "p ≤ %d y s ≤ %d" % (x["at"]["p"], x["at"]["s"]), "Equivalente si la precisión y la escala declaradas caben en el destino.")
                fila(s, d, ts, x, "con-perdida", "p > %d o s > %d" % (x["at"]["p"], x["at"]["s"]), "La declaración supera la precisión o escala admitida por el destino.")


def flotantes(s, d):
    for ts in de(s, "float"):
        dest = de(d, "float")
        c = [x for x in dest if x["at"]["bits"] == ts["at"]["bits"]] or [x for x in dest if x["at"]["bits"] == 64]
        x = c[0]
        extra = ""
        amb = "no"
        if s == "postgresql":
            extra = " NaN e infinitos del origen: el destino puede no admitirlos (sin verificar)."
            amb = "sí"
        fila(s, d, ts, x, "equivalente", "", ("Mismo tamaño." if x["at"]["bits"] == ts["at"]["bits"] else "Destino de mayor tamaño.") + extra, amb)


def booleanos(s, d):
    for ts in de(s, "bool") + de(s, "bool-entero"):
        x = (de(d, "bool") + de(d, "bool-entero"))[0]
        if ts["fam"] == "bool":
            fila(s, d, ts, x, "equivalente", "", "Valores 0 y 1." if x["fam"] == "bool-entero" else "Verdadero, falso y NULL.")
        elif x["fam"] == "bool-entero":
            fila(s, d, ts, x, "equivalente", "", "Misma semántica de entero.")
        else:
            fila(s, d, ts, x, "con-perdida", "", "El origen acepta cualquier entero (cero falso, no cero verdadero); el destino solo distingue dos valores y se perdería el entero original.", "sí")
    for ts in de(s, "bits"):
        dest = de(d, "bits")
        if dest:
            fila(s, d, ts, dest[0], "equivalente", "", "Mismo tipo.")
        else:
            fila(s, d, ts, None, "sin-correspondencia", "", "Cadena de bits sin tipo equivalente comprobado en el destino (BIT(1) podría ser un booleano).", "sí")


def fechas(s, d):
    for ts in de(s, "fecha"):
        dest = de(d, "fecha")
        if not dest:
            fila(s, d, ts, None, "equivalente", "", "SQLite no tiene tipo de fecha: la aplicación elige TEXT, REAL o INTEGER (datatype3 §2.2).", "sí", "TEXT (ISO 8601)")
            continue
        x = dest[0]
        # Regla conservadora: si el rango del destino no cubre el del origen,
        # lo que quede fuera lo decide la persona (nunca «equivalente» a secas).
        estrecho = int(x["at"]["lo"]) > int(ts["at"]["lo"]) or int(x["at"]["hi"]) < int(ts["at"]["hi"])
        if estrecho:
            fila(s, d, ts, x, "equivalente", "fechas dentro de %s–%s" % (x["at"]["lo"], x["at"]["hi"]), "Rango del destino menor.")
            fila(s, d, ts, x, "con-perdida", "fechas fuera de %s–%s" % (x["at"]["lo"], x["at"]["hi"]), "Fechas fuera del rango del destino no son representables.")
        else:
            nota = "Rango del destino igual o mayor." if x["at"]["lo"] <= ts["at"]["lo"] else "Rango del destino menor."
            if x["motor"] == "mysql":
                nota += " El rango «admitido» de MySQL no garantiza valores anteriores."
            fila(s, d, ts, x, "equivalente", "", nota)
    for ts in de(s, "fecha-sqlite"):
        for x in de(d, "fecha") + de(d, "fechahora"):
            fila(s, d, ts, x, "con-perdida", "", "El contenido declarado como fecha puede ser TEXT, REAL o INTEGER: hay que confirmar el formato antes de convertir.", "sí")


def horas(s, d):
    for ts in de(s, "hora"):
        dest = de(d, "hora")
        if not dest:
            fila(s, d, ts, None, "equivalente", "", "SQLite no tiene tipo de hora.", "sí", "TEXT (ISO 8601)")
            continue
        x = dest[0]
        if ts["at"]["dur"] and not x["at"]["dur"]:
            fila(s, d, ts, x, "con-perdida", "", "El origen admite negativos y más de 24 h (duración); el destino solo guarda una hora del día.", "sí")
        elif ts["at"]["p"] > x["at"]["p"]:
            fila(s, d, ts, x, "equivalente", "precisión ≤ %d" % x["at"]["p"], "Fracciones de segundo dentro del destino.")
            fila(s, d, ts, x, "con-perdida", "precisión > %d" % x["at"]["p"], "El destino admite hasta %d dígitos fraccionarios." % x["at"]["p"])
        else:
            fila(s, d, ts, x, "equivalente", "", "Precisión igual o menor." + (" El destino admite además duraciones." if x["at"]["dur"] else ""), "sí" if x["at"]["dur"] else "no")


def fechahoras(s, d):
    for ts in de(s, "fechahora") + de(s, "fechahora-obsoleto"):
        dest = de(d, "fechahora")
        if not dest:
            fila(s, d, ts, None, "equivalente", "", "SQLite no tiene tipo de fecha y hora.", "sí", "TEXT (ISO 8601)")
            continue
        x = dest[0]
        if ts["at"]["p"] > x["at"]["p"]:
            fila(s, d, ts, x, "equivalente", "precisión ≤ %d" % x["at"]["p"], "Fracciones dentro del destino.")
            fila(s, d, ts, x, "con-perdida", "precisión > %d" % x["at"]["p"], "El destino admite hasta %d dígitos fraccionarios." % x["at"]["p"])
        else:
            fila(s, d, ts, x, "equivalente", "", "Precisión igual o menor." + (" El origen redondea a .000, .003 o .007 s." if ts["fam"] == "fechahora-obsoleto" else ""))
        if ts["at"]["lo"] != x["at"]["lo"] and ts["at"]["lo"] < x["at"]["lo"]:
            fila(s, d, ts, x, "con-perdida", "fechas anteriores a %s" % x["at"]["lo"], "El destino admite fechas desde el año %s." % x["at"]["lo"])


def instantes(s, d):
    for ts in de(s, "instante"):
        dest = de(d, "instante")
        if not dest:
            fila(s, d, ts, None, "equivalente", "", "SQLite no tiene tipo de instante: la aplicación elige el formato.", "sí", "TEXT (ISO 8601 con zona)")
            continue
        x = dest[0]
        if ts["at"]["offset"] and not x["at"]["offset"]:
            lim = " y el rango del destino (desde 1970%s)" % (", hasta 2038 o 2106 según versión" if d == "mariadb" else ", hasta 2038") if d in ("mysql", "mariadb") else ""
            fila(s, d, ts, x, "con-perdida", "", "El destino no conserva el desplazamiento horario original, solo el instante en UTC" + lim + ".", "sí")
        elif x["at"]["offset"] and not ts["at"]["offset"]:
            fila(s, d, ts, x, "equivalente", "", "Mismo instante; el destino exige un desplazamiento: hay que decidir cuál (UTC o el de la sesión).", "sí")
        elif s == "postgresql" and d in ("mysql", "mariadb"):
            fila(s, d, ts, x, "con-perdida", "valores fuera del rango del destino", "TIMESTAMP del destino va de 1970 a 2038 (a 2106 desde MariaDB 11.5 comunidad).", "sí")
        else:
            fila(s, d, ts, x, "equivalente", "", "Misma semántica de instante en UTC; el valor visible depende de la zona de la sesión del destino.", "sí")


def intervalos(s, d):
    for ts in de(s, "intervalo"):
        fila(s, d, ts, None, "sin-correspondencia", "", "TIME no equivale a un intervalo; ningún tipo comprobado del destino lo representa.")


def textos(s, d):
    for ts in de(s, "texto-fijo") + de(s, "texto-var") + de(s, "texto-libre"):
        k = ts["fam"]
        unit_distinta = ts["at"].get("unit", "caracteres") != "caracteres"
        if d == "sqlite":
            fila(s, d, ts, buscar("sqlite", "TEXT"), "equivalente", "", "Los datos se conservan; la longitud declarada no se aplica." + (" Se pierde el relleno de CHAR." if k == "texto-fijo" else ""))
        elif d == "postgresql":
            if k == "texto-libre":
                fila(s, d, ts, buscar(d, "varchar / text"), "equivalente", "valor ≤ 1 GB", "text guarda unos 1 GB por valor.")
                if ts["tipo"] != "varchar / text" and ts["motor"] != "sqlite":
                    fila(s, d, ts, buscar(d, "varchar / text"), "con-perdida", "valor > 1 GB", "PostgreSQL almacena unos 1 GB como máximo por valor.")
            elif k == "texto-fijo":
                fila(s, d, ts, buscar(d, "char(n)"), "equivalente", "", "Relleno con espacios en ambos." + (" Longitud en bytes en el origen y en caracteres en el destino." if unit_distinta else ""), "sí" if s in ("mysql", "mariadb") or unit_distinta else "no")
            else:
                fila(s, d, ts, buscar(d, "varchar(n)"), "equivalente", "n ≤ 10.485.760", "Mismo comportamiento." + (" Longitud en bytes o pares de bytes en el origen, caracteres en el destino." if unit_distinta else ""), "sí" if unit_distinta else "no")
                if "max" in ts["at"]:
                    fila(s, d, ts, buscar(d, "varchar / text"), "equivalente", "n = max (2 GB)", "Se usa text; valores de más de unos 1 GB no caben.", "sí")
        elif d == "sqlserver":
            if k == "texto-libre":
                fila(s, d, ts, buscar(d, "nvarchar"), "equivalente", "valor ≤ 2 GB", "nvarchar(max) guarda Unicode (UTF-16).", "sí")
                if ts["motor"] in ("mysql", "mariadb"):
                    fila(s, d, ts, buscar(d, "nvarchar"), "con-perdida", "LONGTEXT de más de 2 GB", "El destino admite hasta 2 GB por valor.")
            elif k == "texto-fijo":
                fila(s, d, ts, buscar(d, "nchar"), "equivalente", "n ≤ 4.000", "Unicode UTF-16; con caracteres suplementarios caben menos de n.", "sí")
                fila(s, d, ts, buscar(d, "nvarchar"), "equivalente", "n > 4.000", "nchar admite hasta 4.000: se pasa a nvarchar(max) y se pierde el relleno de longitud fija.", "sí")
            else:
                fila(s, d, ts, buscar(d, "nvarchar"), "equivalente", "n ≤ 4.000", "Unicode UTF-16; con caracteres suplementarios caben menos de n.", "sí")
                fila(s, d, ts, buscar(d, "nvarchar"), "equivalente", "n > 4.000", "Se pasa a nvarchar(max).", "sí")
        else:
            vmax = 65535 if d == "mysql" else 65532
            if k == "texto-libre":
                fila(s, d, ts, buscar(d, "TINYTEXT"), "equivalente", "valor ≤ 4 GB", "Se elige TEXT, MEDIUMTEXT o LONGTEXT según el tamaño esperado.", "sí")
            elif k == "texto-fijo":
                fila(s, d, ts, buscar(d, "CHAR"), "equivalente", "n ≤ 255", "El destino elimina los espacios finales al leer CHAR; otros motores los tratan de otro modo.", "sí")
                fila(s, d, ts, buscar(d, "VARCHAR"), "equivalente", "n > 255", "CHAR no admite más de 255: se pasa a VARCHAR y se pierde el relleno.", "sí")
            else:
                fila(s, d, ts, buscar(d, "VARCHAR"), "equivalente", "n ≤ %d y fila ≤ 65.535 bytes" % vmax, "El tope real depende del tamaño de fila compartido y del juego de caracteres.", "sí")
                fila(s, d, ts, buscar(d, "TINYTEXT"), "equivalente", "n > %d o fila excedida" % vmax, "Se pasa a TEXT, MEDIUMTEXT o LONGTEXT.", "sí")


def binarios(s, d):
    for ts in de(s, "binario-fijo") + de(s, "binario-var") + de(s, "binario-libre"):
        if d == "sqlite":
            fila(s, d, ts, buscar("sqlite", "BLOB"), "equivalente", "", "La longitud declarada no se aplica en SQLite.")
        elif d == "postgresql":
            fila(s, d, ts, buscar(d, "bytea"), "equivalente", "", "bytea no admite longitud declarada: se pierde el tope n del origen." if ts["fam"] != "binario-libre" else "")
        elif d == "sqlserver":
            fila(s, d, ts, buscar(d, "varbinary"), "equivalente", "valor ≤ 2 GB", "varbinary(n) hasta 8.000 bytes o varbinary(max).")
            if ts["motor"] in ("mysql", "mariadb") and ts["fam"] == "binario-libre":
                fila(s, d, ts, buscar(d, "varbinary"), "con-perdida", "LONGBLOB de más de 2 GB", "El máximo de varbinary(max) es de unos 2 GB (sin verificar).")
        else:
            fila(s, d, ts, buscar(d, "BINARY"), "equivalente", "n ≤ 65.535", "VARBINARY o BLOB según el tamaño.")
            fila(s, d, ts, buscar(d, "TINYBLOB") if d == "mysql" else buscar(d, "BINARY"), "equivalente", "tamaño mayor", "Se elige el BLOB que cubra el tamaño esperado.")


def uuids(s, d):
    for ts in de(s, "uuid"):
        dest = de(d, "uuid")
        if dest:
            fila(s, d, ts, dest[0], "equivalente", "", "Mismo valor de 128 bits.")
        elif d == "mysql":
            fila(s, d, ts, None, "sin-correspondencia", "", "MySQL no tiene tipo UUID comprobado en esta fecha: hay que elegir entre CHAR(36) y BINARY(16).", "sí", "CHAR(36) o BINARY(16)")
        else:
            fila(s, d, ts, None, "sin-correspondencia", "", "SQLite no tiene tipo UUID: hay que elegir entre TEXT y BLOB.", "sí", "TEXT o BLOB")


def jsons(s, d):
    for ts in de(s, "json-texto") + de(s, "json-normal"):
        dest = de(d, "json-texto") + de(d, "json-normal")
        if not dest:
            fila(s, d, ts, None, "con-perdida", "", "SQLite no tiene tipo JSON comprobado: el documento pasa a TEXT y se pierde la validación.", "sí", "TEXT")
            continue
        for x in dest:
            if ts["fam"] == x["fam"]:
                fila(s, d, ts, x, "equivalente", "", "Misma política de conservación del documento." if ts["fam"] == "json-texto" else "Ambos normalizan el documento (el criterio de orden de claves puede diferir).", "sí" if ts["fam"] == "json-normal" else "no")
            elif ts["fam"] == "json-texto":
                fila(s, d, ts, x, "con-perdida", "", "El destino normaliza: no conserva espacios ni, según el motor, el orden de claves o las claves duplicadas.")
            else:
                fila(s, d, ts, x, "equivalente", "", "El destino conserva más información que el origen.")


def dineros(s, d):
    for ts in de(s, "dinero"):
        if de(d, "dinero"):
            pg = "postgresql" in (s, d)
            fila(s, d, ts, de(d, "dinero")[0], "equivalente", "", "Ambos son tipos de moneda." + (" En PostgreSQL la escala depende de lc_monetary y puede no ser 4." if pg else ""), "sí" if pg else "no")
        elif de(d, "decimal"):
            fila(s, d, ts, de(d, "decimal")[0], "equivalente", "", "Se usa un decimal (p. ej. DECIMAL(19,4) para money de SQL Server)." + (" La escala del money de PostgreSQL depende de lc_monetary." if s == "postgresql" else ""), "sí")
        else:
            fila(s, d, ts, buscar("sqlite", "NUMERIC"), "con-perdida", "", "SQLite no guarda decimales exactos.", "sí")


def especificos(s, d):
    for ts in de(s, "especifico") + de(s, "especifico-sqlite"):
        fila(s, d, ts, None, "sin-correspondencia", "", "Tipos propios de %s sin correspondencia comprobada en %s." % (NOMBRE[s], NOMBRE[d]), "sí")


for s in MOTORES:
    for d in MOTORES:
        if s != d:
            for fn in (enteros, decimales, flotantes, booleanos, fechas, horas, fechahoras, instantes, intervalos, textos, binarios, uuids, jsons, dineros, especificos):
                fn(s, d)


def escribir(nombre, cab, filas):
    buf = io.StringIO(newline="")
    w = csv.writer(buf, lineterminator="\n")
    w.writerow(cab)
    w.writerows(filas)
    with open(os.path.join(AQUI, nombre), "w", encoding="utf-8", newline="") as fh:
        fh.write(buf.getvalue())


ids = {f[0] for f in FUENTES}
for x in T + PAR:
    for f in x["fuentes"].split(";"):
        if f and f not in ids:
            sys.exit("fuente desconocida: " + f)

escribir("fuentes.csv", ["id", "url", "version_documentada", "consultada"], [(a, b, c, FECHA) for a, b, c in FUENTES])
escribir("tipos.csv", ["motor", "tipo", "familia", "versiones", "atributos", "fuentes", "estado", "nota"],
         [(NOMBRE[x["motor"]], x["tipo"], x["fam"], x["versiones"], "; ".join("%s=%s" % kv for kv in x["at"].items()), x["fuentes"], x["estado"], x["nota"]) for x in T])
escribir("pares.csv", ["origen", "destino", "tipo_origen", "tipo_destino", "condicion", "clase", "ambigua", "motivo", "estado", "fuentes"],
         [(NOMBRE[r["origen"]], NOMBRE[r["destino"]], r["tipo_origen"], r["tipo_destino"], r["condicion"], r["clase"], r["ambigua"], r["motivo"], r["estado"], r["fuentes"]) for r in PAR])
print("tipos:", len(T), "pares:", len(PAR))
