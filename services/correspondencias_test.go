package services

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/compare"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

func compararMig(t *testing.T, e *entorno002, pid string) ComparacionDTO {
	t.Helper()
	c, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "documento", DocumentoID: "d"}, Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c"}})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func corr(t *testing.T, e *entorno002, x CorrespondenciasDTO) CorrespondenciasResultadoDTO {
	t.Helper()
	r, err := e.c.Comparacion.Correspondencias(x)
	if err != nil {
		t.Fatalf("%s: %v", x.Accion, err)
	}
	return r
}

const viejo, nueva = "tabla:public.viejo", "tabla:public.nueva"

// 015 T015: vincular, guardar el conjunto, aplicarlo en otra comparación y
// llegar a la migración con los cambios de las columnas.
func TestConjuntoGuardarYAplicar(t *testing.T) {
	e, _, pid := entornoMig(t)
	c := compararMig(t, e, pid)
	base := CorrespondenciasDTO{ProyectoID: pid, ComparacionID: c.ID}
	con := func(f func(*CorrespondenciasDTO)) CorrespondenciasDTO { x := base; f(&x); return x }

	if _, err := e.c.Comparacion.Correspondencias(con(func(x *CorrespondenciasDTO) { x.Accion, x.Nombre = "guardar", "vacío" })); !validation.Es(err, compare.CodigoConjuntoNoVale) {
		t.Fatalf("sin confirmadas no hay nada que guardar: %v", err)
	}
	r := corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.Origen, x.Destino = "enlazar", viejo, nueva }))
	if len(r.Propuestas) != 1 || r.Propuestas[0].Origen.Nombre != "public.viejo" || r.Propuestas[0].Estado != "confirmada" {
		t.Fatalf("propuestas: %+v", r.Propuestas)
	}
	m, err := e.c.Migraciones.Preparar(PrepararDTO{ProyectoID: pid, ComparacionID: c.ID, Motor: "postgres", Version: "16"})
	if err != nil {
		t.Fatal(err)
	}
	tipos := map[string]int{}
	for _, o := range m.Operaciones {
		tipos[o.Tipo]++
	}
	if len(m.Operaciones) < 3 {
		t.Fatalf("la migración debe renombrar la tabla y cambiar sus columnas: %v", tipos)
	}
	r = corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.Nombre, x.Ubicacion = "guardar", "Ventas", "proyecto" }))
	if len(r.Conjuntos) != 1 || r.Conjuntos[0].Nombre != "Ventas" || len(r.Conjuntos[0].Correspondencias) != 1 {
		t.Fatalf("conjuntos: %+v", r.Conjuntos)
	}
	id := r.Conjuntos[0].ID

	// Otra comparación parte de cero; la vista previa no cambia nada.
	base.ComparacionID = compararMig(t, e, pid).ID
	r = corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.ConjuntoID, x.Simular = "aplicar", id, true }))
	if a := r.Aplicacion; a == nil || !a.Simulada || len(a.Aplicadas) != 1 || len(r.Propuestas) != 0 {
		t.Fatalf("vista previa: %+v %+v", r.Aplicacion, r.Propuestas)
	}
	r = corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.ConjuntoID = "aplicar", id }))
	if len(r.Propuestas) != 1 || r.Propuestas[0].Estado != "confirmada" {
		t.Fatalf("aplicado: %+v", r.Propuestas)
	}
	// Dejarla pendiente deshace el vínculo manual.
	r = corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.DiferenciaID = "pendiente", r.Propuestas[0].DiferenciaID }))
	if len(r.Propuestas) != 0 {
		t.Fatalf("desvinculado: %+v", r.Propuestas)
	}
	r = corr(t, e, con(func(x *CorrespondenciasDTO) { x.Accion, x.ConjuntoID = "eliminar", id }))
	if len(r.Conjuntos) != 0 {
		t.Fatalf("eliminado: %+v", r.Conjuntos)
	}
}

// CA-062k: un destino distinto del vigente se muestra y solo cambia si se elige.
func TestAplicarConjuntoMuestraElConflicto(t *testing.T) {
	antes := origenLeido(elm("tabla:public.a", "tabla", "", "a"))
	despues := origenLeido(elm("tabla:public.b", "tabla", "", "b"), elm("tabla:public.c", "tabla", "", "c"))
	c := &comparacionViva{Origen: despues, Destino: antes, Confirmados: map[string]bool{}, Vinculos: map[string]string{}}
	c.recalcular()
	if err := enlazar(c, "tabla:public.a", "tabla:public.b"); err != nil {
		t.Fatal(err)
	}
	xa, xd := extremosDe(antes.Instantanea), extremosDe(despues.Instantanea)
	k := compare.Conjunto{ID: "cj-1", Nombre: "n", Correspondencias: []compare.Correspondencia{
		{Origen: xa.extremo(xa.porID["tabla:public.a"]), Destino: xd.extremo(xd.porID["tabla:public.c"]), Estado: compare.EstadoConfirmada},
		{Origen: compare.Extremo{Nombre: "public.a", Huella: "otra"}, Destino: xd.extremo(xd.porID["tabla:public.c"]), Estado: compare.EstadoConfirmada},
	}}
	r := c.aplicar(k, nil, false)
	if len(r.Conflictos) != 1 || r.Conflictos[0] != (ConflictoConjuntoDTO{"public.a", "public.b", "public.c"}) || len(r.Pendientes) != 1 {
		t.Fatalf("conflicto: %+v", r)
	}
	if c.Vinculos["tabla:public.a"] != "tabla:public.b" {
		t.Fatal("un conflicto sin elegir no cambia nada")
	}
	if r = c.aplicar(k, []string{"public.a"}, false); len(r.Conflictos) != 0 || c.Vinculos["tabla:public.a"] != "tabla:public.c" {
		t.Fatalf("elegido: %+v %v", r, c.Vinculos)
	}
	// Un vínculo imposible no deja la comparación a medias.
	if err := enlazar(c, "tabla:public.a", "tabla:public.no"); !validation.Es(err, CodigoCmpNoEncontrada) || c.Vinculos["tabla:public.a"] != "tabla:public.c" {
		t.Fatalf("vínculo imposible: %v %v", err, c.Vinculos)
	}
}

