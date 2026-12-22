package migrations

// 015 T017 · Pruebas añadidas tras clasificar los mutantes vivos de Gremlins
// en tablas.go (TST-003).

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestVersionCoincideFormas(t *testing.T) {
	casos := []struct {
		texto, v string
		w        bool
	}{
		{"15 a 19", "15", true}, {"15 a 19", "19", true}, {"15 a 19", "17.2", true}, {"15 a 19", "14", false}, {"15 a 19", "20", false},
		{"15 a 19", "", false}, {"15 a 19", "x", false}, {"x a 19", "16", false}, {"15 a x", "16", false},
		{"8.4 y 9.7", "8.4", true}, {"8.4 y 9.7", "9.7.1", true}, {"8.4 y 9.7", "8.40", false}, {"8.4 y 9.7", "9", false},
		{"10.11; 11.4", "11.4", true}, {"10.11; 11.4", "10.11.5", true}, {"10.11; 11.4", "10.1", false},
		{"3.54.1", "3.54.1", true}, {"3.54.1", "3.54", false}, {"a, b", "b", true}, {"; ,", "x", false}, {"", "1", false},
		{"15 a 19", " 16 ", true},
	}
	for _, c := range casos {
		if g := versionCoincide(c.texto, c.v); g != c.w {
			t.Errorf("versionCoincide(%q, %q) = %v", c.texto, c.v, g)
		}
	}
}

func TestInstanciarTipoCasos(t *testing.T) {
	casos := []struct {
		origen, plantilla, w string
		ok                   bool
	}{
		{"varchar(20)", "char(n)", "char(20)", true},
		{"numeric(10,2)", "numeric(p,s)", "numeric(10,2)", true},
		{"numeric(10,2)", "decimal(p, s)", "decimal(10,2)", true},
		{"integer", "bigint", "bigint", true},
		{"varchar(20)", "text", "text", true},
		{"integer", "char(n)", "", false},
		{"varchar(20)", "numeric(p,s)", "", false},
		{"numeric(10,2)", "char(n)", "", false},
		{"varchar(20", "char(n)", "", false},
		{"varchar 20)", "char(n)", "", false},
		{"varchar(20)", "char(n", "", false},
		{"varchar(20)", "", "", false},
		{"varchar(20)", "  ", "", false},
		{"varchar(20)", "timestamp — con zona", "", false},
		{"varchar(20)", "int/bigint", "", false},
		{"varchar(20)", "int o bigint", "", false},
		{"varchar(20)", "varchar(255)", "varchar(255)", true},
		{"varchar(20)", "varchar(max)", "varchar(max)", true},
		{"varchar(20)", " char(n) ", "char(20)", true},
		{"varchar(20); drop", "char(n)", "", false},
	}
	for _, c := range casos {
		g, ok := InstanciarTipo(c.origen, c.plantilla)
		if ok != c.ok || g != c.w {
			t.Errorf("InstanciarTipo(%q, %q) = %q, %v; se esperaba %q, %v", c.origen, c.plantilla, g, ok, c.w, c.ok)
		}
	}
}

func TestCargarTablasValidaCadaColumnaYCapacidad(t *testing.T) {
	cabP := "origen,destino,tipo_origen,tipo_destino,condicion,clase,ambigua,motivo,estado,fuentes\n"
	cabT := "motor,versiones,operacion,transaccional,nota,fuentes,estado\n"
	okT := cabT + "PostgreSQL,15 a 19,crear-indice,si,n,F,verificado\n"
	okP := cabP + "PostgreSQL,MySQL,a,b,,equivalente,no,m,verificado,F\n"
	cargar := func(p, tr string) (*Tablas, error) {
		return CargarTablasDe(fstest.MapFS{"pares.csv": {Data: []byte(p)}, "transaccional.csv": {Data: []byte(tr)}})
	}
	if tb, err := cargar(okP, okT); err != nil || len(tb.Tipos) != 1 || len(tb.Transaccional) != 1 || !tb.Tipos[0].Verificada {
		t.Fatalf("%+v %v", tb, err)
	}
	malos := map[string][2]string{
		"clase desconocida":                  {cabP + "PostgreSQL,MySQL,a,b,,rara,no,m,verificado,F\n", okT},
		"destino desconocido":                {cabP + "PostgreSQL,Oracle,a,b,,equivalente,no,m,verificado,F\n", okT},
		"origen desconocido":                 {cabP + "Oracle,MySQL,a,b,,equivalente,no,m,verificado,F\n", okT},
		"pares corto":                        {cabP + "PostgreSQL,MySQL,a,b,,equivalente,no,m,verificado\n", okT},
		"pares vacío":                        {"", okT},
		"transaccional capacidad":            {okP, cabT + "PostgreSQL,15 a 19,crear-indice,quizá,n,F,verificado\n"},
		"transaccional motor":                {okP, cabT + "Oracle,15 a 19,crear-indice,si,n,F,verificado\n"},
		"transaccional corto":                {okP, cabT + "PostgreSQL,15 a 19,crear-indice,si,n,F\n"},
		"transaccional sin cabecera (vacío)": {okP, ""},
	}
	for nombre, c := range malos {
		if _, err := cargar(c[0], c[1]); err == nil {
			t.Errorf("%s debe rechazarse", nombre)
		}
	}
	if _, err := CargarTablasDe(fstest.MapFS{"transaccional.csv": {Data: []byte(okT)}}); err == nil {
		t.Error("falta pares.csv")
	}
	// Mensaje de fila corta: número de fila y de columnas.
	_, err := cargar("a,b,c\nPostgreSQL,MySQL,a\n", okT)
	if err == nil || !strings.Contains(err.Error(), "fila 2") || !strings.Contains(err.Error(), "3 columnas") || !strings.Contains(err.Error(), "10") {
		t.Errorf("mensaje: %v", err)
	}
	// Las tres capacidades se admiten; «parcial» y «no» también.
	for _, c := range []string{"si", "no", "parcial"} {
		tb, err := cargar(okP, cabT+"PostgreSQL,15 a 19,crear-indice,"+c+",n,F,sin verificar\n")
		if err != nil || tb.Transaccional[0].Verificada || string(tb.Transaccional[0].Capacidad) != c {
			t.Errorf("%s: %+v %v", c, tb, err)
		}
	}
	// Ambigua y sin verificar se leen bien.
	tb, _ := cargar(cabP+"PostgreSQL,MySQL,a,b,cond,con-perdida,si,m,sin verificar,F\n", okT)
	if f := tb.Tipos[0]; !f.Ambigua || f.Verificada || f.Condicion != "cond" || f.Clase != ClaseConPerdida || f.Motivo != "m" {
		t.Errorf("%+v", f)
	}
}

func TestBaseTipoNormaliza(t *testing.T) {
	for in, w := range map[string]string{"VARCHAR(20)": "varchar", "  Double   Precision ": "double precision", "numeric(10, 2)": "numeric", "timestamp(6) with time zone": "timestamp with time zone"} {
		if g := BaseTipo(in); g != w {
			t.Errorf("BaseTipo(%q) = %q, se esperaba %q", in, g, w)
		}
	}
}

func TestInstanciarTipoMaxEsLiteral(t *testing.T) {
	if g, ok := InstanciarTipo("varchar(20)", "varchar(max)"); !ok || g != "varchar(max)" {
		t.Fatalf("%q %v", g, ok)
	}
}
