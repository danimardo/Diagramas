package logging

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/clock"
)

func leerEventos(t *testing.T, dir string) []map[string]any {
	t.Helper()
	nombres, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	sort.Strings(nombres)
	var eventos []map[string]any
	for _, n := range nombres {
		f, err := os.Open(n)
		if err != nil {
			t.Fatal(err)
		}
		s := bufio.NewScanner(f)
		s.Buffer(make([]byte, 1<<20), 1<<20)
		for s.Scan() {
			var m map[string]any
			if err := json.Unmarshal(s.Bytes(), &m); err != nil {
				t.Fatalf("línea no JSON %q: %v", s.Text(), err)
			}
			eventos = append(eventos, m)
		}
		f.Close()
	}
	return eventos
}

func nuevo(t *testing.T, mod func(*Opciones)) (*Registrador, *clock.Fijo, string) {
	t.Helper()
	dir := t.TempDir()
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	op := Opciones{Dir: dir, Reloj: reloj, Depuracion: true, Personal: `C:\Users\ana`}
	if mod != nil {
		mod(&op)
	}
	r, err := Nuevo(op)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Cerrar() })
	return r, reloj, dir
}

func TestEventoDelCatalogo(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	r.Registrar("ARR-INICIO", "op-1", Campos{"version": "0.1.0", "depuracion": true})
	r.Cerrar()
	ev := leerEventos(t, dir)
	if len(ev) != 1 {
		t.Fatalf("eventos %v", ev)
	}
	e := ev[0]
	if e["codigo"] != "ARR-INICIO" || e["nivel"] != "INFO" || e["operacion"] != "op-1" || e["instante"] != "2026-12-19T10:00:00Z" {
		t.Fatalf("evento %v", e)
	}
	campos := e["campos"].(map[string]any)
	if campos["version"] != "0.1.0" || campos["depuracion"] != true {
		t.Fatalf("campos %v", campos)
	}
}

func TestCodigoDesconocidoSeSustituye(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	r.Registrar("XYZ-NO-EXISTE", "", Campos{"secreto": "contenido del usuario"})
	r.Registrar("ARR-INICIO", "", Campos{"version": "0.1.0", "ruta": `C:\Users\ana\x`})
	r.Cerrar()
	ev := leerEventos(t, dir)
	if len(ev) != 2 {
		t.Fatalf("eventos %v", ev)
	}
	for i, recibido := range []string{"XYZ-NO-EXISTE", "ARR-INICIO"} {
		e := ev[i]
		if e["codigo"] != "REG-EVENTO-INVALIDO" {
			t.Fatalf("debe sustituirse: %v", e)
		}
		campos := e["campos"].(map[string]any)
		if campos["codigoRecibido"] != recibido || len(campos) != 1 {
			t.Fatalf("campos %v", campos)
		}
	}
}

func TestCodigoRecibidoHostilSeAcota(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	r.Registrar("X\nY "+strings.Repeat("A", 80), "", nil)
	r.Cerrar()
	ev := leerEventos(t, dir)
	campos := ev[0]["campos"].(map[string]any)
	if campos["codigoRecibido"] != "desconocido" {
		t.Fatalf("valor hostil no acotado: %v", campos)
	}
}

