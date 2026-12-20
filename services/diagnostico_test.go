package services

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/logging"
)

// T014 (CA-077, RF-077): secretos sintéticos sembrados no aparecen en los
// registros ni en el paquete de diagnóstico, y no existe ningún envío.

var secretosSinteticos = map[string]string{
	"componente": `Password=Hunter2xyz`,
	"codigo":     `Server=db1;Database=ventasSecretas;User Id=sa;Password=Hunter2xyz;`,
	"sql":        `SELECT * FROM clientesOcultos WHERE id = 1`,
	"diagrama":   "Table usuariosPrivados {\n id int\n}",
	"ruta":       `C:\Users\ana.perez\Documents\secreto.dbml`,
	"uri":        `postgres://admin:Hunter2xyz@db.interna:5432/x`,
}

var prohibidos = []string{"Hunter2xyz", "ventasSecretas", "clientesOcultos", "usuariosPrivados", "ana.perez", "admin:"}

func diagnosticoDePrueba(t *testing.T) (*DiagnosticoService, *Dependencias, string) {
	t.Helper()
	dir := t.TempDir()
	reloj := clock.NuevoFijo(time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	reg, err := logging.Nuevo(logging.Opciones{Dir: filepath.Join(dir, "Registros"), Reloj: reloj, Depuracion: true, Personal: `C:\Users\ana.perez`})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = reg.Cerrar() })
	d := &Dependencias{Version: "0.1.0", Registro: reg, DirRegistros: filepath.Join(dir, "Registros"),
		Sistema: func() string { return "Windows 11 (10.0.26100)" }}
	return NuevoDiagnostico(d), d, dir
}

func sembrar(t *testing.T, d *Dependencias) {
	t.Helper()
	r := NuevoRegistro(d)
	if err := r.Registrar(EventoFrontendDTO{Codigo: "FRT-ERROR-NO-CONTROLADO", Campos: map[string]string{
		"componente": secretosSinteticos["componente"], "codigo": secretosSinteticos["codigo"],
	}}); err != nil {
		t.Fatal(err)
	}
	for _, clave := range []string{"sql", "diagrama", "ruta", "uri"} {
		if err := r.Registrar(EventoFrontendDTO{Codigo: "FRT-ERROR-NO-CONTROLADO", Campos: map[string]string{
			"componente": "editor", "codigo": secretosSinteticos[clave],
		}}); err != nil {
			t.Fatal(err)
		}
	}
	d.Registro.Registrar("ARR-INICIO", "", logging.Campos{"version": "0.1.0", "depuracion": true})
}

func sinSecretos(t *testing.T, donde, texto string) {
	t.Helper()
	for _, p := range prohibidos {
		if strings.Contains(texto, p) {
			t.Errorf("%s contiene %q", donde, p)
		}
	}
}

