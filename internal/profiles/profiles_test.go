package profiles_test

import (
	"os"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/identidad"
	"diagramas/internal/profiles"
	"diagramas/internal/validation"
)

var candidatos = []profiles.Candidato{
	{Ruta: "ventas/pedidos.dbml", Tipo: "dbml", Etiquetas: []string{"cliente"}},
	{Ruta: "ventas/facturas.dbml", Tipo: "dbml", Etiquetas: []string{"cliente", "interno"}},
	{Ruta: "ventas/flujo.bpmn", Tipo: "bpmn", Etiquetas: []string{"cliente"}},
	{Ruta: "rrhh/nominas.dbml", Tipo: "dbml", Etiquetas: []string{"interno"}},
	{Ruta: "secreto/claves.dbml", Tipo: "dbml", Etiquetas: []string{"cliente"}},
}

func rutas(cs []profiles.Candidato) string {
	var r []string
	for _, c := range cs {
		r = append(r, c.Ruta)
	}
	return strings.Join(r, ",")
}

const perfilCliente = `{
  "formato": "diagramas.perfil", "version": 1, "nombre": "cliente",
  "seleccion": {"dinamica": {"carpetas": ["ventas", "secreto"], "tipos": ["dbml"], "etiquetas": ["cliente"]}},
  "exclusiones": {"documentos": ["secreto/*"], "sql": true},
  "salida": {"formatos": ["pdf"], "plantilla": "sobria", "tema": "claro", "pagina": "A4", "umbralTexto": 10}
}`

