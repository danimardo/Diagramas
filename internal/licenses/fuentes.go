package licenses

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const maxTextoLicencia = 64 * 1024

var reArchivoLicencia = regexp.MustCompile(`(?i)^(licen[cs]e|copying|unlicense)([-._][a-z0-9._-]+)?(\.(md|txt|markdown))?$`)

// textoLicencia busca los archivos de licencia de dir y devuelve su texto
// unido.
func textoLicencia(dir string) string {
	_, texto := licenciasDeDir(dir)
	return texto
}

// licenciasDeDir clasifica cada archivo de licencia de dir y devuelve la
// expresión «A AND B» de las encontradas y el texto unido. Los inventarios de
// terceros de una dependencia (LICENSE-3RD-PARTY) se incluyen como texto,
// pero no se clasifican: sus componentes enlazados figuran por separado.
func licenciasDeDir(dir string) (string, string) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return "", ""
	}
	var textos, tipos []string
	for _, e := range entradas {
		if e.IsDir() || !reArchivoLicencia.MatchString(e.Name()) {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name())) //nolint:gosec // archivos de dependencias locales
		if err != nil {
			continue
		}
		if len(b) > maxTextoLicencia {
			b = b[:maxTextoLicencia]
		}
		texto := strings.TrimSpace(string(b))
		textos = append(textos, texto)
		nombre := strings.ToUpper(e.Name())
		// El logotipo de modernc.org/memory (LICENSE-LOGO) es una imagen del
		// repositorio que no se compila en el binario.
		if strings.Contains(nombre, "3RD-PARTY") || strings.Contains(nombre, "THIRD-PARTY") || strings.Contains(nombre, "LOGO") {
			continue
		}
		if tipo := ClasificarTexto(texto); !slices.Contains(tipos, tipo) {
			tipos = append(tipos, tipo)
		}
	}
	return strings.Join(tipos, " AND "), strings.Join(textos, "\n\n")
}

type paqueteLock struct {
	Version      string            `json:"version"`
	License      json.RawMessage   `json:"license"`
	Dev          bool              `json:"dev"`
	Dependencies map[string]string `json:"dependencies"`
}

// licenciaDeclarada interpreta «license» como cadena u objeto {type}.
func licenciaDeclarada(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var o struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(raw, &o) == nil {
		return o.Type
	}
	return ""
}

func nombreNpm(clave string) string {
	if _, nombre, ok := strings.CutLast(clave, "node_modules/"); ok {
		return nombre
	}
	return clave
}

// LeerNpm lee un package-lock.json (v2 o v3). Incluye las dependencias de
// producción y, además, los paquetes de desarrollo cuyo código acaba en el
// paquete (por ejemplo el runtime de Svelte) junto con sus dependencias.
func LeerNpm(lock string, incluidosDeDesarrollo []string) ([]Componente, error) {
	b, err := os.ReadFile(lock) //nolint:gosec // archivo de bloqueo del repositorio
	if err != nil {
		return nil, err
	}
	var l struct {
		Packages map[string]paqueteLock `json:"packages"`
	}
	if err := json.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("%s: %w", lock, err)
	}
	base := filepath.Dir(lock)
	incluir := map[string]bool{}
	var pendientes []string
	for _, n := range incluidosDeDesarrollo {
		pendientes = append(pendientes, "node_modules/"+n)
	}
	for len(pendientes) > 0 {
		k := pendientes[0]
		pendientes = pendientes[1:]
		p, ok := l.Packages[k]
		if !ok || incluir[k] {
			continue
		}
		incluir[k] = true
		for dep := range p.Dependencies {
			anidada := k + "/node_modules/" + dep
			if _, ok := l.Packages[anidada]; ok {
				pendientes = append(pendientes, anidada)
			} else {
				pendientes = append(pendientes, "node_modules/"+dep)
			}
		}
	}
	var out []Componente
	for k, p := range l.Packages {
		if k == "" || !strings.Contains(k, "node_modules/") || (p.Dev && !incluir[k]) {
			continue
		}
		dir := filepath.Join(base, filepath.FromSlash(k))
		c := Componente{Nombre: nombreNpm(k), Version: p.Version, Ecosistema: "npm", Licencia: licenciaDeclarada(p.License), Texto: textoLicencia(dir)}
		if c.Licencia == "" {
			c.Licencia = licenciaPackageJSON(dir)
		}
		if c.Licencia == "" {
			c.Licencia = ClasificarTexto(c.Texto)
		}
		if c.Texto == "" {
			c.Texto = textoDeReferencia(c, autorPackageJSON(dir))
		}
		out = append(out, c)
	}
	return out, nil
}

func licenciaPackageJSON(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "package.json")) //nolint:gosec // dependencia local
	if err != nil {
		return ""
	}
	var p struct {
		License  json.RawMessage `json:"license"`
		Licenses []struct {
			Type string `json:"type"`
		} `json:"licenses"`
	}
	if json.Unmarshal(b, &p) != nil {
		return ""
	}
	if l := licenciaDeclarada(p.License); l != "" {
		return l
	}
	var tipos []string
	for _, x := range p.Licenses {
		tipos = append(tipos, x.Type)
	}
	return strings.Join(tipos, " OR ")
}

