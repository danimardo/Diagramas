//go:build !windows

package cli

import "path/filepath"

func rutaReal(ruta string) (string, error) {
	r, err := filepath.EvalSymlinks(ruta)
	if err != nil {
		return "", err
	}
	return filepath.Abs(r)
}

func rutaNoValida(string) string { return "" }
