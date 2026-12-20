package policy

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"diagramas/internal/validation"
)

// clave genera un par efímero en memoria. Ninguna clave de las pruebas se
// escribe en disco ni en el repositorio (T001 es reserva humana).
func clave(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

// firmada devuelve el JSON y su .sig en base64, como se publican.
func firmada(priv ed25519.PrivateKey, json string) ([]byte, []byte) {
	sig := ed25519.Sign(priv, []byte(json))
	return []byte(json), []byte(base64.StdEncoding.EncodeToString(sig) + "\n")
}

func politicaJSON(emitida, minima string) string {
	return `{"formato":1,"emitida":"` + emitida + `","min_version":"` + minima + `","avisos":[]}`
}

func TestVerificarAceptaClaveVigenteYAnterior(t *testing.T) {
	vigentePub, vigentePriv := clave(t)
	anteriorPub, anteriorPriv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "2026-b", Clave: vigentePub}, ClavePublica{ID: "2026-a", Clave: anteriorPub})

	for nombre, priv := range map[string]ed25519.PrivateKey{"2026-b": vigentePriv, "2026-a": anteriorPriv} {
		datos, sig := firmada(priv, politicaJSON("2026-12-01T00:00:00Z", "1.2.0"))
		p, err := v.Verificar(datos, sig)
		if err != nil {
			t.Fatalf("firma con %s: %v", nombre, err)
		}
		if p.ClaveUsada != nombre || p.MinVersion != "1.2.0" {
			t.Fatalf("política %+v", p)
		}
	}
}

func TestVerificarRechazaClaveDesconocidaYAlteracion(t *testing.T) {
	pub, priv := clave(t)
	_, ajena := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})

	datos, sig := firmada(ajena, politicaJSON("2026-12-01T00:00:00Z", "1.2.0"))
	if _, err := v.Verificar(datos, sig); !validation.Es(err, CodigoFirmaNoValida) {
		t.Fatalf("clave desconocida: %v", err)
	}
	datos, sig = firmada(priv, politicaJSON("2026-12-01T00:00:00Z", "1.2.0"))
	alterado := bytes.Replace(datos, []byte("1.2.0"), []byte("0.0.1"), 1)
	if _, err := v.Verificar(alterado, sig); !validation.Es(err, CodigoFirmaNoValida) {
		t.Fatalf("contenido alterado: %v", err)
	}
	if _, err := v.Verificar(datos, []byte("no-es-base64!")); !validation.Es(err, CodigoFirmaNoValida) {
		t.Fatalf("firma ilegible: %v", err)
	}
	if _, err := NuevoVerificador().Verificar(datos, sig); !validation.Es(err, CodigoFirmaNoValida) {
		t.Fatalf("sin claves debe rechazar: %v", err)
	}
}

func TestVerificarIgnoraCamposNuevosYRechazaTamano(t *testing.T) {
	pub, priv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})

	datos, sig := firmada(priv, `{"formato":1,"emitida":"2026-12-01T00:00:00Z","min_version":"1.0.0","avisos":[],"catalogo":"https://x","ejecutar":"rm"}`)
	if _, err := v.Verificar(datos, sig); err != nil {
		t.Fatalf("campos nuevos deben ignorarse (VAL-002): %v", err)
	}

	grande := `{"formato":1,"emitida":"2026-12-01T00:00:00Z","min_version":"1.0.0","relleno":"` + strings.Repeat("x", MaxBytes) + `"}`
	datos, sig = firmada(priv, grande)
	if _, err := v.Verificar(datos, sig); !validation.Es(err, CodigoTamano) {
		t.Fatalf("más de 256 KB (VAL-003): %v", err)
	}
}

