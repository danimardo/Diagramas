package ids

import "testing"

func TestNuevoEsUUIDv4Unico(t *testing.T) {
	vistos := map[string]bool{}
	for range 1000 {
		id := Nuevo()
		if !Valido(id) || id[14] != '4' || !containsByte("89ab", id[19]) || vistos[id] {
			t.Fatalf("UUID no válido o repetido: %s", id)
		}
		vistos[id] = true
	}
	for _, mal := range []string{"", "x", "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c22", "8a2d4b9e_61f0-4f73-b1c5-7e3a90d4c222"} {
		if Valido(mal) {
			t.Fatalf("%q no es un UUID", mal)
		}
	}
}

func containsByte(s string, b byte) bool {
	for i := range len(s) {
		if s[i] == b {
			return true
		}
	}
	return false
}
