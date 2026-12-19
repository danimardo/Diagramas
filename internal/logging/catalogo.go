package logging

import "log/slog"

// Entrada del catálogo: nivel fijado por el catálogo y campos permitidos.
type Entrada struct {
	Nivel  slog.Level
	Campos []string
}

// catalogo es la fuente de verdad de los códigos de registro de 001
// (contracts/catalogo-de-eventos.md). Cada funcionalidad añade los suyos con
// su prefijo mediante Ampliar. Un código no se reutiliza con otro significado.
var catalogo = map[string]Entrada{
	"ARR-INICIO":               {slog.LevelInfo, []string{"version", "depuracion"}},
	"ARR-CIERRE":               {slog.LevelInfo, []string{"duracionMs"}},
	"ARR-PROCESO":              {slog.LevelInfo, []string{"monotonicoMs"}},
	"ARR-VENTANA-UTIL":         {slog.LevelInfo, []string{"desdeProcesoMs"}},
	"PRF-ILEGIBLE":             {slog.LevelError, []string{"motivo"}},
	"PRF-RESTABLECIDA":         {slog.LevelInfo, nil},
	"PRF-VALOR-RECHAZADO":      {slog.LevelWarn, []string{"clave", "motivo"}},
	"INS-ARGUMENTOS-RECIBIDOS": {slog.LevelInfo, []string{"aceptados", "descartados"}},
	"INS-ARGUMENTO-DESCARTADO": {slog.LevelDebug, []string{"motivo", "extension"}},
	"REG-SUSPENDIDO":           {slog.LevelWarn, []string{"motivo"}},
	"REG-RECUPERADO":           {slog.LevelInfo, []string{"duracionMs"}},
	"REG-EVENTO-INVALIDO":      {slog.LevelWarn, []string{"codigoRecibido"}},
	"PAN-CONTENIDO":            {slog.LevelError, []string{"operacion", "origen"}},
	"FRT-ERROR-NO-CONTROLADO":  {slog.LevelError, []string{"componente", "codigo"}},
}

// Ampliar añade códigos de otra funcionalidad. Falla si un código ya existe,
// para que nunca se reutilice con otro significado.
func Ampliar(entradas map[string]Entrada) error {
	for c := range entradas {
		if _, ok := catalogo[c]; ok {
			return &errCodigoDuplicado{c}
		}
	}
	for c, e := range entradas {
		catalogo[c] = e
	}
	return nil
}

type errCodigoDuplicado struct{ codigo string }

func (e *errCodigoDuplicado) Error() string { return "código de registro duplicado: " + e.codigo }

// Codigos devuelve los códigos del catálogo.
func Codigos() []string {
	out := make([]string, 0, len(catalogo))
	for c := range catalogo {
		out = append(out, c)
	}
	return out
}
