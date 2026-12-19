# Contrato · Conectores

Versión 1 · 013 · [Modelo de datos](../data-model.md) · [Consultas admitidas](consultas.md)

## Interfaz de motor

```text
type Conector interface {
    Motor() string
    Probar(ctx, Conexion, Secreto) (InfoServidor, *Fallo)
    LeerCatalogo(ctx, Conexion, Secreto, Filtro) (Catalogo, *Fallo)   // solo consultas de consultas.md
}
```

## ConexionesService

| Método | Salida | Errores |
|---|---|---|
| `Listar(ambito)`, `Guardar(conexion)` y `Borrar(id)` | `ConexionDTO`; guardar cambios sensibles devuelve `autorizacionInvalidada` | `CON-NO-VALIDA`, `CON-SALIDA-PRODUCCION-SIN-CONFIRMAR` |
| `Categorias()` y `GuardarCategoria(c)` | — | `CON-CLASE-INMUTABLE` |
| `Probar(id)` | `InfoServidorDTO` | Clases de RF-123 como códigos `CON-<CLASE>` |
| `Credenciales(id, secreto, guardar)` | — | `CRED-ALMACEN-NO-DISPONIBLE` (queda solo en la sesión) |
| `Olvidar(id)` | — | — |
| `Autorizar(proyectoId, id, horarios, zona)` y `Suspender(…)` | `AutorizacionDTO` con las tres próximas ejecuciones | — |
| `Actividad(filtro)` | `LecturaCatalogoDTO[]` | — |

Eventos: `conexion:estado` (ciclo de fallo y suspensión) y `conexion:aviso` (falta de credenciales, sin diálogo).
