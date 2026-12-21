package drawio_test

import (
	"bytes"
	"compress/flate"
	"encoding/base64"
	stderrors "errors"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/interchange/drawio"
	"diagramas/internal/validation"
)

func corpus(tb testing.TB, nombre string) []byte {
	tb.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "intercambio", "drawio", nombre))
	if err != nil {
		tb.Fatal(err)
	}
	return b
}

func leer(t *testing.T, nombre string) *drawio.Propuesta {
	t.Helper()
	p, err := drawio.Analizar(corpus(t, nombre), drawio.Opciones{})
	if err != nil {
		t.Fatalf("%s: %v", nombre, err)
	}
	return p
}

func objeto(p *drawio.Propuesta, id string) (drawio.Objeto, bool) {
	i := slices.IndexFunc(p.Objetos, func(o drawio.Objeto) bool { return o.ID == id })
	if i < 0 {
		return drawio.Objeto{}, false
	}
	return p.Objetos[i], true
}

func TestSinComprimirRecuperaTablasYRelacion(t *testing.T) {
	p := leer(t, "sin-comprimir.drawio")
	if len(p.Esquema.Tablas) != 2 {
		t.Fatalf("tablas = %+v", p.Esquema.Tablas)
	}
	cli := p.Esquema.Tablas[0]
	if cli.Nombre != "clientes" || len(cli.Columnas) != 2 || cli.Columnas[0].Nombre != "id" || cli.Columnas[0].Tipo != "integer" {
		t.Errorf("clientes = %+v", cli)
	}
	if len(p.Esquema.ClavesForaneas) != 1 {
		t.Fatalf("relaciones = %+v", p.Esquema.ClavesForaneas)
	}
	fk := p.Esquema.ClavesForaneas[0]
	if fk.Tabla.Nombre != "pedidos" || fk.Columnas[0] != "cliente_id" || fk.Referencia.Nombre != "clientes" || fk.ColumnasRef[0] != "id" {
		t.Errorf("relación = %+v", fk)
	}
	nota, ok := objeto(p, "nota")
	if !ok || nota.Tipo != drawio.TipoGrafico || nota.Etiqueta != "Nota libre" || nota.Geometria != (diagrams.Rect{X: 40, Y: 200, Ancho: 160, Alto: 60}) || !nota.Seleccionado {
		t.Errorf("nota = %+v", nota)
	}
	if r, ok := objeto(p, "ref-1"); !ok || r.Tipo != drawio.TipoRelacion || len(r.Puntos) != 1 {
		t.Errorf("arista = %+v", r)
	}
}

func TestComprimidoIgualQueSinComprimir(t *testing.T) {
	a := leer(t, "sin-comprimir.drawio")
	b := leer(t, "comprimido.drawio")
	if len(a.Objetos) != len(b.Objetos) || len(a.Esquema.Tablas) != len(b.Esquema.Tablas) {
		t.Fatalf("objetos %d/%d, tablas %d/%d", len(a.Objetos), len(b.Objetos), len(a.Esquema.Tablas), len(b.Esquema.Tablas))
	}
	for i := range a.Objetos {
		if a.Objetos[i].ID != b.Objetos[i].ID || a.Objetos[i].Geometria != b.Objetos[i].Geometria {
			t.Errorf("objeto %d: %+v / %+v", i, a.Objetos[i], b.Objetos[i])
		}
	}
}

func TestHostiles(t *testing.T) {
	casos := map[string]struct {
		codigo, clave, valor string
	}{
		"hostil-bomba.drawio":     {drawio.CodigoTopeSuperado, "campo", "proporcion"},
		"hostil-entidades.drawio": {drawio.CodigoXMLNoValido, "motivo", "dtd"},
		"hostil-truncado.drawio":  {drawio.CodigoXMLNoValido, "motivo", "sintaxis"},
	}
	for nombre, c := range casos {
		_, err := drawio.Analizar(corpus(t, nombre), drawio.Opciones{})
		v, ok := errors(err)
		if !ok || v.Codigo != c.codigo || v.Parametros[c.clave] != c.valor {
			t.Errorf("%s: err = %v, quiere %s %s=%s", nombre, err, c.codigo, c.clave, c.valor)
		}
	}
}

func errors(err error) (*validation.Error, bool) {
	return stderrors.AsType[*validation.Error](err)
}

