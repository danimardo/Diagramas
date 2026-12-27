package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages/dbml"
)

type motoresFijos struct{}

func (motoresFijos) Escena(context.Context, diagrams.Lenguaje, string, string) (diagrams.ResultadoEscena, error) {
	g := diagrams.Rect{Ancho: 240, Alto: 32}
	e := diagrams.Escena{Estado: diagrams.Vigente, Limites: g, Elementos: []diagrams.Elemento{{ID: "tabla:public.t", Tipo: "tabla", Etiqueta: "t", Color: "cat-0", Geometria: g}}}
	return diagrams.ResultadoEscena{Escena: &e}, nil
}

func (motoresFijos) DBML(context.Context, string) (*dbml.Modelo, []diagrams.Diagnostico, error) {
	return nil, nil, nil
}

// 011 RF-042c: la CLI usa el complemento que está junto al documento y los
// estilos del proyecto, y ambos cuentan para --update.
func TestMotorUsaElComplemento(t *testing.T) {
	raiz := t.TempDir()
	doc := Documento{Ruta: filepath.Join(raiz, "m.dbml"), Relativa: "m.dbml", Nombre: "m", Tipo: "dbml", RaizProyecto: raiz, Fuente: []byte("Table t {}")}
	escribir := func(ruta, texto string) {
		if err := os.MkdirAll(filepath.Dir(ruta), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	s := Solicitud{Documento: doc, Formato: "svg", Propiedades: map[string]string{}, Leer: func(r string, _ int64) ([]byte, error) { return os.ReadFile(r) }}
	motor := Motor011{Motores: motoresFijos{}}
	generar := func() (string, []string) {
		t.Helper()
		var b bytes.Buffer
		inf, err := motor.Generar(t.Context(), s, &b)
		if err != nil {
			t.Fatal(err)
		}
		return b.String(), inf.Avisos
	}
	sin, _ := generar()
	d, err := motor.Dependencias(t.Context(), s)
	if err != nil || len(d.Recursos) != 0 {
		t.Fatalf("sin complemento no hay recursos: %v %v", d.Recursos, err)
	}

	escribir(doc.Ruta+".diagramas.json", `{"formato":1,"estilos":{"tabla:public.t":{"estilo":"r","ancho":500}}}`)
	escribir(filepath.Join(raiz, "estilos", "estilos.json"), `{"formato":"diagramas.estilos","version":1,"estilos":[{"id":"r","nombre":"R","propiedades":{"relleno":"#AA2200"}}],"reglas":[]}`)
	con, avisos := generar()
	if con == sin || !strings.Contains(strings.ToLower(con), "#aa2200") || !strings.Contains(con, `width="516"`) {
		t.Errorf("no usa lo guardado: %v\n%s", avisos, con)
	}
	d, _ = motor.Dependencias(t.Context(), s)
	if len(d.Recursos) != 2 {
		t.Errorf("recursos de la huella: %v", d.Recursos)
	}

	escribir(doc.Ruta+".diagramas.json", `{`)
	roto, avisos := generar()
	if !slices.Contains(avisos, "CMP-ILEGIBLE") || !strings.Contains(roto, `width="256"`) {
		t.Errorf("complemento ilegible: se avisa y se usa la colocación automática: %v", avisos)
	}
}