func TestVerificarRechazaFormatoInvalido(t *testing.T) {
	pub, priv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	casos := map[string]string{
		"no JSON":         `no es json`,
		"sin mínima":      `{"formato":1,"emitida":"2026-12-01T00:00:00Z"}`,
		"mínima inválida": politicaJSON("2026-12-01T00:00:00Z", "1.x"),
		"sin emitida":     `{"formato":1,"min_version":"1.0.0"}`,
		"formato futuro":  `{"formato":2,"emitida":"2026-12-01T00:00:00Z","min_version":"1.0.0"}`,
	}
	for nombre, js := range casos {
		datos, sig := firmada(priv, js)
		if _, err := v.Verificar(datos, sig); !validation.Es(err, CodigoFormato) {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

// T037 (R2-35): los avisos tienen un tope de longitud y se reducen a texto
// plano; los tipos no previstos se descartan.
func TestAvisosAcotadosYTextoPlano(t *testing.T) {
	pub, priv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	largo := strings.Repeat("á", MaxTextoAviso+50)
	js := `{"formato":1,"emitida":"2026-12-01T00:00:00Z","min_version":"1.0.0","avisos":[` +
		`{"tipo":"seguridad","texto":"` + largo + `","versiones":"<1.0.0"},` +
		`{"tipo":"incompatibilidad","texto":"<b>hola</b>\u0007\nmundo"},` +
		`{"tipo":"publicidad","texto":"compra"}]}`
	datos, sig := firmada(priv, js)
	p, err := v.Verificar(datos, sig)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Avisos) != 2 {
		t.Fatalf("avisos %+v", p.Avisos)
	}
	if n := len([]rune(p.Avisos[0].Texto)); n != MaxTextoAviso {
		t.Fatalf("texto de %d caracteres", n)
	}
	if got := p.Avisos[1].Texto; got != "<b>hola</b> mundo" {
		t.Fatalf("texto sin controles: %q", got)
	}
}

func TestSemVer(t *testing.T) {
	casos := []struct {
		a, b string
		want int
	}{
		{"1.2.0-beta", "1.2.0", -1},
		{"1.2.0", "1.2.0-beta", 1},
		{"1.2.0-alpha", "1.2.0-beta", -1},
		{"1.2.0-beta.2", "1.2.0-beta.11", -1},
		{"1.2.0-beta", "1.2.0-beta.1", -1},
		{"1.10.0", "1.9.9", 1},
		{"v1.0.0", "1.0.0", 0},
		{"1.0.0+build.5", "1.0.0", 0},
		{"0.1.0", "1.0.0", -1},
	}
	for _, c := range casos {
		got, err := Comparar(c.a, c.b)
		if err != nil || got != c.want {
			t.Errorf("Comparar(%s, %s) = %d, %v; quiero %d", c.a, c.b, got, err, c.want)
		}
	}
	for _, malo := range []string{"", "1", "1.2", "1.2.x", "01.2.3", "1.2.3-", "1.2.3-beta..1"} {
		if _, err := ParsearVersion(malo); err == nil {
			t.Errorf("%q debería ser inválida", malo)
		}
	}
}

func vigente(t *testing.T, v *Verificador, priv ed25519.PrivateKey, emitida, minima string) Verificada {
	t.Helper()
	datos, sig := firmada(priv, politicaJSON(emitida, minima))
	p, err := v.VerificarArchivos(datos, sig)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAceptarMonotonia(t *testing.T) {
	pub, priv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	base := vigente(t, v, priv, "2026-12-10T00:00:00Z", "1.3.0")
	actual, err := Aceptar(nil, base, OrigenRed)
	if err != nil {
		t.Fatal(err)
	}
	if actual.Minima != "1.3.0" || actual.Origen != OrigenRed {
		t.Fatalf("estado %+v", actual)
	}

	anterior := vigente(t, v, priv, "2026-12-01T00:00:00Z", "1.4.0")
	if _, err = Aceptar(&actual, anterior, OrigenRed); !validation.Es(err, CodigoAnterior) {
		t.Fatalf("emitida anterior debe ignorarse: %v", err)
	}

	// T028: misma fecha de emisión y otro contenido se rechaza; idéntica no cambia nada.
	gemela := vigente(t, v, priv, "2026-12-10T00:00:00Z", "1.5.0")
	if _, err = Aceptar(&actual, gemela, OrigenImportada); !validation.Es(err, CodigoAnterior) {
		t.Fatalf("igual emitida y distinto contenido: %v", err)
	}
	if mismo, errM := Aceptar(&actual, base, OrigenImportada); errM != nil || mismo.Origen != OrigenRed {
		t.Fatalf("la misma política no cambia el estado: %+v, %v", mismo, errM)
	}

	// La mínima nunca baja, aunque la política sea más reciente.
	baja := vigente(t, v, priv, "2026-12-15T00:00:00Z", "1.0.0")
	nuevo, err := Aceptar(&actual, baja, OrigenRed)
	if err != nil {
		t.Fatal(err)
	}
	if nuevo.Minima != "1.3.0" || !nuevo.Emitida.Equal(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("la mínima bajó: %+v", nuevo)
	}
	sube := vigente(t, v, priv, "2026-12-16T00:00:00Z", "2.0.0-beta")
	nuevo, err = Aceptar(&nuevo, sube, OrigenRed)
	if err != nil || nuevo.Minima != "2.0.0-beta" {
		t.Fatalf("subida: %+v, %v", nuevo, err)
	}
}

// Una política antigua no caduca ni bloquea por sí sola (RF-074): solo cuenta
// la comparación de la versión instalada con la mínima.
func TestPoliticaAntiguaNoCaduca(t *testing.T) {
	pub, priv := clave(t)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	vieja := vigente(t, v, priv, "2020-01-01T00:00:00Z", "0.0.1")
	e, err := Aceptar(nil, vieja, OrigenInstalador)
	if err != nil {
		t.Fatal(err)
	}
	if Inferior("1.0.0", e.Minima) {
		t.Fatal("una política de 2020 con mínima 0.0.1 no debe restringir")
	}
}

func FuzzVerificar(f *testing.F) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	v := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	datos, sig := firmada(priv, politicaJSON("2026-12-01T00:00:00Z", "1.0.0"))
	f.Add(datos, sig)
	f.Add([]byte(`{}`), []byte(``))
	f.Fuzz(func(t *testing.T, d, s []byte) {
		p, err := v.Verificar(d, s)
		if err == nil && p.MinVersion == "" {
			t.Fatal("aceptada sin mínima")
		}
	})
}
