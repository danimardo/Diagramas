package dbml

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/diagrams/canonico"
	"diagramas/internal/engines/js"
	"diagramas/internal/languages"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// variableSinNode salta a propósito las pruebas que necesitan Node, como en
// internal/engines/js. Sin ella, la ausencia de Node es un fallo.
const variableSinNode = "DIAGRAMAS_PRUEBAS_SIN_NODE"

var compartido struct {
	once sync.Once
	anf  *js.Anfitrion
	an   *Analizador
	err  error
}

func TestMain(m *testing.M) {
	codigo := m.Run()
	if compartido.anf != nil {
		_ = compartido.anf.Cerrar()
	}
	os.Exit(codigo)
}

// analizadorDePrueba comparte un anfitrión con el paquete DBML cargado entre
// todas las pruebas del paquete: cargar el IIFE cuesta medio segundo.
func analizadorDePrueba(t *testing.T) *Analizador {
	t.Helper()
	if os.Getenv(variableSinNode) == "1" {
		t.Skip("saltada a propósito: " + variableSinNode + "=1")
	}
	compartido.once.Do(func() {
		node, err := js.Localizar(js.Opciones{BuscarEnPATH: true})
		if err != nil {
			compartido.err = fmt.Errorf("node no disponible (%w): defina %s, añádalo al PATH o defina %s=1", err, js.VariableNode, variableSinNode)
			return
		}
		compartido.anf = js.Nuevo(js.Opciones{Node: node})
		compartido.an, compartido.err = NuevoAnalizador(compartido.anf)
	})
	if compartido.err != nil {
		t.Fatalf("analizador: %v (¿falta `wails3 task motores:js`?)", compartido.err)
	}
	return compartido.an
}

func corpus(t *testing.T, nombre string) string {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "corpus", "dbml", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return string(d)
}

func renderizar(t *testing.T, fuente string, detalle string) diagrams.ResultadoEscena {
	t.Helper()
	m := NuevoMotor(analizadorDePrueba(t))
	s := diagrams.SolicitudEscena{DocumentoID: "doc", Revision: 1, Lenguaje: diagrams.LenguajeDBML, Fuente: fuente, Opciones: diagrams.Opciones{Detalle: detalle}, OperacionID: "op"}
	if err := s.Validar(m.Capacidades().Lenguajes); err != nil {
		t.Fatal(err)
	}
	r, err := m.Renderizar(t.Context(), s)
	if err != nil {
		t.Fatalf("Renderizar: %v", err)
	}
	for _, d := range r.Diagnosticos {
		if err := d.Validar(); err != nil {
			t.Fatalf("diagnóstico fuera del contrato %+v: %v", d, err)
		}
	}
	if r.Escena != nil {
		if err := r.Escena.Validar(); err != nil {
			t.Fatalf("escena fuera del contrato: %v", err)
		}
	}
	return r
}

func elemento(e *diagrams.Escena, id diagrams.ID) (diagrams.Elemento, bool) {
	i := slices.IndexFunc(e.Elementos, func(x diagrams.Elemento) bool { return x.ID == id })
	if i < 0 {
		return diagrams.Elemento{}, false
	}
	return e.Elementos[i], true
}

