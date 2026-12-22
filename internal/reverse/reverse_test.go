package reverse

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/schema/diff"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

func fuente(t *testing.T, nombre string) Fuente {
	t.Helper()
	d, err := os.ReadFile(filepath.Join("..", "..", "tests", "corpus", "ingenieria", "catalogos", nombre))
	if err != nil {
		t.Fatal(err)
	}
	f, err := LeerFuente(d)
	if err != nil {
		t.Fatalf("%s: %v", nombre, err)
	}
	return f
}

func codigo(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return ""
}

func esquema(nodos []NodoEsquema, nombre string) *NodoEsquema {
	for i := range nodos {
		if nodos[i].Esquema == nombre {
			return &nodos[i]
		}
	}
	return nil
}

func categoria(n *NodoEsquema, c Categoria) *NodoCategoria {
	for i := range n.Categorias {
		if n.Categorias[i].Categoria == c {
			return &n.Categorias[i]
		}
	}
	return nil
}

func TestArbolCategoriasVisiblesUOcultasPorSoportePermisos(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	a := Arbol(f)
	v := esquema(a, "ventas")
	if v == nil || v.Estado != Legible {
		t.Fatalf("ventas: %+v", v)
	}
	for _, c := range Categorias() {
		n := categoria(v, c)
		if n == nil || n.Estado != Legible {
			t.Fatalf("categoría %s en ventas: %+v", c, n)
		}
	}
	if n := categoria(v, CategoriaTrigger); len(n.Objetos) != 1 || n.Objetos[0].ID != "trigger:ventas.tr_pedidos_auditoria" {
		t.Fatalf("triggers: %+v", n.Objetos)
	}
	aud := esquema(a, "auditoria")
	if aud == nil || aud.Estado != SinPermiso {
		t.Fatalf("auditoria debe figurar sin permiso: %+v", aud)
	}

	// Un conector sin soporte de rutinas oculta la categoría y lo explica.
	f.Admitidas = []Categoria{CategoriaTabla, CategoriaVista}
	v = esquema(Arbol(f), "ventas")
	if n := categoria(v, CategoriaFuncion); n == nil || n.Estado != NoAdmitida || len(n.Objetos) != 0 {
		t.Fatalf("funciones sin soporte: %+v", n)
	}
	// Una categoría sin permiso de lectura.
	f.Admitidas = nil
	f.NoLeidas = append(f.NoLeidas, "categoria:secuencia")
	if n := categoria(esquema(Arbol(f), "ventas"), CategoriaSecuencia); n.Estado != SinPermiso {
		t.Fatalf("secuencias sin permiso: %+v", n)
	}
}

