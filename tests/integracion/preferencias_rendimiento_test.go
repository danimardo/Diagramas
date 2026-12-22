package integracion

// 017 T014 · 017 · CA-038b: el mismo proyecto en dos equipos y con dos
// personas en el primero. Cada equipo es una base interna distinta.

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"testing"

	"diagramas/services"
)

func huellaCarpeta(t *testing.T, carpeta string) string {
	t.Helper()
	h := sha256.New()
	err := fs.WalkDir(os.DirFS(carpeta), ".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		datos, err := fs.ReadFile(os.DirFS(carpeta), ruta)
		h.Write([]byte(ruta))
		h.Write(datos)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func TestPreferenciasDeRecalculoNoViajan(t *testing.T) {
	carpeta, modelo := copiaVentas(t), modeloDe(2, 2)
	ana := nuevoEquipo(t, carpeta, modelo) // equipo 1, primera persona
	ref := ana.preparar(t)
	if m := ana.simular(t, ref); !m.Simulacion.Vigente {
		t.Fatal("la simulación inicial debe ser vigente")
	}
	antes := huellaCarpeta(t, carpeta)

	si, umbral := true, 30
	m := ana.configurar(t, ref, func(x *services.ConfigurarDTO) { x.RecalculoManual, x.UmbralSegundos = &si, &umbral })
	if !m.RecalculoManual || m.UmbralSegundos != 30 || !m.Simulacion.Vigente {
		t.Fatalf("excepción de la primera persona: %+v", m)
	}
	if huellaCarpeta(t, carpeta) != antes {
		t.Fatal("una preferencia local no puede cambiar el proyecto portable")
	}

	otra := t.TempDir() // el proyecto copiado a otro equipo
	if err := os.CopyFS(otra, os.DirFS(carpeta)); err != nil {
		t.Fatal(err)
	}
	for nombre, x := range map[string]*equipo{
		"otra persona en el equipo 1": nuevoEquipo(t, carpeta, modelo),
		"equipo 2":                    nuevoEquipo(t, otra, modelo),
	} {
		m = x.obtener(t, ref)
		if m.RecalculoManual || m.UmbralSegundos != 10 || m.ModoRecalculo != "automatico" {
			t.Errorf("%s hereda preferencias ajenas: %s, %d s", nombre, m.ModoRecalculo, m.UmbralSegundos)
		}
		if m.Simulacion == nil || !m.Simulacion.Vigente {
			t.Errorf("%s: la simulación debe seguir vigente", nombre)
		}
	}

	// La primera persona cierra y vuelve a abrir: conserva su elección.
	if m = ana.reabrir(t, carpeta).obtener(t, ref); !m.RecalculoManual || m.UmbralSegundos != 30 || !m.Simulacion.Vigente {
		t.Errorf("al reabrir: %+v", m)
	}
	if huellaCarpeta(t, carpeta) != antes {
		t.Error("abrir y consultar no cambian el proyecto")
	}
}

// RF-018a · 002 CA-038a: el ajuste general de recálculo (modo y umbral de
// aviso) vale para todos los proyectos sin excepción; la excepción local
// prevalece, se puede restablecer y la interfaz indica de dónde viene el valor.
func TestAjusteGeneralDeRecalculoYExcepcionLocal(t *testing.T) {
	carpeta, modelo := copiaVentas(t), modeloDe(2, 2)
	ana := nuevoEquipo(t, carpeta, modelo)
	ref := ana.preparar(t)
	m := ana.obtener(t, ref)
	if m.UmbralSegundos != 10 || m.OrigenUmbral != "predeterminado" || m.ModoRecalculo != "automatico" || m.OrigenModo != "predeterminado" {
		t.Fatalf("sin ajustes: %+v", m)
	}

	// Modo general manual: vale mientras el proyecto no tenga excepción.
	if _, err := ana.prefs.Actualizar("recalculoModo", "manual"); err != nil {
		t.Fatal(err)
	}
	if m = ana.obtener(t, ref); m.ModoRecalculo != "manual" || m.FactorRecalculo != "preferencia" || m.OrigenModo != "general" || !m.RecalculoManual {
		t.Fatalf("modo general manual: %+v", m)
	}
	// La excepción local prevalece.
	no := false
	if m = ana.configurar(t, ref, func(x *services.ConfigurarDTO) { x.RecalculoManual = &no }); m.ModoRecalculo != "automatico" || m.OrigenModo != "proyecto" {
		t.Fatalf("excepción de modo: %+v", m)
	}
	// Restablecer devuelve el valor general.
	if m = ana.configurar(t, ref, func(x *services.ConfigurarDTO) { x.RestablecerModo = true }); m.ModoRecalculo != "manual" || m.OrigenModo != "general" {
		t.Fatalf("modo restablecido: %+v", m)
	}

	// Umbral: general 10, proyecto 30; el general pasa a 15 y el proyecto conserva 30.
	treinta := 30
	if m = ana.configurar(t, ref, func(x *services.ConfigurarDTO) { x.UmbralSegundos = &treinta }); m.UmbralSegundos != 30 || m.OrigenUmbral != "proyecto" {
		t.Fatalf("excepción de umbral: %+v", m)
	}
	if _, err := ana.prefs.Actualizar("recalculoUmbral", "15"); err != nil {
		t.Fatal(err)
	}
	if m = ana.obtener(t, ref); m.UmbralSegundos != 30 || m.OrigenUmbral != "proyecto" {
		t.Fatalf("el proyecto conserva su excepción: %+v", m)
	}
	// Otra persona con el mismo general (15) y sin excepción usa el general.
	bea := nuevoEquipo(t, carpeta, modelo)
	if _, err := bea.prefs.Actualizar("recalculoUmbral", "15"); err != nil {
		t.Fatal(err)
	}
	if m = bea.obtener(t, ref); m.UmbralSegundos != 15 || m.OrigenUmbral != "general" {
		t.Fatalf("sin excepción usa el general: %+v", m)
	}
	// Quitar la excepción: también 15.
	if m = ana.configurar(t, ref, func(x *services.ConfigurarDTO) { x.RestablecerUmbral = true }); m.UmbralSegundos != 15 || m.OrigenUmbral != "general" {
		t.Fatalf("umbral restablecido: %+v", m)
	}
	// Un umbral no elegible no se acepta y no cambia nada.
	siete := 7
	if _, err := ana.mig.Configurar(services.ConfigurarDTO{ProyectoID: ana.pid, MigracionID: ref.MigracionID, UmbralSegundos: &siete}); err == nil {
		t.Fatal("el umbral 7 no es elegible")
	}
}
