package models

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

const vistaEjemplo = `{
  "formato": 1,
  "id": "5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11",
  "documento": "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222",
  "nombre": "Pedidos y clientes",
  "modalidad": "estatica",
  "exploracion": {"origen": "tabla:ventas.pedidos", "profundidad": 2, "direccion": "ambas", "tipos": ["fisica", "logica"], "esquemas": ["ventas"], "futuro": {"a": 1}},
  "tablas": ["tabla:ventas.pedidos", "tabla:ventas.clientes"],
  "distribucion": {"tabla:ventas.pedidos": {"x": 0, "y": 10.5}},
  "personalizaciones": {"tabla:ventas.pedidos": {"nivel": "completo", "fijada": true, "camposOcultos": ["total"]}},
  "otraVersion": [1, 2]
}`

func codigoDe(t *testing.T, err error) (string, map[string]string) {
	t.Helper()
	v, ok := errorEstable(err)
	if !ok {
		t.Fatalf("error sin código: %v", err)
	}
	return v.Codigo, v.Parametros
}

func errorEstable(err error) (*validation.Error, bool) {
	v, ok := err.(*validation.Error) //nolint:errorlint // los errores de este paquete no se envuelven
	return v, ok
}

func TestVistaLeerYEscribir(t *testing.T) {
	v, err := LeerVista([]byte(vistaEjemplo))
	if err != nil {
		t.Fatal(err)
	}
	if v.Modalidad != Estatica || v.Exploracion.Profundidad != 2 || len(v.Tablas) != 2 || v.Distribucion["tabla:ventas.pedidos"].Y != 10.5 ||
		!v.Personalizaciones["tabla:ventas.pedidos"].Fijada || v.Personalizaciones["tabla:ventas.pedidos"].Nivel != "completo" {
		t.Fatalf("vista = %+v", v)
	}
	v.Nombre = "Renombrada"
	datos, err := v.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	texto := string(datos)
	// Desconocidos conservados en la raíz y en exploracion.
	for _, s := range []string{`"otraVersion": [`, `"futuro": {`, `"nombre": "Renombrada"`} {
		if !strings.Contains(texto, s) {
			t.Errorf("falta %s en\n%s", s, texto)
		}
	}
	// Orden fijo: formato primero y salto de línea final.
	if !strings.HasPrefix(texto, "{\n  \"formato\": 1,\n  \"id\":") || !strings.HasSuffix(texto, "}\n") {
		t.Fatalf("formato de escritura:\n%s", texto)
	}
	v2, err := LeerVista(datos)
	if err != nil {
		t.Fatal(err)
	}
	datos2, _ := v2.Serializar()
	if string(datos2) != texto {
		t.Fatal("leer y escribir no es estable")
	}
}

func TestVistaRechazos(t *testing.T) {
	cambiar := func(de, a string) []byte { return []byte(strings.Replace(vistaEjemplo, de, a, 1)) }
	muchas := make([]string, MaxTablasVista+1)
	for i := range muchas {
		muchas[i] = fmt.Sprintf(`"tabla:public.t%d"`, i)
	}
	casos := map[string]struct {
		datos  []byte
		codigo string
		param  string
	}{
		"posterior":           {cambiar(`"formato": 1`, `"formato": 2`), CodigoFormatoPosterior, ""},
		"no-json":             {[]byte("{"), CodigoVistaIlegible, "objeto"},
		"modalidad":           {cambiar(`"estatica"`, `"mixta"`), CodigoVistaIlegible, "modalidad"},
		"id":                  {cambiar(`"5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11"`, `"x"`), CodigoVistaIlegible, "id"},
		"direccion":           {cambiar(`"ambas"`, `"lateral"`), CodigoVistaIlegible, "exploracion"},
		"tipo":                {cambiar(`"logica"]`, `"rara"]`), CodigoVistaIlegible, "exploracion"},
		"nivel":               {cambiar(`"completo"`, `"gigante"`), CodigoVistaIlegible, "personalizaciones"},
		"tabla-id":            {cambiar(`"tabla:ventas.clientes"]`, `"sin prefijo"]`), CodigoVistaIlegible, "tablas"},
		"profundidad":         {cambiar(`"profundidad": 2`, `"profundidad": 11`), CodigoTopeSuperado, "profundidad"},
		"tablas":              {cambiar(`["tabla:ventas.pedidos", "tabla:ventas.clientes"]`, "["+strings.Join(muchas, ",")+"]"), CodigoTopeSuperado, "tablas"},
		"estatica-sin-tablas": {cambiar(`"tablas": ["tabla:ventas.pedidos", "tabla:ventas.clientes"],`, ``), CodigoVistaIlegible, "tablas"},
		"archivo":             {[]byte(strings.Repeat(" ", MaxArchivo+1)), CodigoTopeSuperado, "archivo"},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := LeerVista(c.datos)
			cod, par := codigoDe(t, err)
			if cod != c.codigo || (c.param != "" && par["motivo"] != c.param && par["campo"] != c.param) {
				t.Fatalf("error = %s %v", cod, par)
			}
		})
	}
	// Una dinámica puede no tener aún composición aceptada.
	if _, err := LeerVista(cambiar(`"modalidad": "estatica",`, `"modalidad": "dinamica",`)); err != nil {
		t.Fatal(err)
	}
}

