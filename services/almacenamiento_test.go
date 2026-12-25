package services

import (
	"testing"

	"diagramas/internal/history"
	"diagramas/internal/validation"
)

// 002 T086 (RF-088): Preferencias › Almacenamiento.

func TestAlmacenamientoPorProyectoLiberarYLimites(t *testing.T) {
	e := nuevo002(t)
	// Historial anterior a abrir el proyecto: se le asigna al abrirlo.
	if _, err := e.n.hist.CrearPunto(t.Context(), idVentas, []byte("automático antiguo"), history.Automatico, ""); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	if _, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.c.Historial.CrearPunto(CrearPuntoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	a, err := e.c.Historial.Almacenamiento()
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Proyectos) != 1 || a.Proyectos[0].ID != p.ID || a.Proyectos[0].Nombre != p.Nombre || a.Proyectos[0].Bytes != a.Bytes {
		t.Fatalf("almacenamiento %+v", a)
	}
	if len(a.Proyectos[0].Tipos) != 2 || a.Proyectos[0].Tipos[0].Tipo != "manual" || a.Proyectos[0].Tipos[1].Tipo != "automatico" {
		t.Fatalf("tipos %+v", a.Proyectos[0].Tipos)
	}
	if a.Limites != (LimitesHistorialDTO{Dias: 90, Versiones: 100, Megabytes: 1024}) {
		t.Fatalf("límites %+v", a.Limites)
	}
	pedido := LiberarHistorialDTO{Proyectos: []string{p.ID}}
	previa, err := e.c.Historial.PrevisualizarLiberacion(pedido)
	if err != nil || previa.Puntos != 1 {
		t.Fatalf("vista previa %+v %v", previa, err)
	}
	hecho, err := e.c.Historial.Liberar(pedido)
	if err != nil || hecho != previa {
		t.Fatalf("liberar %+v %v", hecho, err)
	}
	ps, _ := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: idVentas})
	if len(ps) != 1 || ps[0].Clase != "manual" {
		t.Fatalf("quedan %+v", ps)
	}
	nuevos := LimitesHistorialDTO{Dias: 30, Versiones: 50, Megabytes: 500}
	if _, err = e.c.Historial.PrevisualizarLimites(nuevos); err != nil {
		t.Fatal(err)
	}
	a, err = e.c.Historial.GuardarLimites(nuevos)
	if err != nil || a.Limites != nuevos {
		t.Fatalf("guardar límites %+v %v", a.Limites, err)
	}
	if _, err = e.c.Historial.GuardarLimites(LimitesHistorialDTO{Dias: 0, Versiones: 50, Megabytes: 500}); !validation.Es(err, history.CodigoLimiteNoValido) {
		t.Fatalf("fuera de intervalo: %v", err)
	}
	// Otra ejecución conserva los límites.
	otro := NuevoNucleo(OpcionesNucleo{Base: e.base.DB(), Datos: e.datos, Reloj: e.reloj, Preferencias: e.n.op.Preferencias})
	if l := otro.hist.Limites(); l.Dias != 30 || l.VersionesPorDocumento != 50 || l.BytesTotales != 500<<20 {
		t.Fatalf("persistidos %+v", l)
	}
}
