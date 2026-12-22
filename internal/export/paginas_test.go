package export_test

import (
	"math"
	"slices"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/validation"
)

func TestResolverBanderas(t *testing.T) {
	casos := []struct {
		nombre string
		b      export.Banderas
		modo   export.Modo
		error  bool
	}{
		{"fit", export.Banderas{Ajuste: true}, export.ModoAjuste, false},
		{"tile", export.Banderas{Mosaico: true}, export.ModoMosaico, false},
		{"tile con escala", export.Banderas{Mosaico: true, Escala: new(0.5)}, export.ModoMosaico, false},
		{"fit con tile", export.Banderas{Ajuste: true, Mosaico: true}, "", true},
		{"fit con escala", export.Banderas{Ajuste: true, Escala: new(0.5)}, "", true},
		{"sin banderas", export.Banderas{}, export.ModoAutomatico, false},
	}
	for _, c := range casos {
		op, err := export.Resolver(c.b)
		if c.error {
			if !validation.Es(err, export.CodigoCombinacionInvalida) {
				t.Errorf("%s: err = %v, quiere %s", c.nombre, err, export.CodigoCombinacionInvalida)
			}
			continue
		}
		if err != nil || op.Modo != c.modo {
			t.Errorf("%s: %+v %v, quiere modo %q", c.nombre, op, err, c.modo)
		}
		if op.Solape != 10 || op.UmbralTexto != 10 {
			t.Errorf("%s: valores iniciales solape %v y umbral %v, quiere 10 y 10", c.nombre, op.Solape, op.UmbralTexto)
		}
	}
}

func TestUmbralEnSusExtremos(t *testing.T) {
	for _, u := range []float64{7, 10, 14} {
		op := export.OpcionesPorOmision()
		op.UmbralTexto = u
		if err := op.Validar(); err != nil {
			t.Errorf("umbral %v: %v", u, err)
		}
	}
	for _, u := range []float64{6.9, 14.1, math.NaN(), 0} {
		op := export.OpcionesPorOmision()
		op.UmbralTexto = u
		if err := op.Validar(); !validation.Es(err, export.CodigoOpcionNoValida) {
			t.Errorf("umbral %v: err = %v", u, err)
		}
	}
	op := export.OpcionesPorOmision()
	op.Modo, op.Escala = export.ModoAjuste, new(1.0)
	if err := op.Validar(); !validation.Es(err, export.CodigoCombinacionInvalida) {
		t.Errorf("ajuste con escala en OpcionesPagina: err = %v", err)
	}
	op = export.OpcionesPorOmision()
	op.Solape = -1
	if err := op.Validar(); !validation.Es(err, export.CodigoOpcionNoValida) {
		t.Errorf("solape negativo: err = %v", err)
	}
}

// escena extensa: una cuadrícula de 12 × 8 tablas con relaciones largas.
func escenaExtensa() diagrams.Escena {
	var e diagrams.Escena
	for i := range 96 {
		x, y := float64(i%12)*300, float64(i/12)*200
		e.Elementos = append(e.Elementos, diagrams.Elemento{ID: diagrams.NuevoID("tabla", string(rune('a'+i%26)), string(rune('a'+i/26))), Tipo: "tabla", Geometria: diagrams.Rect{X: x, Y: y, Ancho: 240, Alto: 120}})
	}
	for i := range 40 {
		o, d := e.Elementos[i], e.Elementos[95-i]
		e.Relaciones = append(e.Relaciones, diagrams.Relacion{ID: diagrams.NuevoID("relacion", string(rune('a'+i%26)), string(rune('a'+i/26))), Origen: o.ID, Destino: d.ID,
			Puntos: []diagrams.Punto{{X: o.Geometria.X + 120, Y: o.Geometria.Y + 60}, {X: d.Geometria.X + 120, Y: d.Geometria.Y + 60}}})
	}
	e.Limites = diagrams.Rect{X: 0, Y: 0, Ancho: 11*300 + 240, Alto: 7*200 + 120}
	return e
}

