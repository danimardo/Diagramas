# Modelo de datos · 013 Conectores

Fase 1 del [plan](plan.md).

| Entidad | Campos | Reglas |
|---|---|---|
| Conexion | id, nombre, ambito (`proyecto` o `global`), motor, parametros (servidor, instancia, puerto, base, ruta SQLite, DSN u ODBC, usuario), categoriaId, carpeta?, etiquetas[], favorita, credencialRef?, tiempos {conectar 15 s, catalogo 120 s}, reintentos {numero 3, esperas [1, 5, 15] min, activos} | Sin secretos. `huellaSensible` = SHA-256 de los campos de RF-CONEX-04. |
| CategoriaEntorno | id, nombre, color, icono, etiqueta, clase (`produccion` o `no-produccion`), avisoAlConectar | La clase no cambia al renombrar. Se borra solo si ninguna conexión la usa y no es la única. |
| AutorizacionAutomatica | proyectoId, conexionId, horarios, zona, huellaSensible, aceptadaEn (UTC), suspendidaHasta? | Local. Se invalida si cambia la huella. |
| CredencialSesion | conexionId, secreto en memoria | Se borra al cerrar. |
| CicloFallo | conexionId, clase, intentos, proximo?, suspendido | Uno por conexión. La suspensión (conexionId y clase) se conserva entre sesiones. |
| LecturaCatalogo | id, conexionId, proyectos[], origen, inicio y fin (UTC), resultado, claseFallo?, partesNoLeidas[] | Registro LOG-004, 90 días. |
| Catalogo | motor, version, objetos[], partesNoLeidas[] | Modelo común entregado a 014. |
