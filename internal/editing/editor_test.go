package editing

import (
	"context"
	"errors"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/validation"
)

// editorPrueba es un adaptador mínimo que cumple el contrato de Editor
// (contracts/servicios.md): una matriz con las tres clases de estado, una
// operación que cambia una palabra y fragmentos por línea.
type editorPrueba struct {
	familia string
}

func (e editorPrueba) Capacidades() []Capacidad {
	return []Capacidad{
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "mover", Estado: Admitida},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "renombrar", Estado: Admitida},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "borrar", Estado: ConDiferencias},
		{Lenguaje: diagrams.LenguajeDBML, Operacion: "mover-columna", Estado: NoAdmitida, Motivo: "ambigua"},
		{Lenguaje: diagrams.LenguajeDBML, Familia: "otra", Operacion: "solo-otra", Estado: Admitida},
	}
}

func (e editorPrueba) Familia(string) string { return e.familia }

func (editorPrueba) Proponer(_ context.Context, f languages.Fuente, _ *diagrams.Escena, op OperacionGrafica) (CambiosDocumento, error) {
	switch op.Tipo {
	case "mover":
		return CambiosDocumento{SoloComplemento: true}, nil
	case "renombrar":
		return CambiosDocumento{Cambios: []languages.Cambio{{Desde: 0, Hasta: 1, Texto: op.Parametros["nombre"]}}}, nil
	case "borrar":
		return CambiosDocumento{Cambios: []languages.Cambio{{Desde: 0, Hasta: len(f.Texto)}}, Regeneracion: true}, nil
	}
	return CambiosDocumento{}, validation.Nuevo(CodigoNoAdmitida, map[string]string{"motivo": "desconocida"})
}

func (editorPrueba) Fragmentos(_ context.Context, f languages.Fuente) ([]Fragmento, error) {
	return []Fragmento{{ElementoID: "tabla:a", Rango: diagrams.Rango{Desde: 0, Hasta: len(f.Texto)}}}, nil
}

var _ Editor = editorPrueba{}

// T001 · El registro publica la matriz del adaptador: rechaza adaptadores
// nulos y repetidos sin cambiar nada.
func TestRegistroDeEditores(t *testing.T) {
	r := NuevoRegistro()
	if err := r.Registrar(diagrams.LenguajeDBML, nil); !validation.Es(err, CodigoNoValida) {
		t.Fatalf("adaptador nulo: %v", err)
	}
	if err := r.Registrar(diagrams.LenguajeDBML, editorPrueba{}); err != nil {
		t.Fatal(err)
	}
	if err := r.Registrar(diagrams.LenguajeDBML, editorPrueba{}); !validation.Es(err, CodigoNoValida) {
		t.Fatalf("repetido: %v", err)
	}
	if _, ok := r.Obtener(diagrams.LenguajeBPMN); ok {
		t.Fatal("un lenguaje sin editor no se obtiene")
	}
	if _, ok := r.Obtener(diagrams.LenguajeDBML); !ok {
		t.Fatal("falta el editor registrado")
	}
}

// T001 · Capacidades filtra por la familia de la fuente: las filas sin
// familia valen para todas.
func TestCapacidadesPorFamilia(t *testing.T) {
	r := NuevoRegistro()
	if err := r.Registrar(diagrams.LenguajeDBML, editorPrueba{familia: "una"}); err != nil {
		t.Fatal(err)
	}
	cs := r.Capacidades(diagrams.LenguajeDBML, "x")
	if len(cs) != 4 {
		t.Fatalf("capacidades de la familia «una»: %+v", cs)
	}
	for _, c := range cs {
		if c.Operacion == "solo-otra" {
			t.Fatal("una fila de otra familia no se publica")
		}
	}
	if cs := r.Capacidades(diagrams.LenguajeBPMN, "x"); len(cs) != 0 {
		t.Fatalf("sin editor no hay capacidades: %+v", cs)
	}
}

// T001 · Una operación se valida contra la matriz antes de llegar al
// adaptador: desconocida o no admitida devuelve EDI-NO-ADMITIDA con su motivo.
func TestValidarOperacionContraLaMatriz(t *testing.T) {
	cs := editorPrueba{}.Capacidades()
	casos := []struct {
		op     string
		motivo string
		estado Estado
	}{
		{"mover", "", Admitida},
		{"borrar", "", ConDiferencias},
		{"mover-columna", "ambigua", NoAdmitida},
		{"inventada", "desconocida", NoAdmitida},
	}
	for _, c := range casos {
		fila, err := Validar(cs, c.op)
		if c.motivo == "" {
			if err != nil || fila.Estado != c.estado {
				t.Errorf("%s: %+v %v", c.op, fila, err)
			}
			continue
		}
		if !validation.Es(err, CodigoNoAdmitida) {
			t.Errorf("%s: %v", c.op, err)
			continue
		}
		v, _ := errors.AsType[*validation.Error](err)
		if v.Parametros["motivo"] != c.motivo {
			t.Errorf("%s: motivo %q", c.op, v.Parametros["motivo"])
		}
	}
}

// T001 · Una matriz que publica una operación no admitida sin motivo
// incumple RF-116 (la interfaz no tendría qué decir).
func TestComprobarMatriz(t *testing.T) {
	if err := ComprobarMatriz(editorPrueba{}.Capacidades()); err != nil {
		t.Fatal(err)
	}
	mala := []Capacidad{{Lenguaje: diagrams.LenguajeDBML, Operacion: "x", Estado: NoAdmitida}}
	if err := ComprobarMatriz(mala); !validation.Es(err, CodigoNoValida) {
		t.Fatalf("no admitida sin motivo: %v", err)
	}
	repetida := []Capacidad{{Operacion: "x", Estado: Admitida}, {Operacion: "x", Estado: Admitida}}
	if err := ComprobarMatriz(repetida); !validation.Es(err, CodigoNoValida) {
		t.Fatalf("operación repetida: %v", err)
	}
	estado := []Capacidad{{Operacion: "x", Estado: "rara"}}
	if err := ComprobarMatriz(estado); !validation.Es(err, CodigoNoValida) {
		t.Fatalf("estado desconocido: %v", err)
	}
}
