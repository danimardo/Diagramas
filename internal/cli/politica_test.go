package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"diagramas/internal/policy"
)

type politicaPrueba struct {
	pub  ed25519.PublicKey
	priv ed25519.PrivateKey
	ver  *policy.Verificador
}

func nuevaPoliticaPrueba(t *testing.T) politicaPrueba {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return politicaPrueba{pub, priv, policy.NuevoVerificador(policy.ClavePublica{ID: "k", Clave: pub})}
}

func (p politicaPrueba) firmar(emitida, minima string) (datos, firma []byte) {
	datos = []byte(fmt.Sprintf(`{"formato":1,"emitida":%q,"min_version":%q}`, emitida, minima))
	return datos, []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(p.priv, datos)))
}

// escribir deja la política y su firma en un archivo, como las entrega un
// equipo sin red.
func (p politicaPrueba) escribir(t *testing.T, emitida, minima string) string {
	t.Helper()
	datos, firma := p.firmar(emitida, minima)
	ruta := filepath.Join(t.TempDir(), "diagramas-policy.json")
	if err := os.WriteFile(ruta, datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta+".sig", firma, 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func (p politicaPrueba) gestor(t *testing.T, version string) *policy.Gestor {
	t.Helper()
	g, err := policy.AbrirGestor(t.TempDir(), p.ver, version)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// T005 · CA-075, CA-POLITICA-01.
func TestPolicyCheckImportYMinimaInferior(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	g := p.gestor(t, "1.5.0")
	env := Entorno{Politica: &PoliticaGestor{Gestor: g}}

	c, o, _ := ejecutar(t, env, "policy", "check")
	if c != 0 || !strings.Contains(o, "modo: normal") || !strings.Contains(o, "origen: ninguno") {
		t.Fatalf("check sin política: %d %q", c, o)
	}

	// Sin red: importar una política firmada que sube la mínima.
	c, o, e := ejecutar(t, env, "policy", "import", p.escribir(t, "2026-12-10T00:00:00Z", "1.1.0"))
	if c != 0 || !strings.Contains(o, "1.1.0") {
		t.Fatalf("import: %d %q %q", c, o, e)
	}
	c, o, _ = ejecutar(t, env, "policy", "check")
	if c != 0 || !strings.Contains(o, "modo: normal") || !strings.Contains(o, "minima: 1.1.0") || !strings.Contains(o, "origen: importada") {
		t.Fatalf("check tras importar: %d %q", c, o)
	}

	// Una mínima inferior, aunque sea posterior y firmada, no la reduce.
	c, _, _ = ejecutar(t, env, "policy", "import", p.escribir(t, "2026-12-20T00:00:00Z", "0.9.0"))
	if c != 0 {
		t.Fatalf("una mínima menor se acepta sin bajar la vigente: %d", c)
	}
	_, o, _ = ejecutar(t, env, "policy", "check")
	if !strings.Contains(o, "minima: 1.1.0") {
		t.Fatalf("la mínima bajó: %q", o)
	}
	// Una política anterior se rechaza.
	c, _, e = ejecutar(t, env, "policy", "import", p.escribir(t, "2026-12-01T00:00:00Z", "0.1.0"))
	if c != 1 || !strings.Contains(e, policy.CodigoAnterior) {
		t.Fatalf("anterior: %d %q", c, e)
	}
}

func TestPolicyImportRechazaFirmaInvalidaSinCambiarNada(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	ajena := nuevaPoliticaPrueba(t)
	g := p.gestor(t, "1.5.0")
	env := Entorno{Politica: &PoliticaGestor{Gestor: g}}
	if c, _, _ := ejecutar(t, env, "policy", "import", p.escribir(t, "2026-12-10T00:00:00Z", "1.1.0")); c != 0 {
		t.Fatal("importación previa")
	}
	c, o, e := ejecutar(t, env, "policy", "import", ajena.escribir(t, "2026-12-15T00:00:00Z", "9.0.0"))
	if c != 1 || o != "" || !strings.Contains(e, policy.CodigoFirmaNoValida) {
		t.Fatalf("firma ajena: %d %q %q", c, o, e)
	}
	if v := g.Vigente(); v == nil || v.Minima != "1.1.0" {
		t.Fatalf("la vigente cambió: %+v", v)
	}
	// Archivo ausente.
	c, _, e = ejecutar(t, env, "policy", "import", filepath.Join(t.TempDir(), "no-existe.json"))
	if c != 1 || !strings.Contains(e, policy.CodigoFormato) {
		t.Fatalf("ausente: %d %q", c, e)
	}
}

func TestPolicyRefreshDescargaSoloLaPolitica(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	datos, firma := p.firmar("2026-12-10T00:00:00Z", "1.2.0")
	var peticiones atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		peticiones.Add(1)
		switch r.URL.Path {
		case "/pol.json":
			_, _ = w.Write(datos)
		case "/pol.json.sig":
			_, _ = w.Write(firma)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	cliente := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} //nolint:gosec // servidor de prueba local

	g := p.gestor(t, "1.0.0")
	env := Entorno{Politica: &PoliticaGestor{Gestor: g, URL: srv.URL + "/pol.json", Cliente: cliente}}
	c, o, e := ejecutar(t, env, "policy", "refresh")
	if c != 0 || !strings.Contains(o, "1.2.0") {
		t.Fatalf("refresh: %d %q %q", c, o, e)
	}
	if peticiones.Load() != 2 {
		t.Fatalf("peticiones %d: solo la política y su firma", peticiones.Load())
	}
	if v := g.Vigente(); v == nil || v.Origen != policy.OrigenRed {
		t.Fatalf("vigente %+v", v)
	}

	// Sin dirección o sin red: POL-SIN-RED, código 1 y la mínima no cambia.
	env = Entorno{Politica: &PoliticaGestor{Gestor: g}}
	c, _, e = ejecutar(t, env, "policy", "refresh")
	if c != 1 || !strings.Contains(e, policy.CodigoSinRed) {
		t.Fatalf("sin dirección: %d %q", c, e)
	}
	srv.Close()
	env = Entorno{Politica: &PoliticaGestor{Gestor: g, URL: srv.URL + "/pol.json", Cliente: cliente}}
	c, _, e = ejecutar(t, env, "policy", "refresh")
	if c != 1 || !strings.Contains(e, policy.CodigoSinRed) || g.Vigente().Minima != "1.2.0" {
		t.Fatalf("sin red: %d %q %+v", c, e, g.Vigente())
	}
}

// T019 · RF-120, CA-POLITICA-01: tabla de órdenes por estado de política,
// por encima y por debajo de la mínima, y 2 antes que 4.
func TestTablaDeOrdenesPorEstadoDePolitica(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	casos := []struct {
		nombre  string
		version string
		minima  string
	}{
		{"por encima", "1.3.0", "1.1.0"},
		{"igual a la mínima", "1.1.0", "1.1.0"},
		{"por debajo", "1.0.0", "1.1.0"},
		{"beta de la mínima", "1.1.0-beta.1", "1.1.0"},
	}
	ordenes := []struct {
		args     []string
		siempre  bool // se atiende también por debajo de la mínima
		leeDisco bool
	}{
		{[]string{"help"}, true, false},
		{[]string{"version"}, true, false},
		{[]string{"policy", "check"}, true, false},
		{[]string{"policy", "refresh"}, true, false},
		{[]string{"diagnostico", "--out", "{salida}/diag.json"}, true, false},
		{[]string{"policy", "import", "{pol}"}, false, true},
		{[]string{"export", "{entrada}", "--out", "{salida}/o"}, false, true},
		{[]string{"convert", "{entrada}", "--to", "mermaid", "--out", "{salida}/o.mmd"}, false, true},
	}
	for _, c := range casos {
		restringido := policyInferior(c.version, c.minima)
		for _, o := range ordenes {
			t.Run(c.nombre+"/"+o.args[0]+" "+strings.Join(o.args[1:min(2, len(o.args))], " "), func(t *testing.T) {
				g := p.gestor(t, c.version)
				if _, err := g.Importar(mustFirmada(p, c.minima)); err != nil {
					t.Fatal(err)
				}
				dir := t.TempDir()
				entrada := filepath.Join(dir, "a.dbml")
				if err := os.WriteFile(entrada, []byte("Table t { id int }"), 0o600); err != nil {
					t.Fatal(err)
				}
				salida := filepath.Join(dir, "salida")
				args := make([]string, len(o.args))
				for i, a := range o.args {
					a = strings.ReplaceAll(a, "{entrada}", entrada)
					a = strings.ReplaceAll(a, "{salida}", salida)
					a = strings.ReplaceAll(a, "{pol}", p.escribir(t, "2026-12-11T00:00:00Z", c.minima))
					args[i] = a
				}
				code, _, errs := ejecutar(t, Entorno{Politica: &PoliticaGestor{Gestor: g}, Version: c.version}, args...)
				if restringido && !o.siempre {
					if code != CodigoPoliticaMin || !strings.Contains(errs, policy.CodigoRestringido) {
						t.Fatalf("por debajo de la mínima: %d %q", code, errs)
					}
					if _, err := os.Stat(salida); err == nil {
						t.Fatal("se escribió una salida por debajo de la mínima")
					}
					return
				}
				if code == CodigoPoliticaMin {
					t.Fatalf("la política no debía bloquear: %q", errs)
				}
			})
		}
	}
}

func policyInferior(v, m string) bool { return policy.Inferior(v, m) }

func mustFirmada(p politicaPrueba, minima string) (datos, firma []byte, origen policy.Origen) {
	d, f := p.firmar("2026-12-10T00:00:00Z", minima)
	return d, f, policy.OrigenInstalador
}

// 2 antes que 4: los argumentos se validan antes de la política.
func TestParametrosInvalidosGanaAlCodigoDePolitica(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	g := p.gestor(t, "1.0.0")
	if _, err := g.Importar(mustFirmada(p, "1.1.0")); err != nil {
		t.Fatal(err)
	}
	env := Entorno{Politica: &PoliticaGestor{Gestor: g}}
	if c, _, _ := ejecutar(t, env, "export", "a.dbml", "--out", "o", "--strict", "--allow-partial"); c != 2 {
		t.Fatalf("2 antes que 4: %d", c)
	}
	if c, _, _ := ejecutar(t, env, "db", "inspect"); c != 2 {
		t.Fatalf("reservada: %d", c)
	}
	if c, _, _ := ejecutar(t, env, "export", "a.dbml", "--out", "o"); c != 4 {
		t.Fatalf("válida pero bloqueada: %d", c)
	}
}

// Convertir no contacta servidores ni actualiza la aplicación (CA-075).
type politicaContador struct {
	Politica
	refrescos atomic.Int32
}

func (p *politicaContador) Refrescar(ctx context.Context) (policy.Vigente, error) {
	p.refrescos.Add(1)
	return p.Politica.Refrescar(ctx)
}

func TestConvertirNoRefrescaLaPolitica(t *testing.T) {
	p := nuevaPoliticaPrueba(t)
	cont := &politicaContador{Politica: &PoliticaGestor{Gestor: p.gestor(t, "1.0.0")}}
	ejecutar(t, Entorno{Politica: cont}, "export", filepath.Join(t.TempDir(), "x.dbml"), "--out", t.TempDir())
	ejecutar(t, Entorno{Politica: cont}, "convert", filepath.Join(t.TempDir(), "x.puml"), "--to", "mermaid", "--out", filepath.Join(t.TempDir(), "o.mmd"))
	if cont.refrescos.Load() != 0 {
		t.Fatal("convertir no debe contactar servidores")
	}
}
