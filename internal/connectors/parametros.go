package connectors

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"diagramas/internal/validation"
)

// Códigos de error de parámetros (contracts/servicios.md).
const (
	CodigoNoValida           = "CON-NO-VALIDA"
	CodigoParametroProhibido = "CON-PARAMETRO-PROHIBIDO"
	CodigoOpcionNoAdmitida   = "CON-OPCION-NO-ADMITIDA"
	CodigoMotorDesconocido   = "CON-MOTOR-DESCONOCIDO"
	maxTexto                 = 256
	maxRuta                  = 1024
)

// Autenticacion de la conexión.
type Autenticacion string

// Métodos de autenticación.
const (
	AutenticacionContrasena Autenticacion = "contrasena"
	AutenticacionWindows    Autenticacion = "windows"
	AutenticacionNinguna    Autenticacion = "ninguna"
)

// Parametros de destino de una conexión, sin secretos (data-model.md).
// Opciones admite solo las claves de la lista blanca de cada motor (R2-21).
type Parametros struct {
	Servidor      string
	Instancia     string
	Puerto        int
	Base          string
	Ruta          string
	DSN           string
	Controlador   string
	Usuario       string
	Autenticacion Autenticacion
	Opciones      map[string]string
}

// opcionesAdmitidas por motor: clave → valores admitidos (vacío = ninguno).
var opcionesAdmitidas = map[Motor]map[string][]string{
	MotorPostgres: {
		"sslmode": {"disable", "allow", "prefer", "require", "verify-ca", "verify-full"},
	},
	MotorSQLServer: {
		"encrypt":                {"disable", "false", "true", "strict", "optional", "mandatory"},
		"trustservercertificate": {"true", "false"},
	},
	MotorMySQL: {
		"tls": {"true", "false", "skip-verify", "preferred"},
	},
	MotorMariaDB: {
		"tls": {"true", "false", "skip-verify", "preferred"},
	},
	MotorODBC: {
		"encrypt":                {"yes", "no", "true", "false", "strict", "optional", "mandatory"},
		"trustservercertificate": {"yes", "no", "true", "false"},
		"sslmode":                {"disable", "allow", "prefer", "require", "verify-ca", "verify-full"},
	},
}

// clavesProhibidas son las que llevarían secretos u opciones de sesión.
var clavesProhibidas = []string{
	"pwd", "password", "passwd", "pass", "options", "initsql", "init_command", "initstmt",
	"default_transaction_read_only", "readonly", "read_only", "applicationintent", "connstr",
	"filedsn", "savefile", "driver", "dsn", "uid", "user", "server", "database",
}

var servidorValido = regexp.MustCompile(`^[A-Za-z0-9._:\-\[\]]+$`)

func texto(campo, valor string, max int) error {
	if valor == "" {
		return nil
	}
	if !utf8.ValidString(valor) || utf8.RuneCountInString(valor) > max {
		return validation.Nuevo(CodigoNoValida, map[string]string{"campo": campo})
	}
	for _, r := range valor {
		if unicode.IsControl(r) || strings.ContainsRune(";{}=", r) {
			return validation.Nuevo(CodigoNoValida, map[string]string{"campo": campo})
		}
	}
	return nil
}

func requerido(campo, valor string) error {
	if strings.TrimSpace(valor) == "" {
		return validation.Nuevo(CodigoNoValida, map[string]string{"campo": campo})
	}
	return nil
}

// ValidarParametros comprueba los parámetros de un motor. Rechaza
// contraseñas, opciones de sesión y claves fuera de la lista blanca.
func ValidarParametros(m Motor, p Parametros) error {
	if !slices.Contains(Motores(), m) {
		return validation.Nuevo(CodigoMotorDesconocido, nil)
	}
	for campo, v := range map[string]string{"instancia": p.Instancia, "base": p.Base,
		"usuario": p.Usuario, "dsn": p.DSN, "controlador": p.Controlador} {
		if err := texto(campo, v, maxTexto); err != nil {
			return err
		}
	}
	if p.Servidor != "" && (len(p.Servidor) > maxTexto || !servidorValido.MatchString(p.Servidor)) {
		return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "servidor"})
	}
	if p.Puerto < 0 || p.Puerto > 65535 {
		return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "puerto"})
	}
	switch p.Autenticacion {
	case "", AutenticacionContrasena, AutenticacionNinguna:
	case AutenticacionWindows:
		if m != MotorSQLServer && m != MotorODBC {
			return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "autenticacion"})
		}
	default:
		return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "autenticacion"})
	}
	if err := validarOpciones(m, p.Opciones); err != nil {
		return err
	}
	switch m {
	case MotorSQLite:
		if err := requerido("ruta", p.Ruta); err != nil {
			return err
		}
		if len(p.Ruta) > maxRuta || strings.ContainsAny(p.Ruta, "?#\x00") || !filepath.IsAbs(p.Ruta) {
			return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "ruta"})
		}
	case MotorODBC:
		if p.DSN == "" && p.Controlador == "" {
			return validation.Nuevo(CodigoNoValida, map[string]string{"campo": "controlador"})
		}
	default:
		if err := requerido("servidor", p.Servidor); err != nil {
			return err
		}
	}
	return nil
}

func validarOpciones(m Motor, opciones map[string]string) error {
	admitidas := opcionesAdmitidas[m]
	for k, v := range opciones {
		clave := strings.ToLower(strings.TrimSpace(k))
		if slices.Contains(clavesProhibidas, clave) {
			return validation.Nuevo(CodigoParametroProhibido, nil)
		}
		valores, ok := admitidas[clave]
		if !ok {
			return validation.Nuevo(CodigoOpcionNoAdmitida, nil)
		}
		if !slices.Contains(valores, strings.ToLower(v)) {
			return validation.Nuevo(CodigoOpcionNoAdmitida, nil)
		}
	}
	return nil
}

// Opcion devuelve el valor normalizado de una opción admitida.
func (p Parametros) Opcion(clave string) string {
	for k, v := range p.Opciones {
		if strings.EqualFold(k, clave) {
			return strings.ToLower(v)
		}
	}
	return ""
}