func TestDiagnosticoSinSecretosEnRegistros(t *testing.T) {
	_, d, dir := diagnosticoDePrueba(t)
	sembrar(t, d)
	_ = d.Registro.Cerrar()
	err := filepath.WalkDir(filepath.Join(dir, "Registros"), func(r string, e os.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		b, err := os.ReadFile(r)
		sinSecretos(t, "registro "+e.Name(), string(b))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDiagnosticoVisorFiltraYPagina(t *testing.T) {
	s, d, _ := diagnosticoDePrueba(t)
	sembrar(t, d)
	todo, err := s.Registros(FiltroRegistrosDTO{})
	if err != nil {
		t.Fatal(err)
	}
	if todo.Total != 6 || len(todo.Entradas) != 6 {
		t.Fatalf("total %d, entradas %d", todo.Total, len(todo.Entradas))
	}
	errores, _ := s.Registros(FiltroRegistrosDTO{Niveles: []string{"ERROR"}})
	if errores.Total != 5 {
		t.Fatalf("errores %d", errores.Total)
	}
	arr, _ := s.Registros(FiltroRegistrosDTO{Codigo: "ARR-"})
	if arr.Total != 1 || arr.Entradas[0].Codigo != "ARR-INICIO" {
		t.Fatalf("por código %+v", arr)
	}
	pag, _ := s.Registros(FiltroRegistrosDTO{Pagina: 1, Tamano: 4})
	if len(pag.Entradas) != 2 || pag.Total != 6 {
		t.Fatalf("segunda página %+v", pag)
	}
	for _, e := range todo.Entradas {
		for k, v := range e.Campos {
			sinSecretos(t, "visor "+k, v)
		}
	}
	if _, err = s.Registros(FiltroRegistrosDTO{Tamano: 10_000}); err == nil {
		t.Fatal("tamaño de página excesivo (VAL-003)")
	}
	vacio, err := s.Registros(FiltroRegistrosDTO{Codigo: "NADA-"})
	if err != nil || vacio.Total != 0 || vacio.Entradas == nil {
		t.Fatalf("sin eventos: %+v %v", vacio, err)
	}
}

func TestDiagnosticoPaqueteLocalSinSecretos(t *testing.T) {
	s, d, dir := diagnosticoDePrueba(t)
	sembrar(t, d)
	vista, err := s.VistaPreviaPaquete()
	if err != nil {
		t.Fatal(err)
	}
	nombres := map[string]bool{}
	for _, a := range vista.Archivos {
		nombres[a.Nombre] = true
		sinSecretos(t, "vista "+a.Nombre, a.Contenido)
	}
	if !nombres["resumen.json"] || !nombres["errores.jsonl"] {
		t.Fatalf("archivos %v", nombres)
	}
	if !strings.Contains(vista.Archivos[0].Contenido, "Windows 11") || !strings.Contains(vista.Archivos[0].Contenido, "amd64") {
		t.Fatalf("resumen sin sistema o arquitectura: %s", vista.Archivos[0].Contenido)
	}
	destino := filepath.Join(dir, "salida", "diagnostico.zip")
	if err = os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
		t.Fatal(err)
	}
	if err = s.GenerarPaquete(destino); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(destino)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	if len(z.File) != len(vista.Archivos) {
		t.Fatalf("el paquete no coincide con la vista previa: %d", len(z.File))
	}
	for _, f := range z.File {
		r, _ := f.Open()
		b, _ := io.ReadAll(r)
		_ = r.Close()
		sinSecretos(t, "zip "+f.Name, string(b))
	}
	// Recuperación: rutas no válidas no escriben nada.
	for _, malo := range []string{"relativo.zip", filepath.Join(dir, "x.txt"), filepath.Join(dir, "no", "existe", "p.zip")} {
		if err := s.GenerarPaquete(malo); err == nil {
			t.Errorf("%s debería rechazarse", malo)
		}
	}
}

// No existe ninguna acción de envío (RF-077, UI-TEST-063).
func TestDiagnosticoSinEnvio(t *testing.T) {
	tipo := reflect.TypeFor[*DiagnosticoService]()
	for m := range tipo.Methods() {
		n := strings.ToLower(m.Name)
		for _, prohibido := range []string{"enviar", "subir", "send", "upload", "compartir"} {
			if strings.Contains(n, prohibido) {
				t.Fatalf("método de envío %s", m.Name)
			}
		}
	}
}

func TestAcercaDeNovedadesHastaLaInstalada(t *testing.T) {
	s, d, _ := diagnosticoDePrueba(t)
	d.Version = "0.2.0"
	d.Novedades = []byte("# Novedades\n\n## [Sin publicar]\n\n- Algo futuro.\n\n## [0.3.0] - 2027-02-01\n\n- Futura.\n\n## [0.2.0] - 2027-01-10\n\n- Segunda.\n\n## [0.1.0] - 2026-12-20\n\n- Primera.\n")
	d.LicenciasTerceros = []byte(`{"formato":1,"componentes":[{"nombre":"zod","version":"4.6.7","ecosistema":"npm","licencia":"MIT","texto":"MIT License"}]}`)
	a := s.AcercaDe()
	if a.Version != "0.2.0" || a.Licencia != "Apache-2.0" {
		t.Fatalf("%+v", a)
	}
	if len(a.Novedades) != 2 || a.Novedades[0].Version != "0.2.0" || a.Novedades[1].Version != "0.1.0" || !strings.Contains(a.Novedades[0].Texto, "Segunda") {
		t.Fatalf("novedades %+v", a.Novedades)
	}
	if len(a.Licencias) != 1 || a.Licencias[0].Licencia != "MIT" {
		t.Fatalf("licencias %+v", a.Licencias)
	}
	// Sin datos incrustados no falla: listas vacías.
	d.Novedades, d.LicenciasTerceros = nil, []byte("{roto")
	if a := s.AcercaDe(); a.Novedades == nil || a.Licencias == nil {
		t.Fatalf("listas nulas %+v", a)
	}
}
