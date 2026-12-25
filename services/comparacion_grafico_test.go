package services

import (
	"strings"
	"testing"
)

func graficoTexto(objetos []ObjetoGraficoDTO) string {
	var b strings.Builder
	for _, o := range objetos {
		b.WriteString(o.Tipo + " " + o.Nombre + "\n")
		for _, p := range o.Partes {
			b.WriteString("  " + p.Tipo + " " + p.Nombre + " " + p.Detalle + " " + p.Referencia + "\n")
		}
	}
	return b.String()
}

// RF-062i: los dos lados llevan la estructura comparada, con las columnas en su
// orden, y antes es el estado actual.
func TestComparacionLlevaLaEstructuraDeLosDosLados(t *testing.T) {
	e, _, pid := entornoMig(t)
	c, _ := prepararMig(t, e, pid)
	if got := graficoTexto(c.Estructura.Antes); got != "tabla viejo\n  columna x integer \n" {
		t.Fatalf("antes:\n%s", got)
	}
	if got := graficoTexto(c.Estructura.Despues); got != "tabla nueva\n  columna id integer \n" {
		t.Fatalf("después:\n%s", got)
	}
}

func TestTresBandasEstructuraEsBaseDeDatosYModelo(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `Ref fk_clientes_pais:`, "Table aviso {\n  id integer [pk]\n}\nRef fk_clientes_pais:")
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	antes, despues := graficoTexto(r.Estructura.Antes), graficoTexto(r.Estructura.Despues)
	if strings.Contains(antes, "aviso") || !strings.Contains(despues, "tabla aviso") {
		t.Fatalf("antes:\n%s\ndespués:\n%s", antes, despues)
	}
	if !strings.Contains(antes, "foranea fk_clientes_pais pais → codigo tabla:maestros.paises") {
		t.Fatalf("relaciones:\n%s", antes)
	}
}
