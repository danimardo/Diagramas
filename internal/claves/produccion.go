package claves

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
)

// IDPrefijoPrueba es el prefijo que identifica una clave de política de
// prueba. Ninguna clave con este prefijo entra en un binario de producción.
const IDPrefijoPrueba = "prueba"

// ComprobarProduccion rechaza lo que no debe llevar un binario compilado con
// -tags production: claves de prueba (por identificador o por ser las
// deterministas de ParDePrueba), claves mal formadas y la misma clave para la
// política y el actualizador (T027). Una cadena vacía se admite: sin claves de
// política se permite el uso local y sin clave de actualizador no se busca
// nada (RF-131). `politica` es «id:base64[,id:base64]» y `actualizador`, el
// base64 de la clave (con un «id:» opcional, que también se comprueba).
func ComprobarProduccion(politica, actualizador string) error {
	var delPolitica []ed25519.PublicKey
	for parte := range strings.SplitSeq(politica, ",") {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		id, b64, ok := strings.Cut(parte, ":")
		if !ok || id == "" {
			return ErrClaveNoValida
		}
		if esIDDePrueba(id) {
			return ErrClavePrueba
		}
		k, err := decodificar(b64)
		if err != nil {
			return err
		}
		if esDePrueba(k) {
			return ErrClavePrueba
		}
		delPolitica = append(delPolitica, k)
	}
	if strings.TrimSpace(actualizador) == "" {
		return nil
	}
	b64 := strings.TrimSpace(actualizador)
	if id, resto, ok := strings.Cut(b64, ":"); ok {
		if esIDDePrueba(id) {
			return ErrClavePrueba
		}
		b64 = resto
	}
	k, err := decodificar(b64)
	if err != nil {
		return err
	}
	if esDePrueba(k) {
		return ErrClavePrueba
	}
	for _, p := range delPolitica {
		if p.Equal(k) {
			return ErrMismaClave
		}
	}
	return nil
}

func esIDDePrueba(id string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(id)), IDPrefijoPrueba)
}

func decodificar(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, ErrClaveNoValida
	}
	return ed25519.PublicKey(raw), nil
}

func esDePrueba(k ed25519.PublicKey) bool {
	for _, rol := range []string{"politica", "actualizador"} {
		if p, _ := ParDePrueba(rol); p.Equal(k) {
			return true
		}
	}
	return false
}
