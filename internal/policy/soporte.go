package policy

import "time"

// MesesSoporte de la línea mayor anterior desde la publicación de su sucesora
// (RNF-076): solo seguridad y defectos críticos.
const MesesSoporte = 12

// FinSoporte devuelve el fin de la ventana de soporte de la línea anterior.
// Es informativo: el fin de soporte no bloquea por sí solo (CA-076); solo
// rige la mínima firmada.
func FinSoporte(publicacionSucesora time.Time) time.Time {
	return publicacionSucesora.UTC().AddDate(0, MesesSoporte, 0)
}

// EnSoporte indica si ahora está dentro de la ventana de soporte.
func EnSoporte(ahora, publicacionSucesora time.Time) bool {
	return ahora.Before(FinSoporte(publicacionSucesora))
}
