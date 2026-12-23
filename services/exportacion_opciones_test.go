package services

import (
	"context"
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/export"
	"diagramas/internal/exporting"
	"diagramas/internal/validation"
)

// 011 T032: el escritorio admite ancho, alto, DPI, calidad y fondo (RF-041),
// muestra las dimensiones (CA-041) y permite exportar incompleto con
// confirmación (RF-053).

func (e *entornoExportacion) exportarCon(t *testing.T, x SolicitudExportacionDTO, c ConfirmacionesDTO) (PlanExportacionDTO, ResultadoExportacionDTO) {
	t.Helper()
	plan, err := e.s.Planificar(x)
	if err != nil {
		t.Fatal(err)
	}
	c.Sobrescribir = true
	tarea, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID, Confirmaciones: c})
	if err != nil {
		t.Fatal(err)
	}
	return plan, e.esperar(t, tarea.TareaID).Resultados[0]
}

func (e *entornoExportacion) medidas(t *testing.T) (ancho, alto int, alfa uint32) {
	t.Helper()
	f, err := os.Open(filepath.Join(e.destino, "modelos", "ventas.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, a := img.At(0, 0).RGBA()
	return img.Bounds().Dx(), img.Bounds().Dy(), a
}

func TestExportacionImagenAnchoAltoDPICalidadYFondo(t *testing.T) {
	e := nuevoExportacion(t)
	plan, r := e.exportarCon(t, e.solicitud("png"), ConfirmacionesDTO{})
	an2, al2, alfa := e.medidas(t)
	if r.Estado != string(exporting.Completo) || alfa != 0 {
		t.Fatalf("por omisión: %+v alfa %d", r, alfa)
	}
	if plan.Entradas[0].AnchoPx != an2 || plan.Entradas[0].AltoPx != al2 {
		t.Errorf("el plan anuncia %dx%d y sale %dx%d", plan.Entradas[0].AnchoPx, plan.Entradas[0].AltoPx, an2, al2)
	}

	x := e.solicitud("png")
	x.Opciones.Ancho, x.Opciones.Fondo = new(300), "#ffffff"
	plan, _ = e.exportarCon(t, x, ConfirmacionesDTO{})
	an, al, alfa := e.medidas(t)
	if an != 300 || alfa != 0xffff || plan.Entradas[0].AnchoPx != 300 || abs(al*an2-al2*300) > an2 {
		t.Errorf("ancho: %dx%d (2x %dx%d) alfa %d", an, al, an2, al2, alfa)
	}
	x = e.solicitud("png")
	x.Opciones.Alto = new(200)
	e.exportarCon(t, x, ConfirmacionesDTO{})
	if _, al, _ = e.medidas(t); al != 200 {
		t.Errorf("alto: %d", al)
	}
	x = e.solicitud("png")
	x.Opciones.DPI = new(96.0)
	e.exportarCon(t, x, ConfirmacionesDTO{})
	if an, _, _ = e.medidas(t); abs(an*2-an2) > 2 {
		t.Errorf("96 ppp es 1x: %d frente a %d", an, an2)
	}

	tamano := func(calidad *int) int {
		x := e.solicitud("jpeg")
		x.Opciones.Calidad = calidad
		e.exportarCon(t, x, ConfirmacionesDTO{})
		b, err := os.ReadFile(filepath.Join(e.destino, "modelos", "ventas.jpeg"))
		if err != nil || binary.BigEndian.Uint16(b) != 0xffd8 {
			t.Fatal("no es JPEG", err)
		}
		return len(b)
	}
	if baja, omision := tamano(new(10)), tamano(nil); baja >= omision {
		t.Errorf("la calidad no se aplica: %d >= %d", baja, omision)
	}
}

func abs(v int) int { return max(v, -v) }

func TestExportacionOpcionesDeImagenNoValidas(t *testing.T) {
	e := nuevoExportacion(t)
	casos := map[string]struct {
		o      OpcionesExportacionDTO
		codigo string
	}{
		"ancho y escala":  {OpcionesExportacionDTO{Ancho: new(10), EscalaImagen: new(2.0)}, export.CodigoCombinacionInvalida},
		"ancho y alto":    {OpcionesExportacionDTO{Ancho: new(10), Alto: new(10)}, export.CodigoCombinacionInvalida},
		"ancho cero":      {OpcionesExportacionDTO{Ancho: new(0)}, export.CodigoOpcionNoValida},
		"alto negativo":   {OpcionesExportacionDTO{Alto: new(-1)}, export.CodigoOpcionNoValida},
		"dpi cero":        {OpcionesExportacionDTO{DPI: new(0.0)}, export.CodigoOpcionNoValida},
		"calidad 101":     {OpcionesExportacionDTO{Calidad: new(101)}, export.CodigoOpcionNoValida},
		"calidad cero":    {OpcionesExportacionDTO{Calidad: new(0)}, export.CodigoOpcionNoValida},
		"fondo sin color": {OpcionesExportacionDTO{Fondo: "azul"}, export.CodigoOpcionNoValida},
		"tema actual":     {OpcionesExportacionDTO{Tema: "actual"}, export.CodigoTemaNoValido},
	}
	for nombre, c := range casos {
		x := e.solicitud("png")
		x.Opciones = c.o
		if _, err := e.s.Planificar(x); !validation.Es(err, c.codigo) {
			t.Errorf("%s: %v, quiere %s", nombre, err, c.codigo)
		}
	}
}

func TestExportacionDimensionesAntesDeElegirDestino(t *testing.T) {
	e := nuevoExportacion(t)
	d, err := e.s.Dimensiones(DimensionesDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Opciones: OpcionesExportacionDTO{Ancho: new(400)}})
	if err != nil || d.Ancho != 400 || d.Alto < 1 || len(d.Avisos) != 0 {
		t.Fatalf("%+v %v", d, err)
	}
	d, err = e.s.Dimensiones(DimensionesDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Opciones: OpcionesExportacionDTO{Ancho: new(20000)}})
	if err != nil || len(d.Avisos) != 1 || d.Avisos[0].Codigo != export.CodigoMemoria || d.Avisos[0].Parametros["mb"] == "" {
		t.Fatalf("aviso de memoria: %+v %v", d, err)
	}
	_, err = e.s.Dimensiones(DimensionesDTO{ProyectoID: e.p.ID, DocumentoID: idVentas, Opciones: OpcionesExportacionDTO{Ancho: new(60000)}})
	if !validation.Es(err, export.CodigoTopeSuperado) {
		t.Errorf("tope: %v", err)
	}
}

