package entorno

import (
	"errors"
	"strings"
	"testing"
)

const nuestra = `C:\Users\u\AppData\Local\Programs\Diagramas`

// RF-132: añadir y quitar son inversas y conservan el resto íntegro.
func TestAnadirYQuitarSonInversas(t *testing.T) {
	casos := []string{
		"",
		`C:\Windows;C:\Windows\System32`,
		`C:\Windows;C:\Windows\System32;`,
		`%USERPROFILE%\bin;;C:\x y\z`,
		";",
		`C:\Una carpeta con espacios\bin;D:\otra`,
	}
	for _, original := range casos {
		nuevo, anadida, err := Anadir(original, nuestra)
		if err != nil || !anadida || !strings.Contains(nuevo, nuestra) {
			t.Fatalf("%q: %q %v %v", original, nuevo, anadida, err)
		}
		if !strings.HasPrefix(nuevo, original) {
			t.Fatalf("%q: el contenido anterior no se conserva íntegro: %q", original, nuevo)
		}
		vuelta, quitada := Quitar(nuevo, nuestra)
		if !quitada || vuelta != original {
			t.Fatalf("%q: quitar da %q (%v)", original, vuelta, quitada)
		}
	}
}

// No duplica: mayúsculas, barra final, comillas y variables cuentan como la misma.
func TestAnadirNoDuplica(t *testing.T) {
	t.Setenv("DIAGRAMAS_PRUEBA_RAIZ", `C:\Users\u\AppData\Local`)
	for _, existente := range []string{
		nuestra,
		strings.ToUpper(nuestra),
		nuestra + `\`,
		`"` + nuestra + `"`,
		`%DIAGRAMAS_PRUEBA_RAIZ%\Programs\Diagramas`,
		strings.ReplaceAll(nuestra, `\`, "/"),
	} {
		actual := `C:\a;` + existente + `;C:\b`
		nuevo, anadida, err := Anadir(actual, nuestra)
		if err != nil || anadida || nuevo != actual {
			t.Errorf("%q: %q %v %v", existente, nuevo, anadida, err)
		}
	}
	// Una carpeta distinta pero con el mismo prefijo no cuenta como presente.
	if _, anadida, _ := Anadir(nuestra+"2", nuestra); !anadida {
		t.Error("Diagramas2 no es Diagramas")
	}
}

// No trunca valores largos y rechaza los que superan el límite sin escribir.
func TestValoresLargos(t *testing.T) {
	largo := strings.Repeat(`C:\una\carpeta\bastante\larga;`, 120) // más de 3 000 caracteres
	nuevo, anadida, err := Anadir(largo, nuestra)
	if err != nil || !anadida || !strings.HasPrefix(nuevo, largo) || !strings.HasSuffix(nuevo, nuestra+";") {
		t.Fatalf("largo: %d %v %v", len(nuevo), anadida, err)
	}
	enorme := strings.Repeat("a", MaxValorEntorno-10)
	if n, anadida, err := Anadir(enorme, nuestra); !errors.Is(err, ErrDemasiadoLargo) || anadida || n != enorme {
		t.Fatalf("enorme: %v %v", anadida, err)
	}
}

func TestQuitarSoloLaPropia(t *testing.T) {
	actual := `C:\a;` + nuestra + `2;C:\b`
	if n, quitada := Quitar(actual, nuestra); quitada || n != actual {
		t.Fatalf("no debía quitar nada: %q", n)
	}
	if n, quitada := Quitar("", nuestra); quitada || n != "" {
		t.Fatalf("vacío: %q", n)
	}
}

func TestValidarCarpeta(t *testing.T) {
	for _, mala := range []string{"", "   ", `C:\a;b`, `C:\"a"`, "C:\\a\nb", `relativa\ruta`, "X"} {
		if err := ValidarCarpeta(mala, false); !errors.Is(err, ErrCarpeta) {
			t.Errorf("%q debería rechazarse", mala)
		}
	}
	if err := ValidarCarpeta(`C:\100%\x`, true); !errors.Is(err, ErrCarpeta) {
		t.Error("% con valor expandible debe rechazarse")
	}
	if err := ValidarCarpeta(`C:\100%\x`, false); err != nil {
		t.Errorf("%% con valor no expandible es válido: %v", err)
	}
	if err := ValidarCarpeta(nuestra, true); err != nil {
		t.Fatal(err)
	}
}