func cliente(t *testing.T) profiles.Perfil {
	t.Helper()
	p, err := profiles.Leer([]byte(perfilCliente))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSeleccionDinamicaConExclusionesPorDelante(t *testing.T) {
	p := cliente(t)
	got := rutas(p.Seleccionar(candidatos))
	if got != "ventas/pedidos.dbml,ventas/facturas.dbml" {
		t.Errorf("selección = %s", got)
	}
	// Un documento nuevo que coincide entra sin editar el perfil.
	mas := append(slices.Clone(candidatos), profiles.Candidato{Ruta: "ventas/envios.dbml", Tipo: "dbml", Etiquetas: []string{"cliente"}})
	if got := rutas(p.Seleccionar(mas)); !strings.HasSuffix(got, "ventas/envios.dbml") {
		t.Errorf("selección dinámica sin el documento nuevo: %s", got)
	}
}

func TestSeleccionManualPorOmision(t *testing.T) {
	p, err := profiles.Leer([]byte(`{"formato":"diagramas.perfil","version":1,"nombre":"manual",
		"seleccion":{"manual":["rrhh/nominas.dbml","ventas/flujo.bpmn","no/existe.dbml"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := rutas(p.Seleccionar(candidatos)); got != "ventas/flujo.bpmn,rrhh/nominas.dbml" {
		t.Errorf("selección manual = %s", got)
	}
	if !p.ExcluyeFuente() {
		t.Error("la fuente debe quedar excluida por omisión (RF-035)")
	}
	vacio, err := profiles.Leer([]byte(`{"formato":"diagramas.perfil","version":1,"nombre":"vacio"}`))
	if err != nil || len(vacio.Seleccionar(candidatos)) != 0 {
		t.Errorf("un perfil sin selección no elige nada: %v", err)
	}
}

func TestExclusionesPrevalecenSobreParametros(t *testing.T) {
	p := cliente(t)
	// El tema sí puede cambiarse con un parámetro ordinario.
	ef, err := p.Aplicar(profiles.Parametros{Tema: "oscuro"})
	if err != nil || ef.Tema != "oscuro" || !ef.ExcluirFuente || !ef.ExcluirSQL {
		t.Fatalf("efectivo = %+v, %v", ef, err)
	}
	casos := map[string]profiles.Parametros{
		"fuente":     {IncluirFuente: true},
		"sql":        {IncluirSQL: true},
		"documentos": {Documentos: []string{"secreto/claves.dbml"}},
	}
	for campo, par := range casos {
		_, err := p.Aplicar(par)
		if !validation.Es(err, profiles.CodigoExcluye) {
			t.Errorf("%s: err = %v, quiere %s", campo, err, profiles.CodigoExcluye)
			continue
		}
		// CA-PERFIL-01: el error no revela el contenido ni el documento.
		if msg := err.Error(); strings.Contains(msg, "secreto") || strings.Contains(msg, "claves") {
			t.Errorf("%s: el error revela contenido: %q", campo, msg)
		}
	}
	// Un documento no excluido pedido de forma explícita sí entra.
	if _, err := p.Aplicar(profiles.Parametros{Documentos: []string{"ventas/flujo.bpmn"}}); err != nil {
		t.Errorf("documento permitido: %v", err)
	}
}

func TestRechazaCredencialesRutasYCamposDesconocidos(t *testing.T) {
	casos := map[string]struct{ json, codigo string }{
		"campo desconocido":  {`{"formato":"diagramas.perfil","version":1,"nombre":"a","contrasena":"x"}`, validation.CodigoCampoDesconocido},
		"ruta absoluta":      {`{"formato":"diagramas.perfil","version":1,"nombre":"a","seleccion":{"manual":["C:/proyecto/a.dbml"]}}`, profiles.CodigoNoValido},
		"ruta raíz":          {`{"formato":"diagramas.perfil","version":1,"nombre":"a","seleccion":{"dinamica":{"carpetas":["/home/ana"]}}}`, profiles.CodigoNoValido},
		"ruta que sube":      {`{"formato":"diagramas.perfil","version":1,"nombre":"a","exclusiones":{"documentos":["../fuera"]}}`, profiles.CodigoNoValido},
		"cadena de conexión": {`{"formato":"diagramas.perfil","version":1,"nombre":"a","seleccion":{"dinamica":{"nombres":["postgres://ana:clave@servidor/db"]}}}`, profiles.CodigoNoValido},
		"usuario y clave":    {`{"formato":"diagramas.perfil","version":1,"nombre":"ana:clave@servidor"}`, profiles.CodigoNoValido},
		"nombre de archivo":  {`{"formato":"diagramas.perfil","version":1,"nombre":"../a"}`, profiles.CodigoNoValido},
		"versión":            {`{"formato":"diagramas.perfil","version":2,"nombre":"a"}`, profiles.CodigoNoValido},
		"tema actual":        {`{"formato":"diagramas.perfil","version":1,"nombre":"a","salida":{"tema":"actual"}}`, profiles.CodigoNoValido},
		"formato":            {`{"formato":"diagramas.perfil","version":1,"nombre":"a","salida":{"formatos":["docx"]}}`, profiles.CodigoNoValido},
		"umbral":             {`{"formato":"diagramas.perfil","version":1,"nombre":"a","salida":{"umbralTexto":15}}`, profiles.CodigoNoValido},
		"patrón":             {`{"formato":"diagramas.perfil","version":1,"nombre":"a","seleccion":{"dinamica":{"nombres":["[a"]}}}`, profiles.CodigoNoValido},
	}
	for nombre, c := range casos {
		if _, err := profiles.Leer([]byte(c.json)); !validation.Es(err, c.codigo) {
			t.Errorf("%s: err = %v, quiere %s", nombre, err, c.codigo)
		}
	}
}

func listar(t *testing.T, dir string) []string {
	t.Helper()
	var r []string
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		r = append(r, e.Name())
		if e.IsDir() {
			for _, x := range listar(t, dir+"/"+e.Name()) {
				r = append(r, e.Name()+"/"+x)
			}
		}
	}
	return r
}

func TestAlmacenEnElProyectoYSimulacionSinArchivos(t *testing.T) {
	dir := t.TempDir()
	raiz, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer raiz.Close()
	a := profiles.NuevoAlmacen(raiz)
	if ps, errL := a.Listar(); errL != nil || len(ps) != 0 {
		t.Fatalf("proyecto sin perfiles: %v %v", ps, errL)
	}
	p := cliente(t)
	if err = a.Guardar(p); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(listar(t, dir), ","); got != "perfiles,perfiles/cliente.json" {
		t.Fatalf("archivos = %s", got)
	}
	leido, err := a.Cargar("cliente")
	if err != nil || rutas(leido.Seleccionar(candidatos)) != rutas(p.Seleccionar(candidatos)) {
		t.Fatalf("ida y vuelta: %v", err)
	}
	// --dry-run: simular no crea ni cambia archivos.
	antes := listar(t, dir)
	sim, err := profiles.Simular(leido, candidatos, profiles.Parametros{Tema: "monocromatico"})
	if err != nil || len(sim.Documentos) != 2 || sim.Efectivo.Tema != "monocromatico" {
		t.Errorf("simulación = %+v, %v", sim, err)
	}
	if _, err = profiles.Simular(leido, candidatos, profiles.Parametros{IncluirFuente: true}); !validation.Es(err, profiles.CodigoExcluye) {
		t.Errorf("simulación con fuente: %v", err)
	}
	if got := listar(t, dir); !slices.Equal(got, antes) {
		t.Errorf("la simulación cambió archivos: %v → %v", antes, got)
	}
	// Un perfil dañado en disco no se carga y no se reescribe.
	if err = os.WriteFile(dir+"/perfiles/roto.json", []byte(`{"formato":"diagramas.perfil","version":1,"nombre":"roto","clave":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Cargar("roto"); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Errorf("perfil dañado: %v", err)
	}
	if _, err = a.Cargar("../fuera"); !validation.Es(err, profiles.CodigoNoValido) {
		t.Errorf("nombre fuera del proyecto: %v", err)
	}
	ps, err := a.Listar()
	if err != nil || len(ps) != 1 || ps[0] != "cliente" {
		t.Errorf("Listar = %v, %v (el dañado se omite)", ps, err)
	}
	// Recuperación: borrar y volver a guardar.
	if err = a.Borrar("cliente"); err != nil {
		t.Fatal(err)
	}
	if _, err = a.Cargar("cliente"); !validation.Es(err, profiles.CodigoNoEncontrado) {
		t.Errorf("tras borrar: %v", err)
	}
	if err = a.Guardar(p); err != nil {
		t.Fatal(err)
	}
}

// 011 RF-036: el perfil guarda la identidad y rechaza credenciales en ella.
func TestPerfilConIdentidad(t *testing.T) {
	p := profiles.Perfil{Formato: "diagramas.perfil", Version: 1, Nombre: "cliente", Salida: profiles.Salida{Identidad: &identidad.Identidad{Autor: "Ana", Logotipo: "recursos/logo.png", ColorTexto: "#000000"}}}
	b, err := profiles.Codificar(p)
	if err != nil {
		t.Fatal(err)
	}
	q, err := profiles.Leer(b)
	if err != nil || q.Salida.Identidad == nil || *q.Salida.Identidad != *p.Salida.Identidad {
		t.Fatalf("%+v %v", q.Salida.Identidad, err)
	}
	for _, mala := range []identidad.Identidad{{Encabezado: "postgres://u:c@servidor/bd"}, {Logotipo: "C:/logo.png"}, {ColorTexto: "x"}} {
		p.Salida.Identidad = &mala
		if err := p.Validar(); err == nil {
			t.Errorf("admitida: %+v", mala)
		}
	}
}
