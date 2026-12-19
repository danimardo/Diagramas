package projects

import (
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
