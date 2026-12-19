package projects

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 002 T012: manifiesto de formato 1 (contracts/manifiesto.md, data-model.md).

func leerVentas(t *testing.T) []byte {
	t.Helper()
	datos, err := os.ReadFile("../../tests/fixtures/proyectos/ventas/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	return datos
}

func TestManifiestoConservaDesconocidos(t *testing.T) {
	entrada := strings.Replace(string(leerVentas(t)), `"vinculado": false }`,
		`"vinculado": false, "nota": {"a": [1, 2]} }`, 1)
	entrada = strings.Replace(entrada, `"nombre": "Ventas" }`, `"nombre": "Ventas", "color": "azul" }`, 1)
	m, err := LeerManifiesto([]byte(entrada))
	if err != nil {
		t.Fatal(err)
	}
	m.Proyecto.Nombre = "Ventas 2"
	salida, err := m.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	var generico map[string]any
	if err = json.Unmarshal(salida, &generico); err != nil {
		t.Fatal(err)
	}
	if generico["extensionFutura"].(map[string]any)["conservar"] != true {
		t.Fatal("se pierde la propiedad desconocida de la raíz")
	}
	pr := generico["proyecto"].(map[string]any)
	if pr["color"] != "azul" || pr["nombre"] != "Ventas 2" {
		t.Fatalf("proyecto: %v", pr)
	}
	doc := generico["documentos"].([]any)[0].(map[string]any)
	if doc["nota"] == nil {
		t.Fatal("se pierde la propiedad desconocida del documento")
	}
	if strings.HasPrefix(string(salida), "\uFEFF") {
		t.Fatal("UTF-8 sin BOM")
	}
}

func TestDocumentoIDEstableYTipo(t *testing.T) {
	m, err := LeerManifiesto(leerVentas(t))
	if err != nil {
		t.Fatal(err)
	}
	d := m.Documentos[0]
	if d.ID != "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222" || d.Tipo != "dbml" || d.Ruta != "modelos/ventas.dbml" {
		t.Fatalf("documento: %+v", d)
	}
	// Renombrar la ruta no cambia el identificador.
	if err = m.Renombrar(d.ID, "modelos/clientes.dbml"); err != nil {
		t.Fatal(err)
	}
	salida, _ := m.Serializar()
	m2, err := LeerManifiesto(salida)
	if err != nil || m2.Documentos[0].ID != d.ID || m2.Documentos[0].Ruta != "modelos/clientes.dbml" {
		t.Fatalf("tras renombrar: %+v %v", m2.Documentos, err)
	}
	for _, tipo := range []string{"", "DBML", "tipo con espacios", strings.Repeat("x", 40)} {
		mal := strings.Replace(string(leerVentas(t)), `"tipo": "dbml"`, `"tipo": "`+tipo+`"`, 1)
		if _, err = LeerManifiesto([]byte(mal)); !validation.Es(err, CodigoManifiestoIlegible) {
			t.Fatalf("tipo %q: %v", tipo, err)
		}
	}
}

func TestVinculadoSinRuta(t *testing.T) {
	m, err := LeerManifiesto(leerVentas(t))
	if err != nil {
		t.Fatal(err)
	}
	id, err := m.AgregarDocumento("", "mermaid", true)
	if err != nil {
		t.Fatal(err)
	}
	salida, _ := m.Serializar()
	var generico struct {
		Documentos []map[string]any `json:"documentos"`
	}
	_ = json.Unmarshal(salida, &generico)
	for _, d := range generico.Documentos {
		if d["id"] == id {
			if _, hay := d["ruta"]; hay || d["vinculado"] != true {
				t.Fatalf("el vinculado no lleva ruta: %v", d)
			}
		}
	}
	if _, err = m.AgregarDocumento("C:/Users/ana/fuera.mmd", "mermaid", true); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("un vinculado nunca guarda ruta: %v", err)
	}
	mal := strings.Replace(string(leerVentas(t)), `"vinculado": false`, `"vinculado": true`, 1)
	if _, err = LeerManifiesto([]byte(mal)); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("vinculado con ruta en el manifiesto: %v", err)
	}
}

func TestRutasDelManifiesto(t *testing.T) {
	casos := map[string]string{
		"C:/x.dbml":           CodigoRutaNoValida,
		"/x.dbml":             CodigoRutaNoValida,
		"../x.dbml":           CodigoRutaNoValida,
		"a/../../x.dbml":      CodigoRutaNoValida,
		`a\x.dbml`:            CodigoRutaNoValida,
		"con.dbml":            CodigoRutaNoValida,
		"MODELOS/Ventas.DBML": CodigoDuplicado,
	}
	for ruta, codigo := range casos {
		m, err := LeerManifiesto(leerVentas(t))
		if err != nil {
			t.Fatal(err)
		}
		if _, err = m.AgregarDocumento(ruta, "dbml", false); !validation.Es(err, codigo) {
			t.Fatalf("%q: %v", ruta, err)
		}
	}
	m, _ := LeerManifiesto(leerVentas(t))
	if _, err := m.AgregarDocumento("modelos/otros/pedidos.dbml", "dbml", false); err != nil {
		t.Fatal(err)
	}
}

func TestFormatoPosteriorYErrores(t *testing.T) {
	posterior := strings.Replace(string(leerVentas(t)), `"formato": 1`, `"formato": 2`, 1)
	m, err := LeerManifiesto([]byte(posterior))
	if err != nil || !m.Posterior() {
		t.Fatalf("un formato posterior legible abre en solo lectura: %v", err)
	}
	if _, err = m.Serializar(); !validation.Es(err, CodigoFormatoPosterior) {
		t.Fatalf("no se reescribe un formato posterior: %v", err)
	}
	for _, mal := range []string{"", "{", `{"formato": "1"}`, `{"formato": 1}`, `[]`} {
		if _, err = LeerManifiesto([]byte(mal)); !validation.Es(err, CodigoManifiestoIlegible) {
			t.Fatalf("%q: %v", mal, err)
		}
	}
	grande := make([]byte, MaxManifiesto+1)
	if _, err = LeerManifiesto(grande); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("manifiesto de más de 16 MiB: %v", err)
	}
	dup := strings.Replace(string(leerVentas(t)), `"c3e19f40-2a6b-4d8e-8f17-5b2c6a7d8333"`, `"8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222"`, 1)
	if _, err = LeerManifiesto([]byte(dup)); !validation.Es(err, CodigoDuplicado) {
		t.Fatalf("identificador repetido: %v", err)
	}
}