func TestMosaicoCubreTodoYMarcaContinuidadEnAmbosLados(t *testing.T) {
	e := escenaExtensa()
	op := export.OpcionesPorOmision()
	op.Modo, op.Tamano, op.Orientacion = export.ModoMosaico, export.A4, export.Vertical
	plan, err := export.Paginar(e, op)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Paginas) < 2 {
		t.Fatalf("mosaico de %d páginas", len(plan.Paginas))
	}
	// Ningún elemento queda fuera de todas las páginas.
	for _, el := range e.Elementos {
		if !slices.ContainsFunc(plan.Paginas, func(p export.Pagina) bool { return corta(p.Recorte, el.Geometria) }) {
			t.Errorf("%s fuera de todas las páginas", el.ID)
		}
	}
	// El solape entre páginas vecinas es de 10 mm.
	if p0, p1 := plan.Paginas[0], plan.Paginas[1]; p1.Fila == p0.Fila {
		solape := (p0.Recorte.X + p0.Recorte.Ancho - p1.Recorte.X) * export.MMPorUnidad * plan.Escala
		if math.Abs(solape-10) > 1e-6 {
			t.Errorf("solape = %v mm, quiere 10", solape)
		}
	}
	// Cada marca tiene su recíproca en la otra página.
	if len(plan.Marcas) == 0 {
		t.Fatal("sin marcas de continuidad")
	}
	for _, m := range plan.Marcas {
		if !slices.ContainsFunc(plan.Marcas, func(r export.Marca) bool {
			return r.Relacion == m.Relacion && r.Pagina == m.Destino && r.Destino == m.Pagina
		}) {
			t.Errorf("marca %+v sin recíproca", m)
		}
		p := plan.Paginas[m.Pagina]
		if !dentro(p.Recorte, m.Punto) {
			t.Errorf("marca %+v fuera de su página %+v", m, p.Recorte)
		}
	}
	// Toda relación que sale de una página tiene marca en ella.
	for _, r := range e.Relaciones {
		a, b := r.Puntos[0], r.Puntos[1]
		for i, p := range plan.Paginas {
			if dentro(p.Recorte, a) != dentro(p.Recorte, b) && !slices.ContainsFunc(plan.Marcas, func(m export.Marca) bool { return m.Relacion == r.ID && m.Pagina == i }) {
				t.Errorf("%s cruza el borde de la página %d sin marca", r.ID, i)
			}
		}
	}
}

func corta(a, b diagrams.Rect) bool {
	return a.X < b.X+b.Ancho && b.X < a.X+a.Ancho && a.Y < b.Y+b.Alto && b.Y < a.Y+a.Alto
}

func dentro(r diagrams.Rect, p diagrams.Punto) bool {
	const eps = 1e-6
	return p.X >= r.X-eps && p.X <= r.X+r.Ancho+eps && p.Y >= r.Y-eps && p.Y <= r.Y+r.Alto+eps
}

func TestAjusteIlegibleAvisaYPrevalece(t *testing.T) {
	e := escenaExtensa()
	op := export.OpcionesPorOmision()
	op.Modo, op.Tamano = export.ModoAjuste, export.A4
	plan, err := export.Paginar(e, op)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Paginas) != 1 {
		t.Fatalf("ajuste en %d páginas", len(plan.Paginas))
	}
	if plan.Legible || plan.TextoPt >= 10 || !slices.ContainsFunc(plan.Avisos, func(a export.Aviso) bool { return a.Codigo == export.CodigoTextoIlegible }) {
		t.Errorf("plan = %+v, quiere aviso de texto ilegible", plan)
	}
	// La orientación automática elige la que da más escala: horizontal.
	if plan.Paginas[0].AnchoMM < plan.Paginas[0].AltoMM {
		t.Errorf("orientación automática vertical para una escena apaisada: %+v", plan.Paginas[0])
	}
}

func TestAutomaticoIncluyeVistaGeneralYDetalles(t *testing.T) {
	e := escenaExtensa()
	plan, err := export.Paginar(e, export.OpcionesPorOmision())
	if err != nil {
		t.Fatal(err)
	}
	if !plan.Paginas[0].VistaGeneral || len(plan.Paginas) < 2 {
		t.Fatalf("plan sin vista general y detalles: %d páginas", len(plan.Paginas))
	}
	if !plan.Legible || math.Abs(plan.TextoPt-10) > 1e-9 {
		t.Errorf("detalles a %v pt, quiere el umbral de 10", plan.TextoPt)
	}
	// Una escena pequeña cabe legible en una sola página.
	pequena := diagrams.Escena{Elementos: e.Elementos[:1], Limites: diagrams.Rect{Ancho: 240, Alto: 120}}
	plan, err = export.Paginar(pequena, export.OpcionesPorOmision())
	if err != nil || len(plan.Paginas) != 1 || plan.Paginas[0].VistaGeneral {
		t.Errorf("escena pequeña: %+v %v", plan, err)
	}
}

