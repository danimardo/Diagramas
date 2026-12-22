// Package odbc es el conector ODBC (013 T013). Solo usa funciones de
// catálogo de la API ODBC (`SQLTablesW`, `SQLColumnsW`, `SQLPrimaryKeysW`,
// `SQLForeignKeysW` y `SQLGetInfoW`): ninguna sentencia SQL propia. Un
// controlador ausente se informa por su nombre sin afectar a las demás
// conexiones (RF-122). No se redistribuyen controladores de fabricantes.
package odbc

import (
	"context"
	"strconv"
	"strings"

	"diagramas/internal/connectors"
)

// Códigos propios.
const (
	CodigoParametros = "ODBC-PARAMETROS"
	CodigoSinGestor  = "ODBC-SIN-GESTOR"
)

// Funciones de catálogo de contracts/consultas.md.
const (
	FuncionTablas    = "odbc/tablas"
	FuncionColumnas  = "odbc/columnas"
	FuncionPrimarias = "odbc/primarias"
	FuncionForaneas  = "odbc/foraneas"
	FuncionVersion   = "odbc/version"
)

// Funciones devuelve las funciones de catálogo admitidas.
func Funciones() []string {
	return []string{FuncionTablas, FuncionColumnas, FuncionPrimarias, FuncionForaneas, FuncionVersion}
}

// Conector ODBC.
type Conector struct{}

// Nuevo crea el conector.
func Nuevo() *Conector { return &Conector{} }

// Motor devuelve odbc.
func (*Conector) Motor() connectors.Motor { return connectors.MotorODBC }

func llaves(v string) string { return "{" + strings.ReplaceAll(v, "}", "}}") + "}" }

