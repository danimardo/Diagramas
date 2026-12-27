package export_test

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting/svg"
	"diagramas/internal/styles"
)

// 011 RF-042c y RF-042d: lo guardado en el complemento y las relaciones se
// exportan como en pantalla.

// 011 RF-042d: el recorrido es el de `getSmoothStepPath` de @xyflow.
func TestRecorridoIgualQueEnPantalla(t *testing.T) {
	datos, err := os.ReadFile("testdata/recorridos.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Origen, Destino, Etiqueta [2]float64
		LadoOrigen, LadoDestino   string
		Ruta                      string
	}
	if err := json.Unmarshal(datos, &casos); err != nil {
		t.Fatal(err)
	}
	p := func(a [2]float64) diagrams.Punto { return diagrams.Punto{X: a[0], Y: a[1]} }
	for _, c := range casos {
		segs, et := export.Recorrido(p(c.Origen), export.Lado(c.LadoOrigen), p(c.Destino), export.Lado(c.LadoDestino))
		if got, quiero := trazado(segs), normalizar(c.Ruta); got != quiero {
			t.Errorf("%v %s → %v %s:\n got %s\nwant %s", c.Origen, c.LadoOrigen, c.Destino, c.LadoDestino, got, quiero)
		}
		if math.Abs(et.X-c.Etiqueta[0]) > 1e-9 || math.Abs(et.Y-c.Etiqueta[1]) > 1e-9 {
			t.Errorf("etiqueta %v, quiero %v", et, c.Etiqueta)
		}
	}
}

func num(v float64) string { return strconv.FormatFloat(math.Round(v*1000)/1000+0, 'f', -1, 64) }

// trazado escribe los segmentos como el atributo «d» normalizado. Las curvas
// cuadráticas del original llegan como cúbicas equivalentes.
func trazado(segs []svg.Segmento) string {
	var out []string
	var x, y float64
	for _, s := range segs {
		switch s.Orden {
		case svg.Mover, svg.Linea:
			o := map[svg.Orden]string{svg.Mover: "M", svg.Linea: "L"}[s.Orden]
			x, y = s.Puntos[0].X, s.Puntos[0].Y
			out = append(out, o+" "+num(x)+" "+num(y))
		case svg.Cubica:
			qx, qy := x+1.5*(s.Puntos[0].X-x), y+1.5*(s.Puntos[0].Y-y)
			x, y = s.Puntos[2].X, s.Puntos[2].Y
			out = append(out, "Q "+num(qx)+" "+num(qy)+" "+num(x)+" "+num(y))
		}
	}
	return strings.Join(out, " ")
}

func normalizar(d string) string {
	d = strings.NewReplacer("M", " M ", "L", " L ", "Q", " Q ", ",", " ").Replace(d)
	var out []string
	for c := range strings.FieldsSeq(d) {
		if v, err := strconv.ParseFloat(c, 64); err == nil {
			c = num(v)
		}
		out = append(out, c)
	}
	return strings.Join(out, " ")
}

func escenaMovible() diagrams.Escena {
	r := func(x, y, w, h float64) diagrams.Rect { return diagrams.Rect{X: x, Y: y, Ancho: w, Alto: h} }
	col := func(id diagrams.ID, tabla diagrams.ID, i int) diagrams.Elemento {
		return diagrams.Elemento{ID: id, Tipo: "columna", Padre: tabla, Etiqueta: string(id)[8:], Campo: &diagrams.Campo{Familia: "numero", Tipo: "int"}, Geometria: r(0, 32+24*float64(i), 240, 24)}
	}
	b := func(e diagrams.Elemento) diagrams.Elemento { e.Geometria.X += 288; return e }
	return diagrams.Escena{
		Limites: r(0, 0, 528, 208),
		Elementos: []diagrams.Elemento{
			{ID: "tabla:a", Tipo: "tabla", Etiqueta: "a", Color: "cat-0", Geometria: r(0, 0, 240, 80)},
			col("columna:a1", "tabla:a", 0), col("columna:a2", "tabla:a", 1),
			{ID: "tabla:b", Tipo: "tabla", Etiqueta: "b", Color: "cat-1", Geometria: r(288, 0, 240, 56)},
			b(col("columna:b1", "tabla:b", 0)),
			{ID: "enumeracion:e", Tipo: "enumeracion", Etiqueta: "estado", Color: "cat-6", Geometria: r(0, 128, 240, 80)},
			{ID: "valor:e.uno", Tipo: "valor-enumeracion", Padre: "enumeracion:e", Etiqueta: "uno", Geometria: r(0, 160, 240, 24)},
			{ID: "valor:e.dos", Tipo: "valor-enumeracion", Padre: "enumeracion:e", Etiqueta: "dos", Geometria: r(0, 184, 240, 24)},
		},
		Relaciones: []diagrams.Relacion{
			{ID: "ref:ab", Tipo: "fisica", Estilo: "relacion-fisica", Origen: "columna:a1", Destino: "columna:b1", Cardinalidad: "N:1", Puntos: []diagrams.Punto{{X: 240, Y: 44}, {X: 288, Y: 44}}},
			{ID: "ref:ba", Tipo: "logica", Estilo: "relacion-logica", Origen: "tabla:b", Destino: "enumeracion:e"},
		},
	}
}

