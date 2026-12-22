package services

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"

	"diagramas/internal/updates"
)

// anfitrionFalso cumple updater.Host sin aplicación: con WindowNone nunca se
// abre ventana y Restart no se ejerce aquí (lanzaría el ayudante).
type anfitrionFalso struct{}

func (anfitrionFalso) Emit(string, ...any) bool                              { return true }
func (anfitrionFalso) OnEvent(string, func(any)) func()                      { return func() {} }
func (anfitrionFalso) OpenWindow(updater.WindowOptions) updater.WindowHandle { return nil }
func (anfitrionFalso) Quit()                                                 {}

type publicacion struct {
	version, canal string
	paquete        []byte
	firma          []byte // nil: sin firma; se firma el SHA-256 del paquete
	soloResumen    bool
	colgar         bool
}

// servidorActualizaciones sirve manifiestos y paquetes desde 127.0.0.1.
func servidorActualizaciones(t *testing.T, pubs map[string]publicacion) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	for canal, p := range pubs {
		suma := sha256.Sum256(p.paquete)
		art := map[string]any{
			"url": "/paquetes/" + canal + "/diagramas.exe", "filename": "diagramas.exe",
			"size": len(p.paquete), "platform": runtime.GOOS, "arch": runtime.GOARCH,
			"digestAlgo": "sha256", "digest": base64.StdEncoding.EncodeToString(suma[:]),
		}
		if p.firma != nil && !p.soloResumen {
			art["signatureAlgo"] = "ed25519"
			art["signature"] = base64.StdEncoding.EncodeToString(p.firma)
		}
		m, _ := json.Marshal(map[string]any{"schemaVersion": 1, "version": p.version, "channel": p.canal, "notes": "Notas " + p.version, "artifacts": []any{art}})
		mux.HandleFunc("/updates/"+runtime.GOOS+"/"+runtime.GOARCH+"/"+canal+".json", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(m) })
		mux.HandleFunc("/paquetes/"+canal+"/diagramas.exe", func(w http.ResponseWriter, r *http.Request) {
			if p.colgar {
				<-r.Context().Done()
				return
			}
			_, _ = w.Write(p.paquete)
		})
	}
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func actualizadorDePrueba(t *testing.T, s *httptest.Server, pub ed25519.PublicKey, canal updates.Canal) *updates.Actualizador {
	t.Helper()
	f, err := NuevaFuenteWails(updater.New(anfitrionFalso{}), ConfigActualizador{
		URL: s.URL + "/updates/{{platform}}/{{arch}}/{{channel}}.json", ClavePublica: pub, Version: "1.0.0", Cliente: s.Client(),
	})
	if err != nil {
		t.Fatal(err)
	}
	return updates.Nuevo(updates.Opciones{
		Version: "1.0.0", Fuente: f,
		Preferencias:  func() updates.Preferencias { return updates.Preferencias{Canal: canal} },
		PrimerByte:    300 * time.Millisecond,
		SinDatos:      300 * time.Millisecond,
		EntreIntentos: 10 * time.Millisecond,
	})
}

func firmar(priv ed25519.PrivateKey, paquete []byte) []byte {
	suma := sha256.Sum256(paquete)
	return ed25519.Sign(priv, suma[:])
}

func TestActualizadorWailsFirmaValidaQuedaLista(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	paquete := []byte("binario de prueba 1.1.0")
	s := servidorActualizaciones(t, map[string]publicacion{"estable": {version: "1.1.0", canal: "estable", paquete: paquete, firma: firmar(priv, paquete)}})
	a := actualizadorDePrueba(t, s, pub, updates.CanalEstable)
	if err := a.Buscar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if e := a.Estado(); e.Estado != updates.EstadoLista || e.Version != "1.1.0" || e.Notas != "Notas 1.1.0" {
		t.Fatalf("estado %+v", e)
	}
}

// OUT-013 y UI-TEST-060: una firma de otra clave se rechaza, el paquete se
// descarta y no se reintenta.
func TestActualizadorWailsFirmaAjenaRechazada(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	_, ajena, _ := ed25519.GenerateKey(rand.Reader)
	paquete := []byte("binario alterado")
	s := servidorActualizaciones(t, map[string]publicacion{"estable": {version: "1.1.0", canal: "estable", paquete: paquete, firma: firmar(ajena, paquete)}})
	a := actualizadorDePrueba(t, s, pub, updates.CanalEstable)
	if err := a.Buscar(t.Context()); !updates.EsCodigo(err, updates.CodigoFirma) {
		t.Fatalf("error %v", err)
	}
	if e := a.Estado(); e.Estado != updates.EstadoFallo || e.Error != updates.CodigoFirma || e.Intentos != 1 {
		t.Fatalf("estado %+v", e)
	}
}

