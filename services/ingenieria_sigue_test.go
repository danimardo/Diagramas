package services

import (
	"os"
	"path/filepath"
	"testing"
)

// Defecto D28-A (014/015): la referencia de importación sigue al archivo al
// incorporarlo a un proyecto o guardarlo sobre un modelo, y sobrevive al
// reinicio.

// reiniciar sustituye el núcleo por otro sobre los mismos datos, como al
// cerrar y volver a abrir la aplicación.
func (x *entornoInversa) reiniciar(t *testing.T) {
	t.Helper()
	op := x.n.op
	n := NuevoNucleo(op)
	x.n = n
	d := &Dependencias{Nucleo: n, Preferencias: op.Preferencias, ModeloDBML: analizadorDBML(t), Emisor: x.em, Ingenieria: x.dep}
	x.dep.nucleo = nil
	x.c = Nuevos(d)
	x.ing = NuevoIngenieriaInversa(d)
}

func (x *entornoInversa) exigirRegistro(t *testing.T, proyecto, documento, anterior string) {
	t.Helper()
	reg, ok := x.dep.registroDe(t.Context(), documento)
	if !ok || reg.ConexionID != "c1" || reg.ProyectoID != proyecto {
		t.Fatalf("el modelo %s no conserva la referencia de importación: ok=%v %s/%s", documento, ok, reg.ProyectoID, reg.ConexionID)
	}
	if anterior != "" {
		if _, ok := x.dep.registroDe(t.Context(), anterior); ok {
			t.Fatalf("queda la referencia del documento sustituido %s", anterior)
		}
	}
}

func TestLaImportacionSigueAlIncorporarAlProyecto(t *testing.T) {
	for _, conceder := range []bool{true, false} {
		x := nuevoInversa(t)
		p := x.abrirVentas(t, conceder)
		doc := x.importarEn(t, p.ID)
		if !conceder { // importado sin escritura: la referencia está en la cuenta
			x.abrirVentas(t, true)
		}
		r, err := x.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID,
			Documentos: []IncorporadoDTO{{DocumentoID: doc.ID, Ruta: "modelos/importado.dbml"}}})
		if err != nil {
			t.Fatal(err)
		}
		nuevo := r.Documentos[0].Documento.ID
		x.exigirRegistro(t, p.ID, nuevo, doc.ID)
		x.reiniciar(t)
		x.abrirVentas(t, false)
		x.exigirRegistro(t, p.ID, nuevo, doc.ID)
		if _, err = x.ing.Comparar(RefDocumentoDTO{DocumentoID: nuevo}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLaImportacionSigueAlGuardarSobreUnModeloDelProyecto(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	doc := x.importarEn(t, p.ID)
	destino := filepath.Join(x.carpeta, "modelos", "ventas.dbml")
	if _, err := x.c.Documentos.GuardarComo(GuardarComoDTO{DocumentoID: doc.ID, Destino: destino}); err != nil {
		t.Fatal(err)
	}
	x.exigirRegistro(t, p.ID, idVentas, "")
	x.reiniciar(t)
	x.abrirVentas(t, false)
	x.exigirRegistro(t, p.ID, idVentas, "")
}

func TestLaImportacionSigueAlArchivoSueltoTrasReiniciar(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	doc := x.importarEn(t, p.ID)
	destino := filepath.Join(t.TempDir(), "suelto.dbml")
	if _, err := x.c.Documentos.GuardarComo(GuardarComoDTO{DocumentoID: doc.ID, Destino: destino}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(destino); err != nil {
		t.Fatal(err)
	}
	x.reiniciar(t)
	x.abrirVentas(t, false)
	reabierto, err := x.c.Documentos.Abrir(AbrirDTO{RutaLocal: destino})
	if err != nil {
		t.Fatal(err)
	}
	x.exigirRegistro(t, p.ID, reabierto.ID, "")
	r, err := x.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID,
		Documentos: []IncorporadoDTO{{DocumentoID: reabierto.ID, Ruta: "modelos/suelto.dbml"}}})
	if err != nil {
		t.Fatal(err)
	}
	x.exigirRegistro(t, p.ID, r.Documentos[0].Documento.ID, reabierto.ID)
}
