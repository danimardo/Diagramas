package projects

import (
	"fmt"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 002 T014 (RF-045): complemento visual portable con versión de formato.

const complementoBase = `{"formato":1,"posiciones":{"clientes":{"x":10,"y":20,"ancho":200},"pedidos":{"x":300.5,"y":20}},"estilos":{"clientes":{"color":"#0a84ff"}},"tema":"oscuro"}`

func TestComplementoConservaYHuella(t *testing.T) {
	if RutaComplemento("modelos/ventas.dbml") != "modelos/ventas.dbml.diagramas.json" {
		t.Fatal("nombre.extensión.diagramas.json")
	}
	c, err := LeerComplemento([]byte(complementoBase))
	if err != nil {
		t.Fatal(err)
	}
	if p := c.Posiciones["pedidos"]; p.X != 300.5 || p.Y != 20 {
		t.Fatalf("posición: %+v", p)
	}
	salida, err := c.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"tema": "oscuro"`, `"ancho": 200`, `"color": "#0a84ff"`} {
		if !strings.Contains(string(salida), s) {
			t.Fatalf("se pierde %s:\n%s", s, salida)
		}
	}
	// La misma información con otro orden da la misma huella: no se abre diálogo.
	otro, _ := LeerComplemento([]byte(`{"tema":"oscuro","estilos":{"clientes":{"color":"#0a84ff"}},"posiciones":{"pedidos":{"y":20,"x":300.5},"clientes":{"ancho":200,"y":20,"x":10}},"formato":1}`))
	if c.Huella() != otro.Huella() {
		t.Fatal("la huella debe ser canónica")
	}
	c.Mover("clientes", 11, 20)
	if c.Huella() == otro.Huella() {
		t.Fatal("una posición distinta cambia la huella")
	}
}

func TestComplementoNoValido(t *testing.T) {
	for _, mal := range []string{`{}`, `{"formato":0}`, `{"formato":1,"posiciones":{"a":{"x":"1","y":0}}}`,
		`{"formato":1,"posiciones":{"":{"x":1,"y":0}}}`, `[]`} {
		if _, err := LeerComplemento([]byte(mal)); !validation.Es(err, CodigoComplementoIlegible) {
			t.Fatalf("%s: %v", mal, err)
		}
	}
	c, err := LeerComplemento([]byte(`{"formato":2,"posiciones":{}}`))
	if err != nil || !c.Posterior() {
		t.Fatalf("formato posterior legible: %v", err)
	}
	if _, err = c.Serializar(); !validation.Es(err, CodigoFormatoPosterior) {
		t.Fatalf("no se reescribe un formato posterior: %v", err)
	}
}

// 002 T018 (RF-046, CA-046): comparar el complemento local con el compartido.
func TestCompararYElegirComplemento(t *testing.T) {
	local, _ := LeerComplemento([]byte(`{"formato":1,"posiciones":{"a":{"x":1,"y":1}},"estilos":{"a":{"color":"rojo"}}}`))
	compartido, _ := LeerComplemento([]byte(`{"formato":1,"posiciones":{"a":{"x":9,"y":9}},"estilos":{"a":{"color":"azul"}}}`))
	if Iguales(local, local) == false || Iguales(local, compartido) {
		t.Fatal("si coinciden no hay diálogo")
	}
	huellaLocal, huellaCompartido := local.Huella(), compartido.Huella()
	casos := map[Eleccion][2]string{
		ElegirLocal:          {"1", "rojo"},
		ElegirCompartido:     {"9", "azul"},
		ElegirSoloEstilos:    {"1", "azul"},
		ElegirSoloPosiciones: {"9", "rojo"},
	}
	for e, esperado := range casos {
		r, err := Elegir(local, compartido, e)
		if err != nil {
			t.Fatal(err)
		}
		x := fmt.Sprint(r.Posiciones["a"].X)
		if x != esperado[0] || !strings.Contains(string(r.Estilos["a"]), esperado[1]) {
			t.Fatalf("%s: x=%s estilos=%s", e, x, r.Estilos["a"])
		}
	}
	if _, err := Elegir(local, compartido, ElegirCancelar); !validation.Es(err, CodigoEleccionCancelada) {
		t.Fatalf("cancelar: %v", err)
	}
	if local.Huella() != huellaLocal || compartido.Huella() != huellaCompartido {
		t.Fatal("elegir preserva el estado anterior de ambos")
	}
}
