package services

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/languages"
	"diagramas/internal/search"
	"diagramas/internal/validation"
)

// simbolosServicio publica como definición cada «Table X» de un DBML.
type simbolosServicio struct{}

func (simbolosServicio) Simbolos(f languages.Fuente) []languages.Simbolo {
	const pre = "Table "
	var out []languages.Simbolo
	pos := 0
	for i := 0; i < len(f.Texto); {
		fin := i
		for fin < len(f.Texto) && f.Texto[fin] != '\n' {
			fin++
		}
		linea := f.Texto[i:fin]
		if len(linea) > len(pre) && linea[:len(pre)] == pre {
			nombre := linea[len(pre):]
			for j := range nombre {
				if nombre[j] == ' ' {
					nombre = nombre[:j]
					break
				}
			}
			out = append(out, languages.Simbolo{DocumentoID: f.DocumentoID, Nombre: nombre, Tipo: "tabla", Definicion: true,
				Rango: diagrams.Rango{Desde: pos + len(pre), Hasta: pos + len(pre) + len(nombre)}})
		}
		pos += len(linea) + 1
		i = fin + 1
	}
	return out
}
func (simbolosServicio) Reglas() []languages.ReglaCalidad { return nil }
func (simbolosServicio) Correcciones(languages.Fuente, []diagrams.Diagnostico) []languages.Correccion {
	return nil
}

