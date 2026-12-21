package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"diagramas/internal/cli"
	"diagramas/internal/inuse"
	winplat "diagramas/internal/platform/windows"
	"diagramas/internal/policy"
)

// Se inyectan al compilar, como en el escritorio (main_claves.go):
//
//	-ldflags "-X main.clavesPolitica=<id>:<base64>[,<id>:<base64>]
//	          -X main.urlPolitica=https://…/diagramas-policy.json
//	          -X main.version=1.2.3"
//
// Sin claves se permite el uso local (RF-131).
var (
	clavesPolitica string
	urlPolitica    string
)

var errClave = errors.New("clave pública Ed25519 no válida")

func parsearClaves(s string) ([]policy.ClavePublica, error) {
	var out []policy.ClavePublica
	for parte := range strings.SplitSeq(s, ",") {
		if parte = strings.TrimSpace(parte); parte == "" {
			continue
		}
		id, b64, ok := strings.Cut(parte, ":")
		if !ok || id == "" {
			return nil, errClave
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
		if err != nil || len(raw) != ed25519.PublicKeySize {
			return nil, errClave
		}
		out = append(out, policy.ClavePublica{ID: id, Clave: ed25519.PublicKey(raw)})
	}
	return out, nil
}

// abrirPolitica abre la copia local de la política que comparte con el
// escritorio (carpeta de datos del usuario), la vuelve a verificar y, si aún
// no hay ninguna, importa la del instalador junto al ejecutable.
func abrirPolitica(datos string) (cli.Politica, error) {
	claves, err := parsearClaves(clavesPolitica)
	if err != nil {
		return nil, err
	}
	g, err := policy.AbrirGestor(filepath.Join(datos, "Politica"), policy.NuevoVerificador(claves...), version)
	if err != nil {
		return nil, err
	}
	if g.Vigente() == nil {
		if exe, err := os.Executable(); err == nil {
			_, _ = g.ImportarRuta(filepath.Join(filepath.Dir(exe), policy.ArchivoPolitica), policy.OrigenInstalador)
		}
	}
	return &cli.PoliticaGestor{Gestor: g, URL: urlPolitica}, nil
}

// entorno compone la CLI. La carpeta de datos del usuario sale de las rutas
// de la plataforma; no es un ajuste de la CLI (RF-047).
func entorno() (cli.Entorno, func()) {
	env := cli.Entorno{Stdout: os.Stdout, Stderr: os.Stderr, Version: version}
	cierre := func() {}
	rutas, err := winplat.RutasDesde(os.Getenv)
	if err != nil {
		env.AbrirPolitica = func() (cli.Politica, error) { return nil, err }
		return env, cierre
	}
	env.AbrirPolitica = func() (cli.Politica, error) { return abrirPolitica(rutas.Datos) }
	// 016 T008: la actualización detecta la CLI en marcha por esta marca.
	if m, err := inuse.Registrar(rutas.Datos, os.Getpid(), inuse.TipoCLI, winplat.BloquearExclusivo); err == nil {
		cierre = func() { _ = m.Close() }
	}
	return env, cierre
}
