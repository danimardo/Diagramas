//go:build server

package main

import (
	"net/http"
	"net/http/httptest"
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
