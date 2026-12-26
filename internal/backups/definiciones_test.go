package backups

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// 002 (RF-082, CA-082a, T097): las definiciones SQL completas solo entran en
// las copias, manuales y automáticas, si el proyecto lo pide.

const (
	docReferencia = "doc-ventas"
	marcaSQL      = "SECRETO-DE-LA-DEFINICION"
)

func conReferencia(t *testing.T) string {
	t.Helper()
	origen := proyectoDePrueba(t)
	raiz, err := os.OpenRoot(origen)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raiz.Close() }()
	err = reverse.NuevasReferencias(raiz).Guardar(reverse.Registro{DocumentoID: docReferencia, ConexionID: "c1", Importacion: reverse.Importacion{
		ID: "i1", ConexionID: "c1", Instante: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC), Motor: "postgresql",
		Objetos:                 []reverse.Objeto{{ID: "vista:public.activos", Categoria: "vista", Esquema: "public", Nombre: "activos"}},
		DefinicionesConservadas: true,
		Definiciones:            map[string]string{"vista:public.activos": "SELECT '" + marcaSQL + "'"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	return origen
}

func referenciaEnCopia(t *testing.T, ruta string) string {
	t.Helper()
	z, err := zip.OpenReader(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	for _, f := range z.File {
		if f.Name != "ingenieria/"+docReferencia+".json" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		b, err := io.ReadAll(r)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Fatalf("la copia %s no lleva la referencia", ruta)
	return ""
}

func comprobarCopia(t *testing.T, p *perfil, c Copia, conDefiniciones bool) {
	t.Helper()
	ref := referenciaEnCopia(t, c.Ruta)
	if strings.Contains(ref, marcaSQL) != conDefiniciones || !strings.Contains(ref, `"activos"`) {
		t.Fatalf("definiciones=%v: %s", conDefiniciones, ref)
	}
	if err := p.copias.Verificar(t.Context(), c.ID, ""); err != nil {
		t.Fatalf("verificar: %v", err)
	}
	destino := filepath.Join(t.TempDir(), "restaurado")
	if _, err := p.copias.Restaurar(t.Context(), c.Ruta, destino, ""); err != nil {
		t.Fatalf("restaurar: %v", err)
	}
	raiz, err := os.OpenRoot(destino)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = raiz.Close() }()
	reg, ok, err := reverse.NuevasReferencias(raiz).Cargar(docReferencia)
	if err != nil || !ok || reg.Importacion.DefinicionesConservadas != conDefiniciones || (len(reg.Importacion.Definiciones) > 0) != conDefiniciones {
		t.Fatalf("referencia restaurada: %+v %v %v", reg.Importacion, ok, err)
	}
}

func TestCopiaManualSegunDefiniciones(t *testing.T) {
	for _, incluir := range []bool{false, true} {
		p, origen := nuevoPerfil(t), conReferencia(t)
		if v, err := p.copias.IncluirDefiniciones(t.Context(), idPrueba); err != nil || v {
			t.Fatalf("por omisión no se incluyen: %v %v", v, err)
		}
		if err := p.copias.FijarDefiniciones(t.Context(), idPrueba, incluir); err != nil {
			t.Fatal(err)
		}
		c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		comprobarCopia(t, p, c, incluir)
	}
}

func TestCopiaAutomaticaSinDefiniciones(t *testing.T) {
	p, origen := nuevoPerfil(t), conReferencia(t)
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: t.TempDir()}
	if _, err := p.copias.Automatica(t.Context(), pa); err != nil {
		t.Fatal(err)
	}
	modificar(t, origen, "Table a {\n id int\n}\n")
	if hecha, err := p.copias.Automatica(t.Context(), pa); err != nil || !hecha {
		t.Fatalf("automática: %v %v", hecha, err)
	}
	cs, err := p.copias.Listar(t.Context(), idPrueba)
	if err != nil || len(cs) != 1 {
		t.Fatalf("copias: %+v %v", cs, err)
	}
	comprobarCopia(t, p, cs[0], false)
}

func TestCopiaConReferenciaIlegible(t *testing.T) {
	p, origen := nuevoPerfil(t), conReferencia(t)
	roto := filepath.Join(origen, "ingenieria", docReferencia+".json")
	if err := os.WriteFile(roto, []byte(`{"definiciones":"`+marcaSQL), 0o600); err != nil {
		t.Fatal(err)
	}
	destino := t.TempDir()
	for _, cifrar := range []bool{false, true} {
		_, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino, Cifrar: cifrar, Contrasena: "una-clave-portable"})
		if !validation.Es(err, reverse.CodigoReferenciaIlegible) {
			t.Fatalf("cifrar=%v: %v", cifrar, err)
		}
		if a := archivos(t, destino); len(a) != 0 {
			t.Fatalf("no debe quedar nada: %v", a)
		}
	}
}