func TestDescompresionConTopeDeTamano(t *testing.T) {
	modelo := `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` + strings.Repeat(`<mxCell id="x" parent="1"/>`, 1) + `</root></mxGraphModel>`
	arch := envolver(comprimir(t, modelo))
	if _, err := drawio.Analizar(arch, drawio.Opciones{MaxDescomprimido: 32}); !validation.Es(err, drawio.CodigoTopeSuperado) {
		t.Fatalf("err = %v", err)
	}
	// Recuperación: con el tope por omisión el mismo archivo se lee.
	if _, err := drawio.Analizar(arch, drawio.Opciones{}); err != nil {
		t.Fatalf("con tope por omisión: %v", err)
	}
}

func TestCompresionCorrupta(t *testing.T) {
	for nombre, contenido := range map[string]string{
		"base64":  "@@@no-es-base64@@@",
		"deflate": base64.StdEncoding.EncodeToString([]byte("no es deflate")),
	} {
		_, err := drawio.Analizar(envolver(contenido), drawio.Opciones{})
		v, ok := errors(err)
		if !ok || v.Codigo != drawio.CodigoXMLNoValido || v.Parametros["motivo"] != nombre {
			t.Errorf("%s: err = %v", nombre, err)
		}
	}
}

func comprimir(t *testing.T, s string) string {
	t.Helper()
	var b bytes.Buffer
	w, err := flate.NewWriter(&b, 9)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(url.PathEscape(s))); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func envolver(contenido string) []byte {
	return []byte(`<mxfile><diagram id="d" name="p">` + contenido + `</diagram></mxfile>`)
}

func TestContenidoActivoBloqueado(t *testing.T) {
	p := leer(t, "hostil-activo.drawio")
	bloqueados := map[string]string{}
	for _, b := range p.Bloqueados {
		bloqueados[b.ID] = b.Motivo
	}
	quiere := map[string]string{"enlace": "javascript", "html": "html-activo", "imagen": "recurso-remoto"}
	for id, motivo := range quiere {
		if bloqueados[id] != motivo {
			t.Errorf("%s: bloqueado por %q, quiere %q", id, bloqueados[id], motivo)
		}
		if _, ok := objeto(p, id); ok {
			t.Errorf("%s: el objeto bloqueado sigue en la propuesta", id)
		}
	}
	// Una forma de complemento desconocida no es activa: se conserva como
	// gráfico con su pérdida.
	o, ok := objeto(p, "plugin")
	if !ok || !slices.Contains(o.Perdidas, drawio.PerdidaFormaDesconocida) {
		t.Errorf("plugin = %+v", o)
	}
	if !slices.ContainsFunc(p.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == drawio.CodigoContenidoActivo }) {
		t.Errorf("falta el diagnóstico de contenido activo: %+v", p.Diagnosticos)
	}
}

func TestHTMLSeguroSeConvierteEnTexto(t *testing.T) {
	src := `<mxGraphModel><root><mxCell id="0"/><mxCell id="1" parent="0"/>` +
		`<mxCell id="h" value="&lt;b&gt;Hola&lt;/b&gt; &amp;amp; adiós" style="html=1;fillColor=#ffffff;" vertex="1" parent="1"><mxGeometry x="1" y="2" width="3" height="4" as="geometry"/></mxCell>` +
		`<mxCell id="l" value="ir" vertex="1" parent="1"><mxGeometry width="3" height="4" as="geometry"/></mxCell>` +
		`</root></mxGraphModel>`
	p, err := drawio.Analizar([]byte(src), drawio.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	o, _ := objeto(p, "h")
	if o.Etiqueta != "Hola & adiós" || !slices.Contains(o.Perdidas, drawio.PerdidaFormatoHTML) {
		t.Errorf("html = %+v", o)
	}
}

func TestRelacionAmbiguaNoSeRecupera(t *testing.T) {
	// Una arista sin flechas ER entre dos tablas es un gráfico, no una
	// relación: la semántica solo se recupera si es inequívoca.
	src := strings.Replace(string(corpus(t, "sin-comprimir.drawio")), "endArrow=ERone;startArrow=ERmany;", "", 1)
	p, err := drawio.Analizar([]byte(src), drawio.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Esquema.ClavesForaneas) != 0 {
		t.Errorf("relación recuperada sin flechas ER: %+v", p.Esquema.ClavesForaneas)
	}
	// Y una tabla con una fila sin tipo tampoco es una tabla.
	src = strings.Replace(string(corpus(t, "sin-comprimir.drawio")), `value="correo: varchar"`, `value="correo"`, 1)
	p, err = drawio.Analizar([]byte(src), drawio.Opciones{})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Esquema.Tablas) != 1 || p.Esquema.Tablas[0].Nombre != "pedidos" {
		t.Errorf("tablas = %+v", p.Esquema.Tablas)
	}
}