func TestMotorCapacidades(t *testing.T) {
	c := (&Motor{}).Capacidades()
	if c.Motor.Nombre != "@dbml/core" || c.Motor.Version != VersionDBML || !slices.Equal(c.Lenguajes, []diagrams.Lenguaje{diagrams.LenguajeDBML}) {
		t.Fatalf("capacidades = %+v", c)
	}
	// La versión declarada es la que fija motores/js/package.json.
	pkg, err := os.ReadFile(filepath.Join("..", "..", "..", "motores", "js", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(pkg), `"@dbml/core": "`+VersionDBML+`"`) {
		t.Fatalf("motores/js/package.json no fija @dbml/core %s", VersionDBML)
	}
}

// Éxito: el corpus válido produce una escena con identificadores estables,
// rangos y relaciones físicas entre columnas (CA-BASE-006).
func TestMotorCorpusValido(t *testing.T) {
	entradas, err := filepath.Glob(filepath.Join("..", "..", "..", "tests", "corpus", "dbml", "*.dbml"))
	if err != nil || len(entradas) < 5 {
		t.Fatalf("corpus: %v %v", entradas, err)
	}
	for _, ruta := range entradas {
		nombre := filepath.Base(ruta)
		t.Run(nombre, func(t *testing.T) {
			r := renderizar(t, corpus(t, nombre), "")
			if r.Estado != diagrams.Terminada || r.Escena == nil {
				t.Fatalf("resultado = %+v", r)
			}
			for _, d := range r.Diagnosticos {
				if d.Gravedad == diagrams.Error {
					t.Fatalf("error inesperado: %+v", d)
				}
			}
			for _, el := range r.Escena.Elementos {
				if el.Tipo != "grupo" && el.Rango == nil {
					t.Errorf("elemento sin rango: %s", el.ID)
				}
			}
		})
	}
}

func TestMotorTienda(t *testing.T) {
	fuente := corpus(t, "tienda.dbml")
	r := renderizar(t, fuente, "")
	e := r.Escena
	tabla, ok := elemento(e, "tabla:ventas.pedidos")
	if !ok || tabla.Tipo != "tabla" || tabla.Etiqueta != "ventas.pedidos" {
		t.Fatalf("tabla = %+v", tabla)
	}
	if got := subcadenaUTF16(fuente, tabla.Rango.Desde, tabla.Rango.Hasta); !strings.HasPrefix(got, "Table ventas.pedidos {") || !strings.HasSuffix(got, "}") {
		t.Fatalf("rango de la tabla = %q", got)
	}
	col, ok := elemento(e, "columna:ventas.pedidos.cliente_id")
	if !ok || col.Padre != "tabla:ventas.pedidos" || col.Estilo != "columna-fk" {
		t.Fatalf("columna = %+v", col)
	}
	if pk, _ := elemento(e, "columna:ventas.lineas.pedido_id"); pk.Estilo != "columna-pk" {
		t.Fatalf("pk compuesta = %+v", pk)
	}
	i := slices.IndexFunc(e.Relaciones, func(x diagrams.Relacion) bool { return x.Origen == "columna:ventas.pedidos.cliente_id" })
	if i < 0 {
		t.Fatalf("falta la relación pedidos → clientes: %+v", e.Relaciones)
	}
	rel := e.Relaciones[i]
	if rel.Destino != "columna:ventas.clientes.id" || rel.Tipo != string(Fisica) || rel.Estilo != "relacion-fisica" || rel.Cardinalidad != "N:1" || rel.Rango == nil || len(rel.Puntos) < 2 {
		t.Fatalf("relación = %+v", rel)
	}
	if r.Escena.Motor.Nombre != "@dbml/core" {
		t.Fatalf("motor = %+v", r.Escena.Motor)
	}
}

// Determinismo (RF-103): dos análisis de la misma fuente dan la misma escena.
func TestMotorDeterminista(t *testing.T) {
	fuente := corpus(t, "relaciones.dbml")
	a := renderizar(t, fuente, "")
	b := renderizar(t, fuente+" ", "")
	ca, err := canonico.Serializar(*a.Escena)
	if err != nil {
		t.Fatal(err)
	}
	cb, err := canonico.Serializar(*b.Escena)
	if err != nil {
		t.Fatal(err)
	}
	if string(ca) != string(cb) {
		t.Fatal("la escena cambia entre dos análisis equivalentes")
	}
}

// Relaciones compuestas y muchos a muchos se dibujan entre tablas.
func TestMotorRelacionesCompuestas(t *testing.T) {
	e := renderizar(t, corpus(t, "relaciones.dbml"), "").Escena
	casos := map[string][2]diagrams.ID{
		"N:M": {"columna:public.libros.id", "columna:public.etiquetas.id"},
		"1:1": {"columna:public.perfiles.autor_id", "columna:public.autores.id"},
	}
	for card, ext := range casos {
		if !slices.ContainsFunc(e.Relaciones, func(r diagrams.Relacion) bool {
			// En 1:1 no hay extremo «muchos»: se conserva el orden de la fuente.
			return r.Cardinalidad == card && (r.Origen == ext[0] && r.Destino == ext[1] || card == "1:1" && r.Origen == ext[1] && r.Destino == ext[0])
		}) {
			t.Errorf("falta la relación %s %v", card, ext)
		}
	}
	if !slices.ContainsFunc(e.Relaciones, func(r diagrams.Relacion) bool {
		return r.Origen == "tabla:public.reimpresiones" && r.Destino == "tabla:public.ediciones" && r.Cardinalidad == "N:1"
	}) {
		t.Errorf("falta la relación compuesta entre tablas: %+v", e.Relaciones)
	}
}

// T017: nombres con punto, comillas, por ciento y espacio.
func TestMotorNombresEspeciales(t *testing.T) {
	e := renderizar(t, corpus(t, "nombres-especiales.dbml"), "").Escena
	for _, id := range []diagrams.ID{
		"tabla:esquema%20raro.tabla%2Econ%20punto",
		"columna:esquema%20raro.tabla%2Econ%20punto.id%25",
		"columna:esquema%20raro.tabla%2Econ%20punto.con%20%22comillas%22",
		"tabla:public.año",
	} {
		if _, ok := elemento(e, id); !ok {
			t.Errorf("falta %s", id)
		}
	}
}

// T018: PAR-033 (grupos), PAR-034 (enumeraciones y su uso) y PAR-035 (notas).
func TestMotorParidadGruposEnumeracionesNotas(t *testing.T) {
	fuente := corpus(t, "paridad.dbml")
	e := renderizar(t, fuente, "").Escena
	g, ok := elemento(e, "grupo:public.contabilidad")
	if !ok || g.Tipo != "grupo" || g.Etiqueta != "contabilidad" {
		t.Fatalf("grupo = %+v", g)
	}
	for _, id := range []diagrams.ID{"tabla:public.cuentas", "tabla:public.movimientos"} {
		tb, _ := elemento(e, id)
		if tb.Padre != g.ID {
			t.Errorf("%s fuera del grupo: %+v", id, tb)
		}
		if !dentro(tb.Geometria, g.Geometria) {
			t.Errorf("%s no cabe en el grupo: %+v en %+v", id, tb.Geometria, g.Geometria)
		}
	}
	if a, _ := elemento(e, "tabla:public.auditoria"); a.Padre != "" {
		t.Errorf("auditoria no está en ningún grupo: %+v", a)
	}
	en, ok := elemento(e, "enum:public.estado_cuenta")
	if !ok || en.Tipo != "enumeracion" || en.Rango == nil {
		t.Fatalf("enumeración = %+v", en)
	}
	v, ok := elemento(e, "valor:public.estado_cuenta.bloqueada")
	if !ok || v.Padre != en.ID || v.Etiqueta != "bloqueada" {
		t.Fatalf("valor = %+v", v)
	}
	if !slices.ContainsFunc(e.Relaciones, func(r diagrams.Relacion) bool {
		return r.Tipo == "uso-enumeracion" && r.Origen == "columna:public.cuentas.estado" && r.Destino == en.ID
	}) {
		t.Fatal("falta el uso de la enumeración en la columna")
	}
	n, ok := elemento(e, "nota:revision")
	if !ok || n.Tipo != "nota" || !strings.Contains(n.Etiqueta, "importes negativos") || n.Rango == nil {
		t.Fatalf("nota = %+v", n)
	}
	if got := subcadenaUTF16(fuente, n.Rango.Desde, n.Rango.Hasta); !strings.HasPrefix(got, "Note revision") {
		t.Fatalf("rango de la nota = %q", got)
	}
}

func dentro(a, b diagrams.Rect) bool {
	return a.X >= b.X && a.Y >= b.Y && a.X+a.Ancho <= b.X+b.Ancho && a.Y+a.Alto <= b.Y+b.Alto
}

// Detalle resumen: tablas sin columnas y relaciones entre tablas.
func TestMotorDetalleResumen(t *testing.T) {
	e := renderizar(t, corpus(t, "tienda.dbml"), diagrams.DetalleResumen).Escena
	for _, el := range e.Elementos {
		if el.Tipo == "columna" {
			t.Fatalf("columna en resumen: %s", el.ID)
		}
	}
	if !slices.ContainsFunc(e.Relaciones, func(r diagrams.Relacion) bool {
		return r.Origen == "tabla:ventas.pedidos" && r.Destino == "tabla:ventas.clientes"
	}) {
		t.Fatalf("relaciones = %+v", e.Relaciones)
	}
}

// Fallo: el corpus inválido no produce escena y da diagnósticos con código
// estable y rango; la fuente no se toca (recuperación en el editor).
func TestMotorCorpusInvalido(t *testing.T) {
	casos := map[string]string{
		"llave-sin-cerrar.dbml":       CodigoLlaveSinCerrar,
		"referencia-inexistente.dbml": CodigoReferenciaDesconocida,
		"columna-duplicada.dbml":      CodigoValidacion,
		"simbolo-desconocido.dbml":    CodigoSintaxis,
	}
	for nombre, cod := range casos {
		t.Run(nombre, func(t *testing.T) {
			fuente := corpus(t, filepath.Join("invalidos", nombre))
			r := renderizar(t, fuente, "")
			if r.Escena != nil {
				t.Fatal("una fuente inválida no produce escena")
			}
			if !slices.ContainsFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == cod && d.Rango != nil }) {
				t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
			}
		})
	}
}

