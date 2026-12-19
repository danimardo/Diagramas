# ADR-009 · Controladores nativos y ODBC

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 013, 014, 015 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

La introspección difiere por dialecto y algunas instalaciones dependen de ODBC.

## Decisión

Preferir controladores Go y ofrecer ODBC complementario. Cada adaptador traduce consultas de catálogo de solo lectura al modelo común. Separar generación de SQL y acceso a la conexión.

## Alternativas consideradas

Solo ODBC impone un gestor externo. Solo controladores Go excluye instalaciones que requieren ODBC.

## Consecuencias y comprobación

Documentar compatibilidad por motor y plataforma, probar permisos mínimos y controlador ausente. Representar metadatos desconocidos sin inferir bajas de objetos. Jamás ejecutar migraciones externas.
