# Equivalencias de tipos y capacidades transaccionales (015 T001)

Datos de [contracts/equivalencias.md](../../specs/015-migraciones/contracts/equivalencias.md). **Aprobadas por el promotor el 21-12-2026 (T002, D-015-1)**, con la verificación posterior contra la documentación oficial descrita en [revision-equivalencias.md](../../specs/015-migraciones/revision-equivalencias.md). Las filas `sin verificar` siguen bloqueando la operación.

Fecha de consulta de las fuentes: 21-12-2026. Versiones de servidor: las de [docs/versiones.md](../../docs/versiones.md) (D-013-3).

| Archivo | Contenido |
|---|---|
| `fuentes.csv` | Una fila por página oficial consultada: identificador, URL, versión de la documentación y fecha. |
| `tipos.csv` | Catálogo de tipos por motor con sus atributos (rango, precisión, límite), `estado` (`verificado` o `sin verificar`) y fuente. |
| `pares.csv` | Una fila por tipo de origen y par ordenado de motores (20 pares): destino propuesto, `condicion`, `clase`, `ambigua`, `motivo`, `estado` y fuentes. |
| `transaccional.csv` | Capacidad de DDL transaccional por motor, versiones y operación. |
| `derivar_pares.py` | Ayuda de edición que genera `fuentes.csv`, `tipos.csv` y `pares.csv`. No es parte del producto. |

## Clases

- `equivalente`: el destino conserva los valores. Si el rango del destino es mayor se indica («ampliación») y no cuenta como pérdida. Si depende de una condición (longitud, precisión) la fila la lleva en `condicion` y hay otra fila `con-perdida` para el resto.
- `con-perdida`: el destino puede perder información o una garantía del origen. El motivo dice cuál.
- `sin-correspondencia`: no hay tipo comprobado en el destino.
- `ambigua = sí`: hay más de un destino razonable o una decisión de la persona (por ejemplo, desplazamiento horario, formato de fecha en SQLite, intercalación). La migración debe pedir confirmación.

## Reglas de derivación

- Enteros: el entero del destino más estrecho que cubra todo el rango del origen. `BIGINT UNSIGNED` pasa a `numeric(20,0)` o `DECIMAL(20,0)`, o a `con-perdida` en SQLite.
- Decimales: comparar los topes de precisión y escala de ambos motores. Si el origen puede superar al destino hay una fila condicional.
- Fechas y horas: comparar rango y dígitos fraccionarios. Si el rango del destino no cubre el del origen (por ejemplo `DATE` de MariaDB o de SQL Server hacia MySQL, desde 1000), hay una fila «equivalente» con la condición del rango y otra «con pérdida» para lo que queda fuera; la prueba `TestRangoMenorDelDestinoNuncaEsEquivalenteSinCondicionNiPerdida` lo exige. SQLite no tiene tipos de fecha: destino `TEXT` (ISO 8601), ambigua.
- Instantes: `timestamptz` y `TIMESTAMP` guardan UTC y no el desplazamiento; `datetimeoffset` lo conserva.
- Texto y binarios: se usa el tipo que cubre la longitud declarada; SQL Server se tiene por Unicode (`nchar`, `nvarchar`).

## Límites

- Fuera de alcance: intercalaciones, ordenación, juegos de caracteres, columnas autoincrementales o de identidad, valores por defecto, y tipos definidos por la persona.
- Las filas `sin verificar` usan datos que no se pudieron comprobar en una página oficial en esta fecha (cifras por conocimiento general o no consultadas). No son decisiones del producto: solo avisan.
- Las filas de MySQL 9.7 y de las versiones de MariaDB distintas de la citada se apoyan en la documentación de MySQL 8.4 y en la página única de MariaDB, que no distingue versiones, salvo lo anotado en cada fila.
- El DDL transaccional no se probó contra servidores reales: solo se contrastó con la documentación.
