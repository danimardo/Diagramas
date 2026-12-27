package backups

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/reverse"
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

// enCopia lee los nombres de las entradas de una copia sin cifrar.
func enCopia(t *testing.T, ruta string) []string {
	t.Helper()
	z, err := zip.OpenReader(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = z.Close() }()
	var r []string
	for _, f := range z.File {
		r = append(r, f.Name)
	}
	return r
}

// conReferenciaRota añade a la referencia legible otra que no se puede leer.
func conReferenciaRota(t *testing.T) (origen, rota string) {
	t.Helper()
	origen = conReferencia(t)
	rota = "ingenieria/doc-roto.json"
	if err := os.WriteFile(filepath.Join(origen, filepath.FromSlash(rota)), []byte(`{"definiciones":"`+marcaSQL), 0o600); err != nil {
		t.Fatal(err)
	}
	return origen, rota
}

// 002 T098 (RF-082, CA-082b).
func comprobarSinRota(t *testing.T, p *perfil, c Copia, rota string) {
	t.Helper()
	quiero := []Entrada{{Ruta: rota, Motivo: MotivoReferenciaIlegible}}
	if o := c.Informe.Omitidas(); !slices.Equal(o, quiero) {
		t.Fatalf("omitidas: %+v", o)
	}
	nombres := enCopia(t, c.Ruta)
	if slices.Contains(nombres, rota) || !slices.Contains(nombres, "manifest.json") || !slices.Contains(nombres, "modelos/ventas.dbml") {
		t.Fatalf("contenido: %v", nombres)
	}
	inf, err := verificarPaquete(c.Ruta)
	if err != nil || !slices.Equal(inf.Omitidas(), quiero) {
		t.Fatalf("informe de la copia: %+v %v", inf, err)
	}
	comprobarCopia(t, p, c, false) // el resto verifica y se restaura
}

func TestCopiaManualExcluyeSoloLaReferenciaIlegible(t *testing.T) {
	p := nuevoPerfil(t)
	origen, rota := conReferenciaRota(t)
	c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	comprobarSinRota(t, p, c, rota)
	cifrada, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: t.TempDir(), Cifrar: true, Contrasena: "una-clave-portable"})
	if err != nil || len(cifrada.Informe.Omitidas()) != 1 {
		t.Fatalf("cifrada: %+v %v", cifrada.Informe, err)
	}
}

func TestCopiaAutomaticaExcluyeSoloLaReferenciaIlegible(t *testing.T) {
	p := nuevoPerfil(t)
	origen, rota := conReferenciaRota(t)
	var hecha Copia
	pa := Automatico{ID: idPrueba, Nombre: "Ventas", Origen: origen, Documentos: t.TempDir(), AlCopiada: func(c Copia) { hecha = c }}
	if _, err := p.copias.Automatica(t.Context(), pa); err != nil {
		t.Fatal(err)
	}
	modificar(t, origen, "Table a {\n id int\n}\n")
	if ok, err := p.copias.Automatica(t.Context(), pa); err != nil || !ok {
		t.Fatalf("automática: %v %v", ok, err)
	}
	comprobarSinRota(t, p, hecha, rota)
}

// 002 T100 (RF-082, CA-082c): mientras las copias omitan una referencia, se
// conserva además la última que la incluyó. Una copia que la llevó ya
// estropeada (con las definiciones marcadas) no cuenta.
func TestRetencionConservaLaUltimaCopiaConLaReferencia(t *testing.T) {
	p := nuevoPerfil(t)
	origen, destino := conReferencia(t), t.TempDir()
	copiar := func() Copia {
		t.Helper()
		p.reloj.Avanzar(time.Hour)
		c, err := p.copias.Crear(t.Context(), Solicitud{Origen: origen, Destino: destino})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	marcar := func(v bool) {
		t.Helper()
		if err := p.copias.FijarDefiniciones(t.Context(), idPrueba, v); err != nil {
			t.Fatal(err)
		}
	}
	existe := func(c Copia) bool {
		_, err := os.Stat(c.Ruta)
		return err == nil
	}
	vieja, buena := copiar(), copiar()
	refs, err := filepath.Glob(filepath.Join(origen, "ingenieria", "*.json"))
	if err != nil || len(refs) != 1 {
		t.Fatalf("referencias: %v %v", refs, err)
	}
	original, err := os.ReadFile(refs[0])
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(refs[0], []byte(`{"definiciones":"`+marcaSQL), 0o600); err != nil {
		t.Fatal(err)
	}
	marcar(true)
	rota := copiar()
	marcar(false)
	var ultima Copia
	for range Conservar + 2 {
		ultima = copiar()
	}
	if len(ultima.Informe.Omitidas()) != 1 {
		t.Fatalf("la copia debía omitirla: %+v", ultima.Informe)
	}
	if !existe(buena) || existe(vieja) || existe(rota) {
		t.Fatalf("buena=%v vieja=%v rota=%v", existe(buena), existe(vieja), existe(rota))
	}
	lista, err := p.copias.Listar(t.Context(), idPrueba)
	if err != nil || len(lista) != Conservar+1 || len(archivos(t, destino)) != Conservar+1 {
		t.Fatalf("una copia de más: %d %v %v", len(lista), archivos(t, destino), err)
	}
	// Reparada, la siguiente copia no omite nada y la de más se borra.
	if err = os.WriteFile(refs[0], original, 0o600); err != nil {
		t.Fatal(err)
	}
	copiar()
	if existe(buena) || len(archivos(t, destino)) != Conservar {
		t.Fatalf("tras reparar: %v", archivos(t, destino))
	}
}
