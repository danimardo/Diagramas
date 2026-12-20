package fetch

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// Todas las pruebas usan un servidor TLS local (httptest); ninguna sale a
// Internet.
func servidor(t *testing.T, h http.HandlerFunc) (*httptest.Server, Opciones) {
	t.Helper()
	s := httptest.NewTLSServer(h)
	t.Cleanup(s.Close)
	return s, Opciones{Cliente: s.Client()}
}

func TestDescargaPoliticaYFirma(t *testing.T) {
	s, op := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/diagramas-policy.json":
			_, _ = w.Write([]byte(`{"formato":1}`))
		case "/diagramas-policy.json.sig":
			_, _ = w.Write([]byte("Zmlyb WE="))
		default:
			http.NotFound(w, r)
		}
	})
	datos, firma, err := Descargar(t.Context(), s.URL+"/diagramas-policy.json", op)
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != `{"formato":1}` || string(firma) != "Zmlyb WE=" {
		t.Fatalf("datos %q firma %q", datos, firma)
	}
}

func TestSoloHTTPS(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{}")) }))
	defer s.Close()
	if _, _, err := Descargar(t.Context(), s.URL+"/p.json", Opciones{Cliente: s.Client()}); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("http debe rechazarse: %v", err)
	}
}

func TestTamanoMaximo(t *testing.T) {
	s, op := servidor(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("x", policy.MaxBytes+1)))
	})
	if _, _, err := Descargar(t.Context(), s.URL+"/p.json", op); !validation.Es(err, policy.CodigoTamano) {
		t.Fatalf("más de 256 KB: %v", err)
	}
}

func TestPlazoYSinRed(t *testing.T) {
	s, op := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(5 * time.Second):
		}
	})
	op.Plazo = 100 * time.Millisecond
	if _, _, err := Descargar(t.Context(), s.URL+"/p.json", op); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("plazo: %v", err)
	}
	if _, _, err := Descargar(t.Context(), "https://127.0.0.1:1/p.json", op); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("sin red: %v", err)
	}
	s404, op404 := servidor(t, http.NotFound)
	if _, _, err := Descargar(t.Context(), s404.URL+"/p.json", op404); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("404: %v", err)
	}
}

func TestRedireccionesAcotadas(t *testing.T) {
	var s *httptest.Server
	s, op := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, s.URL+r.URL.Path+"x", http.StatusFound)
	})
	if _, _, err := Descargar(t.Context(), s.URL+"/p.json", op); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("bucle de redirecciones: %v", err)
	}
	plano := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("{}")) }))
	defer plano.Close()
	s2, op2 := servidor(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plano.URL+"/p.json", http.StatusFound)
	})
	if _, _, err := Descargar(t.Context(), s2.URL+"/p.json", op2); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("redirección a http: %v", err)
	}
}