const complementoDePrueba = `{"formato":1,"posiciones":{"tabla:b":{"x":600,"y":400}},
"estilos":{"tabla:a":{"manual":{"borde":"token:cat-3"},"ancho":320},
"tabla:b":{"estilo":"rojo"},
"$visual":{"estilos":[{"id":"rojo","nombre":"Rojo","propiedades":{"relleno":"#AA0000"}}]}}}`

// 011 RF-042c y CA-042c: posiciones, tamaños y estilos guardados.
func TestAplicarLoGuardado(t *testing.T) {
	v, err := export.LeerVisual([]byte(complementoDePrueba))
	if err != nil {
		t.Fatal(err)
	}
	e, est := export.AplicarVisual(escenaMovible(), &v)
	porID := map[diagrams.ID]diagrams.Elemento{}
	for _, el := range e.Elementos {
		porID[el.ID] = el
	}
	if g := porID["tabla:b"].Geometria; g.X != 600 || g.Y != 400 {
		t.Errorf("posición guardada: %+v", g)
	}
	if g := porID["columna:b1"].Geometria; g.X != 600 || g.Y != 432 {
		t.Errorf("las filas siguen a su tabla: %+v", g)
	}
	if porID["tabla:a"].Geometria.Ancho != 320 || porID["columna:a1"].Geometria.Ancho != 320 {
		t.Error("el ancho guardado llega a la tabla y a sus filas")
	}
	if l := e.Limites; l.X+l.Ancho < 840 || l.Y+l.Alto < 456 {
		t.Errorf("los límites cubren lo movido: %+v", l)
	}
	if est["tabla:a"].Acento != "token:cat-3" || est["tabla:b"].Relleno != "#AA0000" || est["tabla:b"].Cabecera != "#AA0000" {
		t.Errorf("estilos resueltos: %+v %+v", est["tabla:a"], est["tabla:b"])
	}
	tema, _ := export.TemaPorNombre("claro")
	d := export.DibujoDeEscenaEstilos(e, tema, est)
	tk, _ := styles.CargarTokens()
	if !hayRelleno(d, color(t, tk.Temas["claro"].Categorias[3])) {
		t.Error("el color manual no se dibuja")
	}
	if !hayRelleno(d, color(t, "#AA0000")) {
		t.Error("el estilo reutilizable no se dibuja")
	}
	if tx := textos(d); tx["b"].X != 720-e.Limites.X {
		t.Errorf("la tabla movida no se dibuja en su sitio: %+v", tx["b"])
	}
}

func relaciones(d *svg.Dibujo, c svg.Color) (out []int) {
	for i, f := range d.Figuras {
		if f.Trazo != nil && *f.Trazo == c && f.Relleno == nil && f.Grosor == export.GrosorRelacion {
			out = append(out, i)
		}
	}
	return out
}

