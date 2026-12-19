package diagrams

import (
	"strings"
	"testing"

	"diagramas/internal/validation"
)

func solicitud() SolicitudEscena {
	return SolicitudEscena{
		DocumentoID: "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222",
		Revision:    0,
		Lenguaje:    LenguajeDBML,
		Fuente:      "Table a {}",
		Opciones:    Opciones{Tema: "tema-claro", Detalle: DetalleCompleto},
		OperacionID: "op-1",
	}
}

// RF-099, CA-099: sin revisión o con lenguaje no admitido se rechaza con un
// código identificable; la revisión 0 es válida (002 empieza en 0).
func TestSolicitudValida(t *testing.T) {
	admitidos := []Lenguaje{LenguajeDBML, LenguajeMermaid}
	if err := solicitud().Validar(admitidos); err != nil {
		t.Fatal(err)
	}
	s := solicitud()
	s.Revision = SinRevision
	if err := s.Validar(admitidos); !validation.Es(err, CodigoRevisionDesconocida) {
		t.Fatalf("sin revisión: %v", err)
	}
	s = solicitud()
	s.Lenguaje = LenguajeBPMN
	if err := s.Validar(admitidos); !validation.Es(err, CodigoLenguajeNoAdmitido) {
		t.Fatalf("lenguaje: %v", err)
	}
	s.Lenguaje = "cobol"
	if err := s.Validar([]Lenguaje{"cobol"}); !validation.Es(err, CodigoLenguajeNoAdmitido) {
		t.Fatalf("lenguaje desconocido: %v", err)
	}
	s = solicitud()
	s.Fuente = strings.Repeat("x", MaxFuente+1)
	if err := s.Validar(admitidos); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("tope: %v", err)
	}
	// Opciones.tema: solo tokens, nunca colores literales.
	for _, tema := range []string{"#ffffff", "rgb(0,0,0)", "Tema Claro", "--x"} {
		s = solicitud()
		s.Opciones.Tema = tema
		if err := s.Validar(admitidos); !validation.Es(err, CodigoSolicitudNoValida) {
			t.Fatalf("tema %q: %v", tema, err)
		}
	}
	s = solicitud()
	s.Opciones.Detalle = "todo"
	if err := s.Validar(admitidos); !validation.Es(err, CodigoSolicitudNoValida) {
		t.Fatalf("detalle: %v", err)
	}
}

// RF-100, R-002: identificadores con prefijo de tipo.
func TestIdentificadores(t *testing.T) {
	if id := NuevoID("tabla", "ventas", "pedidos"); id != "tabla:ventas.pedidos" || id.Tipo() != "tabla" {
		t.Fatalf("%q", id)
	}
	for _, v := range []ID{"tabla:ventas.pedidos", "participante:A", "nodo:a-1", "flujo:proceso/2"} {
		if !v.Valido() {
			t.Fatalf("%q debe ser válido", v)
		}
	}
	for _, v := range []ID{"", "ventas", ":x", "tabla:", "Tabla:x", "ta bla:x", ID("tabla:" + strings.Repeat("x", MaxID))} {
		if v.Valido() {
			t.Fatalf("%q no debe ser válido", v)
		}
	}
}

func escena() Escena {
	return Escena{
		DocumentoID: "d1",
		Revision:    3,
		Estado:      Vigente,
		Motor:       MotorInfo{Nombre: "prueba", Version: "1.0.0"},
		Elementos: []Elemento{
			{ID: "tabla:a", Tipo: "tabla", Geometria: Rect{X: 0, Y: 0, Ancho: 100, Alto: 40}, Estilo: "superficie", Etiqueta: "a", Rango: &Rango{Desde: 0, Hasta: 10}},
			{ID: "columna:a.id", Tipo: "columna", Geometria: Rect{X: 0, Y: 20, Ancho: 100, Alto: 20}, Estilo: "texto", Padre: "tabla:a"},
			{ID: "tabla:b", Tipo: "tabla", Geometria: Rect{X: 200, Y: 0, Ancho: 100, Alto: 40}, Estilo: "superficie"},
		},
		Relaciones: []Relacion{
			{ID: "ref:a-b", Tipo: "referencia", Origen: "tabla:a", Destino: "tabla:b", Puntos: []Punto{{X: 100, Y: 20}, {X: 200, Y: 20}}, Estilo: "borde", Cardinalidad: "1-n"},
		},
		Limites: Rect{Ancho: 300, Alto: 40},
	}
}