// T047 (R1-14): clave y extension también se acotan a [A-Za-z0-9._-]{1,32}.
func TestCamposAcotadosHostiles(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	hostiles := []string{"a b", "x\ny", "<script>", strings.Repeat("k", 33), "", "C:\\Users\\ana", "ñ"}
	for _, h := range hostiles {
		r.Registrar("PRF-VALOR-RECHAZADO", "", Campos{"clave": h, "motivo": "valor-no-admitido"})
	}
	r.Registrar("PRF-VALOR-RECHAZADO", "", Campos{"clave": "idioma", "motivo": "valor-no-admitido"})
	r.Registrar("PRF-VALOR-RECHAZADO", "", Campos{"clave": 42, "motivo": "valor-no-admitido"})
	r.Cerrar()
	ev := leerEventos(t, dir)
	if len(ev) != len(hostiles)+2 {
		t.Fatalf("eventos: %d", len(ev))
	}
	for i := range hostiles {
		if c := ev[i]["campos"].(map[string]any)["clave"]; c != "desconocido" {
			t.Fatalf("clave hostil %q registrada como %v", hostiles[i], c)
		}
	}
	if c := ev[len(hostiles)]["campos"].(map[string]any)["clave"]; c != "idioma" {
		t.Fatalf("clave válida alterada: %v", c)
	}
	if c := ev[len(hostiles)+1]["campos"].(map[string]any)["clave"]; c != "desconocido" {
		t.Fatalf("clave no textual registrada como %v", c)
	}
}

func TestExtensionAcotada(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	r.Registrar("INS-ARGUMENTO-DESCARTADO", "", Campos{"motivo": "extension", "extension": ".exe\u0000malo"})
	r.Registrar("INS-ARGUMENTO-DESCARTADO", "", Campos{"motivo": "extension", "extension": ".dbml"})
	r.Cerrar()
	ev := leerEventos(t, dir)
	if c := ev[0]["campos"].(map[string]any)["extension"]; c != "desconocido" {
		t.Fatalf("extensión hostil registrada como %v", c)
	}
	if c := ev[1]["campos"].(map[string]any)["extension"]; c != ".dbml" {
		t.Fatalf("extensión válida alterada: %v", c)
	}
}

func TestRutasSembradasNormalizadas(t *testing.T) {
	r, _, dir := nuevo(t, nil)
	r.Registrar("FRT-ERROR-NO-CONTROLADO", "", Campos{"componente": `C:\Users\ana\Documentos\x.dbml`, "codigo": "c:/users/ana/y"})
	r.Cerrar()
	datos, _ := os.ReadFile(filepath.Join(dir, mustUno(t, dir)))
	texto := string(datos)
	if strings.Contains(strings.ToLower(texto), "users") || strings.Contains(texto, "ana") {
		t.Fatalf("ruta personal sin normalizar: %s", texto)
	}
	if !strings.Contains(texto, `~\\Documentos\\x.dbml`) {
		t.Fatalf("se esperaba la carpeta personal como ~: %s", texto)
	}
}

func mustUno(t *testing.T, dir string) string {
	t.Helper()
	n, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	if len(n) != 1 {
		t.Fatalf("archivos %v", n)
	}
	return filepath.Base(n[0])
}

func TestNivelDepuracion(t *testing.T) {
	r, _, dir := nuevo(t, func(o *Opciones) { o.Depuracion = false })
	r.Registrar("INS-ARGUMENTO-DESCARTADO", "", Campos{"motivo": "inexistente", "extension": ".dbml"})
	r.Cerrar()
	if len(leerEventos(t, dir)) != 0 {
		t.Fatal("sin depuración no debe escribirse un evento de depuración")
	}
}

func TestRotacionYPurgaPorTamano(t *testing.T) {
	r, reloj, dir := nuevo(t, func(o *Opciones) {
		o.MaxArchivo = 400
		o.MaxTotal = 1200
	})
	for i := range 60 {
		reloj.Avanzar(time.Second)
		r.Registrar("ARR-CIERRE", "", Campos{"duracionMs": i})
	}
	r.Cerrar()
	var total int64
	nombres, _ := filepath.Glob(filepath.Join(dir, "*.log"))
	if len(nombres) < 2 {
		t.Fatalf("debe rotar: %v", nombres)
	}
	for _, n := range nombres {
		st, _ := os.Stat(n)
		if st.Size() > 400+256 {
			t.Fatalf("%s supera el tope por archivo: %d", n, st.Size())
		}
		total += st.Size()
	}
	if total > 1200 {
		t.Fatalf("total %d supera 1200", total)
	}
	ev := leerEventos(t, dir)
	ultimo := ev[len(ev)-1]["campos"].(map[string]any)["duracionMs"]
	if ultimo != float64(59) {
		t.Fatalf("debe conservarse lo más reciente: %v", ultimo)
	}
}

