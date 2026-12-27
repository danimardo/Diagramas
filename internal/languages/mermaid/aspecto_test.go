package mermaid

import (
	"context"
	"testing"

	"diagramas/internal/diagrams"
)

func escenaDe(t *testing.T, m *Motor, fuente string) diagrams.Escena {
	t.Helper()
	r, err := m.Renderizar(context.Background(), solicitud(fuente))
	if err != nil || r.Escena == nil {
		t.Fatalf("sin escena: %v %+v", err, r.Diagnosticos)
	}
	if err := r.Escena.Validar(); err != nil {
		t.Fatal(err)
	}
	return *r.Escena
}

func porID(e diagrams.Escena, id diagrams.ID) diagrams.Elemento {
	for _, el := range e.Elementos {
		if el.ID == id {
			return el
		}
	}
	return diagrams.Elemento{}
}

// 009 RF-115a · La forma decide el color; inicio y fin solo por la estructura.
func TestAspectoFlujo(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	e := escenaDe(t, m, `flowchart TD
  A([Fin]) --> B{¿Hay?}
  subgraph V [Validación]
    B -->|Sí| C[Reservar]
  end
  C --> E[(Pedidos)]
  E --> F([Inicio])
  F --- G([Suelto])
  C -.-> H([Otro])
  style C fill:#800000
  classDef rosa fill:#f9f,stroke:#333,color:#000
  E:::rosa
  linkStyle 0 stroke:#f00
`)
	for _, c := range []struct {
		id                  diagrams.ID
		forma, color, icono string
	}{
		{"n:A", diagrams.FormaEstadio, "cat-1", "play"},
		{"n:B", diagrams.FormaRombo, "cat-2", ""},
		{"n:C", diagrams.FormaRectangulo, "cat-0", ""},
		{"n:E", diagrams.FormaCilindro, "cat-6", ""},
		// F está unido sin punta a G: no hay certeza de que sea un fin.
		{"n:F", diagrams.FormaEstadio, "cat-5", ""},
		{"n:H", diagrams.FormaEstadio, "cat-3", "square"},
		{"s:V", diagrams.FormaZona, "cat-0", ""},
	} {
		el := porID(e, c.id)
		if el.Forma != c.forma || el.Color != c.color || el.Icono != c.icono {
			t.Errorf("%s: %q %q %q", c.id, el.Forma, el.Color, el.Icono)
		}
	}
	if d := porID(e, "n:C").Declarado; d == nil || d.Relleno != "#800000" || d.Texto != "#FFFFFF" {
		t.Errorf("style de C: %+v", d)
	}
	if d := porID(e, "n:E").Declarado; d == nil || d.Relleno != "#FF99FF" || d.Borde != "#333333" || d.Texto != "#000000" {
		t.Errorf("classDef de E: %+v", d)
	}
	var etiqueta, punteada, roja bool
	for _, r := range e.Relaciones {
		etiqueta = etiqueta || r.Etiqueta == "Sí" && r.PuntaDestino == "flecha" && r.PuntaOrigen == ""
		punteada = punteada || r.Trazo == "punteado"
		roja = roja || r.Color == "#FF0000"
	}
	if !etiqueta || !punteada || !roja {
		t.Errorf("relaciones: etiqueta %v punteada %v color %v: %+v", etiqueta, punteada, roja, e.Relaciones)
	}
}

// 009 RF-115b · Clases: tarjeta, visibilidad, métodos y puntas.
func TestAspectoClases(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	e := escenaDe(t, m, `classDiagram
  class Documento {
    <<interface>>
    +abrir() bool
  }
  class Diagrama {
    -uuid id
    #date creado
    dibujar()$
    exportar() Archivo*
  }
  Documento <|.. Diagrama
  A "1" *-- "*" B : parte
`)
	d := porID(e, "n:Documento")
	if d.Forma != diagrams.FormaTarjeta || d.Etiqueta != "Documento" || d.Estereotipo != "«interface»" || d.Color != "cat-5" {
		t.Errorf("Documento: %+v", d)
	}
	if x := porID(e, "n:Diagrama"); x.Color != "cat-0" || x.Estereotipo != "" {
		t.Errorf("Diagrama: %+v", x)
	}
	campo := func(id diagrams.ID, nombre, tipo, familia, vis string) *diagrams.Campo {
		t.Helper()
		el := porID(e, id)
		c := el.Campo
		if c == nil || el.Forma != diagrams.FormaFila || el.Etiqueta != nombre || c.Tipo != tipo || c.Familia != familia || c.Visibilidad != vis {
			t.Errorf("%s: %q %+v", id, el.Etiqueta, c)
			return &diagrams.Campo{}
		}
		p := porID(e, el.Padre).Geometria
		if g := el.Geometria; g.Alto <= 0 || g.Y < p.Y+32 || g.Y+g.Alto > p.Y+p.Alto+0.5 || g.Ancho != p.Ancho {
			t.Errorf("%s fuera de su tarjeta: %+v en %+v", id, g, p)
		}
		return c
	}
	campo("m:Documento#1", "abrir()", "bool", "metodo", "+")
	campo("m:Diagrama#1", "id", "uuid", "identificador", "-")
	campo("m:Diagrama#2", "creado", "date", "fecha", "#")
	if c := campo("m:Diagrama#3", "dibujar()", "", "metodo", ""); !c.Estatico {
		t.Error("estático")
	}
	if c := campo("m:Diagrama#4", "exportar()", "Archivo", "metodo", ""); !c.Abstracto {
		t.Error("abstracto")
	}
	var hereda, compone bool
	for _, r := range e.Relaciones {
		hereda = hereda || r.PuntaOrigen == "triangulo" && r.Trazo == "discontinuo"
		compone = compone || r.PuntaOrigen == "rombo" && r.Etiqueta == "parte" && r.Cardinalidad == "1 : *"
	}
	if !hereda || !compone {
		t.Errorf("relaciones %+v", e.Relaciones)
	}
}

