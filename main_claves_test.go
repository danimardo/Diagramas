package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

// La clave de esta prueba es efímera y solo vive en memoria: la de
// producción llega con T001.
func TestParsearClavesPolitica(t *testing.T) {
	a, _, _ := ed25519.GenerateKey(rand.Reader)
	b, _, _ := ed25519.GenerateKey(rand.Reader)
	s := "vigente:" + base64.StdEncoding.EncodeToString(a) + ", anterior:" + base64.StdEncoding.EncodeToString(b)
	claves, err := parsearClavesPolitica(s)
	if err != nil || len(claves) != 2 || claves[0].ID != "vigente" || !claves[1].Clave.Equal(b) {
		t.Fatalf("%+v %v", claves, err)
	}
	if c, err := parsearClavesPolitica(""); err != nil || len(c) != 0 {
		t.Fatal("sin claves no es un error: uso local (RF-131)")
	}
	for _, malo := range []string{"sinid", ":" + base64.StdEncoding.EncodeToString(a), "k:corta", "k:" + base64.StdEncoding.EncodeToString(a[:31])} {
		if _, err := parsearClavesPolitica(malo); err == nil {
			t.Errorf("%q debería rechazarse", malo)
		}
	}
	if _, err := parsearClave(base64.StdEncoding.EncodeToString(a)); err != nil {
		t.Fatal(err)
	}
}
