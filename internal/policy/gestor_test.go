package policy

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/validation"
)

func TestGestorPersisteYReverifica(t *testing.T) {
	pub, priv := clave(t)
	ver := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	dir := t.TempDir()

	g, err := AbrirGestor(dir, ver, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if g.Vigente() != nil || g.Guarda().Estado().Modo != ModoNormal {
		t.Fatal("sin política previa se permite el uso local (RF-131)")
	}
	datos, sig := firmada(priv, politicaJSON("2026-12-10T00:00:00Z", "1.1.0"))
	if _, err = g.Importar(datos, sig, OrigenImportada); err != nil {
		t.Fatal(err)
	}
	if g.Guarda().Estado().Modo != ModoRestringido {
		t.Fatal("1.0.0 < 1.1.0 debe restringir")
	}

	// Sin red, al volver a abrir se usa la copia local verificada.
	g2, err := AbrirGestor(dir, ver, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if v := g2.Vigente(); v == nil || v.Minima != "1.1.0" || v.Origen != OrigenImportada {
		t.Fatalf("copia local: %+v", v)
	}
	if g2.Guarda().Estado().Modo != ModoRestringido {
		t.Fatal("la copia local también restringe")
	}

	// CA-130: importar después una política con una mínima menor se ignora.
	datos, sig = firmada(priv, politicaJSON("2026-12-20T00:00:00Z", "0.9.0"))
	v, err := g2.Importar(datos, sig, OrigenImportada)
	if err != nil || v.Minima != "1.1.0" {
		t.Fatalf("la mínima no baja: %+v, %v", v, err)
	}
}

func TestGestorRechazosNoCambianLaVigente(t *testing.T) {
	pub, priv := clave(t)
	_, ajena := clave(t)
	ver := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	dir := t.TempDir()
	g, _ := AbrirGestor(dir, ver, "1.0.0")
	datos, sig := firmada(priv, politicaJSON("2026-12-10T00:00:00Z", "0.5.0"))
	if _, err := g.Importar(datos, sig, OrigenRed); err != nil {
		t.Fatal(err)
	}
	casos := map[string]func() ([]byte, []byte){
		"anterior": func() ([]byte, []byte) { return firmada(priv, politicaJSON("2026-12-01T00:00:00Z", "9.0.0")) },
		"ajena":    func() ([]byte, []byte) { return firmada(ajena, politicaJSON("2026-12-30T00:00:00Z", "9.0.0")) },
		"alterada": func() ([]byte, []byte) {
			d, s := firmada(priv, politicaJSON("2026-12-30T00:00:00Z", "9.0.0"))
			d[len(d)-3] = ' '
			return d, s
		},
	}
	for nombre, c := range casos {
		d, s := c()
		if _, err := g.Importar(d, s, OrigenRed); err == nil {
			t.Errorf("%s debería rechazarse", nombre)
		}
		if v := g.Vigente(); v.Minima != "0.5.0" {
			t.Errorf("%s cambió la vigente: %+v", nombre, v)
		}
	}
	if g.Guarda().Estado().Modo != ModoNormal {
		t.Fatal("un rechazo no restringe")
	}
}

func TestGestorCopiaLocalAlteradaSeDescarta(t *testing.T) {
	pub, priv := clave(t)
	ver := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	dir := t.TempDir()
	g, _ := AbrirGestor(dir, ver, "1.0.0")
	datos, sig := firmada(priv, politicaJSON("2026-12-10T00:00:00Z", "0.5.0"))
	if _, err := g.Importar(datos, sig, OrigenRed); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(dir, ArchivoPolitica)
	if err := os.WriteFile(ruta, []byte(politicaJSON("2026-12-10T00:00:00Z", "0.0.1")), 0o600); err != nil {
		t.Fatal(err)
	}
	g2, err := AbrirGestor(dir, ver, "1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if g2.Vigente() != nil {
		t.Fatalf("una copia que no verifica no se usa: %+v", g2.Vigente())
	}
}

// T028 (R2-13): el primer arranque verifica e importa la política que trae el
// instalador; si falta, se sigue sin política.
func TestGestorImportaPoliticaDelInstalador(t *testing.T) {
	pub, priv := clave(t)
	ver := NuevoVerificador(ClavePublica{ID: "k", Clave: pub})
	inst := t.TempDir()
	datos, sig := firmada(priv, politicaJSON("2026-12-10T00:00:00Z", "1.0.0"))
	if err := os.WriteFile(filepath.Join(inst, ArchivoPolitica), datos, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(inst, ArchivoPolitica+".sig"), sig, 0o600); err != nil {
		t.Fatal(err)
	}
	g, _ := AbrirGestor(t.TempDir(), ver, "1.0.0")
	v, err := g.ImportarRuta(filepath.Join(inst, ArchivoPolitica), OrigenInstalador)
	if err != nil || v.Origen != OrigenInstalador {
		t.Fatalf("instalador: %+v, %v", v, err)
	}
	if _, err := g.ImportarRuta(filepath.Join(t.TempDir(), ArchivoPolitica), OrigenInstalador); !validation.Es(err, CodigoFormato) {
		t.Fatalf("sin archivo: %v", err)
	}
	// Un archivo de 300 KB se rechaza sin leerlo entero (CA-074, guía 2).
	grande := filepath.Join(inst, "grande.json")
	if err := os.WriteFile(grande, make([]byte, 300*1024), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grande+".sig", sig, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := g.ImportarRuta(grande, OrigenImportada); !validation.Es(err, CodigoTamano) {
		t.Fatalf("300 KB: %v", err)
	}
}

// Quien escucha a la guarda puede consultar el gestor sin interbloqueo.
func TestGestorAvisoSinInterbloqueo(t *testing.T) {
	pub, priv := clave(t)
	g, _ := AbrirGestor(t.TempDir(), NuevoVerificador(ClavePublica{ID: "k", Clave: pub}), "1.0.0")
	vista := ""
	g.Guarda().AlCambiar(func(Estado) {
		if v := g.Vigente(); v != nil {
			vista = v.Minima
		}
	})
	datos, sig := firmada(priv, politicaJSON("2026-12-10T00:00:00Z", "2.0.0"))
	if _, err := g.Importar(datos, sig, OrigenRed); err != nil {
		t.Fatal(err)
	}
	if vista != "2.0.0" {
		t.Fatalf("el aviso vio %q", vista)
	}
}