// LeerGo lista los módulos que se enlazan en el binario de escritorio de
// Windows y lee sus licencias de la caché de módulos, más la de Go.
func LeerGo(raiz string) ([]Componente, error) {
	cmd := exec.CommandContext(context.Background(), "go", "list", "-deps", "-f", "{{with .Module}}{{.Path}}\t{{.Version}}\t{{.Dir}}{{end}}", ".")
	cmd.Dir = raiz
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64")
	var salida, errores bytes.Buffer
	cmd.Stdout, cmd.Stderr = &salida, &errores
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, strings.TrimSpace(errores.String()))
	}
	vistos := map[string]bool{}
	var out []Componente
	sc := bufio.NewScanner(&salida)
	for sc.Scan() {
		campos := strings.Split(sc.Text(), "\t")
		if len(campos) != 3 || campos[0] == "diagramas" || vistos[campos[0]] {
			continue
		}
		vistos[campos[0]] = true
		licencia, texto := licenciasDeDir(campos[2])
		if licencia == "" {
			licencia = Desconocida
		}
		out = append(out, Componente{Nombre: campos[0], Version: campos[1], Ecosistema: "go", Licencia: licencia, Texto: texto})
	}
	goroot, version, err := entornoGo(raiz)
	if err != nil {
		return nil, err
	}
	texto := textoLicencia(goroot)
	out = append(out, Componente{Nombre: "Go (biblioteca estándar y runtime)", Version: version, Ecosistema: "go", Licencia: ClasificarTexto(texto), Texto: texto})
	return out, nil
}

func entornoGo(raiz string) (string, string, error) {
	cmd := exec.CommandContext(context.Background(), "go", "env", "GOROOT", "GOVERSION")
	cmd.Dir = raiz
	b, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("go env: %w", err)
	}
	return leerEntornoGo(string(b))
}

func leerEntornoGo(salida string) (string, string, error) {
	lineas := strings.Split(strings.TrimSpace(strings.ReplaceAll(salida, "\r\n", "\n")), "\n")
	if len(lineas) != 2 {
		return "", "", errors.New("go env: salida inesperada")
	}
	return lineas[0], lineas[1], nil
}

// IncluidosDeDesarrollo: paquetes de devDependencies del frontend cuyo código
// o CSS acaba en frontend/dist (runtime de Svelte y base de Tailwind).
var IncluidosDeDesarrollo = []string{"svelte", "tailwindcss"}

// Generar reúne Go, el frontend y los motores JS de raiz.
func Generar(raiz string) (Inventario, error) {
	inv := Inventario{Formato: 1}
	gos, err := LeerGo(raiz)
	if err != nil {
		return inv, err
	}
	inv.Componentes = append(inv.Componentes, gos...)
	vistos := map[string]bool{}
	for _, f := range []struct {
		lock    string
		incluir []string
	}{
		{filepath.Join(raiz, "frontend", "package-lock.json"), IncluidosDeDesarrollo},
		{filepath.Join(raiz, "motores", "js", "package-lock.json"), nil},
	} {
		cs, err := LeerNpm(f.lock, f.incluir)
		if err != nil {
			return inv, err
		}
		for _, c := range cs {
			if k := c.Nombre + "@" + c.Version; !vistos[k] {
				vistos[k] = true
				inv.Componentes = append(inv.Componentes, c)
			}
		}
	}
	inv.Ordenar()
	return inv, nil
}

func autorPackageJSON(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "package.json")) //nolint:gosec // dependencia local
	if err != nil {
		return ""
	}
	var p struct {
		Author json.RawMessage `json:"author"`
	}
	if json.Unmarshal(b, &p) != nil {
		return ""
	}
	var s string
	if json.Unmarshal(p.Author, &s) == nil {
		return s
	}
	var o struct {
		Name string `json:"name"`
	}
	if json.Unmarshal(p.Author, &o) == nil {
		return o.Name
	}
	return ""
}

// plantillas de las licencias permisivas habituales, para los paquetes que
// declaran su licencia en package.json sin incluir el archivo.
var plantillas = map[string]string{
	"MIT": `Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the "Software"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.`,
	"BSD-3-Clause": `Redistribution and use in source and binary forms, with or without modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this list of conditions and the following disclaimer.
2. Redistributions in binary form must reproduce the above copyright notice, this list of conditions and the following disclaimer in the documentation and/or other materials provided with the distribution.
3. Neither the name of the copyright holder nor the names of its contributors may be used to endorse or promote products derived from this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.`,
}

// textoDeReferencia compone el aviso de un paquete sin archivo de licencia a
// partir de la licencia declarada y su autor. Vacío si no hay plantilla: la
// prueba de compatibilidad lo señala.
func textoDeReferencia(c Componente, autor string) string {
	p, ok := plantillas[c.Licencia]
	if !ok {
		return ""
	}
	titular := autor
	if titular == "" {
		titular = "los autores de " + c.Nombre
	}
	return "Texto de referencia: el paquete " + c.Nombre + " " + c.Version + " declara la licencia " + c.Licencia +
		" en package.json y no incluye archivo de licencia.\n\nCopyright (c) " + titular + "\n\n" + p
}
