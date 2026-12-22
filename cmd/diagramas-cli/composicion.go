package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows"

	"diagramas/internal/cli"
	"diagramas/internal/composicion"
	"diagramas/internal/diagrams"
	"diagramas/internal/inuse"
	"diagramas/internal/languages/dbml"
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

// motoresPerezosos abre el anfitrión JS (un proceso de Node) solo cuando una
// orden necesita una escena o el modelo DBML: ayuda, versión, política y
// diagnóstico no lo arrancan.
type motoresPerezosos struct {
	mu  sync.Mutex
	m   *composicion.Motores
	err error
}

func (p *motoresPerezosos) abrir() (*composicion.Motores, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m == nil && p.err == nil {
		// Node va empaquetado junto al ejecutable (js.Localizar).
		p.m, p.err = composicion.Abrir(composicion.Opciones{})
	}
	return p.m, p.err
}

func (p *motoresPerezosos) Escena(ctx context.Context, l diagrams.Lenguaje, sintaxis, fuente string) (diagrams.ResultadoEscena, error) {
	m, err := p.abrir()
	if err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	return m.Escena(ctx, l, sintaxis, fuente)
}

func (p *motoresPerezosos) DBML(ctx context.Context, fuente string) (*dbml.Modelo, []diagrams.Diagnostico, error) {
	m, err := p.abrir()
	if err != nil {
		return nil, nil, err
	}
	return m.DBML(ctx, fuente)
}

// MermaidSVG da el SVG propio de un documento Mermaid (motor de 011).
func (p *motoresPerezosos) MermaidSVG(ctx context.Context, fuente string) (string, []diagrams.Diagnostico, error) {
	m, err := p.abrir()
	if err != nil {
		return "", nil, err
	}
	return m.MermaidSVG(ctx, fuente)
}

func (p *motoresPerezosos) cerrar() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.m != nil {
		p.m.Cerrar()
	}
}

// entorno compone la CLI. La carpeta de datos del usuario sale de las rutas
// de la plataforma; no es un ajuste de la CLI (RF-047).
func entorno() (cli.Entorno, func()) {
	motores := &motoresPerezosos{}
	env := cli.Entorno{
		Stdout: os.Stdout, Stderr: os.Stderr, Version: version,
		Motores: motores,
		// «fuente» y «drawio» los resuelve la base; el resto (png, svg, pdf,
		// jpeg, webp, markdown y html, y los consolidados) el motor de 011.
		Exportador: cli.ExportadorBase{Motores: motores, Siguiente: cli.Motor011{Motores: motores}},
		Seguridad:  cli.SeguridadWindows,
	}
	if pd, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0); err == nil {
		env.ProgramData = pd
	}
	cierre := motores.cerrar
	rutas, err := winplat.RutasDesde(os.Getenv)
	if err != nil {
		env.AbrirPolitica = func() (cli.Politica, error) { return nil, err }
		return env, cierre
	}
	env.AbrirPolitica = func() (cli.Politica, error) { return abrirPolitica(rutas.Datos) }
	// 016 T008: la actualización detecta la CLI en marcha por esta marca.
	if m, err := inuse.Registrar(rutas.Datos, os.Getpid(), inuse.TipoCLI, winplat.BloquearExclusivo); err == nil {
		cierre = func() { motores.cerrar(); _ = m.Close() }
	}
	return env, cierre
}
