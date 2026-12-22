//go:build !windows

package claves

// restringirAlUsuario: fuera de Windows el archivo ya se crea con 0600.
func restringirAlUsuario(string) error { return nil }
