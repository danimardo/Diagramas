//go:build !windows

package odbc

import "diagramas/internal/connectors"

// En otros sistemas el conector ODBC queda para la fase posterior a la
// primera versión (DEC-022): se informa como controlador ausente.
type conexion struct{}

func conectar(string, string, connectors.Tiempos) (*conexion, *connectors.Fallo) {
	return nil, connectors.NuevoFallo(connectors.ClaseControlador, CodigoSinGestor)
}

func (*conexion) cerrar() {}

func (*conexion) version() (string, *connectors.Fallo) { return "", nil }

func (*conexion) leer(*connectors.Armador) *connectors.Fallo { return nil }
