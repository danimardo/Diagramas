package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/policy"
)

// Claves públicas y direcciones de producción. Llegan con T001 (reserva
// humana) y con la publicación humana; ninguna clave privada entra en el
// repositorio ni en el producto. Se inyectan al compilar:
//
//	-ldflags "-X main.clavesPolitica=<id>:<base64>[,<id>:<base64>]
//	          -X main.claveActualizador=<base64>
//	          -X main.urlPolitica=https://…/diagramas-policy.json
//	          -X main.urlActualizaciones=https://…/{{platform}}/{{arch}}/{{channel}}.json"
//
// La política admite dos claves durante una rotación (RF-131); el
// actualizador usa una clave propia y distinta (T027). Sin claves de política
// se permite el uso local (RF-131); sin clave de actualizador no se busca
// ninguna actualización (fail closed).
//
// clavesPolitica, claveActualizador y urlActualizaciones viven en
// main_desktop.go: la server build de pruebas no las tiene.
var urlPolitica string

var errClave = errors.New("clave pública Ed25519 no válida")

// parsearClavesPolitica interpreta «id:base64,id:base64».
func parsearClavesPolitica(s string) ([]policy.ClavePublica, error) {
	var out []policy.ClavePublica
	for parte := range strings.SplitSeq(s, ",") {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		id, b64, ok := strings.Cut(parte, ":")
		if !ok || id == "" {
			return nil, errClave
		}
		clave, err := parsearClave(b64)
		if err != nil {
			return nil, err
		}
		out = append(out, policy.ClavePublica{ID: id, Clave: clave})
	}
	return out, nil
}

// parsearClave decodifica una clave pública Ed25519 de 32 bytes en base64.
func parsearClave(b64 string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errClave
	}
	return ed25519.PublicKey(raw), nil
}

// importarPoliticaInstalador importa en el primer arranque la política que
// trae el instalador junto al ejecutable (RF-131, T028). Si falta o no
// verifica, se sigue con la copia local o sin política.
func importarPoliticaInstalador(g *policy.Gestor) {
	if g.Vigente() != nil {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	_, _ = g.ImportarRuta(filepath.Join(filepath.Dir(exe), policy.ArchivoPolitica), policy.OrigenInstalador)
}
