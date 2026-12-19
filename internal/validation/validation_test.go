package validation

import (
	"errors"
	"strings"
	"testing"
)

func TestErrorEstable(t *testing.T) {
	err := Nuevo("PRF-VALOR-NO-ADMITIDO", map[string]string{"clave": "idioma"})
	var e *Error
	if !errors.As(err, &e) {
		t.Fatal("debe ser *Error")
	}
	if e.Codigo != "PRF-VALOR-NO-ADMITIDO" || e.Parametros["clave"] != "idioma" {
		t.Fatalf("error %+v", e)
	}
	if !Es(err, "PRF-VALOR-NO-ADMITIDO") || Es(err, "OTRO") {
		t.Fatal("Es no reconoce el código")
	}
	if !strings.Contains(err.Error(), "PRF-VALOR-NO-ADMITIDO") {
		t.Fatal("el texto debe incluir el código")
	}
}

func TestConOperacion(t *testing.T) {
	err := Nuevo("X-Y", nil).ConOperacion("op-1")
	if err.Operacion != "op-1" {
		t.Fatal("operación no asignada")
	}
}

func TestTopes(t *testing.T) {
	if err := TextoMax("clave", strings.Repeat("ñ", 64), 64); err != nil {
		t.Fatalf("64 caracteres deben admitirse: %v", err)
	}
	if err := TextoMax("clave", strings.Repeat("ñ", 65), 64); !Es(err, CodigoTope) {
		t.Fatalf("65 caracteres deben rechazarse: %v", err)
	}
	if err := BytesMax("valor", strings.Repeat("a", 4096), 4096); err != nil {
		t.Fatalf("4 KiB debe admitirse: %v", err)
	}
	if err := BytesMax("valor", strings.Repeat("a", 4097), 4096); !Es(err, CodigoTope) {
		t.Fatalf("4 KiB + 1 debe rechazarse: %v", err)
	}
	if err := CantidadMax("campos", 17, 16); !Es(err, CodigoTope) {
		t.Fatalf("17 elementos deben rechazarse: %v", err)
	}
	err := TextoMax("clave", strings.Repeat("a", 70), 64)
	var e *Error
	errors.As(err, &e)
	if e.Parametros["campo"] != "clave" || e.Parametros["maximo"] != "64" {
		t.Fatalf("parámetros del tope %+v", e.Parametros)
	}
}

type dto struct {
	Clave string `json:"clave"`
	Valor string `json:"valor"`
}

func TestDecodificarEstricto(t *testing.T) {
	var d dto
	if err := DecodificarEstricto([]byte(`{"clave":"a","valor":"b"}`), &d, 1024); err != nil {
		t.Fatalf("válido rechazado: %v", err)
	}
	if err := DecodificarEstricto([]byte(`{"clave":"a","otro":1}`), &d, 1024); !Es(err, CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	if err := DecodificarEstricto([]byte(`{"clave":"a"} {}`), &d, 1024); !Es(err, CodigoJSONInvalido) {
		t.Fatalf("datos sobrantes: %v", err)
	}
	if err := DecodificarEstricto([]byte(`{"clave":`), &d, 1024); !Es(err, CodigoJSONInvalido) {
		t.Fatalf("JSON roto: %v", err)
	}
	if err := DecodificarEstricto([]byte(`{"clave":"`+strings.Repeat("a", 2000)+`"}`), &d, 1024); !Es(err, CodigoTope) {
		t.Fatalf("tamaño excedido: %v", err)
	}
}

func FuzzDecodificarEstricto(f *testing.F) {
	f.Add([]byte(`{"clave":"a","valor":"b"}`))
	f.Add([]byte(`{"x":1}`))
	f.Add([]byte(`[`))
	f.Fuzz(func(t *testing.T, datos []byte) {
		var d dto
		err := DecodificarEstricto(datos, &d, 512)
		if err != nil {
			if _, ok := errors.AsType[*Error](err); !ok {
				t.Fatalf("error no estable: %v", err)
			}
		}
	})
}

func FuzzTextoMax(f *testing.F) {
	f.Add("hola", 3)
	f.Fuzz(func(t *testing.T, s string, max int) {
		if max < 0 || max > 1<<16 {
			return
		}
		err := TextoMax("c", s, max)
		if err != nil && !Es(err, CodigoTope) {
			t.Fatalf("código inesperado: %v", err)
		}
	})
}