// cadena construye la cadena de conexión ODBC a partir de parámetros
// validados. El secreto solo se añade aquí, entre llaves, y la cadena nunca
// sale del paquete (ni a registros ni a errores).
func cadena(p connectors.Parametros, s *connectors.Secreto) (string, error) {
	if err := connectors.ValidarParametros(connectors.MotorODBC, p); err != nil {
		return "", err
	}
	var partes []string
	if p.DSN != "" {
		partes = append(partes, "DSN="+llaves(p.DSN))
	} else {
		partes = append(partes, "DRIVER="+llaves(p.Controlador))
	}
	if p.Servidor != "" {
		servidor := p.Servidor
		if p.Instancia != "" {
			servidor += `\` + p.Instancia
		}
		// Los controladores de SQL Server toman el puerto tras una coma; los
		// demás (MySQL, MariaDB, PostgreSQL) usan la clave PORT.
		porComa := p.Puerto > 0 && (p.DSN != "" || strings.Contains(strings.ToLower(p.Controlador), "sql server"))
		if porComa {
			servidor += "," + strconv.Itoa(p.Puerto)
		}
		partes = append(partes, "SERVER="+llaves(servidor))
		if p.Puerto > 0 && !porComa {
			partes = append(partes, "PORT="+strconv.Itoa(p.Puerto))
		}
	}
	if p.Base != "" {
		partes = append(partes, "DATABASE="+llaves(p.Base))
	}
	if p.Autenticacion == connectors.AutenticacionWindows {
		partes = append(partes, "Trusted_Connection=Yes")
	} else if p.Usuario != "" {
		partes = append(partes, "UID="+llaves(p.Usuario))
		if !s.Vacio() {
			partes = append(partes, "PWD="+llaves(s.Valor()))
		}
	}
	for _, clave := range []string{"Encrypt", "TrustServerCertificate", "SSLMode"} {
		if v := p.Opcion(clave); v != "" {
			partes = append(partes, clave+"="+v)
		}
	}
	return strings.Join(partes, ";"), nil
}

// clasificar traduce el SQLSTATE y el error nativo (RF-123).
func clasificar(estado string, nativo int32, controlador string) *connectors.Fallo {
	codigo := estado
	if nativo != 0 {
		codigo += "/" + strconv.Itoa(int(nativo))
	}
	switch nativo {
	case 2061, 2026: // MySQL: el método de autenticación exige TLS; error de TLS
		return connectors.NuevoFallo(connectors.ClaseTLS, codigo)
	case 18470, 18486, 18487, 18488, 3118, 4151:
		return connectors.NuevoFallo(connectors.ClaseCuentaBloqueada, codigo)
	case 18456, 1045:
		return connectors.NuevoFallo(connectors.ClaseCredencialesRechazadas, codigo)
	case 4060, 4063, 1044:
		return connectors.NuevoFallo(connectors.ClasePermisos, codigo)
	}
	switch {
	case estado == "IM002" || estado == "IM003" || estado == "IM004" || estado == "IM005":
		f := connectors.NuevoFallo(connectors.ClaseControlador, codigo)
		if controlador != "" {
			f = f.ConParametro("controlador", controlador)
		}
		return f
	case estado == "28000":
		return connectors.NuevoFallo(connectors.ClaseCredencialesRechazadas, codigo)
	case estado == "HYT00" || estado == "HYT01":
		return connectors.NuevoFallo(connectors.ClaseTiempoDeEspera, codigo)
	case strings.HasPrefix(estado, "08"):
		return connectors.NuevoFallo(connectors.ClaseConectividad, codigo)
	case estado == "42000" || estado == "42S02":
		return connectors.NuevoFallo(connectors.ClasePermisos, codigo)
	}
	return connectors.NuevoFallo(connectors.ClaseDesconocido, codigo)
}

// Probar conecta y lee el nombre y la versión del gestor.
func (*Conector) Probar(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	var info connectors.InfoServidor
	f := ejecutar(ctx, cx, s, func(c *conexion) *connectors.Fallo {
		v, f := c.version()
		info = connectors.InfoServidor{Motor: connectors.MotorODBC, Version: v, Admitida: true}
		return f
	})
	return info, f
}

// LeerCatalogo lee tablas, vistas, columnas y claves con funciones de catálogo.
func (*Conector) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, filtro connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	var cat connectors.Catalogo
	f := ejecutar(ctx, cx, s, func(c *conexion) *connectors.Fallo {
		v, f := c.version()
		if f != nil {
			return f
		}
		a := connectors.NuevoArmador(connectors.MotorODBC, v, filtro)
		if f := c.leer(a); f != nil {
			return f
		}
		// Las funciones de catálogo de ODBC no devuelven definiciones ni
		// dependencias (contracts/consultas.md, ampliación de 013).
		for _, parte := range []string{connectors.ParteRutinas, connectors.ParteTriggers, connectors.ParteSecuencias,
			connectors.ParteMaterializadas, connectors.ParteDependencias, connectors.ParteDefiniciones} {
			a.NoSoportada(parte)
		}
		cat = a.Catalogo()
		return nil
	})
	return cat, f
}

// ejecutar abre la conexión y corre fn fuera del hilo del llamante: las
// funciones ODBC bloquean y no atienden el contexto, así que se aplican los
// plazos del controlador (inicio de sesión y consulta) y, si el contexto
// vence antes, se devuelve el fallo sin esperar y la conexión se libera al
// terminar en segundo plano.
func ejecutar(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, fn func(*conexion) *connectors.Fallo) *connectors.Fallo {
	if err := ctx.Err(); err != nil {
		return connectors.FalloDeContexto(err)
	}
	texto, err := cadena(cx.Parametros, s)
	if err != nil {
		return connectors.NuevoFallo(connectors.ClaseDesconocido, CodigoParametros)
	}
	t := cx.Tiempos.Efectivos()
	ctx, cancelar := context.WithTimeout(ctx, t.Conectar+t.Catalogo)
	defer cancelar()
	hecho := make(chan *connectors.Fallo, 1)
	go func() {
		c, f := conectar(texto, cx.Parametros.Controlador, t)
		if f != nil {
			hecho <- f
			return
		}
		defer c.cerrar()
		hecho <- fn(c)
	}()
	select {
	case f := <-hecho:
		return f
	case <-ctx.Done():
		return connectors.FalloDeContexto(ctx.Err())
	}
}
