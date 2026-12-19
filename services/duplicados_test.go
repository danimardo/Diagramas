package services

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"diagramas/internal/documents"
	"diagramas/internal/validation"
)

// 002 T042 (RF-015a, CA-015a): un proyecto con el mismo identificador abierto
// desde otra ruta avisa y, si se acepta, se abre aislado y en solo lectura.

func copiaDeVentas(t *testing.T, e *entorno002) string {
	t.Helper()
	otra := filepath.Join(t.TempDir(), "ventas-copia")
	copiarArbol(t, e.carpeta, otra)
	return otra
}

func TestProyectoDuplicadoAvisaYCancelarNoAbreNada(t *testing.T) {
	e := nuevo002(t)
	orig := e.abrirVentas(t, true)
	otra := copiaDeVentas(t, e)
	_, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: otra})
	var ve *validation.Error
	if !errors.As(err, &ve) || ve.Codigo != CodigoProyectoDuplicado {
		t.Fatalf("se esperaba el aviso de duplicado: %v", err)
	}
	if ve.Parametros["ruta"] != e.carpeta || ve.Parametros["nombre"] == "" {
		t.Fatalf("el aviso indica la copia ya abierta: %+v", ve.Parametros)
	}
	if len(e.n.proyectos) != 1 || e.n.proyectos[orig.ID] == nil {
		t.Fatalf("cancelar no abre nada más: %d proyectos", len(e.n.proyectos))
	}
	// Volver a abrir la misma ruta no es un duplicado.
	if _, err = e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: e.carpeta}); err != nil {
		t.Fatalf("la misma ruta se reabre: %v", err)
	}
}

func TestCopiaDuplicadaSeAislaYNoSePuedeEditar(t *testing.T) {
	e := nuevo002(t)
	orig := e.abrirVentas(t, true)
	docO, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: orig.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	otra := copiaDeVentas(t, e)
	copia, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: otra, CopiaSoloLectura: true})
	if err != nil {
		t.Fatal(err)
	}
	if !copia.Copia || !copia.SoloLectura || copia.ID == orig.ID || copia.Documentos[0].ID == idVentas {
		t.Fatalf("la copia tiene identidad propia: %+v", copia)
	}
	if orig.Copia {
		t.Fatal("el original no es copia")
	}
	docC, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: copia.ID, DocumentoID: copia.Documentos[0].ID})
	if err != nil || !docC.SoloLectura || docC.Motivo != "copia-duplicada" || docC.ID == docO.ID {
		t.Fatalf("documento de la copia: %+v %v", docC, err)
	}
	if _, err = e.c.Documentos.AplicarCambios(CambiosDTO{DocumentoID: docC.ID, RevisionBase: docC.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: 1, Texto: "X"}}, Grupo: "g", Origen: "codigo"}); err == nil {
		t.Fatal("la copia no admite cambios")
	}
	// El original se edita y se guarda sin tocar la copia ni mezclar historial.
	reemplazarTodo(t, e, docO, "Table solo_original {}\n", "g")
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: docO.ID}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(otra, "modelos", "ventas.dbml")); string(b) == "Table solo_original {}\n" {
		t.Fatal("los archivos de la copia no cambian")
	}
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: docC.ID}); !validation.Es(err, documents.CodigoSoloLectura) {
		t.Fatalf("guardar la copia se rechaza: %v", err)
	}
	if i, _ := e.n.docs.Instantanea(docC.ID); i.Texto == "Table solo_original {}\n" {
		t.Fatal("la copia conserva su propio texto")
	}
	e.reloj.Avanzar(10 * time.Second)
	e.n.Tic(t.Context())
	puntosC, _ := e.n.hist.Puntos(t.Context(), docC.ID)
	puntosO, _ := e.n.hist.Puntos(t.Context(), docO.ID)
	for _, pc := range puntosC {
		for _, po := range puntosO {
			if pc.ContenidoSHA == po.ContenidoSHA && pc.ContenidoSHA != "" {
				t.Fatalf("el historial de la copia no comparte puntos con el original: %+v", pc)
			}
		}
	}
	// Las operaciones que escribirían el manifiesto se rechazan.
	if _, err = e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: copia.ID, Destino: filepath.Join(t.TempDir(), "x.diagramas")}); err == nil {
		t.Fatal("convertir una copia en solo lectura se rechaza")
	}
}

func TestCopiaDuplicadaConservaLaMismaIdentidadAlReabrir(t *testing.T) {
	e := nuevo002(t)
	e.abrirVentas(t, true)
	otra := copiaDeVentas(t, e)
	a, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: otra, CopiaSoloLectura: true})
	if err != nil {
		t.Fatal(err)
	}
	// «Reiniciar»: un núcleo nuevo sin el original abierto sigue dando la misma identidad.
	e2 := e.reiniciar(t)
	b, err := e2.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: otra, CopiaSoloLectura: true})
	if err != nil || b.ID != a.ID || b.Documentos[0].ID != a.Documentos[0].ID || !b.Copia {
		t.Fatalf("misma identidad tras reiniciar: %+v %+v %v", a, b, err)
	}
}

func TestPaqueteDuplicadoNoBorraLaCarpetaDeTrabajoDelOriginal(t *testing.T) {
	e := nuevo002(t)
	dir := t.TempDir()
	b, _ := os.ReadFile("../tests/fixtures/proyectos/hostiles/valido.diagramas")
	uno, dos := filepath.Join(dir, "uno.diagramas"), filepath.Join(dir, "dos.diagramas")
	_ = os.WriteFile(uno, b, 0o600)
	_ = os.WriteFile(dos, b, 0o600)
	orig, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: uno})
	if err != nil {
		t.Fatal(err)
	}
	trabajo := filepath.Join(e.datos, "trabajo", orig.ID, "manifest.json")
	if _, err = e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: dos}); !validation.Es(err, CodigoProyectoDuplicado) {
		t.Fatalf("duplicado de paquete: %v", err)
	}
	if _, err = os.Stat(trabajo); err != nil {
		t.Fatalf("el aviso no toca la carpeta de trabajo del original: %v", err)
	}
	copia, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: dos, CopiaSoloLectura: true})
	if err != nil || !copia.Copia || copia.ID == orig.ID {
		t.Fatalf("copia de paquete: %+v %v", copia, err)
	}
	if _, err = os.Stat(trabajo); err != nil {
		t.Fatalf("abrir la copia no borra el trabajo del original: %v", err)
	}
	if after, _ := os.ReadFile(dos); string(after) != string(b) {
		t.Fatal("el paquete de la copia no se modifica")
	}
}

func TestProyectoMovidoNoEsDuplicado(t *testing.T) {
	e := nuevo002(t)
	orig := e.abrirVentas(t, true)
	nueva := filepath.Join(t.TempDir(), "movida")
	if err := os.Rename(e.carpeta, nueva); err != nil {
		t.Fatal(err)
	}
	p, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: nueva})
	if err != nil || p.ID != orig.ID || p.Copia {
		t.Fatalf("relocalizar el proyecto movido lo sustituye sin aviso: %+v %v", p, err)
	}
}
