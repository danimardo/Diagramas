//go:build !windows

package cli

import "errors"

// SeguridadWindows no está disponible fuera de Windows: la configuración
// administrada no se lee (falla cerrado).
func SeguridadWindows(string) error { return errors.New("solo Windows") }
