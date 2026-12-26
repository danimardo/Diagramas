package export_test

import (
	"strings"
	"testing"

	"diagramas/internal/export"
	"diagramas/internal/identidad"
)

// 011 RF-036 y CA-036: la identidad se aplica sobre la plantilla sin cambiar
// el diagrama.
func TestAplicarIdentidadSobrePlantilla(t *testing.T) {
	base, _ := export.PlantillaPorID("pizarra")
	id := &identidad.Identidad{ColorPrimario: "#123456", TipografiaTitulos: "JetBrains Mono", Encabezado: "Cliente · {titulo}", Pie: "Reservado", Autor: "Ana Ruiz", Logotipo: "logo.png"}
	p := export.AplicarIdentidad(&base, id)
	if p.Colores.Primario != "#123456" || p.Colores.Texto != base.Colores.Texto || p.Tipografia.Titulos != "JetBrains Mono" || p.Tipografia.Texto != base.Tipografia.Texto {
		t.Fatalf("colores y tipografía: %+v", p)
	}
	if p.Encabezado != (export.Banda{Izquierda: "Cliente · {titulo}"}) || p.Pie.Izquierda != "Reservado" || p.Pie.Derecha != "{pagina} / {paginas}" || p.Autor != "Ana Ruiz" || p.Logotipo != "logo.png" {
		t.Fatalf("bandas: %+v", p)
	}
	if base.Colores.Primario == "#123456" {
		t.Fatal("la plantilla incluida no se modifica")
	}
	if export.AplicarIdentidad(nil, &identidad.Identidad{}) != nil || export.AplicarIdentidad(nil, nil) != nil {
		t.Fatal("sin identidad no hay plantilla")
	}
	if sin := export.AplicarIdentidad(nil, &identidad.Identidad{Autor: "Ana"}); sin == nil || sin.Autor != "Ana" || sin.Colores != (export.Colores{}) {
		t.Fatalf("sin plantilla solo cambia lo escrito: %+v", sin)
	}
}

func TestIdentidadEnElResultadoSinCambiarElDiagrama(t *testing.T) {
	p := &proveedorPrueba{escena: escenaPrueba()}
	_, antes, _ := generar(t, p, documentos(1), "html", export.Opciones{})
	pl := export.AplicarIdentidad(nil, &identidad.Identidad{ColorPrimario: "#123456", TipografiaTexto: "JetBrains Mono", Autor: "Ana Ruiz"})
	inf, despues, _ := generar(t, p, documentos(1), "html", export.Opciones{Plantilla: pl})
	s := string(despues)
	if !strings.Contains(s, "h1,h2,h3{color:#123456") || !strings.Contains(s, "body{font-family:'JetBrains Mono'") {
		t.Error("faltan el color o la tipografía en el HTML")
	}
	svg := func(s string) string { return s[strings.Index(s, "<svg "):strings.Index(s, "</svg>")] }
	if svg(string(antes)) != svg(s) {
		t.Error("la identidad no debe cambiar el diagrama")
	}
	if len(inf.Avisos) != 0 {
		t.Errorf("contraste suficiente: %v", inf.Avisos)
	}
}

func TestContrasteInsuficienteAvisa(t *testing.T) {
	pl := export.AplicarIdentidad(nil, &identidad.Identidad{ColorTexto: "#dddddd", ColorPrimario: "#000000", ColorAcento: "#eeeeee"})
	av := export.AvisosContraste(pl, nil)
	campos := map[string]bool{}
	for _, a := range av {
		if a.Codigo != export.CodigoContraste || a.Parametros["ratio"] == "" || a.Parametros["minimo"] == "" {
			t.Fatalf("aviso %+v", a)
		}
		campos[a.Parametros["campo"]] = true
	}
	if !campos["colorTexto"] || !campos["colorAcento"] || campos["colorPrimario"] || len(av) != 2 {
		t.Fatalf("campos %v", campos)
	}
	ps, err := export.Plantillas()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if av := export.AvisosContraste(&p, nil); len(av) != 0 {
			t.Errorf("la plantilla incluida %s no supera su propio contraste: %+v", p.ID, av)
		}
	}
}
