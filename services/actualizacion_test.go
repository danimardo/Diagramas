package services

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"diagramas/internal/inuse"
	winplat "diagramas/internal/platform/windows"
	"diagramas/internal/updates"
	"diagramas/internal/validation"
)

// T011: ActualizacionService con una fuente falsa (la integración con Wails y
// un servidor local está en actualizador_test.go).

type fuenteServicio struct {
	mu         sync.Mutex
	version    *updates.Version
	instaladas int
}

func (f *fuenteServicio) Buscar(context.Context, updates.Canal) (*updates.Version, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.version, nil
}

func (f *fuenteServicio) Descargar(_ context.Context, v updates.Version, progreso func(int64, int64)) error {
	progreso(v.Tamano, v.Tamano)
	return nil
}

func (f *fuenteServicio) Instalar(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.instaladas++
	return nil
}

func actualizacionDePrueba(t *testing.T) (*ActualizacionService, *Dependencias, *entorno002, *fuenteServicio) {
	t.Helper()
	d, _, _, e := politicaDePrueba(t, "1.0.0")
	d.DatosInstalacion = t.TempDir()
	d.PrefsActualizacion = updates.NuevoAlmacenPreferencias(filepath.Join(t.TempDir(), "actualizacion.json"))
	f := &fuenteServicio{version: &updates.Version{Numero: "1.1.0", Canal: updates.CanalEstable, Tamano: 10, Notas: "Novedades",
		Firma: &updates.Firma{Algoritmo: "ed25519", Valor: make([]byte, 64)}}}
	ConectarActualizacion(d, f, func() (uint64, error) { return 1 << 40, nil })
	return NuevoActualizacion(d), d, e, f
}

func TestActualizacionSinConfigurar(t *testing.T) {
	s := NuevoActualizacion(&Dependencias{Version: "1.0.0"})
	if e := s.Estado(); e.Disponible || e.VersionInstalada != "1.0.0" {
		t.Fatalf("estado %+v", e)
	}
	if err := s.Buscar(); !validation.Es(err, updates.CodigoBloqueada) {
		t.Fatalf("sin clave no se busca: %v", err)
	}
}

func TestActualizacionBuscarYEsperarBloqueos(t *testing.T) {
	s, d, e, f := actualizacionDePrueba(t)
	em := e.em
	// Un proceso de la CLI en marcha bloquea la instalación (RF-073, UI-TEST-059).
	cli, err := inuse.Registrar(d.DatosInstalacion, 4242, inuse.TipoCLI, winplat.BloquearExclusivo)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Buscar(); !validation.Es(err, updates.CodigoBloqueada) {
		t.Fatalf("con la CLI en marcha la descarga espera: %v", err)
	}
	st := s.Estado()
	if st.Estado != "disponible" || !slices.ContainsFunc(st.Bloqueos, func(b BloqueoActualizacionDTO) bool {
		return b.Tipo == updates.BloqueoProcesoCLI && b.Detalle == "4242"
	}) {
		t.Fatalf("estado %+v", st)
	}
	if em.cuenta(EventoActualizacion) == 0 {
		t.Fatal("falta actualizacion:estado")
	}
	if err = cli.Close(); err != nil {
		t.Fatal(err)
	}
	if err = s.Descargar(); err != nil {
		t.Fatal(err)
	}
	if st := s.Estado(); st.Estado != "lista" || st.Version != "1.1.0" || st.Notas != "Novedades" {
		t.Fatalf("lista %+v", st)
	}
	// Un trabajo en curso de la guarda también bloquea la instalación.
	fin, err := d.Politica.Guarda().Iniciar("editar")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Instalar(); !validation.Es(err, updates.CodigoBloqueada) {
		t.Fatalf("instalar con trabajo: %v", err)
	}
	fin()
	if err := s.Instalar(); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.instaladas != 1 {
		t.Fatalf("instaladas %d", f.instaladas)
	}
}

func TestActualizacionPreferencias(t *testing.T) {
	s, _, _, _ := actualizacionDePrueba(t)
	st, err := s.FijarPreferencias(PreferenciasActualizacionDTO{Canal: "preliminar", Automatica: true})
	if err != nil || st.Canal != "preliminar" || !st.Automatica {
		t.Fatalf("%+v %v", st, err)
	}
	if _, err := s.FijarPreferencias(PreferenciasActualizacionDTO{Canal: "nocturno"}); err == nil {
		t.Fatal("canal no admitido")
	}
}

// T026: tras restaurar la versión anterior, la interfaz recibe un aviso una
// sola vez y queda en el registro; sin restauración no hay aviso.
func TestAvisoDeRestauracionSeDaUnaSolaVez(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "Diagramas.exe")
	if err := os.WriteFile(exe, []byte("V1"), 0o600); err != nil {
		t.Fatal(err)
	}
	ahora := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	rec := &updates.Recuperador{Dir: filepath.Join(dir, "datos", "actualizacion"), Ahora: func() time.Time { return ahora }}
	s := NuevoActualizacion(&Dependencias{Version: "1.0.0", Recuperador: rec})
	if a := s.AvisoRestauracion(); a.Hay {
		t.Fatalf("sin restauración no hay aviso: %+v", a)
	}
	if err := rec.Preparar(exe, "1.0.0", "1.1.0"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exe, []byte("V2 ROTA"), 0o600); err != nil {
		t.Fatal(err)
	}
	ahora = ahora.Add(updates.PlazoArranque + time.Second)
	if res, err := rec.Evaluar("1.1.0"); err != nil || res != updates.Restaurado {
		t.Fatalf("%v %v", res, err)
	}
	a := s.AvisoRestauracion()
	if !a.Hay || a.VersionFallida != "1.1.0" || a.VersionRestaurada != "1.0.0" {
		t.Fatalf("aviso %+v", a)
	}
	if a = s.AvisoRestauracion(); a.Hay {
		t.Fatalf("el aviso solo se da una vez: %+v", a)
	}
	// Sin recuperador (no se localizó el ejecutable) tampoco hay aviso.
	if a = NuevoActualizacion(&Dependencias{}).AvisoRestauracion(); a.Hay {
		t.Fatal("sin recuperador no hay aviso")
	}
}