// El rango del diagnóstico de referencia apunta a la tabla que falta.
func TestMotorRangoDeDiagnostico(t *testing.T) {
	fuente := "// ñ😀\n" + corpus(t, filepath.Join("invalidos", "referencia-inexistente.dbml"))
	r := renderizar(t, fuente, "")
	i := slices.IndexFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoReferenciaDesconocida })
	if i < 0 {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	d := r.Diagnosticos[i]
	if got := subcadenaUTF16(fuente, d.Rango.Desde, d.Rango.Hasta); got != "clientes" {
		t.Fatalf("rango = %+v (%q)", d.Rango, got)
	}
}

// Recuperación: tras una fuente inválida, la siguiente válida vuelve a dar
// escena con el mismo analizador.
func TestMotorRecuperacion(t *testing.T) {
	if renderizar(t, corpus(t, filepath.Join("invalidos", "llave-sin-cerrar.dbml")), "").Escena != nil {
		t.Fatal("se esperaba un fallo")
	}
	if renderizar(t, corpus(t, "tienda.dbml"), "").Escena == nil {
		t.Fatal("no se recupera tras el fallo")
	}
}

// Reglas de calidad sobre el modelo: tabla sin clave primaria y relación con
// tipos incompatibles.
func TestMotorReglasDeCalidad(t *testing.T) {
	fuente := "Table a {\n  id integer [pk]\n}\nTable b {\n  a_id varchar\n}\nRef: b.a_id > a.id\n"
	r := renderizar(t, fuente, "")
	sinPK := slices.IndexFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoTablaSinPK })
	tipos := slices.IndexFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoRelacionTipos })
	if sinPK < 0 || tipos < 0 || r.Escena == nil {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	if r.Diagnosticos[sinPK].Gravedad != diagrams.Recomendacion || r.Diagnosticos[sinPK].Parametros["tabla"] != "b" {
		t.Fatalf("sin pk = %+v", r.Diagnosticos[sinPK])
	}
	// int e integer son el mismo tipo: sin aviso.
	r = renderizar(t, "Table a {\n  id integer [pk]\n}\nTable b {\n  id int [pk]\n  a_id int\n}\nRef: b.a_id > a.id\n", "")
	if slices.ContainsFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoRelacionTipos }) {
		t.Fatalf("aviso de tipos con int e integer: %+v", r.Diagnosticos)
	}
}