const relacionesEjemplo = `{
  "formato": 1,
  "documento": "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222",
  "logicas": [
    {"id": "logica:tabla:public.pedidos.cliente_id->tabla:public.clientes.id", "origen": {"tabla": "tabla:public.pedidos", "columnas": ["cliente_id"]}, "destino": {"tabla": "tabla:public.clientes", "columnas": ["id"]}, "color": "teja"}
  ],
  "decisiones": [
    {"sugerencia": "sugerencia:tabla:public.pedidos.id_clientes->tabla:public.clientes.id", "estado": "rechazada", "autor": "x"}
  ],
  "extra": true
}`

func TestRelacionesLeerYEscribir(t *testing.T) {
	r, err := LeerRelaciones([]byte(relacionesEjemplo))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Logicas) != 1 || r.Logicas[0].Origen.Columnas[0] != "cliente_id" || r.Decisiones[0].Estado != "rechazada" {
		t.Fatalf("relaciones = %+v", r)
	}
	r.Decisiones = append(r.Decisiones, Decision{Sugerencia: "sugerencia:otra", Estado: "oculta"})
	datos, err := r.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{`"color": "teja"`, `"autor": "x"`, `"extra": true`, `"estado": "oculta"`} {
		if !strings.Contains(string(datos), s) {
			t.Errorf("falta %s en\n%s", s, datos)
		}
	}
	r2, err := LeerRelaciones(datos)
	if err != nil || len(r2.Decisiones) != 2 {
		t.Fatalf("relectura: %+v %v", r2, err)
	}
	var cualquiera map[string]any
	if json.Unmarshal(datos, &cualquiera) != nil {
		t.Fatal("JSON no válido")
	}
}

func TestRelacionesRechazos(t *testing.T) {
	cambiar := func(de, a string) []byte { return []byte(strings.Replace(relacionesEjemplo, de, a, 1)) }
	casos := map[string]struct {
		datos  []byte
		codigo string
	}{
		"posterior":   {cambiar(`"formato": 1`, `"formato": 7`), CodigoFormatoPosterior},
		"estado":      {cambiar(`"rechazada"`, `"propuesta"`), CodigoRelacionesIlegible},
		"documento":   {cambiar(`"8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222"`, `"doc"`), CodigoRelacionesIlegible},
		"sin-columna": {cambiar(`"columnas": ["cliente_id"]`, `"columnas": []`), CodigoRelacionesIlegible},
		"id":          {cambiar(`"logica:tabla:public.pedidos.cliente_id->tabla:public.clientes.id"`, `"sin prefijo"`), CodigoRelacionesIlegible},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := LeerRelaciones(c.datos)
			if cod, _ := codigoDe(t, err); cod != c.codigo {
				t.Fatalf("error = %s", cod)
			}
		})
	}
	var b strings.Builder
	b.WriteString(`{"formato":1,"documento":"8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222","logicas":[],"decisiones":[`)
	for i := range MaxEntradas + 1 {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `{"sugerencia":"sugerencia:s%d","estado":"oculta"}`, i)
	}
	b.WriteString("]}")
	cod, par := codigoDe(t, func() error { _, err := LeerRelaciones([]byte(b.String())); return err }())
	if cod != CodigoTopeSuperado || par["campo"] != "decisiones" {
		t.Fatalf("tope = %s %v", cod, par)
	}
}

// FuzzLeerVista: ninguna entrada hace entrar en pánico al lector, y lo que
// se lee se escribe y se vuelve a leer igual.
func FuzzLeerVista(f *testing.F) {
	f.Add([]byte(vistaEjemplo))
	f.Add([]byte(relacionesEjemplo))
	f.Add([]byte(`{"formato":1}`))
	f.Fuzz(func(t *testing.T, datos []byte) {
		if v, err := LeerVista(datos); err == nil {
			d, err := v.Serializar()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := LeerVista(d); err != nil {
				t.Fatalf("lo escrito no se relee: %v\n%s", err, d)
			}
		}
		if r, err := LeerRelaciones(datos); err == nil {
			d, err := r.Serializar()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := LeerRelaciones(d); err != nil {
				t.Fatalf("lo escrito no se relee: %v\n%s", err, d)
			}
		}
	})
}