// CA-062p: la excepción vive en el proyecto hasta publicarla.
func TestExcepcionYPublicacion(t *testing.T) {
	e, dm, pid := entornoMig(t)
	dm.DirBiblioteca = t.TempDir()
	c := compararMig(t, e, pid)
	base := CorrespondenciasDTO{ProyectoID: pid, ComparacionID: c.ID}
	x := base
	x.Accion, x.Origen, x.Destino = "enlazar", viejo, nueva
	corr(t, e, x)
	x = base
	x.Accion, x.Nombre, x.Ubicacion = "guardar", "Común", "biblioteca"
	bib := corr(t, e, x).Conjuntos[0]
	v, err := e.c.Comparacion.Vincular(VincularDTO{ProyectoID: pid, ConjuntoID: bib.ID, Modo: "vinculo"})
	if err != nil {
		t.Fatal(err)
	}
	x = base
	x.Accion, x.ConjuntoID, x.Origen, x.Destino = "excepcionar", v.ID, "public.viejo.x", "public.nueva.id"
	r := corr(t, e, x)
	for _, k := range r.Conjuntos {
		if want := map[string]int{v.ID: 1, bib.ID: 0}[k.ID]; len(k.Excepciones) != want {
			t.Errorf("%s: %d excepciones, quiere %d", k.ID, len(k.Excepciones), want)
		}
	}
	p, err := e.c.Comparacion.Publicar(PublicarDTO{ProyectoID: pid, ConjuntoID: v.ID, Origen: "public.viejo.x"})
	if err != nil || len(p.Correspondencias) != 2 || p.Version != 2 {
		t.Fatalf("publicado: %+v %v", p, err)
	}
	// Exportar e importar: el identificador que ya existe no se sustituye.
	ruta := filepath.Join(t.TempDir(), "conjunto.json")
	if err = e.c.Comparacion.Exportar(ExportarConjuntoDTO{ProyectoID: pid, ConjuntoID: bib.ID, Ruta: ruta}); err != nil {
		t.Fatal(err)
	}
	i, err := e.c.Comparacion.Importar(ImportarConjuntoDTO{ProyectoID: pid, ComparacionID: c.ID, Ruta: ruta, Ubicacion: "biblioteca"})
	if err != nil || i.ID == bib.ID || i.Correspondencias[0].Estado != "confirmada" {
		t.Fatalf("importado: %+v %v", i, err)
	}
	if fs, _ := os.ReadDir(dm.DirBiblioteca); len(fs) != 2 {
		t.Errorf("%d archivos en la biblioteca, quiere 2", len(fs))
	}
}

func origenLeido(es ...diff.Elemento) OrigenLeido {
	return OrigenLeido{Instantanea: diff.Instantanea{Elementos: es}}
}

// Un modelo cerrado del proyecto se compara desde su archivo, sin abrirlo; uno
// con errores se rechaza en lugar de proponer eliminar todas las tablas.
func TestOrigenDocumentoCerradoYConErrores(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	leer := OrigenesMigraciones(&Dependencias{Nucleo: e.n, ModeloDBML: analizadorDBML(t)})
	o := OrigenDTO{Tipo: "documento", DocumentoID: p.Documentos[0].ID}
	e.n.docs.Cerrar(o.DocumentoID)
	r, err := leer(t.Context(), p.ID, o)
	if err != nil || len(r.Instantanea.Elementos) == 0 {
		t.Fatalf("cerrado: %d elementos, %v", len(r.Instantanea.Elementos), err)
	}
	if len(e.n.docs.Abiertos()) != 0 {
		t.Error("comparar no debe abrir el documento")
	}
	ab, err := e.n.proyecto(p.ID)
	if err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(ab.raiz, filepath.FromSlash(p.Documentos[0].Ruta))
	if err = os.WriteFile(ruta, []byte("Table rota {"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = leer(t.Context(), p.ID, o); !validation.Es(err, CodigoCmpModeloConErrores) {
		t.Fatalf("con errores: %v", err)
	}
	if _, err = leer(t.Context(), p.ID, OrigenDTO{Tipo: "documento", DocumentoID: "ajeno"}); err == nil {
		t.Fatal("un documento ajeno al proyecto no se lee")
	}
}
