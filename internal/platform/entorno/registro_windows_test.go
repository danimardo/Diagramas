//go:build windows

package entorno

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/sys/windows/registry"
)

// Todas las pruebas usan una clave propia bajo HKCU\Software\DiagramasPruebas:
// nunca el PATH real.
func destinoDePrueba(t *testing.T) Destino {
	t.Helper()
	var azar [8]byte
	if _, err := rand.Read(azar[:]); err != nil {
		t.Fatal(err)
	}
	sub := fmt.Sprintf("t%x", azar)
	d, err := Pruebas(sub)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		for _, hija := range []string{`\Environment`, `\Estado`, ""} {
			_ = registry.DeleteKey(registry.CURRENT_USER, prefijoPruebas+sub+hija)
		}
	})
	return d
}

func ponerPath(t *testing.T, d Destino, valor string, tipo uint32) {
	t.Helper()
	k, _, err := registry.CreateKey(registry.CURRENT_USER, d.entorno, registry.SET_VALUE)
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if tipo == registry.EXPAND_SZ {
		err = k.SetExpandStringValue(valorPath, valor)
	} else {
		err = k.SetStringValue(valorPath, valor)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func leerDePrueba(t *testing.T, d Destino) (string, uint32, bool) {
	t.Helper()
	k, err := registry.OpenKey(registry.CURRENT_USER, d.entorno, registry.QUERY_VALUE)
	if err != nil {
		return "", 0, false
	}
	defer k.Close()
	v, tp, err := k.GetStringValue(valorPath)
	if err != nil {
		return "", 0, false
	}
	return v, tp, true
}

func TestDestinoDePruebasNoAdmiteElPathReal(t *testing.T) {
	for _, malo := range []string{"", `..\..\Environment`, "../x", `\`} {
		if _, err := Pruebas(malo); !errors.Is(err, ErrDestinoPruebas) {
			t.Errorf("%q debería rechazarse", malo)
		}
	}
	d, err := Pruebas("x")
	if err != nil || !strings.HasPrefix(d.entorno, prefijoPruebas) || d.avisar {
		t.Fatalf("%+v %v", d, err)
	}
}

// RF-132 · CA-132: conserva el tipo REG_EXPAND_SZ y el contenido.
func TestAnadirConservaTipoYContenido(t *testing.T) {
	for _, tipo := range []uint32{registry.EXPAND_SZ, registry.SZ} {
		d := destinoDePrueba(t)
		original := `%USERPROFILE%\bin;C:\Program Files\Algo;`
		ponerPath(t, d, original, tipo)
		r, err := d.Anadir(nuestra)
		if err != nil || !r.Cambio {
			t.Fatalf("tipo %d: %+v %v", tipo, r, err)
		}
		v, tp, _ := leerDePrueba(t, d)
		if tp != tipo || v != original+nuestra+";" {
			t.Fatalf("tipo %d: quedó %d %q", tipo, tp, v)
		}
		// Repetir no cambia nada ni duplica.
		if r, err = d.Anadir(nuestra); err != nil || r.Cambio {
			t.Fatalf("repetir: %+v %v", r, err)
		}
		if v2, _, _ := leerDePrueba(t, d); v2 != v {
			t.Fatalf("duplicado: %q", v2)
		}
		// Quitar devuelve el valor original y su tipo.
		if r, err = d.Quitar(); err != nil || !r.Cambio {
			t.Fatalf("quitar: %+v %v", r, err)
		}
		if v3, tp3, _ := leerDePrueba(t, d); v3 != original || tp3 != tipo {
			t.Fatalf("tras quitar: %d %q", tp3, v3)
		}
		// Quitar de nuevo no hace nada.
		if r, err = d.Quitar(); err != nil || r.Cambio {
			t.Fatalf("segunda baja: %+v %v", r, err)
		}
	}
}

// Un valor largo (más de 4 000 caracteres) no se trunca.
func TestAnadirNoTruncaValoresLargos(t *testing.T) {
	d := destinoDePrueba(t)
	largo := strings.TrimSuffix(strings.Repeat(`C:\una\carpeta\bastante\larga;`, 200), ";")
	if len(largo) < 4000 {
		t.Fatal("la prueba necesita un valor largo")
	}
	ponerPath(t, d, largo, registry.EXPAND_SZ)
	if _, err := d.Anadir(nuestra); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := leerDePrueba(t, d); v != largo+";"+nuestra {
		t.Fatalf("truncado o alterado: %d caracteres", len(v))
	}
	if _, err := d.Quitar(); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := leerDePrueba(t, d); v != largo {
		t.Fatal("quitar no devolvió el valor original")
	}
}

// Una entrada que ya estaba (no la añadió el instalador) no se retira.
func TestNoRetiraLoQueNoAnadio(t *testing.T) {
	d := destinoDePrueba(t)
	original := `C:\a;` + strings.ToUpper(nuestra) + `\;C:\b`
	ponerPath(t, d, original, registry.EXPAND_SZ)
	if r, err := d.Anadir(nuestra); err != nil || r.Cambio {
		t.Fatalf("%+v %v", r, err)
	}
	if r, err := d.Quitar(); err != nil || r.Cambio {
		t.Fatalf("no debía retirar: %+v %v", r, err)
	}
	if v, _, _ := leerDePrueba(t, d); v != original {
		t.Fatalf("cambió: %q", v)
	}
}

// Sin PATH previo se crea como REG_EXPAND_SZ y al quitar desaparece.
func TestSinPathPrevio(t *testing.T) {
	d := destinoDePrueba(t)
	if _, err := d.Anadir(nuestra); err != nil {
		t.Fatal(err)
	}
	if v, tp, ok := leerDePrueba(t, d); !ok || v != nuestra || tp != registry.EXPAND_SZ {
		t.Fatalf("%q %d %v", v, tp, ok)
	}
	if _, err := d.Quitar(); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := leerDePrueba(t, d); ok {
		t.Fatal("el valor vacío debía desaparecer")
	}
}

// Una carpeta no válida o un valor que no es una cadena no escriben nada.
func TestRechazosNoEscriben(t *testing.T) {
	d := destinoDePrueba(t)
	ponerPath(t, d, `C:\a`, registry.EXPAND_SZ)
	for _, mala := range []string{`C:\a;b`, `C:\100%\x`, "relativa"} {
		if _, err := d.Anadir(mala); !errors.Is(err, ErrCarpeta) {
			t.Errorf("%q: %v", mala, err)
		}
	}
	if v, _, _ := leerDePrueba(t, d); v != `C:\a` {
		t.Fatalf("cambió: %q", v)
	}
	// Valor que no es cadena.
	k, _, _ := registry.CreateKey(registry.CURRENT_USER, d.entorno, registry.SET_VALUE)
	_ = k.SetDWordValue(valorPath, 7)
	k.Close()
	if _, err := d.Anadir(nuestra); err == nil {
		t.Fatal("un valor que no es cadena debe rechazarse")
	}
}

// Si la instalación cambia de carpeta, la entrada anterior del instalador se sustituye.
func TestSustituyeLaEntradaAnterior(t *testing.T) {
	d := destinoDePrueba(t)
	ponerPath(t, d, `C:\a`, registry.EXPAND_SZ)
	otra := `D:\Programas\Diagramas`
	if _, err := d.Anadir(nuestra); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Anadir(otra); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := leerDePrueba(t, d); v != `C:\a;`+otra {
		t.Fatalf("%q", v)
	}
	if _, err := d.Quitar(); err != nil {
		t.Fatal(err)
	}
	if v, _, _ := leerDePrueba(t, d); v != `C:\a` {
		t.Fatalf("%q", v)
	}
}