func TestProponerSeleccionJerarquicaConDependencias(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	base := Perfil{Esquemas: []string{"ventas"}, Nombres: []string{"fac_*"}, Tipos: []Categoria{CategoriaTabla}}
	casos := []struct {
		nombre string
		dep    Dependencias
		quiero []string
	}{
		{"sin dependencias", Dependencias{}, []string{"tabla:ventas.fac_cabecera", "tabla:ventas.fac_detalle"}},
		{"ascendentes 1", Dependencias{Sentido: relations.Ascendente, Profundidad: 1},
			[]string{"tabla:ventas.fac_cabecera", "tabla:ventas.fac_detalle", "tabla:ventas.pedidos"}},
		{"ascendentes 2", Dependencias{Sentido: relations.Ascendente, Profundidad: 2},
			[]string{"tabla:ventas.clientes", "tabla:ventas.fac_cabecera", "tabla:ventas.fac_detalle", "tabla:ventas.pedidos"}},
		{"ascendentes completa", Dependencias{Sentido: relations.Ascendente, Profundidad: ProfundidadCompleta},
			[]string{"tabla:maestros.paises", "tabla:ventas.clientes", "tabla:ventas.fac_cabecera", "tabla:ventas.fac_detalle", "tabla:ventas.pedidos"}},
	}
	for _, c := range casos {
		p := base
		p.Dependencias = c.dep
		r, err := Proponer(f, p)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		if !slices.Equal(r.Objetos, c.quiero) {
			t.Fatalf("%s: objetos %v, quiero %v", c.nombre, r.Objetos, c.quiero)
		}
		if c.dep.Profundidad == 0 && len(r.Dependencias) != 0 {
			t.Fatalf("%s: dependencias añadidas sin pedirlas: %v", c.nombre, r.Dependencias)
		}
		if r.Recuento[CategoriaTabla] != len(c.quiero) {
			t.Fatalf("%s: recuento %v", c.nombre, r.Recuento)
		}
	}

	// Descendentes de pedidos: tablas que la referencian y objetos que dependen de ella.
	r, err := Proponer(f, Perfil{Esquemas: []string{"ventas"}, Nombres: []string{"pedidos"},
		Dependencias: Dependencias{Sentido: relations.Descendente, Profundidad: 1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"tabla:ventas.lineas", "tabla:ventas.fac_cabecera", "vista:ventas.resumen_ventas",
		"trigger:ventas.tr_pedidos_auditoria", "funcion:ventas.total_cliente", "procedimiento:ventas.cerrar_pedidos"} {
		if !slices.Contains(r.Objetos, id) || !slices.Contains(r.Dependencias, id) {
			t.Fatalf("falta la dependencia descendente %s: %v", id, r.Objetos)
		}
	}
	if slices.Contains(r.Objetos, "tabla:ventas.clientes") || slices.Contains(r.Objetos, "tabla:ventas.fac_detalle") {
		t.Fatalf("descendentes de profundidad 1 incluyen de más: %v", r.Objetos)
	}
	if r.Recuento[CategoriaVista] != 1 || r.Recuento[CategoriaTrigger] != 1 {
		t.Fatalf("recuento %v", r.Recuento)
	}
}

func TestExclusionesAntesDeCrearNada(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	p := Perfil{Nombres: []string{"pedidos"}, Exclusiones: []string{"ventas.clientes"},
		Dependencias: Dependencias{Sentido: relations.Ascendente, Profundidad: ProfundidadCompleta}}
	r, err := Proponer(f, p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Objetos, []string{"tabla:ventas.pedidos"}) {
		t.Fatalf("la exclusión no corta el recorrido: %v", r.Objetos)
	}
	if !slices.Contains(r.Excluidos, "tabla:ventas.clientes") {
		t.Fatalf("excluidos: %v", r.Excluidos)
	}
	imp := Importar(f, r, OpcionesImportacion{ID: "i1", ConexionID: "c1", Instante: time.Unix(0, 0)})
	for _, o := range imp.Objetos {
		if o.ID == "tabla:ventas.clientes" {
			t.Fatal("se importó una tabla excluida")
		}
	}
	// La clave foránea hacia la tabla excluida no se emite como relación.
	if strings.Contains(EmitirDBML(imp, nil), `"clientes"`) {
		t.Fatal("el DBML menciona la tabla excluida")
	}
	// Exclusión por patrón y por identificador.
	r, _ = Proponer(f, Perfil{Esquemas: []string{"ventas"}, Tipos: []Categoria{CategoriaTabla}, Exclusiones: []string{"fac_*", "tabla:ventas.lineas"}})
	for _, id := range r.Objetos {
		if strings.Contains(id, "fac_") || id == "tabla:ventas.lineas" {
			t.Fatalf("exclusión ignorada: %v", r.Objetos)
		}
	}
}

func TestEsquemaSinPermisoNoSeSelecciona(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	_, err := Proponer(f, Perfil{Esquemas: []string{"auditoria"}})
	if codigo(err) != CodigoSeleccionVacia {
		t.Fatalf("selección vacía: %v", err)
	}
	r, err := Proponer(f, Perfil{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.NoLeidas, "esquema:auditoria") {
		t.Fatalf("partes no leídas: %v", r.NoLeidas)
	}
}

func TestPerfilNoValido(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	for _, p := range []Perfil{
		{Dependencias: Dependencias{Sentido: "lateral", Profundidad: 1}},
		{Dependencias: Dependencias{Sentido: relations.Ambas, Profundidad: 11}},
		{Dependencias: Dependencias{Sentido: relations.Ambas, Profundidad: -2}},
		{Tipos: []Categoria{"tabla", "indice"}},
		{Nombres: []string{"[sin-cerrar"}},
	} {
		if _, err := Proponer(f, p); codigo(err) != CodigoPerfilNoValido {
			t.Fatalf("perfil %+v: %v", p, err)
		}
	}
}

func TestPerfilSinCredencialesEnElProyecto(t *testing.T) {
	p := Perfil{Esquemas: []string{"ventas"}, Nombres: []string{"fac_*"}, Tipos: []Categoria{CategoriaTabla},
		Dependencias: Dependencias{Sentido: relations.Ambas, Profundidad: 2}, Exclusiones: []string{"ventas.auditoria"}}
	datos, err := p.Serializar()
	if err != nil {
		t.Fatal(err)
	}
	q, err := LeerPerfil(datos)
	if err != nil || !slices.Equal(q.Nombres, p.Nombres) || q.Dependencias != p.Dependencias {
		t.Fatalf("ida y vuelta: %+v %v", q, err)
	}
	for _, hostil := range []string{
		`{"formato":1,"esquemas":["x"],"contrasena":"s3creto"}`,
		`{"formato":1,"conexion":{"usuario":"sa"}}`,
		`{"formato":2}`,
		`no es json`,
	} {
		if _, err := LeerPerfil([]byte(hostil)); codigo(err) != CodigoPerfilNoValido {
			t.Fatalf("%s: %v", hostil, err)
		}
	}
}

func TestImportarSinDefinicionesPorDefecto(t *testing.T) {
	f := fuente(t, "v1-completo.json")
	r, err := Proponer(f, Perfil{})
	if err != nil {
		t.Fatal(err)
	}
	imp := Importar(f, r, OpcionesImportacion{ID: "i1", ConexionID: "c1", Instante: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)})
	if imp.DefinicionesConservadas || imp.Definiciones != nil {
		t.Fatal("definiciones conservadas por defecto")
	}
	datos, err := json.Marshal(imp)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragmento := range []string{"secreto-filtro", "SUM(", "c.id = p.cliente_id", "coalesce", "RETURN"} {
		if strings.Contains(string(datos), fragmento) {
			t.Fatalf("la importación guarda texto de definiciones: %q", fragmento)
		}
	}
	if !slices.Contains(imp.NoLeidas, "esquema:auditoria") {
		t.Fatalf("partes no leídas: %v", imp.NoLeidas)
	}
	var vista *Objeto
	for i := range imp.Objetos {
		if imp.Objetos[i].ID == "vista:ventas.resumen_ventas" {
			vista = &imp.Objetos[i]
		}
	}
	if vista == nil || vista.HuellaDefinicion == "" {
		t.Fatalf("la vista no conserva la huella de su definición: %+v", vista)
	}

	con := Importar(f, r, OpcionesImportacion{ID: "i2", ConservarDefiniciones: true})
	if !con.DefinicionesConservadas || !strings.Contains(con.Definiciones["vista:ventas.resumen_ventas"], "SUM(") {
		t.Fatal("con permiso se deben conservar las definiciones")
	}
	// Retirar las definiciones conserva la estructura y el linaje calculado.
	sin := con.SinDefiniciones()
	if sin.DefinicionesConservadas || sin.Definiciones != nil || len(sin.Linaje) != len(con.Linaje) || len(sin.Objetos) != len(con.Objetos) {
		t.Fatal("retirar las definiciones pierde estructura o linaje")
	}
}

func TestDesdeCatalogoDeConectores(t *testing.T) {
	def := "0"
	cat := connectors.Catalogo{Motor: connectors.MotorSQLite, Objetos: []connectors.Objeto{
		{Esquema: "main", Nombre: "a", Tipo: connectors.TipoTabla,
			Columnas: []connectors.Columna{{Nombre: "id", Posicion: 1, Tipo: "INTEGER"}, {Nombre: "b_id", Posicion: 2, Tipo: "INTEGER", Nula: true, Predefinido: &def}},
			Restricciones: []connectors.Restriccion{
				{Nombre: "pk", Tipo: connectors.RestriccionPrimaria, Columnas: []string{"id"}},
				{Nombre: "fk", Tipo: connectors.RestriccionForanea, Columnas: []string{"b_id"}, EsquemaReferido: "main", TablaReferida: "b", ColumnasReferidas: []string{"id"}, AlBorrar: "cascada"},
				{Nombre: "uq", Tipo: connectors.RestriccionUnica, Columnas: []string{"b_id"}}},
			Indices: []connectors.Indice{{Nombre: "ix", Columnas: []string{"b_id"}}}},
		{Esquema: "main", Nombre: "b", Tipo: connectors.TipoTabla, Columnas: []connectors.Columna{{Nombre: "id", Posicion: 1, Tipo: "INTEGER"}}},
		{Esquema: "main", Nombre: "v", Tipo: connectors.TipoVista, Columnas: []connectors.Columna{{Nombre: "id", Posicion: 1, Tipo: "INTEGER"}}},
	}, PartesNoLeidas: []connectors.ParteNoLeida{{Parte: "objetos", Motivo: connectors.MotivoTope}}}
	f := DesdeCatalogo(cat, Ampliacion{})
	if f.Motor != "sqlite" || len(f.Objetos) != 3 {
		t.Fatalf("fuente: %+v", f)
	}
	a := f.Objetos[0]
	if a.ID != "tabla:main.a" || !slices.Equal(a.Clave, []string{"id"}) || len(a.Foraneas) != 1 || a.Foraneas[0].AlBorrar != "cascada" ||
		len(a.Unicas) != 1 || len(a.Indices) != 1 || a.Columnas[1].Predeterminado == nil || !a.Columnas[1].Nula {
		t.Fatalf("tabla convertida: %+v", a)
	}
	if f.Objetos[2].Categoria != CategoriaVista || f.Objetos[2].ID != "vista:main.v" {
		t.Fatalf("vista: %+v", f.Objetos[2])
	}
	// Sin ampliación, el conector solo admite tablas y vistas; el tope hace
	// que ninguna categoría de objeto produzca bajas.
	if !slices.Equal(f.Admitidas, []Categoria{CategoriaTabla, CategoriaVista}) {
		t.Fatalf("admitidas: %v", f.Admitidas)
	}
	if !slices.Contains(f.NoLeidas, "categoria:tabla") || !slices.Contains(f.NoLeidas, "categoria:vista") {
		t.Fatalf("tope sin traducir: %v", f.NoLeidas)
	}
}

func TestIdentificadoresEstablesConCaracteresEspeciales(t *testing.T) {
	f := Fuente{Motor: "postgres", Objetos: []Objeto{{Categoria: CategoriaTabla, Esquema: "mi esquema", Nombre: "a.b"}}}
	f.Normalizar()
	if f.Objetos[0].ID != "tabla:mi%20esquema.a%2Eb" {
		t.Fatalf("ID = %s", f.Objetos[0].ID)
	}
}

func diferencia(c Comparacion, tipo diff.TipoDiferencia, objeto string) *diff.Diferencia {
	for i := range c.Diferencias {
		if c.Diferencias[i].Tipo == tipo && c.Diferencias[i].Objeto == objeto {
			return &c.Diferencias[i]
		}
	}
	return nil
}

func importar(t *testing.T, f Fuente, p Perfil) Importacion {
	t.Helper()
	r, err := Proponer(f, p)
	if err != nil {
		t.Fatal(err)
	}
	return Importar(f, r, OpcionesImportacion{ID: "i", ConexionID: "c", Instante: time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)})
}

func TestCompararConLaImportacionAnterior(t *testing.T) {
	v1 := importar(t, fuente(t, "v1-completo.json"), Perfil{})
	c, err := Comparar(v1, fuente(t, "v2-sucesiva.json"))
	if err != nil {
		t.Fatal(err)
	}
	if diferencia(c, diff.Alta, "tabla:ventas.devoluciones") == nil {
		t.Fatalf("falta el alta: %+v", c.Diferencias)
	}
	if diferencia(c, diff.Baja, "tabla:registro.eventos") == nil || diferencia(c, diff.Baja, "columna:ventas.clientes.alta") == nil {
		t.Fatal("faltan las bajas")
	}
	if d := diferencia(c, diff.Renombrado, "tabla:ventas.fac_detalle"); d == nil || d.Destino != "tabla:ventas.fac_lineas" {
		t.Fatalf("falta el renombrado: %+v", c.Diferencias)
	}
	if d := diferencia(c, diff.Cambio, "columna:ventas.pedidos.importe"); d == nil {
		t.Fatal("falta el cambio de importe")
	}
	if d := diferencia(c, diff.Cambio, "funcion:ventas.total_cliente"); d == nil || d.Aspecto != "definicion" {
		t.Fatal("falta el cambio de definición de la función")
	}
	for _, d := range c.Diferencias {
		if d.Esquema == "auditoria" {
			t.Fatalf("diferencia en el esquema no leído: %+v", d)
		}
		for _, v := range []string{d.ValorAntes, d.ValorDespues} {
			if strings.Contains(v, "coalesce") || strings.Contains(v, "SUM(") {
				t.Fatal("la comparación expone texto de definiciones")
			}
		}
	}
}

func TestEsquemaOcultoSinBajasFicticias(t *testing.T) {
	v1 := importar(t, fuente(t, "v1-completo.json"), Perfil{})
	c, err := Comparar(v1, fuente(t, "v1-esquema-oculto.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Diferencias) != 1 || c.Diferencias[0].Objeto != "columna:ventas.pedidos.canal" {
		t.Fatalf("solo la columna nueva es un cambio confirmado: %+v", c.Diferencias)
	}
	if !slices.Contains(c.NoLeidas, "esquema:maestros") || !slices.Contains(c.Conservados, "tabla:maestros.paises") {
		t.Fatalf("el esquema desaparecido no se trata como no leído: %v %v", c.NoLeidas, c.Conservados)
	}
	// Con permisos restaurados no hay bajas ficticias.
	c, err = Comparar(v1, fuente(t, "v1-completo.json"))
	if err != nil || len(c.Diferencias) != 0 {
		t.Fatalf("sin cambios: %+v %v", c.Diferencias, err)
	}
}

func TestPermisosRestauradosAparecenComoAltas(t *testing.T) {
	v2 := importar(t, fuente(t, "v2-sucesiva.json"), Perfil{})
	c, err := Comparar(v2, fuente(t, "v3-permisos-restaurados.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Diferencias) != 1 || diferencia(c, diff.Alta, "tabla:auditoria.registro") == nil {
		t.Fatalf("diferencias: %+v", c.Diferencias)
	}
}

func TestCompararAplicaElPerfilDeCadaProyecto(t *testing.T) {
	// RF-059m: dos proyectos comparan la misma lectura con sus perfiles.
	v2 := fuente(t, "v2-sucesiva.json")
	soloPedidos := importar(t, fuente(t, "v1-completo.json"), Perfil{Nombres: []string{"pedidos"}})
	c, err := Comparar(soloPedidos, v2)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range c.Diferencias {
		if !strings.Contains(d.Objeto, "pedidos") {
			t.Fatalf("diferencia fuera del perfil: %+v", d)
		}
	}
	if diferencia(c, diff.Cambio, "columna:ventas.pedidos.importe") == nil {
		t.Fatal("falta el cambio de pedidos")
	}
}

func TestAplicarSeleccion(t *testing.T) {
	v1 := importar(t, fuente(t, "v1-completo.json"), Perfil{})
	f2 := fuente(t, "v2-sucesiva.json")
	c, err := Comparar(v1, f2)
	if err != nil {
		t.Fatal(err)
	}
	alta := diferencia(c, diff.Alta, "tabla:ventas.devoluciones").ID
	ren := diferencia(c, diff.Renombrado, "tabla:ventas.fac_detalle").ID
	var tipo string
	for _, d := range c.Diferencias {
		if d.Objeto == "columna:ventas.pedidos.importe" && d.Aspecto == "tipo" {
			tipo = d.ID
		}
	}
	baja := diferencia(c, diff.Baja, "tabla:registro.eventos").ID

	// El renombrado sin confirmar no se aplica aunque esté seleccionado.
	nueva, err := Aplicar(v1, f2, c, []string{alta, ren, tipo}, nil, OpcionesImportacion{ID: "i2", Instante: time.Unix(10, 0).UTC()})
	if err != nil {
		t.Fatal(err)
	}
	ids := func(imp Importacion) []string {
		var r []string
		for _, o := range imp.Objetos {
			r = append(r, o.ID)
		}
		return r
	}
	got := ids(nueva)
	if !slices.Contains(got, "tabla:ventas.devoluciones") || !slices.Contains(got, "tabla:ventas.fac_detalle") ||
		slices.Contains(got, "tabla:ventas.fac_lineas") || !slices.Contains(got, "tabla:registro.eventos") {
		t.Fatalf("objetos tras aplicar: %v", got)
	}
	importe := columnaDe(nueva, "tabla:ventas.pedidos", "importe")
	if importe == nil || importe.Tipo != "numeric(12,2)" || !importe.Nula {
		t.Fatalf("solo el aspecto tipo debía aplicarse: %+v", importe)
	}

	// Con la confirmación, el renombrado cambia el identificador y conserva las partes.
	nueva, err = Aplicar(v1, f2, c, []string{ren, baja}, []string{ren}, OpcionesImportacion{ID: "i3"})
	if err != nil {
		t.Fatal(err)
	}
	got = ids(nueva)
	if slices.Contains(got, "tabla:ventas.fac_detalle") || !slices.Contains(got, "tabla:ventas.fac_lineas") || slices.Contains(got, "tabla:registro.eventos") {
		t.Fatalf("objetos tras renombrar y borrar: %v", got)
	}
	if !slices.Contains(nueva.NoLeidas, "esquema:auditoria") {
		t.Fatal("se pierde la cobertura")
	}
	// Las personalizaciones afectadas son las de los objetos renombrados o borrados.
	af := Afectadas(c, []string{ren, baja, alta}, []string{ren})
	if !slices.Equal(af, []string{"tabla:registro.eventos", "tabla:ventas.fac_detalle"}) {
		t.Fatalf("afectadas: %v", af)
	}

	// Una selección con identificadores desconocidos se rechaza.
	if _, err = Aplicar(v1, f2, c, []string{"alta|nada"}, nil, OpcionesImportacion{}); codigo(err) != CodigoDiferenciaDesconocida {
		t.Fatalf("diferencia desconocida: %v", err)
	}
	// Tras aplicar todo, comparar de nuevo no da diferencias (salvo el renombrado no confirmado).
	var todas, confirmados []string
	for _, d := range c.Diferencias {
		todas = append(todas, d.ID)
		if d.Tipo == diff.Renombrado {
			confirmados = append(confirmados, d.ID)
		}
	}
	nueva, err = Aplicar(v1, f2, c, todas, confirmados, OpcionesImportacion{ID: "i4"})
	if err != nil {
		t.Fatal(err)
	}
	if c2, err := Comparar(nueva, f2); err != nil || len(c2.Diferencias) != 0 {
		t.Fatalf("tras aplicar todo: %+v %v", c2.Diferencias, err)
	}
}

func columnaDe(imp Importacion, tabla, nombre string) *Columna {
	for _, o := range imp.Objetos {
		if o.ID == tabla {
			for i := range o.Columnas {
				if o.Columnas[i].Nombre == nombre {
					return &o.Columnas[i]
				}
			}
		}
	}
	return nil
}

// 014 T004/T005 con la ampliación de 013 (D-EJ-04): rutinas, triggers,
// secuencias, materializadas, dependencias y definiciones del catálogo.
func catalogoAmpliado() connectors.Catalogo {
	cols := []connectors.Columna{{Nombre: "id", Posicion: 1, Tipo: "int"}, {Nombre: "total", Posicion: 2, Tipo: "int", Nula: true}}
	return connectors.Catalogo{
		Motor: connectors.MotorPostgres, Version: "180000", Ampliado: true,
		Objetos: []connectors.Objeto{
			{Esquema: "ventas", Nombre: "pedido", Tipo: connectors.TipoTabla, Columnas: cols},
			{Esquema: "ventas", Nombre: "v_pedidos", Tipo: connectors.TipoVista, Columnas: cols[:1],
				Definicion: "SELECT p.id FROM ventas.pedido p"},
			{Esquema: "ventas", Nombre: "mv_totales", Tipo: connectors.TipoVista, Materializada: true, Columnas: cols[1:],
				Definicion: "SELECT sum(total) AS total FROM ventas.pedido"},
		},
		Rutinas: []connectors.Rutina{
			{Esquema: "ventas", Nombre: "doble(x integer)", Funcion: true, Definicion: "SELECT x * 2"},
			{Esquema: "ventas", Nombre: "limpiar()", Definicion: "SELECT 1"},
		},
		Triggers:   []connectors.Trigger{{Esquema: "ventas", Nombre: "tg_pedido", Tabla: "pedido", Definicion: "CREATE TRIGGER x"}},
		Secuencias: []connectors.Secuencia{{Esquema: "ventas", Nombre: "sec_pedido"}},
		Dependencias: []connectors.Dependencia{{
			Origen:  connectors.Referencia{Categoria: connectors.RefVista, Esquema: "ventas", Nombre: "v_pedidos"},
			Destino: connectors.Referencia{Categoria: connectors.RefObjeto, Esquema: "ventas", Nombre: "pedido"}}},
		PartesNoLeidas: []connectors.ParteNoLeida{{Parte: connectors.ParteDefiniciones, Motivo: string(connectors.ClasePermisos)}},
	}
}

func TestDesdeCatalogoAmpliado(t *testing.T) {
	f := DesdeCatalogo(catalogoAmpliado(), Ampliacion{})
	ids := map[string]Objeto{}
	for _, o := range f.Objetos {
		ids[o.ID] = o
	}
	for _, id := range []string{"tabla:ventas.pedido", "vista:ventas.v_pedidos", "vista-materializada:ventas.mv_totales",
		"funcion:ventas.doble(x%20integer)", "procedimiento:ventas.limpiar()", "secuencia:ventas.sec_pedido"} {
		if _, ok := ids[id]; !ok {
			t.Errorf("falta %s en %v", id, slices.Sorted(maps.Keys(ids)))
		}
	}
	var trig Objeto
	for _, o := range f.Objetos {
		if o.Categoria == CategoriaTrigger {
			trig = o
		}
	}
	if trig.Tabla != "tabla:ventas.pedido" || trig.Nombre != "tg_pedido" {
		t.Fatalf("trigger: %+v", trig)
	}
	// Todas las categorías se admiten y las definiciones sin permiso se informan.
	if len(f.Admitidas) != len(Categorias()) {
		t.Fatalf("admitidas: %v", f.Admitidas)
	}
	if !slices.Contains(f.NoLeidas, "definiciones") {
		t.Fatalf("la parte «definiciones» debe quedar anotada: %v", f.NoLeidas)
	}
	if got := f.Definiciones["vista:ventas.v_pedidos"]; got == "" {
		t.Fatal("definición de vista ausente")
	}
	if !slices.Contains(f.Dependencias, Dependencia{Origen: "vista:ventas.v_pedidos", Destino: "tabla:ventas.pedido"}) {
		t.Fatalf("dependencias: %v", f.Dependencias)
	}
	// La importación no conserva las definiciones, pero sí huella y linaje.
	r, err := Proponer(f, Perfil{})
	if err != nil {
		t.Fatal(err)
	}
	imp := Importar(f, r, OpcionesImportacion{ID: "i"})
	if imp.Definiciones != nil || imp.DefinicionesConservadas {
		t.Fatal("las definiciones no se conservan por defecto")
	}
	if !slices.ContainsFunc(imp.Linaje, func(l Linaje) bool {
		return strings.HasPrefix(l.Destino, "columna:ventas.v_pedidos.") && strings.HasPrefix(l.Origen, "columna:ventas.pedido.")
	}) {
		t.Fatalf("linaje de la vista: %v", imp.Linaje)
	}
}

func TestDesdeCatalogoCategoriasNoSoportadasYDependenciasDerivadas(t *testing.T) {
	cat := catalogoAmpliado()
	cat.Motor = connectors.MotorSQLite
	cat.Rutinas, cat.Secuencias, cat.Dependencias = nil, nil, nil
	cat.Objetos[2].Materializada = false
	cat.PartesNoLeidas = nil
	for _, p := range []string{connectors.ParteRutinas, connectors.ParteSecuencias, connectors.ParteMaterializadas, connectors.ParteDependencias} {
		cat.PartesNoLeidas = append(cat.PartesNoLeidas, connectors.ParteNoLeida{Parte: p, Motivo: connectors.MotivoNoSoportado})
	}
	f := DesdeCatalogo(cat, Ampliacion{})
	if slices.Contains(f.Admitidas, CategoriaProcedimiento) || slices.Contains(f.Admitidas, CategoriaFuncion) ||
		slices.Contains(f.Admitidas, CategoriaSecuencia) || slices.Contains(f.Admitidas, CategoriaVistaMaterializada) ||
		!slices.Contains(f.Admitidas, CategoriaTrigger) || !slices.Contains(f.Admitidas, CategoriaVista) {
		t.Fatalf("admitidas: %v", f.Admitidas)
	}
	// Una categoría no soportada nunca es una parte no leída ni produce bajas.
	if slices.Contains(f.NoLeidas, "categoria:funcion") || slices.Contains(f.NoLeidas, "dependencias") {
		t.Fatalf("no soportado no es no leído: %v", f.NoLeidas)
	}
	// Sin dependencias en el catálogo, se derivan del SELECT de las vistas.
	if !slices.Contains(f.Dependencias, Dependencia{Origen: "vista:ventas.v_pedidos", Destino: "tabla:ventas.pedido"}) {
		t.Fatalf("dependencia derivada del SELECT: %v", f.Dependencias)
	}
	// Las nuevas categorías en no leído por permisos o tope sí se anotan.
	cat.PartesNoLeidas = []connectors.ParteNoLeida{{Parte: connectors.ParteTriggers, Motivo: string(connectors.ClasePermisos)},
		{Parte: connectors.ParteRutinas, Motivo: connectors.MotivoTope}}
	g := DesdeCatalogo(cat, Ampliacion{})
	for _, c := range []string{"categoria:trigger", "categoria:procedimiento", "categoria:funcion"} {
		if !slices.Contains(g.NoLeidas, c) {
			t.Errorf("falta %s: %v", c, g.NoLeidas)
		}
	}
}

// D-EJ-03 (decisión del promotor, 21-12-2026): un esquema que no devuelve
// nada es no leído, sin inferir bajas; la persona puede confirmar la baja a
// mano, y solo de los objetos conservados.
func TestConfirmarBajaManualDeUnEsquemaNoLeido(t *testing.T) {
	v1 := importar(t, fuente(t, "v1-completo.json"), Perfil{})
	f := fuente(t, "v1-esquema-oculto.json")
	c, err := Comparar(v1, f)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(c.Pendientes, "tabla:maestros.paises") || slices.Contains(c.Pendientes, "tabla:ventas.pedidos") {
		t.Fatalf("pendientes de confirmar: %v", c.Pendientes)
	}
	// Sin confirmar, aplicar todo conserva el esquema.
	sel := []string{c.Diferencias[0].ID}
	nueva, err := Aplicar(v1, f, c, sel, nil, OpcionesImportacion{ID: "i2"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(nueva.Objetos, func(o Objeto) bool { return o.ID == "tabla:maestros.paises" }) {
		t.Fatal("sin confirmación, el objeto no leído se conserva")
	}
	// Confirmada la baja, el objeto desaparece; los demás no leídos siguen.
	confirmadas := []string{"tabla:maestros.paises"}
	if afectadas := AfectadasPorBajas(c, confirmadas); !slices.Contains(afectadas, "tabla:maestros.paises") {
		t.Fatalf("afectadas: %v", afectadas)
	}
	nueva, err = Aplicar(v1, f, c, sel, nil, OpcionesImportacion{ID: "i3", BajasConfirmadas: confirmadas})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(nueva.Objetos, func(o Objeto) bool { return o.ID == "tabla:maestros.paises" }) {
		t.Fatal("la baja confirmada debía aplicarse")
	}
	if !slices.ContainsFunc(nueva.Objetos, func(o Objeto) bool { return o.ID == "tabla:ventas.pedidos" }) {
		t.Fatal("solo se retira lo confirmado")
	}
	// Un objeto leído (no conservado) no se puede dar de baja por esta vía.
	_, err = Aplicar(v1, f, c, sel, nil, OpcionesImportacion{ID: "i4", BajasConfirmadas: []string{"tabla:ventas.pedidos"}})
	var ve *validation.Error
	if !errors.As(err, &ve) || ve.Codigo != CodigoDiferenciaDesconocida {
		t.Fatalf("se esperaba %s: %v", CodigoDiferenciaDesconocida, err)
	}
}
