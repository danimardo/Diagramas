// Package ids genera identificadores estables UUID versión 4 para documentos,
// proyectos y operaciones (002, data-model.md).
package ids

import (
	"crypto/rand"
	"encoding/hex"
	"regexp"
)

var reUUID = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// Nuevo devuelve un UUID v4 en minúsculas.
func Nuevo() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand no falla en las plataformas admitidas
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// Valido indica si s tiene forma de UUID.
func Valido(s string) bool { return reUUID.MatchString(s) }
