package services

import (
	"os"
	"path/filepath"
	"testing"
)

// 002 T045 (RF-010, CA-010): versiones al guardar a mano con cambios y antes
// de recargar.

func puntosCon(t *testing.T, e *entorno002, id, etiqueta string) []string {
	t.Helper()
	ps, err := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: id})
	if err != nil {
		t.Fatal(err)
	}
	var textos []string
	for _, p := range ps {
		if p.Etiqueta != etiqueta {
			continue
		}
		v, err := e.c.Historial.Previsualizar(PuntoRefDTO{PuntoID: p.ID})
		if err != nil {
			t.Fatal(err)
		}
		textos = append(textos, v.Texto)
	}
	return textos
}

func abrirVentasEditable(t *testing.T, e *entorno002) (ProyectoDTO, DocumentoDTO) {
	t.Helper()
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	return p, doc
}

func TestGuardarAManoConCambiosCreaVersion(t *testing.T) {
	e := nuevo002(t)
	_, doc := abrirVentasEditable(t, e)
	ref := RefDocumentoDTO{DocumentoID: idVentas}
	if _, err := e.c.Documentos.Guardar(ref); err != nil {
		t.Fatal(err)
	}
	if v := puntosCon(t, e, idVentas, "guardado"); len(v) != 0 {
		t.Fatalf("sin cambios no hay versión: %q", v)
	}
	reemplazarTodo(t, e, doc, "Table uno {}\n", "g1")
	if _, err := e.c.Documentos.Guardar(ref); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Documentos.Guardar(ref); err != nil {
		t.Fatal(err)
	}
	if v := puntosCon(t, e, idVentas, "guardado"); len(v) != 1 || v[0] != "Table uno {}\n" {
		t.Fatalf("versiones: %q", v)
	}
	ps, _ := e.c.Historial.Puntos(ref)
	for _, p := range ps {
		if p.Etiqueta == "guardado" && p.Clase != "automatico" {
			t.Fatalf("la versión de guardado es purgable (RF-009): %+v", p)
		}
	}
}

func TestGuardarAlcanceYCierreGuardandoCreanVersion(t *testing.T) {
	e := nuevo002(t)
	p, doc := abrirVentasEditable(t, e)
	reemplazarTodo(t, e, doc, "Table dos {}\n", "g1")
	if _, err := e.c.Documentos.GuardarAlcance(AlcanceDTO{Alcance: "proyecto", ID: p.ID}); err != nil {
		t.Fatal(err)
	}
	doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas})
	r := reemplazarTodo(t, e, doc, "x", "g2")
	_ = r
	if _, err := e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{idVentas}, Decision: "guardar"}); err != nil {
		t.Fatal(err)
	}
	if v := puntosCon(t, e, idVentas, "guardado"); len(v) != 2 {
		t.Fatalf("versiones: %q", v)
	}
}

func TestGuardarComoConCambiosCreaVersion(t *testing.T) {
	e := nuevo002(t)
	d, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, d, "Table n {}\n", "g")
	if _, err = e.c.Documentos.GuardarComo(GuardarComoDTO{DocumentoID: d.ID, Destino: filepath.Join(t.TempDir(), "n.dbml")}); err != nil {
		t.Fatal(err)
	}
	if v := puntosCon(t, e, d.ID, "guardado"); len(v) != 1 || v[0] != "Table n {}\n" {
		t.Fatalf("versiones: %q", v)
	}
}

func TestElGuardadoAutomaticoNoCreaVersionDeGuardado(t *testing.T) {
	e := nuevo002(t)
	_, doc := abrirVentasEditable(t, e)
	reemplazarTodo(t, e, doc, "Table auto {}\n", "g1")
	if _, err := e.n.guardarUno(t.Context(), idVentas); err != nil {
		t.Fatal(err)
	}
	if v := puntosCon(t, e, idVentas, "guardado"); len(v) != 0 {
		t.Fatalf("versiones: %q", v)
	}
}

func TestRecargarYSobrescribirTrasConflictoCreanVersion(t *testing.T) {
	for _, accion := range []string{"recargar", "sobrescribir"} {
		t.Run(accion, func(t *testing.T) {
			e := nuevo002(t)
			_, doc := abrirVentasEditable(t, e)
			reemplazarTodo(t, e, doc, "Table local {}\n", "g1")
			ajeno := filepath.Join(e.carpeta, "modelos", "ventas.dbml")
			if err := os.WriteFile(ajeno, []byte("Table ajena {}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err == nil {
				t.Fatal("se esperaba conflicto")
			}
			r, err := e.c.Documentos.ResolverConflicto(ResolverDTO{DocumentoID: idVentas, Accion: accion})
			if err != nil {
				t.Fatal(err)
			}
			etiqueta := map[string]string{"recargar": "previo-a-operacion", "sobrescribir": "guardado"}[accion]
			if v := puntosCon(t, e, idVentas, etiqueta); len(v) != 1 || v[0] != "Table local {}\n" {
				t.Fatalf("versión %s: %q (texto %q)", etiqueta, v, r.Texto)
			}
		})
	}
}
