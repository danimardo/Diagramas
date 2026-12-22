package services

import (
	"regexp"
	"strings"
)

// Segunda red de sanitización (CA-077, LOG-005): se aplica a los valores que
// llegan del frontend antes de registrarlos y, otra vez, a todo lo que sale
// por el visor y el paquete de diagnóstico. El registrador de 001 ya limita
// los campos por catálogo y sustituye las rutas personales.
var (
	reRutaPersonal = regexp.MustCompile(`(?i)[a-z]:[\\/]+users[\\/]+[^\\/"\s]+`)
	reDiagrama     = regexp.MustCompile(`(?i)(@startuml|@enduml|<\??(bpmn|definitions|xml)\b|\btable\s+\S+\s*\{|^\s*(graph|flowchart|sequencediagram|erdiagram|classdiagram)\b)`)
	reSQL          = regexp.MustCompile(`(?is)\b(select\s.+\sfrom\b|insert\s+into\b|update\s+\S+\s+set\b|delete\s+from\b|drop\s+(table|database|schema|view)\b|create\s+(table|database|schema|view|index)\b|alter\s+table\b|truncate\s+table\b|exec(ute)?\s+\S)`)
	reParClave     = regexp.MustCompile(`(?i)\b(server|data source|host|user id|uid|database|initial catalog|password|pwd|port|driver|dsn)\s*=\s*[^;]*;`)
	reURIUsuario   = regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)[^/@\s]+@`)
	reSecreto      = regexp.MustCompile(`(?i)\b(password|passwd|pwd|contraseña|secret|token|api[_-]?key|clave)\s*[=:]\s*[^;\s,&]+`)
)

// Marcadores que sustituyen un valor completo.
const (
	marcaContenido = "[contenido]"
	marcaSQL       = "[sql]"
	marcaConexion  = "[cadena-de-conexion]"
)

// sanearValor devuelve s sin rutas personales, secretos, cadenas de conexión,
// SQL ni contenido de diagramas.
func sanearValor(s string) string {
	s = reRutaPersonal.ReplaceAllString(s, "~")
	switch {
	case strings.ContainsAny(s, "\r\n"), reDiagrama.MatchString(s):
		return marcaContenido
	case reSQL.MatchString(s):
		return marcaSQL
	case len(reParClave.FindAllStringIndex(s+";", -1)) >= 2:
		return marcaConexion
	}
	s = reURIUsuario.ReplaceAllString(s, "${1}[oculto]@")
	return reSecreto.ReplaceAllString(s, "${1}=[oculto]")
}