// D-003-1 (RF-104a): por encima de 200 tablas se avisa del modo de
// rendimiento; la escena se coloca en cuadrícula igualmente.
func TestMotorModoRendimiento(t *testing.T) {
	var b strings.Builder
	for i := range TopeDistribucion + 1 {
		fmt.Fprintf(&b, "Table t%d {\n  id int [pk]\n}\n", i)
	}
	r := renderizar(t, b.String(), "")
	i := slices.IndexFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoModoRendimiento })
	if i < 0 || r.Escena == nil || r.Diagnosticos[i].Gravedad != diagrams.Informacion {
		t.Fatalf("diagnósticos = %+v", r.Diagnosticos)
	}
	r = renderizar(t, corpus(t, "tienda.dbml"), "")
	if slices.ContainsFunc(r.Diagnosticos, func(d diagrams.Diagnostico) bool { return d.Codigo == CodigoModoRendimiento }) {
		t.Fatal("aviso de rendimiento con 4 tablas")
	}
}

// Topes previos: la fuente con demasiadas tablas no llega al analizador.
func TestMotorTopePrevio(t *testing.T) {
	var b strings.Builder
	for i := range MaxTablas + 1 {
		fmt.Fprintf(&b, "Table t%d {\n}\n", i)
	}
	m := NuevoMotor(analizadorDePrueba(t))
	_, err := m.Renderizar(t.Context(), diagrams.SolicitudEscena{DocumentoID: "d", Revision: 0, Lenguaje: diagrams.LenguajeDBML, Fuente: b.String()})
	if !validation.Es(err, diagrams.CodigoTopeSuperado) {
		t.Fatalf("error = %v", err)
	}
}