func TestUmbralJustoPorDebajoYEnElUmbral(t *testing.T) {
	// Texto natural de 12 unidades = 9 pt. Con umbral 9 y una escena que
	// en A4 obliga a la escala exacta 1 el texto queda en el umbral; con
	// algo más ancha, justo por debajo.
	op := export.OpcionesPorOmision()
	op.Modo, op.Tamano, op.Orientacion, op.UmbralTexto = export.ModoAjuste, export.A4, export.Vertical, 9
	anchoUtil := (210 - 2*export.MargenMM) / export.MMPorUnidad
	en := diagrams.Escena{Limites: diagrams.Rect{Ancho: anchoUtil, Alto: 10}}
	plan, err := export.Paginar(en, op)
	if err != nil || !plan.Legible || math.Abs(plan.TextoPt-9) > 1e-9 {
		t.Errorf("en el umbral: %+v %v", plan, err)
	}
	debajo := diagrams.Escena{Limites: diagrams.Rect{Ancho: anchoUtil * 1.01, Alto: 10}}
	plan, err = export.Paginar(debajo, op)
	if err != nil || plan.Legible {
		t.Errorf("justo por debajo: %+v %v", plan, err)
	}
}

func TestAdaptativaEscalaNatural(t *testing.T) {
	e := escenaExtensa()
	op := export.OpcionesPorOmision()
	op.Modo = export.ModoAdaptativa
	plan, err := export.Paginar(e, op)
	if err != nil || len(plan.Paginas) != 1 || plan.Escala != 1 {
		t.Fatalf("adaptativa: %+v %v", plan, err)
	}
	p := plan.Paginas[0]
	quiere := e.Limites.Ancho*export.MMPorUnidad + 2*export.MargenMM
	if math.Abs(p.AnchoMM-quiere) > 1e-6 {
		t.Errorf("ancho = %v mm, quiere %v", p.AnchoMM, quiere)
	}
}

func TestTopeDePaginas(t *testing.T) {
	e := diagrams.Escena{Limites: diagrams.Rect{Ancho: 1e6, Alto: 1e6}}
	op := export.OpcionesPorOmision()
	op.Modo, op.Tamano = export.ModoMosaico, export.A4
	if _, err := export.Paginar(e, op); !validation.Es(err, export.CodigoTopeSuperado) {
		t.Errorf("err = %v", err)
	}
}

func TestDimensionesImagenYMemoria(t *testing.T) {
	l := diagrams.Rect{Ancho: 1000, Alto: 500}
	d, err := export.DimensionesImagen(l, export.OpcionesImagen{})
	if err != nil || d.Ancho != 2000 || d.Alto != 1000 || len(d.Avisos) != 0 {
		t.Errorf("escala 2x inicial: %+v %v", d, err)
	}
	d, err = export.DimensionesImagen(l, export.OpcionesImagen{Ancho: 300})
	if err != nil || d.Ancho != 300 || d.Alto != 150 {
		t.Errorf("--width conserva proporciones: %+v %v", d, err)
	}
	if _, err = export.DimensionesImagen(l, export.OpcionesImagen{Ancho: 300, Alto: 300}); !validation.Es(err, export.CodigoCombinacionInvalida) {
		t.Errorf("--width con --height: err = %v", err)
	}
	grande := diagrams.Rect{Ancho: 11472, Alto: 7952}
	d, err = export.DimensionesImagen(grande, export.OpcionesImagen{Escala: 1})
	if err != nil || !slices.ContainsFunc(d.Avisos, func(a export.Aviso) bool { return a.Codigo == export.CodigoMemoria }) {
		t.Errorf("escala D-003-1 sin aviso de memoria: %+v %v", d, err)
	}
	if _, err := export.DimensionesImagen(grande, export.OpcionesImagen{Escala: 2}); !validation.Es(err, export.CodigoTopeSuperado) {
		t.Errorf("escala 2x a D-003-1: err = %v", err)
	}
}

func TestPlanificarSinEscribir(t *testing.T) {
	e := escenaExtensa()
	var plan export.PlanExportacion
	for _, f := range []export.Formato{export.FormatoPDF, export.FormatoSVG, export.FormatoPNG} {
		ent, err := export.Planificar("modelo.dbml", "salida/modelo."+string(f), f, e, export.OpcionesPorOmision(), export.OpcionesImagen{})
		if err != nil {
			t.Fatal(f, err)
		}
		plan.Entradas = append(plan.Entradas, ent)
	}
	if plan.Entradas[0].Paginas < 2 || plan.Entradas[1].Paginas != 1 || plan.Paginas() != plan.Entradas[0].Paginas+2 {
		t.Errorf("plan = %+v", plan)
	}
	if _, err := export.Planificar("a", "b", "docx", e, export.OpcionesPorOmision(), export.OpcionesImagen{}); !validation.Es(err, export.CodigoOpcionNoValida) {
		t.Errorf("formato desconocido: err = %v", err)
	}
}
