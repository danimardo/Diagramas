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