// Cancelación: un contexto cancelado devuelve REN-CANCELADA.
func TestMotorCancelado(t *testing.T) {
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	m := NuevoMotor(analizadorDePrueba(t))
	_, err := m.Renderizar(ctx, diagrams.SolicitudEscena{DocumentoID: "d", Revision: 0, Lenguaje: diagrams.LenguajeDBML, Fuente: "Table cancelada_unica {\n id int\n}"})
	if !validation.Es(err, diagrams.CodigoCancelada) {
		t.Fatalf("error = %v", err)
	}
}

// Sin paquete generado o sin anfitrión no hay analizador.
func TestNuevoAnalizadorSinAnfitrion(t *testing.T) {
	if _, err := NuevoAnalizador(nil); err == nil {
		t.Fatal("se esperaba un error")
	}
}

// Contrato de Lenguaje de 004 sobre el corpus válido e inválido.
func TestLenguajeContrato(t *testing.T) {
	l := NuevoLenguaje(analizadorDePrueba(t))
	entradas := []string{"tienda.dbml", "paridad.dbml", "relaciones.dbml", "nombres-especiales.dbml", filepath.Join("invalidos", "llave-sin-cerrar.dbml")}
	for _, n := range entradas {
		f := languages.Fuente{DocumentoID: "doc", Revision: 3, Texto: corpus(t, n)}
		r := renderizar(t, f.Texto, "")
		if err := languages.Verificar(l, f, r.Diagnosticos); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
}

func TestLenguajeSimbolos(t *testing.T) {
	l := NuevoLenguaje(analizadorDePrueba(t))
	fuente := corpus(t, "tienda.dbml")
	s := l.Simbolos(languages.Fuente{DocumentoID: "doc", Revision: 1, Texto: fuente})
	def := func(tipo, nombre string) bool {
		return slices.ContainsFunc(s, func(x languages.Simbolo) bool { return x.Definicion && x.Tipo == tipo && x.Nombre == nombre })
	}
	if !def("tabla", "pedidos") || !def("columna", "cliente_id") || !def("enumeracion", "estado_pedido") {
		t.Fatalf("faltan definiciones: %+v", s)
	}
	refs := 0
	for _, x := range s {
		if !x.Definicion && x.Tipo == "tabla" && x.Nombre == "clientes" {
			refs++
			if !strings.Contains(subcadenaUTF16(fuente, x.Rango.Desde, x.Rango.Hasta), "clientes") {
				t.Errorf("rango de la referencia = %q", subcadenaUTF16(fuente, x.Rango.Desde, x.Rango.Hasta))
			}
		}
	}
	if refs == 0 {
		t.Fatal("falta la referencia a clientes")
	}
	// Fuente inválida: sin símbolos, sin pánico.
	if got := l.Simbolos(languages.Fuente{DocumentoID: "doc", Texto: "Table {"}); len(got) != 0 {
		t.Fatalf("símbolos de una fuente inválida: %+v", got)
	}
}

func TestLenguajeReglas(t *testing.T) {
	r := NuevoLenguaje(nil).Reglas()
	cods := make([]string, len(r))
	for i, x := range r {
		cods[i] = x.Codigo
		if x.Lenguaje != string(diagrams.LenguajeDBML) {
			t.Errorf("lenguaje = %q", x.Lenguaje)
		}
	}
	if !slices.Equal(cods, []string{CodigoTablaSinPK, CodigoRelacionTipos}) {
		t.Fatalf("reglas = %v", cods)
	}
}

// Corrección determinista: la llave sin cerrar se cierra y la fuente compila.
func TestLenguajeCorreccionLlave(t *testing.T) {
	an := analizadorDePrueba(t)
	l := NuevoLenguaje(an)
	fuente := corpus(t, filepath.Join("invalidos", "llave-sin-cerrar.dbml"))
	r := renderizar(t, fuente, "")
	f := languages.Fuente{DocumentoID: "doc", Revision: 7, Texto: fuente}
	cs := l.Correcciones(f, r.Diagnosticos)
	if len(cs) != 1 || cs[0].RevisionBase != 7 || cs[0].DiagnosticoCodigo != CodigoLlaveSinCerrar {
		t.Fatalf("correcciones = %+v", cs)
	}
	nuevo := aplicar(t, fuente, cs[0].Cambios)
	if res := renderizar(t, nuevo, ""); res.Escena == nil {
		t.Fatalf("la corrección no compila: %q %+v", nuevo, res.Diagnosticos)
	}
	// Sin diagnósticos corregibles no hay correcciones.
	if cs := l.Correcciones(f, []diagrams.Diagnostico{{Codigo: CodigoTablaSinPK}}); len(cs) != 0 {
		t.Fatalf("corrección no determinista: %+v", cs)
	}
}

func aplicar(t *testing.T, fuente string, cambios []languages.Cambio) string {
	t.Helper()
	orden := slices.Clone(cambios)
	slices.SortFunc(orden, func(a, b languages.Cambio) int { return b.Desde - a.Desde })
	for _, c := range orden {
		var err error
		fuente, err = text.Reemplazar(fuente, c.Desde, c.Hasta, c.Texto)
		if err != nil {
			t.Fatal(err)
		}
	}
	return fuente
}

func subcadenaUTF16(s string, desde, hasta int) string {
	a, err1 := text.BytesDesdeUTF16(s, desde)
	b, err2 := text.BytesDesdeUTF16(s, hasta)
	if err1 != nil || err2 != nil {
		return ""
	}
	return s[a:b]
}
