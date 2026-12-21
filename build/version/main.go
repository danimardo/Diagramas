// Orden `go run ./build/version` (016 T013, CON-014): comprueba que todos los
// archivos con la versión del producto coinciden, que no coincide con la ya
// publicada, y fija una versión nueva solo con autorización expresa de una
// persona. Ningún agente incrementa la versión por iniciativa propia.
//
//	go run ./build/version check [--publicada <archivo>]
//	DIAGRAMAS_AUTORIZA_VERSION=<x.y.z> go run ./build/version set <x.y.z> [--publicada <archivo>]
//
// Códigos de salida: 0 correcto, 1 incoherencia o error, 2 uso y 3 decisión
// humana (la versión coincide con la publicada o no hay autorización).
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var reSemVer = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z.-]+)?$`)

// errDecision marca lo que debe decidir una persona.
var errDecision = errors.New("decisión humana")

func esDecisionHumana(err error) bool { return errors.Is(err, errDecision) }

// sitio es un archivo con una versión y la expresión que la localiza: el
// primer grupo es el texto de la versión.
type sitio struct {
	archivo string
	re      *regexp.Regexp
	todos   bool // sustituir todas las apariciones
	// soloLectura: se comprueba, pero Fijar no lo escribe (lo redacta una persona).
	soloLectura bool
}

var sitios = []sitio{
	{archivo: "build/config.yml", re: regexp.MustCompile(`(?m)^  version: "([^"]+)"`)},
	{archivo: "build/windows/info.json", re: regexp.MustCompile(`"(?:file_version|product_version|FileVersion|ProductVersion)": ?"([^"]+)"`), todos: true},
	{archivo: "main.go", re: regexp.MustCompile(`(?m)^var version = "([^"]+)"`)},
	{archivo: "cmd/diagramas-cli/main.go", re: regexp.MustCompile(`(?m)^var version = "([^"]+)"`)},
	{archivo: "frontend/package.json", re: regexp.MustCompile(`"version": ?"([^"]+)"`)},
	{archivo: "CHANGELOG.md", re: regexp.MustCompile(`(?m)^## \[(\d+\.\d+\.\d+[^\]]*)\]`), soloLectura: true},
}

func leer(raiz, archivo string) (string, error) {
	b, err := os.ReadFile(filepath.Join(raiz, filepath.FromSlash(archivo))) //nolint:gosec // archivos fijos de la lista de sitios
	return string(b), err
}

// versiones devuelve la versión de cada archivo (la primera aparición; con
// varias, todas deben coincidir).
func versiones(raiz string) (map[string]string, error) {
	out := map[string]string{}
	for _, s := range sitios {
		t, err := leer(raiz, s.archivo)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", s.archivo, err)
		}
		ms := s.re.FindAllStringSubmatch(t, -1)
		if len(ms) == 0 {
			return nil, fmt.Errorf("%s: no se encuentra la versión", s.archivo)
		}
		v := ms[0][1]
		if s.todos {
			for _, m := range ms {
				if m[1] != v {
					return nil, fmt.Errorf("%s: versiones distintas dentro del archivo (%s y %s)", s.archivo, v, m[1])
				}
			}
		}
		out[s.archivo] = v
	}
	return out, nil
}

// Comprobar exige que todos los archivos lleven la misma versión SemVer y que
// no sea la ya publicada (publicada vacía: no hay ninguna).
func Comprobar(raiz, publicada string) error {
	vs, err := versiones(raiz)
	if err != nil {
		return err
	}
	ref := vs["main.go"]
	if !reSemVer.MatchString(ref) {
		return fmt.Errorf("main.go: %q no es SemVer", ref)
	}
	var dif []string
	for _, s := range sitios {
		if vs[s.archivo] != ref {
			dif = append(dif, fmt.Sprintf("%s lleva %s", s.archivo, vs[s.archivo]))
		}
	}
	if len(dif) > 0 {
		return fmt.Errorf("versión incoherente con main.go (%s): %s", ref, strings.Join(dif, "; "))
	}
	return comprobarPublicada(ref, publicada)
}