// T025: el adaptador exige firma; una publicación solo con resumen se rechaza
// antes de descargar.
func TestActualizadorWailsSoloResumenRechazado(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	paquete := []byte("x")
	s := servidorActualizaciones(t, map[string]publicacion{"estable": {version: "1.1.0", canal: "estable", paquete: paquete, firma: firmar(priv, paquete), soloResumen: true}})
	a := actualizadorDePrueba(t, s, pub, updates.CanalEstable)
	if err := a.Buscar(t.Context()); !updates.EsCodigo(err, updates.CodigoFirma) {
		t.Fatalf("error %v", err)
	}
	if e := a.Estado(); e.Intentos != 0 {
		t.Fatalf("no debía descargarse: %+v", e)
	}
}

// CA-016-A: descarga interrumpida (sin primer byte) dos veces y después fallo
// explicado; la versión instalada no cambia.
func TestActualizadorWailsDescargaColgada(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	paquete := []byte("x")
	s := servidorActualizaciones(t, map[string]publicacion{"estable": {version: "1.1.0", canal: "estable", paquete: paquete, firma: firmar(priv, paquete), colgar: true}})
	a := actualizadorDePrueba(t, s, pub, updates.CanalEstable)
	ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancelar()
	if err := a.Buscar(ctx); !updates.EsCodigo(err, updates.CodigoRed) {
		t.Fatalf("error %v", err)
	}
	if e := a.Estado(); e.Intentos != 2 || e.Estado != updates.EstadoFallo {
		t.Fatalf("estado %+v", e)
	}
}

// T030: en el canal preliminar sin manifiesto (404) se vuelve a estable.
func TestActualizadorWailsPreliminarVuelveAEstable(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	paquete := []byte("estable 1.2.0")
	s := servidorActualizaciones(t, map[string]publicacion{"estable": {version: "1.2.0", canal: "estable", paquete: paquete, firma: firmar(priv, paquete)}})
	a := actualizadorDePrueba(t, s, pub, updates.CanalPreliminar)
	if err := a.Buscar(t.Context()); err != nil {
		t.Fatal(err)
	}
	if e := a.Estado(); e.Version != "1.2.0" || e.Estado != updates.EstadoLista {
		t.Fatalf("estado %+v", e)
	}
}

func TestActualizadorSinClaveNoSeCrea(t *testing.T) {
	if _, err := NuevaFuenteWails(updater.New(anfitrionFalso{}), ConfigActualizador{URL: "https://127.0.0.1/x.json", Version: "1.0.0"}); err == nil {
		t.Fatal("sin clave pública el actualizador no se configura (fail closed)")
	}
}

// T026: antes de reiniciar se guarda la copia del ejecutable anterior; si el
// reinicio falla no queda nada pendiente, y sin copia no se reinicia.
func TestInstalarGuardaCopiaYLaLimpiaSiFallaElReinicio(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "Diagramas.exe")
	if err := os.WriteFile(exe, []byte("EXE 1.0.0"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec := &updates.Recuperador{Dir: filepath.Join(dir, "datos", "actualizacion")}
	f := &FuenteWails{rec: rec, ejecutable: exe, actual: "1.0.0", nueva: "1.1.0"}
	reinicios := 0
	f.reiniciar = func(context.Context) error {
		reinicios++
		p, ok, _ := rec.Pendiente()
		if !ok || p.VersionAnterior != "1.0.0" || p.VersionNueva != "1.1.0" {
			t.Errorf("al reiniciar debía haber una copia pendiente: %+v %v", p, ok)
		}
		return errors.New("el ayudante no arrancó")
	}
	if err := f.Instalar(t.Context()); err == nil || reinicios != 1 {
		t.Fatalf("debía devolver el fallo del reinicio: %v (%d)", err, reinicios)
	}
	if _, ok, _ := rec.Pendiente(); ok {
		t.Fatal("tras un reinicio fallido no debe quedar nada pendiente")
	}
	// Sin ejecutable que copiar no se reinicia.
	f2 := &FuenteWails{rec: rec, ejecutable: filepath.Join(dir, "no-existe.exe"), actual: "1.0.0", nueva: "1.1.0"}
	f2.reiniciar = func(context.Context) error { t.Error("no debe reiniciar sin copia"); return nil }
	if err := f2.Instalar(t.Context()); err == nil {
		t.Fatal("sin copia del anterior no se instala")
	}
}
