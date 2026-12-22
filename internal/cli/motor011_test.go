package cli

import (
	"testing"

	"diagramas/internal/export"
	"diagramas/internal/validation"
)

func TestAjustesDelMotorDe011(t *testing.T) {
	op, err := ajustes(Solicitud{Propiedades: map[string]string{
		"page-size": "a3", "orientation": "landscape", "tile": "true", "scale": "0.5", "min-font-size": "9",
		"theme": "oscuro", "dpi": "192", "quality": "80", "background": "#ffffff", "include-source": "true",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if op.Pagina.Tamano != export.A3 || op.Pagina.Orientacion != export.Horizontal || op.Pagina.Modo != export.ModoMosaico ||
		*op.Pagina.Escala != 0.5 || op.Pagina.UmbralTexto != 9 || op.Tema.Nombre != "oscuro" || op.Imagen.DPI != 192 ||
		op.Calidad != 80 || op.Fondo == nil || !op.IncluirFuente {
		t.Fatalf("%+v", op)
	}
	malos := map[string]map[string]string{
		export.CodigoOpcionNoValida:      {"page-size": "A9"},
		export.CodigoTemaNoValido:        {"theme": "arcoiris"},
		export.CodigoCombinacionInvalida: {"fit": "true", "tile": "true"},
		CodigoPlantillaDesconocida:       {"template": "no-existe"},
	}
	for codigo, props := range malos {
		if _, err := ajustes(Solicitud{Propiedades: props}); !validation.Es(err, codigo) {
			t.Errorf("%v: %v, esperaba %s", props, err, codigo)
		}
	}
	if _, err := ajustes(Solicitud{Propiedades: map[string]string{"quality": "101"}}); err == nil {
		t.Error("calidad fuera de rango")
	}
	if _, err := ajustes(Solicitud{Propiedades: map[string]string{"background": "rojo"}}); err == nil {
		t.Error("color no válido")
	}
}

func TestEstilosDeLaHuellaCambianConElTema(t *testing.T) {
	a, errA := Motor011{}.Dependencias(t.Context(), Solicitud{Propiedades: map[string]string{"theme": "claro"}})
	b, errB := Motor011{}.Dependencias(t.Context(), Solicitud{Propiedades: map[string]string{"theme": "oscuro"}})
	c, _ := Motor011{}.Dependencias(t.Context(), Solicitud{Propiedades: map[string]string{"theme": "claro"}})
	if errA != nil || errB != nil || string(a.Estilos) == string(b.Estilos) || string(a.Estilos) != string(c.Estilos) {
		t.Fatal("los estilos efectivos deben ser estables y depender del tema")
	}
}