// Elemento.id y Elemento.rango; Relacion.origen y Relacion.destino existen en la escena.
func TestEscenaValida(t *testing.T) {
	if err := escena().Validar(); err != nil {
		t.Fatal(err)
	}
	casos := map[string]func(e *Escena){
		"id repetido":         func(e *Escena) { e.Elementos[2].ID = "tabla:a" },
		"id sin prefijo":      func(e *Escena) { e.Elementos[0].ID = "a" },
		"origen inexistente":  func(e *Escena) { e.Relaciones[0].Origen = "tabla:z" },
		"destino inexistente": func(e *Escena) { e.Relaciones[0].Destino = "tabla:z" },
		"padre inexistente":   func(e *Escena) { e.Elementos[1].Padre = "tabla:z" },
		"rango invertido":     func(e *Escena) { e.Elementos[0].Rango = &Rango{Desde: 5, Hasta: 2} },
		"rango negativo":      func(e *Escena) { e.Elementos[0].Rango = &Rango{Desde: -1, Hasta: 2} },
		"estilo literal":      func(e *Escena) { e.Elementos[0].Estilo = "#ff0000" },
		"estado":              func(e *Escena) { e.Estado = "rota" },
		"relación repetida":   func(e *Escena) { e.Relaciones = append(e.Relaciones, e.Relaciones[0]) },
		"id compartido":       func(e *Escena) { e.Relaciones[0].ID = "tabla:a" },
	}
	for nombre, romper := range casos {
		e := escena()
		romper(&e)
		if err := e.Validar(); !validation.Es(err, CodigoMotorFallo) {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
	e := escena()
	e.Elementos = make([]Elemento, MaxElementos+1)
	if err := e.Validar(); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("tope: %v", err)
	}
}

// RF-101, R-006: diagnósticos con código, gravedad, clase y rango, sin texto libre.
func TestDiagnosticos(t *testing.T) {
	d := Diagnostico{Codigo: "DBML-SINTAXIS", Gravedad: Error, Clase: Sintaxis, Rango: &Rango{Desde: 3, Hasta: 7}, Parametros: map[string]string{"esperado": "}"}, DocumentoID: "d1"}
	if err := d.Validar(); err != nil {
		t.Fatal(err)
	}
	if !d.SuspendeGuardado() {
		t.Fatal("un error de sintaxis suspende el guardado automático (RF-003)")
	}
	aviso := Diagnostico{Codigo: "DBML-SIN-CLAVE", Gravedad: Advertencia, Clase: Semantica, DocumentoID: "d1"}
	if err := aviso.Validar(); err != nil || aviso.SuspendeGuardado() {
		t.Fatalf("aviso: %v", err)
	}
	for nombre, x := range map[string]Diagnostico{
		"código en minúsculas": {Codigo: "dbml-sintaxis", Gravedad: Error, Clase: Sintaxis},
		"código con texto":     {Codigo: "Falta una llave", Gravedad: Error, Clase: Sintaxis},
		"gravedad":             {Codigo: "DBML-X", Gravedad: "grave", Clase: Sintaxis},
		"clase":                {Codigo: "DBML-X", Gravedad: Error, Clase: "otra"},
		"rango":                {Codigo: "DBML-X", Gravedad: Error, Clase: Sintaxis, Rango: &Rango{Desde: 4, Hasta: 1}},
		"parámetro largo":      {Codigo: "DBML-X", Gravedad: Error, Clase: Sintaxis, Parametros: map[string]string{"x": strings.Repeat("y", MaxParametro+1)}},
		"clave de parámetro":   {Codigo: "DBML-X", Gravedad: Error, Clase: Sintaxis, Parametros: map[string]string{"con espacio": "y"}},
	} {
		if err := x.Validar(); !validation.Es(err, CodigoMotorFallo) {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
	if DesdeError(errMotor("x"), "d1").Codigo != CodigoMotorFallo {
		t.Fatal("un error de motor se convierte en REN-MOTOR-FALLO")
	}
}

type errMotor string

func (e errMotor) Error() string { return string(e) }