func TestOriginalIntacto(t *testing.T) {
	b := corpus(t, "comprimido.drawio")
	copia := bytes.Clone(b)
	if _, err := drawio.Analizar(b, drawio.Opciones{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, copia) {
		t.Fatal("Analizar modificó la entrada")
	}
}

func escena() diagrams.Escena {
	return diagrams.Escena{
		Estado: diagrams.Vigente,
		Elementos: []diagrams.Elemento{
			{ID: "tabla:public.a", Tipo: "tabla", Geometria: diagrams.Rect{X: 10, Y: 20, Ancho: 240, Alto: 80}, Estilo: "tabla", Etiqueta: `a & "b" <c>`},
			{ID: "columna:public.a.id", Tipo: "columna", Geometria: diagrams.Rect{X: 10, Y: 52, Ancho: 240, Alto: 24}, Estilo: "columna-pk", Etiqueta: "id", Padre: "tabla:public.a"},
			{ID: "tabla:public.b", Tipo: "tabla", Geometria: diagrams.Rect{X: 400, Y: 20, Ancho: 240, Alto: 56}, Estilo: "tabla", Etiqueta: "b"},
		},
		Relaciones: []diagrams.Relacion{
			{ID: "relacion:x", Tipo: "fisica", Origen: "tabla:public.b", Destino: "columna:public.a.id", Puntos: []diagrams.Punto{{X: 400, Y: 40}, {X: 300, Y: 40}, {X: 250, Y: 64}}, Estilo: "relacion-fisica", Cardinalidad: "N:1"},
		},
	}
}

func TestExportarIdaYVuelta(t *testing.T) {
	e := escena()
	out, perdidas, err := drawio.Exportar(e, drawio.OpcionesExportar{Nombre: "página <1>"})
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out, []byte("<c>")) || !bytes.HasPrefix(out, []byte("<mxfile")) {
		t.Fatalf("salida mal escapada o sin mxfile:\n%s", out)
	}
	if !slices.Contains(perdidas, drawio.PerdidaSemantica) {
		t.Errorf("pérdidas declaradas = %v, quiere %s", perdidas, drawio.PerdidaSemantica)
	}
	p, err := drawio.Analizar(out, drawio.Opciones{})
	if err != nil {
		t.Fatalf("reimportar: %v\n%s", err, out)
	}
	for _, el := range e.Elementos {
		o, ok := objeto(p, string(el.ID))
		if !ok || o.Etiqueta != el.Etiqueta || o.Geometria != el.Geometria {
			t.Errorf("%s: %+v, quiere etiqueta %q y %+v", el.ID, o, el.Etiqueta, el.Geometria)
		}
	}
	r, ok := objeto(p, "relacion:x")
	if !ok || r.Origen != "tabla:public.b" || r.Destino != "columna:public.a.id" || len(r.Puntos) != 1 {
		t.Errorf("relación = %+v", r)
	}
	// La salida es determinista.
	otra, _, _ := drawio.Exportar(e, drawio.OpcionesExportar{Nombre: "página <1>"})
	if !bytes.Equal(out, otra) {
		t.Error("la exportación no es determinista")
	}
}

func FuzzAnalizar(f *testing.F) {
	for _, n := range []string{"sin-comprimir.drawio", "comprimido.drawio", "hostil-activo.drawio", "hostil-entidades.drawio", "hostil-truncado.drawio"} {
		f.Add(corpus(f, n))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := drawio.Analizar(b, drawio.Opciones{MaxDescomprimido: 1 << 20})
		if err != nil {
			if _, ok := errors(err); !ok {
				t.Fatalf("error no estable: %v", err)
			}
			return
		}
		ids := map[string]bool{}
		for _, o := range p.Objetos {
			if ids[o.ID] {
				t.Fatalf("id repetido %q", o.ID)
			}
			ids[o.ID] = true
		}
	})
}