func (e *entornoExportacion) romper(t *testing.T) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(e.carpeta, "modelos", "ventas.dbml"), []byte("Table {\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestExportacionIncompletaSinGraficoSoloPDFConConfirmacion(t *testing.T) {
	e := nuevoExportacion(t)
	e.romper(t)
	// Sin pedir incompleto, como hasta ahora: la entrada lleva error.
	plan, err := e.s.Planificar(e.solicitud("pdf"))
	if err != nil || plan.Entradas[0].Error == "" {
		t.Fatalf("%+v %v", plan, err)
	}
	x := e.solicitud("pdf")
	x.Incompleto = true
	plan, r := e.exportarCon(t, x, ConfirmacionesDTO{})
	if plan.Entradas[0].Error != "" || len(plan.Incompletos) != 1 {
		t.Fatalf("plan %+v", plan)
	}
	ruta := filepath.Join(e.destino, "modelos", "ventas.pdf")
	if _, errS := os.Stat(ruta); r.Estado != string(exporting.Fallido) || errS == nil {
		t.Fatalf("sin confirmar no se escribe: %+v %v", r, errS)
	}
	_, r = e.exportarCon(t, x, ConfirmacionesDTO{PermitirParcial: true})
	if _, errS := os.Stat(ruta); r.Estado != string(exporting.Incompleto) || len(r.Omisiones) != 1 || errS != nil {
		t.Fatalf("confirmado: %+v %v", r, errS)
	}
	// Una imagen sin gráfico sigue sin poder producirse.
	x = e.solicitud("png")
	x.Incompleto = true
	plan, err = e.s.Planificar(x)
	if err != nil || plan.Entradas[0].Error == "" {
		t.Errorf("png sin gráfico: %+v %v", plan, err)
	}
}

// motorConErrores dibuja una escena parcial y diagnostica un error, como BPMN
// con una rama sin destino.
type motorConErrores struct{}

func (motorConErrores) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (motorConErrores) Renderizar(_ context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	n := diagrams.Elemento{ID: diagrams.NuevoID("tabla", "a"), Tipo: "tabla", Etiqueta: "a", Geometria: diagrams.Rect{Ancho: 100, Alto: 50}}
	return diagrams.ResultadoEscena{OperacionID: s.OperacionID, Estado: diagrams.Terminada,
		Escena: &diagrams.Escena{DocumentoID: s.DocumentoID, Revision: s.Revision, Estado: diagrams.Vigente, Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"},
			Elementos: []diagrams.Elemento{n}, Limites: diagrams.Rect{Ancho: 100, Alto: 50}},
		Diagnosticos: []diagrams.Diagnostico{{Codigo: "BPMN-RAMA-SIN-DESTINO", Gravedad: diagrams.Error, Clase: diagrams.Semantica, DocumentoID: s.DocumentoID}}}, nil
}

func TestExportacionGraficoConErroresExigeConfirmacion(t *testing.T) {
	e := nuevo002(t, motorConErrores{})
	p := e.abrirVentas(t, true)
	ex := &entornoExportacion{entorno002: e, s: NuevoExportacion(&Dependencias{Nucleo: e.n}), p: p, destino: t.TempDir()}
	plan, r := ex.exportarCon(t, ex.solicitud("png"), ConfirmacionesDTO{})
	ruta := filepath.Join(ex.destino, "modelos", "ventas.png")
	if _, errS := os.Stat(ruta); len(plan.Incompletos) != 1 || r.Estado != string(exporting.Fallido) || r.Motivo != exporting.MotivoIncompleto || errS == nil {
		t.Fatalf("sin confirmar: %+v %+v %v", plan, r, errS)
	}
	_, r = ex.exportarCon(t, ex.solicitud("png"), ConfirmacionesDTO{PermitirParcial: true})
	if _, errS := os.Stat(ruta); r.Estado != string(exporting.Incompleto) || len(r.Omisiones) != 1 || errS != nil {
		t.Fatalf("confirmado: %+v %v", r, errS)
	}
}
