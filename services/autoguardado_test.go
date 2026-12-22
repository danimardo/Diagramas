package services

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 002 T041 (RF-002, RF-004, PAR-026): el guardado automático sigue a Preferencias.

func contenidoVentas(t *testing.T, e *entorno002) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(e.carpeta, "modelos", "ventas.dbml"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAutoguardadoDesactivadoPorOmisionNoGuardaSolo(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	antes := contenidoVentas(t, e)
	reemplazarTodo(t, e, doc, "Table editada {}\n", "g")
	for range 5 {
		e.reloj.Avanzar(30 * time.Second)
		e.n.Tic(t.Context())
	}
	if contenidoVentas(t, e) != antes {
		t.Fatal("con el guardado automático desactivado no se guarda solo (RF-002)")
	}
	// El borrador cada 5 s y la recuperación siguen activos.
	if inst, err := e.n.docs.Instantanea(idVentas); err != nil || inst.Texto != "Table editada {}\n" {
		t.Fatalf("el documento conserva los cambios: %+v %v", inst, err)
	}
	if _, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	if contenidoVentas(t, e) != "Table editada {}\n" {
		t.Fatal("Ctrl+S sigue guardando")
	}
}

func TestAutoguardadoActivadoGuardaTrasElIntervaloElegido(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, _ := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	for _, c := range []CambioPreferenciaDTO{{Clave: "autoguardado", Valor: "activado"}, {Clave: "intervaloGuardado", Valor: "10"}} {
		if _, err := e.c.Preferencias.Actualizar(c); err != nil {
			t.Fatal(err)
		}
	}
	reemplazarTodo(t, e, doc, "Table auto {}\n", "g")
	e.reloj.Avanzar(9 * time.Second)
	e.n.Tic(t.Context())
	if contenidoVentas(t, e) == "Table auto {}\n" {
		t.Fatal("antes de 10 s no se guarda")
	}
	e.reloj.Avanzar(1 * time.Second)
	e.n.Tic(t.Context())
	if contenidoVentas(t, e) != "Table auto {}\n" {
		t.Fatal("a los 10 s de inactividad se guarda")
	}
}

func TestAutoguardadoDesactivadoDeNuevoDejaDeGuardar(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, _ := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	_, _ = e.c.Preferencias.Actualizar(CambioPreferenciaDTO{Clave: "autoguardado", Valor: "activado"})
	_, _ = e.c.Preferencias.Actualizar(CambioPreferenciaDTO{Clave: "autoguardado", Valor: "desactivado"})
	antes := contenidoVentas(t, e)
	reemplazarTodo(t, e, doc, "Table x {}\n", "g")
	e.reloj.Avanzar(5 * time.Minute)
	e.n.Tic(t.Context())
	if contenidoVentas(t, e) != antes {
		t.Fatal("desactivado de nuevo no guarda")
	}
}

func TestAutoguardadoRechazaIntervaloFueraDeRangoEnLaFrontera(t *testing.T) {
	e := nuevo002(t)
	if _, err := e.c.Preferencias.Actualizar(CambioPreferenciaDTO{Clave: "intervaloGuardado", Valor: "15"}); err == nil {
		t.Fatal("15 s no es un intervalo admitido")
	}
	p, _ := e.c.Preferencias.Obtener()
	if p.IntervaloGuardado != "30" || p.Autoguardado != "desactivado" {
		t.Fatalf("%+v", p)
	}
}
