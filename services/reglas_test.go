package services

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"diagramas/internal/clock"
	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/preferences"
	"diagramas/internal/validation"
)

func reglasConLenguaje(t *testing.T) *ReglasService {
	t.Helper()
	reg := languages.NuevoRegistro()
	if err := reg.Registrar(diagrams.LenguajeDBML, lenguajeDelimitador{}); err != nil {
		t.Fatal(err)
	}
	return NuevoReglas(&Dependencias{Lenguajes: reg})
}

// T012 · RF-050: las reglas las publica el adaptador y la activación se guarda por lenguaje y regla.
func TestReglasListarYActivar(t *testing.T) {
	s := reglasConLenguaje(t)
	rs, err := s.Listar(LenguajeReglasDTO{Lenguaje: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 2 || rs[0].Codigo != "DBML-DELIMITADOR" || rs[1].Codigo != "DBML-SIN-CLAVE" {
		t.Fatalf("orden por código: %+v", rs)
	}
	for _, r := range rs {
		if !r.Activa {
			t.Fatalf("todas empiezan activas: %+v", r)
		}
	}
	if rs[1].GravedadPorDefecto != "advertencia" || !rs[1].Desactivable || rs[0].Desactivable {
		t.Fatalf("metadatos: %+v", rs)
	}
	r, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: false})
	if err != nil || r.Activa {
		t.Fatalf("desactivar: %+v %v", r, err)
	}
	if rs, _ = s.Listar(LenguajeReglasDTO{Lenguaje: "dbml"}); rs[1].Activa || !rs[0].Activa {
		t.Fatalf("persiste por regla: %+v", rs)
	}
	if r, err = s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: true}); err != nil || !r.Activa {
		t.Fatalf("volver a activar: %+v %v", r, err)
	}
}

func TestReglasRechazosYRecuperacion(t *testing.T) {
	s := reglasConLenguaje(t)
	if _, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-DELIMITADOR", Activa: false}); !validation.Es(err, CodigoReglaNoDesactivable) {
		t.Fatalf("no desactivable: %v", err)
	}
	if rs, _ := s.Listar(LenguajeReglasDTO{Lenguaje: "dbml"}); !rs[0].Activa {
		t.Fatal("el rechazo no cambia el estado")
	}
	if _, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "NO-EXISTE", Activa: false}); !validation.Es(err, CodigoReglaDesconocida) {
		t.Fatalf("regla desconocida: %v", err)
	}
	if _, err := s.Listar(LenguajeReglasDTO{Lenguaje: "bpmn"}); !validation.Es(err, CodigoReglaLenguajeSinAdaptador) {
		t.Fatalf("lenguaje sin adaptador: %v", err)
	}
	if _, err := s.Listar(LenguajeReglasDTO{Lenguaje: "x"}); !validation.Es(err, CodigoReglaLenguajeSinAdaptador) {
		t.Fatalf("lenguaje no admitido: %v", err)
	}
	// Recuperación: tras los rechazos el servicio sigue funcionando.
	if _, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: false}); err != nil {
		t.Fatal(err)
	}
	var x ActivarReglaDTO
	if err := json.Unmarshal([]byte(`{"lenguaje":"dbml","codigo":"A-B","activa":true,"otro":1}`), &x); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
}

func TestReglasSinNucleoNiLenguajes(t *testing.T) {
	s := NuevoReglas(nil)
	if rs, err := s.Listar(LenguajeReglasDTO{Lenguaje: "dbml"}); !validation.Es(err, CodigoReglaLenguajeSinAdaptador) || rs != nil {
		t.Fatalf("sin adaptadores: %v %v", rs, err)
	}
}

// 004 T062 · RF-050: la activación sobrevive al reinicio (almacén de preferencias de 001).
func TestReglasActivacionPersiste(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "preferencias.db")
	abrirServicio := func() (*ReglasService, *preferences.Servicio) {
		p, err := preferences.Abrir(t.Context(), ruta, clock.Sistema())
		if err != nil {
			t.Fatal(err)
		}
		reg := languages.NuevoRegistro()
		if err := reg.Registrar(diagrams.LenguajeDBML, lenguajeDelimitador{}); err != nil {
			t.Fatal(err)
		}
		return NuevoReglas(&Dependencias{Lenguajes: reg, Preferencias: p}), p
	}
	s, p := abrirServicio()
	if _, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: false}); err != nil {
		t.Fatal(err)
	}
	if err := p.Cerrar(); err != nil {
		t.Fatal(err)
	}
	// Con el almacén cerrado el cambio falla y no se da por hecho.
	if _, err := s.Activar(ActivarReglaDTO{Lenguaje: "dbml", Codigo: "DBML-SIN-CLAVE", Activa: true}); err == nil {
		t.Fatal("sin almacén no se confirma el cambio")
	}
	s, p = abrirServicio()
	t.Cleanup(func() { _ = p.Cerrar() })
	rs, err := s.Listar(LenguajeReglasDTO{Lenguaje: "dbml"})
	if err != nil || rs[1].Activa {
		t.Fatalf("tras reiniciar: %+v %v", rs, err)
	}
}