// 009 RF-115b · Entidad-relación: claves, comentario, cardinalidad y
// atributos con el mismo nombre en dos entidades.
func TestAspectoEntidadRelacion(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	e := escenaDe(t, m, `erDiagram
  CLIENTE ||--o{ PEDIDO : hace
  CLIENTE {
    uuid id PK
    string correo UK "el correo"
  }
  PEDIDO {
    int id PK, FK
    json extras
  }
`)
	if x := porID(e, "n:PEDIDO"); x.Forma != diagrams.FormaTarjeta || x.Etiqueta != "PEDIDO" || x.Color != "cat-0" {
		t.Errorf("PEDIDO: %+v", x)
	}
	filas := map[diagrams.ID][]diagrams.Elemento{}
	for _, el := range e.Elementos {
		if el.Campo != nil {
			filas[el.Padre] = append(filas[el.Padre], el)
		}
	}
	p, c := filas["n:PEDIDO"], filas["n:CLIENTE"]
	if len(p) != 2 || len(c) != 2 {
		t.Fatalf("filas %d %d", len(c), len(p))
	}
	if x := p[0].Campo; p[0].Etiqueta != "id" || x.Tipo != "int" || !x.PK || !x.FK || x.Familia != "numero" {
		t.Errorf("id: %q %+v", p[0].Etiqueta, x)
	}
	if x := c[1].Campo; !x.Unico || x.Extra != "el correo" || x.Familia != "texto" {
		t.Errorf("correo: %+v", x)
	}
	if len(e.Relaciones) != 1 || e.Relaciones[0].Cardinalidad != "1 : 0..N" || e.Relaciones[0].Etiqueta != "hace" {
		t.Errorf("relación %+v", e.Relaciones)
	}
}

// 009 RF-115c · Estados: color estable, compuestos como zona y símbolos.
func TestAspectoEstados(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	base := `stateDiagram-v2
  [*] --> Borrador
  Borrador --> EnCurso
  state EnCurso {
    Revision --> Aprobado
  }
  state f <<fork>>
  state c <<choice>>
  EnCurso --> [*]
`
	e := escenaDe(t, m, base)
	mas := escenaDe(t, m, base+"  Aprobado --> Archivado\n")
	colores := map[string]bool{}
	for _, id := range []diagrams.ID{"n:Borrador", "n:Revision", "n:Aprobado"} {
		el := porID(e, id)
		if el.Color == "" || colores[el.Color] || porID(mas, id).Color != el.Color {
			t.Errorf("color de %s: %q y %q", id, el.Color, porID(mas, id).Color)
		}
		colores[el.Color] = true
	}
	for _, el := range e.Elementos {
		var forma string
		switch el.ID {
		case "s:EnCurso":
			forma = diagrams.FormaZona
		case "n:[*]start":
			forma = diagrams.FormaInicio
		case "n:[*]end":
			forma = diagrams.FormaFin
		case "n:f":
			forma = diagrams.FormaBarra
		case "n:c":
			forma = diagrams.FormaRombo
		default:
			continue
		}
		if el.Forma != forma {
			t.Errorf("%s: %q", el.ID, el.Forma)
		}
	}
	if porID(e, "n:Revision").Padre != "s:EnCurso" {
		t.Errorf("padre %q", porID(e, "n:Revision").Padre)
	}
}

// 009 RF-115d · Las demás familias no cambian.
func TestAspectoOtrasFamiliasSinCambios(t *testing.T) {
	m := NuevoMotor(analizadorDePrueba(t))
	for _, el := range escenaDe(t, m, "mindmap\n  raiz\n    hoja\n").Elementos {
		if el.Forma != "" || el.Color != "" {
			t.Fatalf("%+v", el)
		}
	}
}