func TestPurgaPorEdad(t *testing.T) {
	dir := t.TempDir()
	viejo := filepath.Join(dir, "diagramas-20261201-000000.log")
	if err := os.WriteFile(viejo, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	antiguo := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	os.Chtimes(viejo, antiguo, antiguo)
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	r, err := Nuevo(Opciones{Dir: dir, Reloj: reloj, Depuracion: true})
	if err != nil {
		t.Fatal(err)
	}
	r.Registrar("ARR-INICIO", "", Campos{"version": "0.1.0", "depuracion": true})
	r.Cerrar()
	if _, err := os.Stat(viejo); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("un archivo de más de 14 días debe borrarse")
	}
}

type archivoFallido struct {
	mu     sync.Mutex
	fallar bool
	buf    strings.Builder
}

func (a *archivoFallido) Write(p []byte) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fallar {
		return 0, errors.New("disco lleno")
	}
	return a.buf.Write(p)
}
func (a *archivoFallido) Close() error { return nil }

func TestDiscoLlenoSuspendeYRecupera(t *testing.T) {
	af := &archivoFallido{fallar: true}
	var estados []Estado
	r, reloj, _ := nuevo(t, func(o *Opciones) {
		o.Abrir = func(string) (io.WriteCloser, error) { return af, nil }
		o.AlCambiarEstado = func(e Estado) { estados = append(estados, e) }
	})
	r.Registrar("ARR-CIERRE", "", Campos{"duracionMs": 1})
	r.Registrar("ARR-CIERRE", "", Campos{"duracionMs": 2})
	if r.Estado() != EstadoSuspendido {
		t.Fatalf("estado %v", r.Estado())
	}
	reloj.Avanzar(3 * time.Second)
	af.mu.Lock()
	af.fallar = false
	af.mu.Unlock()
	r.Registrar("ARR-CIERRE", "", Campos{"duracionMs": 3})
	if r.Estado() != EstadoActivo {
		t.Fatalf("estado tras recuperar %v", r.Estado())
	}
	if len(estados) != 3 || estados[0] != EstadoSuspendido || estados[1] != EstadoRecuperado || estados[2] != EstadoActivo {
		t.Fatalf("transiciones %v", estados)
	}
	texto := af.buf.String()
	if !strings.Contains(texto, `"REG-RECUPERADO"`) || !strings.Contains(texto, `"duracionMs":3000`) {
		t.Fatalf("falta la anotación de recuperación: %s", texto)
	}
}

func TestEventoFrontendSoloFRT(t *testing.T) {
	r, _, _ := nuevo(t, nil)
	if err := r.RegistrarFrontend("ARR-INICIO", "", Campos{"version": "x"}); err == nil {
		t.Fatal("el frontend solo puede registrar FRT-")
	}
	if err := r.RegistrarFrontend("FRT-ERROR-NO-CONTROLADO", "", Campos{"componente": "ventana", "codigo": "x"}); err != nil {
		t.Fatalf("FRT válido rechazado: %v", err)
	}
	demasiados := Campos{}
	for i := range 17 {
		demasiados[strings.Repeat("c", i+1)] = "v"
	}
	if err := r.RegistrarFrontend("FRT-ERROR-NO-CONTROLADO", "", demasiados); err == nil {
		t.Fatal("más de 16 campos deben rechazarse")
	}
	if err := r.RegistrarFrontend("FRT-ERROR-NO-CONTROLADO", "", Campos{"componente": strings.Repeat("v", 257)}); err == nil {
		t.Fatal("valores de más de 256 caracteres deben rechazarse")
	}
}
