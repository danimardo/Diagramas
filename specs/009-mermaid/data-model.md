# Modelo de datos · 009 Mermaid

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Familia | id (identificador de mermaid), palabrasClave[], estado (`admitida`, `delegada` o `excluida`), motivo?, capacidades {rangos, edicion} | Inventario de D-009-1. |
| DocumentoMermaid | familia, fuente, frontmatter? | Familia detectada por la palabra clave de cabecera. |
| ConfiguracionSegura | securityLevel `stricter`, deterministic, linkSchemes vacío, limits, fontTables, idPrefix | Fijada por el integrador; el texto no la cambia. |
| AvisoBiblioteca | codigo de mermaid, linea? | Se traduce a un diagnóstico `MMD-`. |
