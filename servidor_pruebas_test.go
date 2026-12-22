//go:build server

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// T049 (R1-29): la server build de pruebas solo atiende a quien presenta el
// secreto de la ejecución y viene del origen de la prueba.
func TestProteccionServidorPruebas(t *testing.T) {
	const secreto = "s3cr3t0-de-prueba-0123456789abcdef"
	const origen = "http://127.0.0.1:34115"
	h := proteger(secreto, origen)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	pedir := func(url string, cabeceras map[string]string, cookie *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		for k, v := range cabeceras {
			r.Header.Set(k, v)
		}
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	if w := pedir("/", nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("sin secreto: %d, se esperaba 403", w.Code)
	}
	if w := pedir("/?secreto=otro", nil, nil); w.Code != http.StatusForbidden {
		t.Fatalf("secreto erróneo: %d, se esperaba 403", w.Code)
	}

	canje := pedir("/?secreto="+secreto, nil, nil)
	if canje.Code != http.StatusSeeOther {
		t.Fatalf("canje del secreto: %d, se esperaba 303", canje.Code)
	}
	cookies := canje.Result().Cookies()
	if len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie de sesión incorrecta: %+v", cookies)
	}

	if w := pedir("/wails/runtime", nil, cookies[0]); w.Code != http.StatusOK {
		t.Fatalf("con cookie: %d, se esperaba 200", w.Code)
	}
	if w := pedir("/wails/runtime", map[string]string{"Origin": "http://evil.example"}, cookies[0]); w.Code != http.StatusForbidden {
		t.Fatalf("otro origen: %d, se esperaba 403", w.Code)
	}
	if w := pedir("/wails/runtime", map[string]string{"Origin": origen}, cookies[0]); w.Code != http.StatusOK {
		t.Fatalf("origen de la prueba: %d, se esperaba 200", w.Code)
	}
}

func TestSecretoObligatorio(t *testing.T) {
	if _, err := secretoDeEntorno(""); err == nil {
		t.Fatal("sin DIAGRAMAS_SECRETO la server build no debe arrancar")
	}
	if _, err := secretoDeEntorno("corto"); err == nil {
		t.Fatal("un secreto corto debe rechazarse")
	}
}

// T039: la server build simula una segunda instancia con un archivo en la
// carpeta de datos de la prueba (la instancia única nativa no existe aquí).
func TestLeerSegundaInstancia(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "segunda-instancia.json")

	if _, ok := leerSegundaInstancia(ruta); ok {
		t.Fatal("sin archivo no hay segunda instancia")
	}
	if err := os.WriteFile(ruta, []byte("no es json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := leerSegundaInstancia(ruta); ok {
		t.Fatal("un JSON inválido se ignora")
	}
	if err := os.WriteFile(ruta, []byte(`{"args":["a.dbml","b.mmd"],"dir":"C:/x","extra":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := leerSegundaInstancia(ruta); ok {
		t.Fatal("campos desconocidos se rechazan")
	}
	if err := os.WriteFile(ruta, []byte(`{"args":["a.dbml","b.mmd"],"dir":"C:/x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	s, ok := leerSegundaInstancia(ruta)
	if !ok || len(s.Args) != 2 || s.Dir != "C:/x" {
		t.Fatalf("lectura %+v %v", s, ok)
	}
}

// UI-TEST-009: la interrupción simulada se pide con interrupcion-simulada.json.
func TestLeerInterrupcion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "interrupcion-simulada.json")
	if _, ok := leerInterrupcion(ruta); ok {
		t.Fatal("sin archivo no hay interrupción")
	}
	for _, malo := range []string{"x", `{}`, `{"carpeta":"C:/p","extra":1}`} {
		if err := os.WriteFile(ruta, []byte(malo), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, ok := leerInterrupcion(ruta); ok {
			t.Fatalf("%q debe ignorarse", malo)
		}
	}
	if err := os.WriteFile(ruta, []byte(`{"carpeta":"C:/p"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if s, ok := leerInterrupcion(ruta); !ok || s.Carpeta != "C:/p" {
		t.Fatalf("lectura %+v %v", s, ok)
	}
}
