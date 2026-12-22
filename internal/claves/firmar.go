package claves

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"

	"diagramas/internal/policy"
)

// ErrClavePrivada indica un archivo que no es una clave privada Ed25519 PKCS#8.
var ErrClavePrivada = errors.New("el archivo no es una clave privada Ed25519 en PEM")

// FirmarPolitica firma la política con la clave privada de la política y
// escribe `<politica>.sig` (Ed25519 en base64). Antes de escribir comprueba
// que la política es válida y que la firma verifica con la clave pública
// correspondiente. No imprime ni devuelve nada de la clave.
func FirmarPolitica(rutaClave, rutaPolitica string) (string, error) {
	datos, err := os.ReadFile(rutaPolitica) //nolint:gosec // ruta que elige el promotor
	if err != nil {
		return "", err
	}
	if len(datos) > policy.MaxBytes {
		return "", errors.New(policy.CodigoTamano)
	}
	pemClave, err := os.ReadFile(rutaClave) //nolint:gosec // ruta que elige el promotor
	if err != nil {
		return "", err
	}
	defer borrar(pemClave)
	bloque, _ := pem.Decode(pemClave)
	if bloque == nil || bloque.Type != "PRIVATE KEY" {
		return "", ErrClavePrivada
	}
	defer borrar(bloque.Bytes)
	k, err := x509.ParsePKCS8PrivateKey(bloque.Bytes)
	if err != nil {
		return "", ErrClavePrivada
	}
	priv, ok := k.(ed25519.PrivateKey)
	if !ok {
		return "", ErrClavePrivada
	}
	pub, _ := priv.Public().(ed25519.PublicKey) // siempre lo es
	firma := ed25519.Sign(priv, datos)
	sig := []byte(base64.StdEncoding.EncodeToString(firma) + "\n")
	if _, err = policy.NuevoVerificador(policy.ClavePublica{ID: "firma", Clave: pub}).Verificar(datos, sig); err != nil {
		return "", err
	}
	destino := rutaPolitica + ".sig"
	if err = escribirAtomico(destino, sig); err != nil {
		return "", err
	}
	return filepath.Clean(destino), nil
}

// escribirAtomico escribe un temporal en la misma carpeta, lo fuerza a disco y
// sustituye el destino. Sin importar internal/recovery: este paquete lo usa la
// CLI, que no puede arrastrar database/sql.
func escribirAtomico(ruta string, datos []byte) error {
	f, err := os.CreateTemp(filepath.Dir(ruta), "."+filepath.Base(ruta)+"-*.tmp")
	if err != nil {
		return err
	}
	if _, err = f.Write(datos); err == nil {
		err = f.Sync()
	}
	if errCerrar := f.Close(); err == nil {
		err = errCerrar
	}
	if err == nil {
		err = os.Rename(f.Name(), ruta)
	}
	if err != nil {
		_ = os.Remove(f.Name())
	}
	return err
}
