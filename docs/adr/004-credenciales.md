# ADR-004 · Credenciales opcionales del sistema

**Estado** — Aceptada el 18-12-2026. Aplicación y verificación pendientes.  
**Funcionalidades** — 013 del [mapa](../governance/feature-map.md). [Arquitectura](../../ARCHITECTURE.md).

## Contexto

Las conexiones pueden requerir una contraseña incluso en equipos sin almacén seguro.

## Decisión

Ofrecer guardado voluntario en Credential Manager, Keychain o Secret Service. Sin almacén, pedir la contraseña para la sesión interactiva. Mantener solo referencias opacas en la configuración local.

## Alternativas consideradas

Guardar texto en SQLite o en el proyecto expondría credenciales. No se acordaron proveedores externos ni variables de entorno.

## Consecuencias y comprobación

Probar rechazo y revocación del acceso. Eliminar el secreto guardado al solicitar olvidarlo. No incluirlo en errores, trazas, archivos compartidos ni argumentos. No ampliar la CLI de conversión a conexiones remotas.
