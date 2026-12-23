package preferences

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/validation"
)

func abrir(t *testing.T, ruta string) *Servicio {
	t.Helper()
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	s, err := Abrir(context.Background(), ruta, reloj)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Cerrar() })
	return s
}

func TestValoresIniciales(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	p, err := s.Obtener()
	if err != nil {
		t.Fatal(err)
	}
	if p.Idioma != "sistema" || p.Apariencia != "sistema" || p.Efectos != "automatico" || s.Ilegible() {
		t.Fatalf("iniciales %+v", p)
	}
}

func TestActualizarYPersistir(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	casos := []struct{ clave, valor string }{
		{"idioma", "fr"}, {"apariencia", "oscuro"}, {"efectos", "sin-efectos"},
	}
	for _, c := range casos {
		if _, err := s.Actualizar(c.clave, c.valor); err != nil {
			t.Fatalf("%s=%s: %v", c.clave, c.valor, err)
		}
	}
	s.Cerrar()
	s2 := abrir(t, ruta)
	p, _ := s2.Obtener()
	if p.Idioma != "fr" || p.Apariencia != "oscuro" || p.Efectos != "sin-efectos" {
		t.Fatalf("no persistido: %+v", p)
	}
}

func TestRechazos(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	casos := []struct{ clave, valor, codigo string }{
		{"idioma", "de", CodigoValorNoAdmitido},
		{"apariencia", "azul", CodigoValorNoAdmitido},
		{"efectos", "", CodigoValorNoAdmitido},
		{"zoom", "2", CodigoClaveDesconocida},
		{strings.Repeat("k", 65), "x", validation.CodigoTope},
		{"idioma", strings.Repeat("v", 4097), validation.CodigoTope},
	}
	for _, c := range casos {
		_, err := s.Actualizar(c.clave, c.valor)
		if !validation.Es(err, c.codigo) {
			t.Fatalf("%q=%q: %v, se esperaba %s", c.clave[:min(len(c.clave), 10)], c.valor[:min(len(c.valor), 10)], err, c.codigo)
		}
	}
	p, _ := s.Obtener()
	if p.Idioma != "sistema" || p.Apariencia != "sistema" || p.Efectos != "automatico" {
		t.Fatalf("un rechazo no debe cambiar nada: %+v", p)
	}
}