// 011 RF-042d y 006 RF-054h: color del token, por detrás de las tablas y por
// delante de las zonas, trazo por tipo y cardinalidad con fondo.
func TestRelacionesComoEnPantalla(t *testing.T) {
	tk, err := styles.CargarTokens()
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range []string{"claro", "oscuro"} {
		tema, _ := export.TemaPorNombre(nombre)
		e := escenaMovible()
		e.Elementos = append([]diagrams.Elemento{{ID: "grupo:g", Tipo: "grupo", Etiqueta: "zona", Color: "cat-2", Geometria: diagrams.Rect{X: 0, Y: 0, Ancho: 560, Alto: 240}}}, e.Elementos...)
		d := export.DibujoDeEscenaTema(e, tema)
		c := color(t, tk.Temas[nombre].Relacion)
		rs := relaciones(d, c)
		if len(rs) != 2 {
			t.Fatalf("%s: %d relaciones en el color del token", nombre, len(rs))
		}
		zona, tarjetaA := -1, -1
		for i, f := range d.Figuras {
			if f.Texto != nil && f.Texto.Cadena == "zona" {
				zona = i
			}
			if f.Texto != nil && f.Texto.Cadena == "a" {
				tarjetaA = i
			}
		}
		if zona >= rs[0] || rs[1] >= tarjetaA {
			t.Errorf("%s: orden zona %d, relaciones %v, tabla %d", nombre, zona, rs, tarjetaA)
		}
		if d.Figuras[rs[0]].Discontinuo != nil || !slices.Equal(d.Figuras[rs[1]].Discontinuo, []float64{10, 6}) {
			t.Errorf("%s: trazos %v %v", nombre, d.Figuras[rs[0]].Discontinuo, d.Figuras[rs[1]].Discontinuo)
		}
		et := textos(d)["N:1"]
		if et == nil || *et.Relleno != tema.Texto || et.Anclaje != svg.Medio {
			t.Fatalf("%s: cardinalidad %+v", nombre, et)
		}
		// Como en pantalla, una tabla tapa la etiqueta que caiga sobre ella.
		etiqueta := slices.IndexFunc(d.Figuras, func(f svg.Figura) bool { return f.Texto != nil && f.Texto.Cadena == "N:1" })
		if rs[1] >= etiqueta || etiqueta >= tarjetaA {
			t.Errorf("%s: orden etiqueta %d, relaciones %v, tabla %d", nombre, etiqueta, rs, tarjetaA)
		}
		// Sale del borde de la tabla, no de la fila: a media altura de «a».
		if p := d.Figuras[rs[0]].Trazado[0].Puntos[0]; fmt.Sprint(p.X, p.Y) != "243 40" {
			t.Errorf("%s: salida %v", nombre, p)
		}
	}
}

// 006 RF-054g: la enumeración es una tarjeta con icono de lista y sus valores.
func TestEnumeracionComoTarjeta(t *testing.T) {
	tema, _ := export.TemaPorNombre("claro")
	d := export.DibujoDeEscenaTema(escenaMovible(), tema)
	tk, _ := styles.CargarTokens()
	c := color(t, tk.Temas["claro"].Categorias[6])
	if !hayRelleno(d, c) || !hayTrazo(d, c) {
		t.Error("faltan la banda de color y el icono de lista")
	}
	tx := textos(d)
	if tx["estado"] == nil || !tx["estado"].Negrita || tx["uno"] == nil || tx["dos"] == nil {
		t.Errorf("cabecera y filas de la enumeración: %v", tx)
	}
}

// Una tabla más baja que sus filas no las dibuja fuera de la tarjeta.
func TestFilasQueNoCaben(t *testing.T) {
	v, _ := export.LeerVisual([]byte(`{"formato":1,"estilos":{"tabla:a":{"alto":56}}}`))
	e, est := export.AplicarVisual(escenaMovible(), &v)
	tema, _ := export.TemaPorNombre("claro")
	tx := textos(export.DibujoDeEscenaEstilos(e, tema, est))
	if tx["a1"] == nil || tx["a2"] != nil {
		t.Errorf("filas: %v", tx)
	}
}

// 011 RF-042b: «como en pantalla» también en los colores base. Se leen de los
// tokens del sistema de diseño para que no diverjan.
func TestColoresDelTemaIgualQueEnPantalla(t *testing.T) {
	datos, err := os.ReadFile("../../frontend/src/design-system/tokens/tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	claro, oscuro, ok := strings.Cut(string(datos), ":root[data-theme=\"dark\"]")
	if !ok {
		t.Fatal("no hay tema oscuro en los tokens")
	}
	for nombre, css := range map[string]string{"claro": claro, "oscuro": oscuro} {
		token := func(n string) svg.Color {
			m := regexp.MustCompile(`--` + n + `:\s*(#[0-9A-Fa-f]{6});`).FindStringSubmatch(css)
			if m == nil {
				t.Fatalf("%s: falta --%s", nombre, n)
			}
			return color(t, m[1])
		}
		tema, _ := export.TemaPorNombre(nombre)
		for n, c := range map[string]svg.Color{"text-primary": tema.Texto, "border": tema.Borde, "surface-raised": tema.Relleno, "surface-sunken": tema.Cabecera} {
			if c != token(n) {
				t.Errorf("%s: --%s distinto: %v", nombre, n, c)
			}
		}
		if tema.Fondo != nil && *tema.Fondo != token("canvas") {
			t.Errorf("%s: fondo distinto de --canvas", nombre)
		}
	}
}
