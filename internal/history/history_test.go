package history

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T005: almacén de contenidos deduplicados, clases de punto y protección
// de borradores, puntos manuales y de emergencia (data-model.md de 002).

func nuevo(t *testing.T, l Limites) (*Historial, *clock.Fijo, *storage.Base) {
	t.Helper()
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	h := Nuevo(b.DB(), reloj, l)
	if err := h.RegistrarDocumento(t.Context(), "d1"); err != nil {
		t.Fatal(err)
	}
	return h, reloj, b
}

func TestContenidoDeduplicadoConSHA256(t *testing.T) {
	h, _, b := nuevo(t, LimitesIniciales())
	datos := []byte("Table clientes {\n  id integer [pk]\n}\n")
	h1, err := h.GuardarContenido(t.Context(), datos)
	if err != nil {
		t.Fatal(err)
	}
	suma := sha256.Sum256(datos)
	if h1 != hex.EncodeToString(suma[:]) {
		t.Fatalf("hash %s no es el SHA-256 del contenido", h1)
	}
	h2, err := h.GuardarContenido(t.Context(), datos)
	if err != nil || h2 != h1 {
		t.Fatalf("el mismo contenido debe dar el mismo hash: %s %v", h2, err)
	}
	var n int
	if err = b.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM contenido`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("contenido duplicado: %d %v", n, err)
	}
	leido, err := h.LeerContenido(t.Context(), h1)
	if err != nil || !bytes.Equal(leido, datos) {
		t.Fatalf("lectura: %q %v", leido, err)
	}
}

func TestContenidoInmutableDetectaAlteracion(t *testing.T) {
	h, _, b := nuevo(t, LimitesIniciales())
	hash, err := h.GuardarContenido(t.Context(), []byte("original"))
	if err != nil {
		t.Fatal(err)
	}
	otro, err := comprimir([]byte("alterado"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.DB().ExecContext(t.Context(), `UPDATE contenido SET datos = ? WHERE hash = ?`, otro, hash); err != nil {
		t.Fatal(err)
	}
	if _, err = h.LeerContenido(t.Context(), hash); !validation.Es(err, CodigoContenidoDanado) {
		t.Fatalf("un contenido alterado debe rechazarse con %s: %v", CodigoContenidoDanado, err)
	}
}

func TestClasesDePunto(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	for _, c := range []Clase{Automatico, Borrador, Manual, Emergencia} {
		if _, err := h.CrearPunto(t.Context(), "d1", []byte("v-"+string(c)), c, ""); err != nil {
			t.Fatalf("clase %s: %v", c, err)
		}
	}
	if _, err := h.CrearPunto(t.Context(), "d1", []byte("x"), Clase("otra"), ""); !validation.Es(err, CodigoClaseNoValida) {
		t.Fatalf("clase no válida: %v", err)
	}
	puntos, err := h.Puntos(t.Context(), "d1")
	if err != nil || len(puntos) != 4 {
		t.Fatalf("puntos: %d %v", len(puntos), err)
	}
}

func TestPuntoManualSinDuplicarContenido(t *testing.T) {
	h, _, b := nuevo(t, LimitesIniciales())
	datos := []byte("mismo contenido")
	if _, err := h.CrearPunto(t.Context(), "d1", datos, Automatico, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := h.CrearPunto(t.Context(), "d1", datos, Manual, "antes de importar"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := b.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM contenido`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("el punto manual no debe duplicar el contenido: %d %v", n, err)
	}
}

func TestProtegidosNoSePurganAutomaticamente(t *testing.T) {
	l := LimitesIniciales()
	l.VersionesPorDocumento = 2
	h, reloj, _ := nuevo(t, l)
	for i, c := range []Clase{Borrador, Manual, Emergencia} {
		if _, err := h.CrearPunto(t.Context(), "d1", []byte{byte(i)}, c, ""); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 5 {
		reloj.Avanzar(time.Minute)
		if _, err := h.CrearPunto(t.Context(), "d1", []byte{byte(10 + i)}, Automatico, ""); err != nil {
			t.Fatal(err)
		}
	}
	reloj.Avanzar(200 * 24 * time.Hour) // todo supera los 90 días
	informe, err := h.Purgar(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	puntos, _ := h.Puntos(t.Context(), "d1")
	quedan := map[Clase]int{}
	for _, p := range puntos {
		quedan[p.Clase]++
	}
	if quedan[Borrador] != 1 || quedan[Manual] != 1 || quedan[Emergencia] != 1 {
		t.Fatalf("los protegidos deben quedar: %v", quedan)
	}
	if quedan[Automatico] != 0 || informe.Purgados != 5 {
		t.Fatalf("los automáticos caducados deben purgarse: %v, informe %+v", quedan, informe)
	}
	if !informe.SoloProtegidos {
		t.Fatal("si solo quedan protegidos por encima del límite debe avisarse (CA-009)")
	}
	// Eliminación expresa: un punto protegido sí se borra.
	for _, p := range puntos {
		if p.Clase == Manual {
			if err := h.EliminarPunto(t.Context(), p.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	puntos, _ = h.Puntos(t.Context(), "d1")
	if len(puntos) != 2 {
		t.Fatalf("la eliminación expresa debe borrar el punto manual: %d", len(puntos))
	}
}

func TestContenidoHuerfanoSeLibera(t *testing.T) {
	l := LimitesIniciales()
	l.VersionesPorDocumento = 1
	h, reloj, b := nuevo(t, l)
	for i := range 3 {
		reloj.Avanzar(time.Minute)
		if _, err := h.CrearPunto(t.Context(), "d1", []byte{byte(i)}, Automatico, ""); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := h.Purgar(t.Context()); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := b.DB().QueryRowContext(t.Context(), `SELECT count(*) FROM contenido`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("solo debe quedar el contenido referenciado: %d %v", n, err)
	}
}

func TestPuntoPorIdentificador(t *testing.T) {
	h, _, _ := nuevo(t, LimitesIniciales())
	p, err := h.CrearPunto(t.Context(), "d1", []byte("texto"), Manual, "antes de renombrar")
	if err != nil {
		t.Fatal(err)
	}
	q, err := h.Punto(t.Context(), p.ID)
	if err != nil || q.DocumentoID != "d1" || q.Etiqueta != "antes de renombrar" || q.ContenidoSHA != p.ContenidoSHA {
		t.Fatalf("%+v %v", q, err)
	}
	if _, err = h.Punto(t.Context(), "no-existe"); !validation.Es(err, CodigoPuntoDesconocido) {
		t.Fatalf("desconocido: %v", err)
	}
}
