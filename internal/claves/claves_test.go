package claves

import (
	"bytes"
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/policy"
)

// Todas las claves de estas pruebas se generan en carpetas temporales y se
// borran con ellas. Las de producción son T001 y las genera el promotor.

func ahora() time.Time { return time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC) }

func generar(t *testing.T) Resultado {
	t.Helper()
	r, err := Generar(Opciones{Carpeta: filepath.Join(t.TempDir(), "claves"), Ahora: ahora})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func leerClavePrivada(t *testing.T, ruta string) ed25519.PrivateKey {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	bl, _ := pem.Decode(b)
	if bl == nil || bl.Type != "PRIVATE KEY" {
		t.Fatalf("%s no es PEM PKCS#8", ruta)
	}
	k, err := x509.ParsePKCS8PrivateKey(bl.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return k.(ed25519.PrivateKey)
}

// T001 y T027: dos pares distintos, con los cuatro archivos y la pública que
// coincide con la privada.
func TestGenerarCreaDosParesSeparados(t *testing.T) {
	r := generar(t)
	if r.Politica.ID != "politica-2026-12" {
		t.Fatalf("id %q", r.Politica.ID)
	}
	pol := leerClavePrivada(t, r.Politica.ArchivoPrivado)
	act := leerClavePrivada(t, r.Actualizador.ArchivoPrivado)
	if pol.Equal(act) {
		t.Fatal("la política y el actualizador comparten clave")
	}
	for _, c := range []struct {
		par  Par
		priv ed25519.PrivateKey
	}{{r.Politica, pol}, {r.Actualizador, act}} {
		raw, err := base64.StdEncoding.DecodeString(c.par.Base64)
		if err != nil || !c.priv.Public().(ed25519.PublicKey).Equal(ed25519.PublicKey(raw)) {
			t.Fatalf("la pública no corresponde a la privada: %v", err)
		}
		b, _ := os.ReadFile(c.par.ArchivoPublico)
		bl, _ := pem.Decode(b)
		if bl == nil || bl.Type != "PUBLIC KEY" {
			t.Fatal("el .pub no es PEM")
		}
	}
	// El resultado solo trae lo público: ni rastro de las privadas.
	for _, p := range []ed25519.PrivateKey{pol, act} {
		semilla := base64.StdEncoding.EncodeToString(p.Seed())
		resumen := strings.Join([]string{r.Carpeta, r.Politica.ID, r.Politica.Base64, r.Actualizador.Base64}, "|")
		if strings.Contains(resumen, semilla) {
			t.Fatal("el resultado contiene una clave privada")
		}
	}
	// La CLI de claves tampoco la imprime.
	var o, e bytes.Buffer
	Informar(&o, r)
	for _, p := range []ed25519.PrivateKey{pol, act} {
		if strings.Contains(o.String(), base64.StdEncoding.EncodeToString(p.Seed())) || strings.Contains(o.String(), "PRIVATE KEY") {
			t.Fatal("la salida imprime una clave privada")
		}
	}
	if !strings.Contains(o.String(), r.Politica.Base64) || !strings.Contains(o.String(), r.Actualizador.Base64) || e.Len() != 0 {
		t.Fatal("la salida debe mostrar las claves públicas")
	}
}

func TestGenerarEnCarpetaConAncestroGit(t *testing.T) {
	for nombre, preparar := range map[string]func(string){
		"directorio .git": func(raiz string) { _ = os.Mkdir(filepath.Join(raiz, ".git"), 0o700) },
		"archivo .git (copia de trabajo)": func(raiz string) {
			_ = os.WriteFile(filepath.Join(raiz, ".git"), []byte("gitdir: x"), 0o600)
		},
	} {
		t.Run(nombre, func(t *testing.T) {
			raiz := t.TempDir()
			preparar(raiz)
			for _, carpeta := range []string{raiz, filepath.Join(raiz, "a", "b")} {
				if _, err := Generar(Opciones{Carpeta: carpeta}); !errors.Is(err, ErrEnRepositorio) {
					t.Fatalf("%s: %v", carpeta, err)
				}
			}
			ents, _ := os.ReadDir(raiz)
			if len(ents) != 1 {
				t.Fatalf("no debía escribirse nada: %v", ents)
			}
		})
	}
}

// Nunca sobrescribe: ni con los cuatro archivos ni con uno solo ni con otro
// archivo de clave de la carpeta; y lo existente queda intacto.
func TestGenerarNoSobrescribe(t *testing.T) {
	r := generar(t)
	antes := map[string][]byte{}
	for _, n := range []string{ArchivoPoliticaPrivada, ArchivoPoliticaPublica, ArchivoActualizadorPriv, ArchivoActualizadorPublic} {
		antes[n], _ = os.ReadFile(filepath.Join(r.Carpeta, n))
	}
	if _, err := Generar(Opciones{Carpeta: r.Carpeta}); !errors.Is(err, ErrYaExisten) {
		t.Fatalf("segunda vez: %v", err)
	}
	for n, b := range antes {
		if d, _ := os.ReadFile(filepath.Join(r.Carpeta, n)); !bytes.Equal(d, b) {
			t.Fatalf("%s cambió", n)
		}
	}
	for _, existente := range []string{ArchivoActualizadorPublic, "otra.key", "copia.PEM"} {
		d := filepath.Join(t.TempDir(), "k")
		_ = os.MkdirAll(d, 0o700)
		_ = os.WriteFile(filepath.Join(d, existente), []byte("previo"), 0o600)
		if _, err := Generar(Opciones{Carpeta: d}); !errors.Is(err, ErrYaExisten) {
			t.Fatalf("%s: %v", existente, err)
		}
		if ents, _ := os.ReadDir(d); len(ents) != 1 {
			t.Fatalf("%s: se escribió algo: %v", existente, ents)
		}
	}
}

func TestGenerarRechazos(t *testing.T) {
	base := t.TempDir()
	for _, o := range []Opciones{
		{Carpeta: ""},
		{Carpeta: filepath.Join(base, "x"), IDPolitica: "con:dos puntos"},
		{Carpeta: filepath.Join(base, "x"), IDPolitica: "a,b"},
		{Carpeta: filepath.Join(base, "x"), IDPolitica: strings.Repeat("a", 60)},
	} {
		if _, err := Generar(o); err == nil {
			t.Errorf("%+v debía rechazarse", o)
		}
	}
	archivo := filepath.Join(base, "archivo")
	_ = os.WriteFile(archivo, []byte("x"), 0o600)
	if _, err := Generar(Opciones{Carpeta: archivo}); !errors.Is(err, ErrCarpeta) {
		t.Fatalf("archivo: %v", err)
	}
	if ents, _ := os.ReadDir(base); len(ents) != 1 {
		t.Fatalf("rechazos con restos: %v", ents)
	}
}

// Un id propio y el aleatorio inyectable.
func TestGenerarConIDPropio(t *testing.T) {
	r, err := Generar(Opciones{Carpeta: filepath.Join(t.TempDir(), "k"), IDPolitica: "2027-a"})
	if err != nil || r.Politica.ID != "2027-a" {
		t.Fatalf("%+v %v", r, err)
	}
}

// ComprobarProduccion: lo de prueba nunca entra en producción.
func TestComprobarProduccion(t *testing.T) {
	buenas := generar(t)
	otras := generar(t)
	pubPrueba, _ := ParDePrueba("politica")
	actPrueba, _ := ParDePrueba("actualizador")
	b64 := base64.StdEncoding.EncodeToString

	if err := ComprobarProduccion("", ""); err != nil {
		t.Fatalf("sin claves se permite el uso local: %v", err)
	}
	if err := ComprobarProduccion(buenas.Politica.ID+":"+buenas.Politica.Base64, buenas.Actualizador.Base64); err != nil {
		t.Fatalf("claves reales: %v", err)
	}
	// Rotación: dos claves de política.
	if err := ComprobarProduccion("nueva:"+buenas.Politica.Base64+",anterior:"+otras.Politica.Base64, buenas.Actualizador.Base64); err != nil {
		t.Fatalf("rotación: %v", err)
	}
	for nombre, c := range map[string]struct{ pol, act string }{
		"id de prueba":                     {"prueba:" + buenas.Politica.Base64, buenas.Actualizador.Base64},
		"id de prueba con mayúsculas":      {"PRUEBA-1:" + buenas.Politica.Base64, ""},
		"clave de prueba de la política":   {"real:" + b64(pubPrueba), ""},
		"clave de prueba del actualizador": {"real:" + buenas.Politica.Base64, b64(actPrueba)},
		"actualizador con id de prueba":    {"", "prueba-x:" + buenas.Actualizador.Base64},
		"política de prueba en rotación":   {"nueva:" + buenas.Politica.Base64 + ",vieja:" + b64(pubPrueba), ""},
	} {
		if err := ComprobarProduccion(c.pol, c.act); !errors.Is(err, ErrClavePrueba) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
	if err := ComprobarProduccion("p:"+buenas.Politica.Base64, buenas.Politica.Base64); !errors.Is(err, ErrMismaClave) {
		t.Errorf("misma clave: %v", err)
	}
	for _, mala := range [][2]string{{"sinid", ""}, {"k:corta", ""}, {"", "no-base64!"}, {"k:" + b64(make([]byte, 31)), ""}} {
		if err := ComprobarProduccion(mala[0], mala[1]); !errors.Is(err, ErrClaveNoValida) {
			t.Errorf("%v: %v", mala, err)
		}
	}
}

// El modo de prueba de Generar produce las claves deterministas que
// ComprobarProduccion rechaza.
func TestClavesDePruebaGeneradasSeRechazan(t *testing.T) {
	r, err := Generar(Opciones{Carpeta: filepath.Join(t.TempDir(), "k"), Prueba: true})
	if err != nil || !strings.HasPrefix(r.Politica.ID, IDPrefijoPrueba) {
		t.Fatalf("%+v %v", r, err)
	}
	if err = ComprobarProduccion(r.Politica.ID+":"+r.Politica.Base64, r.Actualizador.Base64); !errors.Is(err, ErrClavePrueba) {
		t.Fatalf("%v", err)
	}
	if _, err = Generar(Opciones{Carpeta: filepath.Join(t.TempDir(), "k"), Prueba: true, IDPolitica: "real"}); err == nil {
		t.Fatal("el modo de prueba exige el prefijo de prueba")
	}
}

// FirmarPolitica produce una firma que el verificador del producto acepta.
func TestFirmarPolitica(t *testing.T) {
	r := generar(t)
	dir := t.TempDir()
	pol := filepath.Join(dir, "diagramas-policy.json")
	_ = os.WriteFile(pol, []byte(`{"formato":1,"emitida":"2026-12-21T00:00:00Z","min_version":"1.0.0","avisos":[]}`), 0o600)
	sig, err := FirmarPolitica(r.Politica.ArchivoPrivado, pol)
	if err != nil || sig != pol+".sig" {
		t.Fatalf("%q %v", sig, err)
	}
	pub, _ := base64.StdEncoding.DecodeString(r.Politica.Base64)
	datos, _ := os.ReadFile(pol)
	firma, _ := os.ReadFile(sig)
	v := policy.NuevoVerificador(policy.ClavePublica{ID: r.Politica.ID, Clave: pub})
	if p, errV := v.Verificar(datos, firma); errV != nil || p.MinVersion != "1.0.0" || p.ClaveUsada != r.Politica.ID {
		t.Fatalf("no verifica: %+v %v", p, errV)
	}
	// Con la clave del actualizador la firma no verifica con la de la política.
	pubAct, _ := base64.StdEncoding.DecodeString(r.Actualizador.Base64)
	if _, err = FirmarPolitica(r.Actualizador.ArchivoPrivado, pol); err != nil {
		t.Fatal(err)
	}
	firma2, _ := os.ReadFile(sig)
	if _, err = v.Verificar(datos, firma2); err == nil {
		t.Fatal("la firma del actualizador no debe valer para la política")
	}
	if _, err = policy.NuevoVerificador(policy.ClavePublica{ID: "a", Clave: pubAct}).Verificar(datos, firma2); err != nil {
		t.Fatal(err)
	}
}

func TestFirmarPoliticaRechazos(t *testing.T) {
	r := generar(t)
	dir := t.TempDir()
	mala := filepath.Join(dir, "mala.json")
	_ = os.WriteFile(mala, []byte(`{"formato":99}`), 0o600)
	if _, err := FirmarPolitica(r.Politica.ArchivoPrivado, mala); err == nil {
		t.Fatal("una política inválida no se firma")
	}
	if _, err := os.Stat(mala + ".sig"); err == nil {
		t.Fatal("se escribió una firma de una política inválida")
	}
	ok := filepath.Join(dir, "ok.json")
	_ = os.WriteFile(ok, []byte(`{"formato":1,"emitida":"2026-12-21T00:00:00Z","min_version":"1.0.0","avisos":[]}`), 0o600)
	for _, clave := range []string{r.Politica.ArchivoPublico, filepath.Join(dir, "no-existe.key")} {
		if _, err := FirmarPolitica(clave, ok); err == nil {
			t.Errorf("%s no es una clave privada", clave)
		}
	}
	grande := filepath.Join(dir, "grande.json")
	_ = os.WriteFile(grande, bytes.Repeat([]byte("a"), policy.MaxBytes+1), 0o600)
	if _, err := FirmarPolitica(r.Politica.ArchivoPrivado, grande); err == nil {
		t.Fatal("más de 256 KB")
	}
}