func esperarBusqueda(t *testing.T, e *entorno002, op string) ResultadoBusquedaDTO {
	t.Helper()
	for range 300 {
		r, err := e.c.Busqueda.Resultado(OperacionDTO{OperacionID: op})
		if err != nil {
			t.Fatal(err)
		}
		if r.Terminada {
			return r
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("la búsqueda no terminó")
	return ResultadoBusquedaDTO{}
}

func buscarServicio(t *testing.T, e *entorno002, c ConsultaBusquedaDTO) ResultadoBusquedaDTO {
	t.Helper()
	op, err := e.c.Busqueda.Buscar(c)
	if err != nil {
		t.Fatalf("Buscar: %v", err)
	}
	return esperarBusqueda(t, e, op.OperacionID)
}

func consultaDTO(texto, ambito string) ConsultaBusquedaDTO {
	return ConsultaBusquedaDTO{Texto: texto, Modo: "texto", Ambito: ambito}
}

func cuentaCoincidencias(r ResultadoBusquedaDTO) int {
	n := 0
	for _, g := range r.Grupos {
		n += len(g.Coincidencias)
	}
	return n
}

// T008: el ámbito «proyecto» recorre los documentos del manifiesto, también los
// que no están abiertos, y agrupa por proyecto y documento.
func TestBusquedaProyectoAgrupaPorProyectoYDocumento(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	r := buscarServicio(t, e, consultaDTO("clientes", "proyecto"))
	if r.Estado != "completo" || len(r.Grupos) != 1 {
		t.Fatalf("resultado: %+v", r)
	}
	g := r.Grupos[0]
	if g.Proyecto != p.ID || g.DocumentoID != idVentas || len(g.Coincidencias) != 2 {
		t.Fatalf("grupo: %+v", g)
	}
	// El documento no está abierto: la vista no puede deducir sus nombres.
	if g.NombreProyecto != p.Nombre || g.NombreDocumento != "ventas.dbml" {
		t.Fatalf("nombres: %q, %q", g.NombreProyecto, g.NombreDocumento)
	}
	if c := g.Coincidencias[0]; c.Rango != (RangoDTO{Desde: 6, Hasta: 14}) || c.Contexto != "Table clientes {" {
		t.Fatalf("coincidencia: %+v", c)
	}
}

func TestBusquedaUsaElTextoSinGuardarDeLosAbiertos(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table IdCliente {}\n", "g")
	if r := buscarServicio(t, e, consultaDTO("IdCliente", "abiertos")); cuentaCoincidencias(r) != 1 {
		t.Fatalf("abiertos: %+v", r)
	}
	if r := buscarServicio(t, e, consultaDTO("IdCliente", "proyecto")); cuentaCoincidencias(r) != 1 || len(r.Grupos) != 1 {
		t.Fatalf("proyecto no usa el texto abierto: %+v", r)
	}
	c := consultaDTO("IdCliente", "documento")
	c.DocumentoID = idVentas
	if r := buscarServicio(t, e, c); cuentaCoincidencias(r) != 1 {
		t.Fatalf("documento: %+v", r)
	}
	if r := buscarServicio(t, e, consultaDTO("clientes", "proyecto")); cuentaCoincidencias(r) != 0 {
		t.Fatalf("el texto del disco no debe verse mientras hay cambios abiertos: %+v", r)
	}
}

func TestBusquedaSinProyectoNiDocumentosAbiertos(t *testing.T) {
	e := nuevo002(t)
	for _, ambito := range []string{"abiertos", "proyecto"} {
		if r := buscarServicio(t, e, consultaDTO("x", ambito)); r.Estado != "completo" || len(r.Grupos) != 0 {
			t.Fatalf("%s: %+v", ambito, r)
		}
	}
}

func TestBusquedaRechazosYRecuperacion(t *testing.T) {
	e := nuevo002(t)
	e.abrirVentas(t, true)
	c := consultaDTO("(abc", "proyecto")
	c.Regex = true
	_, err := e.c.Busqueda.Buscar(c)
	if !validation.Es(err, search.CodigoRegexNoValida) {
		t.Fatalf("regex: %v", err)
	}
	_, err = e.c.Busqueda.Resultado(OperacionDTO{OperacionID: "no-existe"})
	if !validation.Es(err, search.CodigoOperacionDesconocida) {
		t.Fatalf("operación: %v", err)
	}
	if errC := e.c.Busqueda.Cancelar(OperacionDTO{OperacionID: "no-existe"}); errC != nil {
		t.Fatalf("cancelar una desconocida no falla: %v", errC)
	}
	long := consultaDTO(strings.Repeat("a", 1025), "proyecto")
	_, err = e.c.Busqueda.Buscar(long)
	if !validation.Es(err, validation.CodigoTope) {
		t.Fatalf("tope: %v", err)
	}
	if r := buscarServicio(t, e, consultaDTO("clientes", "proyecto")); cuentaCoincidencias(r) != 2 {
		t.Fatalf("tras los rechazos: %+v", r)
	}
}

func TestBusquedaDTORechazaCamposDesconocidos(t *testing.T) {
	var c ConsultaBusquedaDTO
	err := json.Unmarshal([]byte(`{"texto":"a","modo":"texto","ambito":"proyecto","extra":1}`), &c)
	if !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	if err := json.Unmarshal([]byte(`{"texto":"a","modo":"texto","ambito":"proyecto","tipos":["tabla"],"regex":true}`), &c); err != nil {
		t.Fatal(err)
	}
	if !c.Regex || !slices.Equal(c.Tipos, []string{"tabla"}) {
		t.Fatalf("%+v", c)
	}
}

func TestBusquedaEstructuralUsaLosAdaptadoresRegistrados(t *testing.T) {
	e := nuevo002(t)
	if err := e.c.Busqueda.reg.Registrar(diagrams.LenguajeDBML, simbolosServicio{}); err != nil {
		t.Fatal(err)
	}
	e.abrirVentas(t, true)
	c := ConsultaBusquedaDTO{Texto: "cli", Modo: "definicion", Ambito: "proyecto"}
	r := buscarServicio(t, e, c)
	if cuentaCoincidencias(r) != 1 || r.Grupos[0].Coincidencias[0].Rango != (RangoDTO{Desde: 6, Hasta: 14}) {
		t.Fatalf("definiciones: %+v", r)
	}
	c.Modo = "referencias"
	if r = buscarServicio(t, e, c); cuentaCoincidencias(r) != 0 {
		t.Fatalf("referencias: %+v", r)
	}
}

func TestBusquedaEmiteProgreso(t *testing.T) {
	e := nuevo002(t)
	e.abrirVentas(t, true)
	op, err := e.c.Busqueda.Buscar(consultaDTO("clientes", "proyecto"))
	if err != nil {
		t.Fatal(err)
	}
	esperarBusqueda(t, e, op.OperacionID)
	var visto bool
	e.em.mu.Lock()
	for i, n := range e.em.eventos {
		if d, ok := e.em.datos[i].(BusquedaProgresoEventoDTO); n == EventoBusquedaProgreso && ok && d.OperacionID == op.OperacionID && d.Encontrados == 2 {
			visto = true
		}
	}
	e.em.mu.Unlock()
	if !visto {
		t.Fatalf("falta busqueda:progreso con 2 encontrados: %v", e.em.nombres())
	}
}
