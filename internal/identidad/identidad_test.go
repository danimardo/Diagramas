package identidad_test

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/identidad"
	"diagramas/internal/validation"
)

func pngDe(t *testing.T, ancho, alto int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, ancho, alto))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// 011 RF-036: la identidad que escribe la persona se valida en Go.
func TestIdentidadValidar(t *testing.T) {
	buena := identidad.Identidad{Logotipo: "recursos/logo.png", ColorPrimario: "#112233", TipografiaTitulos: "Inter", TipografiaTexto: "JetBrains Mono",
		Encabezado: "{titulo}", Pie: "Confidencial {fecha}", Titulo: "Informe", Descripcion: "Texto", Autor: "Ana"}
	if err := buena.Validar(); err != nil {
		t.Fatal(err)
	}
	if err := (identidad.Identidad{}).Validar(); err != nil {
		t.Fatalf("vacía es válida: %v", err)
	}
	for campo, mala := range map[string]identidad.Identidad{
		"logotipo":          {Logotipo: "../fuera.png"},
		"colorTexto":        {ColorTexto: "rojo"},
		"tipografiaTitulos": {TipografiaTitulos: "Comic Sans"},
		"marcador":          {Pie: "{usuario}"},
		"encabezado":        {Encabezado: strings.Repeat("a", 201)},
		"autor":             {Autor: strings.Repeat("a", 121)},
		"titulo":            {Titulo: "a\x00b"},
	} {
		err := mala.Validar()
		if !validation.Es(err, identidad.CodigoIdentidadNoValida) {
			t.Errorf("%s: %v", campo, err)
		}
	}
	for _, ruta := range []string{"logo.svg", "logo.gif", "/abs/logo.png", "C:/logo.png", "https://x/logo.png"} {
		if err := (identidad.Identidad{Logotipo: ruta}).Validar(); err == nil {
			t.Errorf("ruta admitida: %s", ruta)
		}
	}
}

// El logotipo es una entrada no confiable: tipo, tamaño, dimensiones y ruta.
func TestLeerLogotipo(t *testing.T) {
	dir, fuera := t.TempDir(), t.TempDir()
	escribir := func(carpeta, nombre string, datos []byte) {
		if err := os.WriteFile(filepath.Join(carpeta, nombre), datos, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	bueno := pngDe(t, 40, 20)
	escribir(dir, "logo.png", bueno)
	escribir(dir, "activo.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	escribir(dir, "disfrazado.png", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	escribir(dir, "roto.png", bueno[:30])
	escribir(dir, "enorme.png", append(bytes.Clone(bueno), make([]byte, identidad.MaxLogotipo)...))
	escribir(dir, "ancho.png", pngDe(t, 5000, 1))
	escribir(fuera, "externo.png", bueno)
	raiz, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer raiz.Close()
	if b, err := identidad.LeerLogotipo(raiz, "logo.png"); err != nil || !bytes.Equal(b, bueno) {
		t.Fatalf("logotipo válido: %v", err)
	}
	casos := map[string]string{"activo.svg": "tipo", "disfrazado.png": "contenido", "roto.png": "contenido", "enorme.png": "tamano",
		"ancho.png": "dimensiones", "no-esta.png": "no-encontrado", "../externo.png": "ruta"}
	if err := os.Symlink(filepath.Join(fuera, "externo.png"), filepath.Join(dir, "enlace.png")); err == nil {
		casos["enlace.png"] = "no-encontrado"
	}
	for ruta, motivo := range casos {
		_, err := identidad.LeerLogotipo(raiz, ruta)
		e, ok := err.(*validation.Error) //nolint:errorlint // error propio sin envolver
		if !ok || e.Codigo != identidad.CodigoLogotipoNoValido || e.Parametros["motivo"] != motivo {
			t.Errorf("%s: quiere %s, es %v %+v", ruta, motivo, err, e)
		}
	}
}
