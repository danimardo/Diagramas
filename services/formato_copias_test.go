package services

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/projects"
	"diagramas/internal/validation"
)

// 002 T064: convertir carpeta ↔ paquete con documentos abiertos (RF-096).

func TestConvertirConDocumentosAbiertos(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	original := doc.Texto
	reemplazarTodo(t, e, doc, "Table sin_guardar {}\n", "g")

	paquete := filepath.Join(t.TempDir(), "ventas.diagramas")
	if _, err = e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: paquete}); !validation.Es(err, CodigoProyectoConCambios) {
		t.Fatalf("con cambios sin guardar no se convierte: %v", err)
	}
	if _, errS := os.Stat(paquete); errS == nil {
		t.Fatal("no debe crearse nada")
	}
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	guardado := "Table sin_guardar {}\n"

	q, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: paquete})
	if err != nil || !q.Paquete || q.ID != p.ID || q.Documentos[0].ID != idVentas {
		t.Fatalf("a paquete: %+v %v", q, err)
	}
	if _, err = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); !validation.Es(err, documents.CodigoNoEncontrado) {
		t.Fatalf("el documento de la carpeta se cierra: %v", err)
	}
	doc, err = e.c.Documentos.Abrir(AbrirDTO{ProyectoID: q.ID, DocumentoID: idVentas})
	if err != nil || doc.Texto != guardado || doc.SoloLectura {
		t.Fatalf("reabrir en el paquete: %+v %v", doc, err)
	}
	reemplazarTodo(t, e, doc, "Table en_paquete {}\n", "g2")
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(e.carpeta, "modelos", "ventas.dbml")); string(b) != guardado || string(b) == original {
		t.Fatalf("la carpeta original no se toca tras convertir: %q", b)
	}

	carpeta := filepath.Join(t.TempDir(), "vuelta")
	r, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: q.ID, Destino: carpeta})
	if err != nil || r.Paquete || r.ID != p.ID || r.Documentos[0].ID != idVentas {
		t.Fatalf("a carpeta: %+v %v", r, err)
	}
	doc, err = e.c.Documentos.Abrir(AbrirDTO{ProyectoID: r.ID, DocumentoID: idVentas})
	if err != nil || doc.Texto != "Table en_paquete {}\n" {
		t.Fatalf("reabrir en la carpeta: %+v %v", doc, err)
	}
}

// 002 T065: copia cifrada y archivos vinculados desde el servicio (RF-082,
// RF-083).
func TestCopiaCifradaConVinculadosDesdeElServicio(t *testing.T) {
	e := nuevo002(t)
	m, _ := projects.AbrirCarpeta(e.carpeta)
	idExt, _ := m.Manifiesto.AgregarDocumento("", "dbml", true)
	datos, _ := m.Manifiesto.Serializar()
	_ = os.WriteFile(filepath.Join(e.carpeta, "manifest.json"), datos, 0o600)
	externo := filepath.Join(t.TempDir(), "externo.dbml")
	_ = os.WriteFile(externo, []byte("Table externa {}\n"), 0o600)
	p := e.abrirVentas(t, true)
	if err := e.n.vinculos.Fijar(t.Context(), idExt, externo); err != nil {
		t.Fatal(err)
	}
	destino := t.TempDir()
	const clave = "una-clave-portable"

	// Sin pedirlo no entra y se avisa de la dependencia.
	c, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: destino})
	if err != nil || c.Dependencias != 1 || c.Cifrada {
		t.Fatalf("sin vinculados: %+v %v", c, err)
	}
	// Pedido pero sin permiso de lectura sobre el recurso externo (RF-022).
	c, err = e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: destino, IncluirVinculados: true})
	if err != nil || c.Dependencias != 1 {
		t.Fatalf("sin permiso: %+v %v", c, err)
	}
	if _, err = e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: externo, Lectura: true}); err != nil {
		t.Fatal(err)
	}
	c, err = e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: destino, IncluirVinculados: true, Cifrar: true, Contrasena: clave})
	if err != nil || c.Dependencias != 0 || !c.Cifrada {
		t.Fatalf("cifrada con vinculados: %+v %v", c, err)
	}
	if err = e.c.Copias.Verificar(CopiaRefDTO{CopiaID: c.ID, Contrasena: "otra-clave-distinta"}); err == nil {
		t.Fatal("clave errónea")
	}
	if err = e.c.Copias.Verificar(CopiaRefDTO{CopiaID: c.ID, Contrasena: clave}); err != nil {
		t.Fatal(err)
	}
	restaurado := filepath.Join(t.TempDir(), "r")
	if _, err = e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: restaurado, Contrasena: "otra-clave-distinta"}); err == nil {
		t.Fatal("restaurar con clave errónea")
	}
	if _, errS := os.Stat(restaurado); errS == nil {
		t.Fatal("sin salida con clave errónea")
	}
	if _, err = e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: restaurado, Contrasena: clave}); err != nil {
		t.Fatal(err)
	}
	if b, errL := os.ReadFile(filepath.Join(restaurado, "vinculados", idExt, "externo.dbml")); errL != nil || string(b) != "Table externa {}\n" {
		t.Fatalf("vinculado restaurado: %q %v", b, errL)
	}
}