func TestClavesDesconocidasSeConservan(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	if _, err := s.base.DB().ExecContext(t.Context(), `INSERT INTO preferencias(clave, valor) VALUES ('futura', '42')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Actualizar("idioma", "en"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restablecer(); err != nil {
		t.Fatal(err)
	}
	var v string
	if err := s.base.DB().QueryRowContext(t.Context(), `SELECT valor FROM preferencias WHERE clave='futura'`).Scan(&v); err != nil || v != "42" {
		t.Fatalf("clave desconocida perdida: %v %q", err, v)
	}
}

func TestIlegibleNoEscribeYRestablece(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "preferencias.db")
	basura := []byte("contenido que no es SQLite y no debe tocarse jamás.")
	// T052 (R1-05): el historial de 002 vive en otra base del mismo directorio.
	historial := filepath.Join(dir, "historial.db")
	contenidoHistorial := []byte("historial de 002")
	if err := os.WriteFile(historial, contenidoHistorial, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, basura, 0o600); err != nil {
		t.Fatal(err)
	}
	s := abrir(t, ruta)
	if !s.Ilegible() {
		t.Fatal("debe quedar en estado Ilegible")
	}
	p, err := s.Obtener()
	if err != nil || p.Idioma != "sistema" {
		t.Fatalf("debe usar los valores iniciales: %+v %v", p, err)
	}
	if _, err := s.Actualizar("idioma", "en"); !validation.Es(err, CodigoSoloLectura) {
		t.Fatalf("Actualizar en Ilegible: %v", err)
	}
	datos, _ := os.ReadFile(ruta)
	if string(datos) != string(basura) {
		t.Fatal("el archivo ilegible no debe modificarse antes de restablecer")
	}
	if _, err := s.Restablecer(); err != nil {
		t.Fatalf("restablecer: %v", err)
	}
	if d, err := os.ReadFile(historial); err != nil || string(d) != string(contenidoHistorial) {
		t.Fatalf("restablecer las preferencias no debe tocar historial.db: %v", err)
	}
	if s.Ilegible() {
		t.Fatal("tras restablecer debe volver a Normal")
	}
	renombrado := filepath.Join(dir, "preferencias.db.ilegible-20261219T100000Z")
	if d, err := os.ReadFile(renombrado); err != nil || string(d) != string(basura) {
		t.Fatalf("el original debe conservarse como %s: %v", renombrado, err)
	}
	if _, err := s.Actualizar("idioma", "en"); err != nil {
		t.Fatalf("tras restablecer debe poder escribirse: %v", err)
	}
}

func TestResolucion(t *testing.T) {
	casos := []struct{ pref, sistema, esperado string }{
		{"sistema", "fr-FR", "fr"},
		{"sistema", "pt-BR", "pt"},
		{"sistema", "de-DE", "es"},
		{"sistema", "", "es"},
		{"en", "fr-FR", "en"},
	}
	for _, c := range casos {
		if got := ResolverIdioma(c.pref, c.sistema); got != c.esperado {
			t.Fatalf("ResolverIdioma(%q,%q)=%q", c.pref, c.sistema, got)
		}
	}
	if ResolverApariencia("sistema", true) != "oscuro" || ResolverApariencia("sistema", false) != "claro" || ResolverApariencia("claro", true) != "claro" {
		t.Fatal("ResolverApariencia")
	}
}

// 002 T041 (RF-002, RF-004, PAR-026): guardado automático y su intervalo.

func TestGuardadoAutomaticoInicialDesactivadoCadaTreintaSegundos(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	p, err := s.Obtener()
	if err != nil {
		t.Fatal(err)
	}
	if p.Autoguardado != "desactivado" || p.IntervaloGuardado != "30" {
		t.Fatalf("iniciales: %+v", p)
	}
	activo, intervalo := s.Autoguardado()
	if activo || intervalo != 30*time.Second {
		t.Fatalf("vigente: %v %v", activo, intervalo)
	}
}

func TestGuardadoAutomaticoSeActivaYCambiaDeIntervalo(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	for _, c := range [][2]string{{"autoguardado", "activado"}, {"intervaloGuardado", "120"}} {
		if _, err := s.Actualizar(c[0], c[1]); err != nil {
			t.Fatalf("%v: %v", c, err)
		}
	}
	activo, intervalo := s.Autoguardado()
	if !activo || intervalo != 120*time.Second {
		t.Fatalf("vigente: %v %v", activo, intervalo)
	}
	// Persiste tras reabrir.
	s.Cerrar()
	s2 := abrir(t, ruta)
	if activo, intervalo = s2.Autoguardado(); !activo || intervalo != 120*time.Second {
		t.Fatalf("tras reabrir: %v %v", activo, intervalo)
	}
	for _, i := range []string{"5", "10", "30", "60", "120"} {
		if err := Validar("intervaloGuardado", i); err != nil {
			t.Fatalf("%s s debe admitirse: %v", i, err)
		}
	}
}

func TestGuardadoAutomaticoRechazaValoresFueraDeRango(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	for _, c := range [][2]string{{"intervaloGuardado", "0"}, {"intervaloGuardado", "4"}, {"intervaloGuardado", "15"},
		{"intervaloGuardado", "121"}, {"intervaloGuardado", "-30"}, {"intervaloGuardado", "30s"}, {"autoguardado", "si"}, {"autoguardado", ""}} {
		if _, err := s.Actualizar(c[0], c[1]); !validation.Es(err, CodigoValorNoAdmitido) {
			t.Fatalf("%v: %v", c, err)
		}
	}
	activo, intervalo := s.Autoguardado()
	if activo || intervalo != 30*time.Second {
		t.Fatalf("un rechazo no cambia nada: %v %v", activo, intervalo)
	}
}

func TestRestablecerDevuelveElGuardadoAutomaticoAInicial(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	_, _ = s.Actualizar("autoguardado", "activado")
	_, _ = s.Actualizar("intervaloGuardado", "5")
	p, err := s.Restablecer()
	if err != nil || p.Autoguardado != "desactivado" || p.IntervaloGuardado != "30" {
		t.Fatalf("restablecido: %+v %v", p, err)
	}
}

func TestGuardadoAutomaticoIlegibleUsaIniciales(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	if err := os.WriteFile(ruta, []byte("no es sqlite, es basura suficiente para fallar"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := abrir(t, ruta)
	if activo, intervalo := s.Autoguardado(); activo || intervalo != 30*time.Second {
		t.Fatalf("ilegible: %v %v", activo, intervalo)
	}
}

// RF-018a: ajuste general de recálculo, por usuario y equipo.
func TestRecalculoGeneralInicialYValidacion(t *testing.T) {
	s := abrir(t, filepath.Join(t.TempDir(), "preferencias.db"))
	p, err := s.Obtener()
	if err != nil || p.RecalculoModo != "predeterminado" || p.RecalculoUmbral != "10" {
		t.Fatalf("iniciales: %+v %v", p, err)
	}
	for _, m := range []string{"predeterminado", "automatico", "manual"} {
		if err := Validar("recalculoModo", m); err != nil {
			t.Errorf("modo %q: %v", m, err)
		}
	}
	for _, u := range []string{"3", "5", "10", "15", "30", "60"} {
		if err := Validar("recalculoUmbral", u); err != nil {
			t.Errorf("umbral %q: %v", u, err)
		}
	}
	for _, c := range [][2]string{{"recalculoModo", ""}, {"recalculoModo", "auto"}, {"recalculoModo", "Manual"},
		{"recalculoUmbral", "0"}, {"recalculoUmbral", "4"}, {"recalculoUmbral", "61"}, {"recalculoUmbral", "10s"}, {"recalculoUmbral", ""}} {
		if err := Validar(c[0], c[1]); !validation.Es(err, CodigoValorNoAdmitido) {
			t.Errorf("%v: %v", c, err)
		}
	}
}

func TestRecalculoGeneralPersisteYSeRestablece(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	_, _ = s.Actualizar("recalculoModo", "manual")
	if _, err := s.Actualizar("recalculoUmbral", "60"); err != nil {
		t.Fatal(err)
	}
	s.Cerrar()
	s2 := abrir(t, ruta)
	if p, _ := s2.Obtener(); p.RecalculoModo != "manual" || p.RecalculoUmbral != "60" {
		t.Fatalf("no persistido: %+v", p)
	}
	if p, err := s2.Restablecer(); err != nil || p.RecalculoModo != "predeterminado" || p.RecalculoUmbral != "10" {
		t.Fatalf("restablecido: %+v %v", p, err)
	}
}

// RF-006 y RF-007: las opciones de arranque y de cierre conservan el
// comportamiento anterior por omisión y se guardan.
func TestInicioYCierre(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	p, _ := s.Obtener()
	if p.Inicio != "restaurar" || p.Cierre != "preguntar" {
		t.Fatalf("iniciales %+v", p)
	}
	for _, c := range [][2]string{{"inicio", "bienvenida"}, {"cierre", "silencioso"}} {
		if _, err := s.Actualizar(c[0], c[1]); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Actualizar("cierre", "descartar"); !validation.Es(err, CodigoValorNoAdmitido) {
		t.Fatalf("valor no admitido: %v", err)
	}
	s.Cerrar()
	s2 := abrir(t, ruta)
	if p, _ = s2.Obtener(); p.Inicio != "bienvenida" || p.Cierre != "silencioso" {
		t.Fatalf("no persistido: %+v", p)
	}
	if p, _ = s2.Restablecer(); p.Inicio != "restaurar" || p.Cierre != "preguntar" {
		t.Fatalf("restablecer: %+v", p)
	}
}

// RF-050: las reglas desactivadas se guardan por lenguaje y regla.
func TestReglasDesactivadas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	s := abrir(t, ruta)
	if err := s.FijarRegla("dbml", "DBML-TABLA-SIN-PK", false); err != nil {
		t.Fatal(err)
	}
	if err := s.FijarRegla("secuencias", "SEQ-FLECHA-NO-ADMITIDA", false); err != nil {
		t.Fatal(err)
	}
	if err := s.FijarRegla("secuencias", "SEQ-FLECHA-NO-ADMITIDA", true); err != nil {
		t.Fatal(err)
	}
	s.Cerrar()
	s2 := abrir(t, ruta)
	apagadas := s2.ReglasDesactivadas()
	if len(apagadas) != 1 || !apagadas["dbml/DBML-TABLA-SIN-PK"] {
		t.Fatalf("persistidas: %v", apagadas)
	}
	if _, err := s2.Restablecer(); err != nil {
		t.Fatal(err)
	}
	if len(s2.ReglasDesactivadas()) != 0 {
		t.Fatal("restablecer reactiva las reglas")
	}
	if err := s2.FijarRegla(strings.Repeat("x", MaxClave), "A", false); err == nil {
		t.Fatal("se admite una clave fuera de tope")
	}
}

// Con las preferencias ilegibles no se escribe ni se pierde nada.
func TestReglasConPreferenciasIlegibles(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	if err := os.WriteFile(ruta, []byte("esto no es una base de datos, ni se le parece"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := abrir(t, ruta)
	if err := s.FijarRegla("dbml", "DBML-TABLA-SIN-PK", false); !validation.Es(err, CodigoSoloLectura) {
		t.Fatalf("ilegible: %v", err)
	}
	if len(s.ReglasDesactivadas()) != 0 {
		t.Fatal("sin reglas apagadas")
	}
}
