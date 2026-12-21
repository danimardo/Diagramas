# Contrato · Equivalencias de tipos y capacidades transaccionales

Versión 1 · 015 · D-015-1. Las tareas completan este contrato a partir de la documentación oficial de cada motor, citada por fila, y el promotor lo revisa antes de la implementación.

| Tabla | Contenido | Uso |
|---|---|---|
| Tipos por par de motores | `equivalente`, `con-perdida` (con el motivo) o `sin-correspondencia` | RF-062 y RF-063 |
| DDL transaccional por motor y versión | Qué operaciones admiten transacción | RF-063b a RF-063d |

Motores: SQL Server, PostgreSQL, MySQL, MariaDB y SQLite, en las versiones fijadas por D-013-3.

## Datos

Escritos el 21-12-2026 en [`data/equivalencias/`](../../../data/equivalencias/README.md): `fuentes.csv`, `tipos.csv`, `pares.csv` y `transaccional.csv`. Cada fila cita su fuente oficial por identificador (URL, versión de la documentación y fecha de consulta en `fuentes.csv`) y lleva el estado `verificado` o `sin verificar`. **Pendiente de la revisión del promotor (T002)**: ver [revision-equivalencias.md](../revision-equivalencias.md). Hasta entonces no se consumen desde código.