func comprobarPublicada(version, publicada string) error {
	if publicada == "" {
		return nil
	}
	if !reSemVer.MatchString(publicada) {
		return fmt.Errorf("la versión publicada %q no es SemVer", publicada)
	}
	if version == publicada {
		return fmt.Errorf("%w: la versión %s coincide con la publicada; no se genera el instalador hasta que una persona decida la versión (CON-014)", errDecision, version)
	}
	return nil
}

// Fijar escribe la versión en todos los archivos salvo CHANGELOG.md. Exige que
// autoriza sea exactamente la versión pedida (la autorización de una persona).
func Fijar(raiz, nueva, autoriza, publicada string) error {
	if !reSemVer.MatchString(nueva) {
		return fmt.Errorf("%q no es una versión SemVer (x.y.z o x.y.z-etiqueta)", nueva)
	}
	if autoriza != nueva {
		return fmt.Errorf("%w: cambiar la versión es una reserva humana; defina DIAGRAMAS_AUTORIZA_VERSION=%s para autorizarlo", errDecision, nueva)
	}
	if err := comprobarPublicada(nueva, publicada); err != nil {
		return err
	}
	// Se lee todo antes de escribir nada.
	nuevos := map[string]string{}
	for _, s := range sitios {
		if s.soloLectura {
			continue
		}
		t, err := leer(raiz, s.archivo)
		if err != nil {
			return fmt.Errorf("%s: %w", s.archivo, err)
		}
		cambiado := false
		r := s.re.ReplaceAllStringFunc(t, func(m string) string {
			if cambiado && !s.todos {
				return m
			}
			cambiado = true
			g := s.re.FindStringSubmatch(m)
			return strings.Replace(m, `"`+g[1]+`"`, `"`+nueva+`"`, 1)
		})
		if !cambiado {
			return fmt.Errorf("%s: no se encuentra la versión", s.archivo)
		}
		nuevos[s.archivo] = r
	}
	for a, t := range nuevos {
		if err := os.WriteFile(filepath.Join(raiz, filepath.FromSlash(a)), []byte(t), 0o600); err != nil {
			return err
		}
	}
	return nil
}

func publicadaDe(args []string) (resto []string, publicada string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] != "--publicada" {
			resto = append(resto, args[i])
			continue
		}
		if i+1 >= len(args) {
			return nil, "", errors.New("--publicada necesita un archivo")
		}
		i++
		b, errR := os.ReadFile(args[i]) //nolint:gosec // orden de desarrollo con una ruta que da la persona
		switch {
		case errors.Is(errR, os.ErrNotExist):
			// Ninguna versión publicada todavía.
		case errR != nil:
			return nil, "", errR
		default:
			publicada = strings.TrimSpace(string(b))
		}
	}
	return resto, publicada, nil
}

func main() {
	args, publicada, err := publicadaDe(os.Args[1:])
	if err != nil || len(args) == 0 {
		fmt.Fprintln(os.Stderr, "uso: go run ./build/version check|set <x.y.z> [--publicada <archivo>]", err)
		os.Exit(2)
	}
	switch args[0] {
	case "print":
		var vs map[string]string
		if vs, err = versiones("."); err == nil {
			fmt.Println(vs["main.go"])
		}
	case "check":
		err = Comprobar(".", publicada)
	case "set":
		if len(args) != 2 {
			fmt.Fprintln(os.Stderr, "uso: set <x.y.z>")
			os.Exit(2)
		}
		err = Fijar(".", args[1], os.Getenv("DIAGRAMAS_AUTORIZA_VERSION"), publicada)
		if err == nil {
			fmt.Println("Versión fijada. Falta la sección «## [" + args[1] + "]» en CHANGELOG.md: la redacta una persona.")
		}
	default:
		fmt.Fprintln(os.Stderr, "orden desconocida:", args[0])
		os.Exit(2)
	}
	switch {
	case err == nil:
	case esDecisionHumana(err):
		fmt.Fprintln(os.Stderr, err)
		os.Exit(3)
	default:
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
