package services

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"diagramas/internal/backups"
	"diagramas/internal/clock"
	"diagramas/internal/credentials"
	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/projects"
	"diagramas/internal/recovery"
	"diagramas/internal/storage"
	"diagramas/internal/validation"
)

// 002 T021: contrato de contracts/servicios.md sobre el núcleo real.

type emisorEventos struct {
	mu      sync.Mutex
	eventos []string
	datos   []any
}

func (e *emisorEventos) Emitir(nombre string, d any) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.eventos = append(e.eventos, nombre)
	e.datos = append(e.datos, d)
}

func (e *emisorEventos) cuenta(nombre string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	for _, x := range e.eventos {
		if x == nombre {
			n++
		}
	}
	return n
}

type entorno002 struct {
	d       *Dependencias
	c       Conjunto
	n       *Nucleo
	em      *emisorEventos
	reloj   *clock.Fijo
	carpeta string
	base    *storage.Base
	datos   string
}

func copiarArbol(t *testing.T, origen, destino string) {
	t.Helper()
	err := filepath.WalkDir(origen, func(r string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(origen, r)
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(destino, rel), 0o750)
		}
		b, err := os.ReadFile(r)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(destino, rel), b, 0o600)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func nuevo002(t *testing.T, motores ...diagrams.Motor) *entorno002 {
	t.Helper()
	d, _ := entorno(t)
	dir := t.TempDir()
	b, err := storage.Abrir(t.Context(), filepath.Join(dir, "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	em := &emisorEventos{}
	d.Emisor = em
	n := NuevoNucleo(OpcionesNucleo{
		Base: b.DB(), Datos: dir, Reloj: reloj, Credenciales: credentials.NuevaMemoria(), Emisor: em,
		Parametros: backups.Parametros{MemoriaKiB: 8 * 1024, Pasadas: 1, Hilos: 1},
		Motores:    motores, Preferencias: d.Preferencias,
	})
	d.Nucleo = n
	carpeta := filepath.Join(t.TempDir(), "ventas")
	copiarArbol(t, "../tests/fixtures/proyectos/ventas", carpeta)
	return &entorno002{d: d, c: Nuevos(d), n: n, em: em, reloj: reloj, carpeta: carpeta, base: b, datos: dir}
}

const idVentas = "8a2d4b9e-61f0-4f73-b1c5-7e3a90d4c222"

func (e *entorno002) abrirVentas(t *testing.T, conceder bool) ProyectoDTO {
	t.Helper()
	p, err := e.c.Proyectos.AbrirCarpeta(RutaDTO{Ruta: e.carpeta})
	if err != nil {
		t.Fatal(err)
	}
	if conceder {
		if _, err = e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto", Lectura: true, Escritura: true}); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func reemplazarTodo(t *testing.T, e *entorno002, doc DocumentoDTO, texto string, grupo string) RevisionDTO {
	t.Helper()
	r, err := e.c.Documentos.AplicarCambios(CambiosDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: len([]rune(doc.Texto)), Texto: texto}}, Grupo: grupo, Origen: "codigo"})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestProyectoAjenoRestringidoYEdicionTrasConceder(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, false)
	if !p.Ajeno || len(p.Documentos) != 1 || p.Documentos[0].ID != idVentas || p.Documentos[0].Ruta != "modelos/ventas.dbml" {
		t.Fatalf("proyecto: %+v", p)
	}
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil || !doc.SoloLectura || doc.Motivo != "proyecto-ajeno" || !strings.Contains(doc.Texto, "clientes") {
		t.Fatalf("abierto restringido: %+v %v", doc, err)
	}
	if _, err = e.c.Documentos.AplicarCambios(CambiosDTO{DocumentoID: doc.ID, RevisionBase: 0, Cambios: []CambioDTO{{Texto: "x"}}, Grupo: "g", Origen: "codigo"}); !validation.Es(err, documents.CodigoSoloLectura) {
		t.Fatalf("ajeno: %v", err)
	}
	acc, err := e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto", Lectura: true, Escritura: true})
	if err != nil || acc.Ajeno {
		t.Fatalf("conceder: %+v %v", acc, err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); doc.SoloLectura {
		t.Fatal("con escritura concedida se edita")
	}
	r := reemplazarTodo(t, e, doc, "Table nueva {}\n", "g1")
	if r.Revision != 1 || e.em.cuenta(EventoDocumentoRevision) == 0 || e.em.cuenta(EventoDocumentoEstado) == 0 {
		t.Fatalf("revisión y eventos: %+v %v", r, e.em.eventos)
	}
	g, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas})
	if err != nil || g.Estado != "limpio" {
		t.Fatalf("guardar: %+v %v", g, err)
	}
	if b, _ := os.ReadFile(filepath.Join(e.carpeta, "modelos", "ventas.dbml")); string(b) != "Table nueva {}\n" {
		t.Fatalf("archivo: %q", b)
	}
	// Deshacer persistente y rehacer.
	if r, err = e.c.Documentos.Deshacer(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); !strings.Contains(doc.Texto, "clientes") {
		t.Fatalf("deshacer: %q", doc.Texto)
	}
	if _, err = e.c.Documentos.Rehacer(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); doc.Texto != "Table nueva {}\n" {
		t.Fatalf("rehacer: %q", doc.Texto)
	}
	// Revocar vuelve a restringir.
	if _, err = e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto"}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); !doc.SoloLectura {
		t.Fatal("revocado")
	}
}

func TestCamposDesconocidosYTopesEnLaFrontera(t *testing.T) {
	var c CambiosDTO
	if err := json.Unmarshal([]byte(`{"documentoId":"x","revisionBase":0,"cambios":[],"grupo":"g","origen":"codigo","extra":1}`), &c); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
	var a AbrirDTO
	if err := json.Unmarshal([]byte(`{"rutaLocal":"x","otro":true}`), &a); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("abrir: %v", err)
	}
	e := nuevo002(t)
	if _, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: "relativa.dbml"}); !validation.Es(err, documents.CodigoRutaNoValida) {
		t.Fatalf("ruta relativa: %v", err)
	}
	if _, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "exe"}); !validation.Es(err, documents.CodigoTipoNoAdmitido) {
		t.Fatalf("tipo: %v", err)
	}
	d, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "mermaid"})
	if err != nil || d.Nombre != "Sin título 1" || d.Tipo != "mermaid" {
		t.Fatalf("nuevo: %+v %v", d, err)
	}
}

func TestGuardarAlcanceProyectoConDiario(t *testing.T) {
	e := nuevo002(t)
	// Segundo documento en el proyecto.
	m, _ := projects.AbrirCarpeta(e.carpeta)
	id2, _ := m.Manifiesto.AgregarDocumento("modelos/pedidos.dbml", "dbml", false)
	datos, _ := m.Manifiesto.Serializar()
	_ = os.WriteFile(filepath.Join(e.carpeta, "manifest.json"), datos, 0o600)
	_ = os.WriteFile(filepath.Join(e.carpeta, "modelos", "pedidos.dbml"), []byte("Table pedidos {}\n"), 0o600)
	p := e.abrirVentas(t, true)
	for i, id := range []string{idVentas, id2} {
		doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: id})
		if err != nil {
			t.Fatal(err)
		}
		reemplazarTodo(t, e, doc, "Table cambiada"+string(rune('0'+i))+" {}\n", "g")
	}
	res, err := e.c.Documentos.GuardarAlcance(AlcanceDTO{Alcance: "proyecto", ID: p.ID})
	if err != nil || len(res) != 2 {
		t.Fatalf("alcance: %+v %v", res, err)
	}
	for _, r := range res {
		if r.Estado != "limpio" || r.Codigo != "" {
			t.Fatalf("resultado por documento: %+v", r)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(e.carpeta, "modelos", "pedidos.dbml")); string(b) != "Table cambiada1 {}\n" {
		t.Fatalf("pedidos: %q", b)
	}
	if pend, _ := e.c.Recuperacion.Pendientes(); len(pend) != 0 {
		t.Fatalf("la operación se cierra: %+v", pend)
	}
}

func TestRecientesHistorialYCierre(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	rec, _ := e.c.Proyectos.Recientes()
	if len(rec) != 1 || rec[0].Tipo != "proyecto" || !rec[0].Disponible {
		t.Fatalf("recientes: %+v", rec)
	}
	doc, _ := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	original := doc.Texto
	pt, err := e.c.Historial.CrearPunto(CrearPuntoDTO{DocumentoID: idVentas, Etiqueta: "antes"})
	if err != nil || pt.Clase != "manual" {
		t.Fatalf("punto: %+v %v", pt, err)
	}
	reemplazarTodo(t, e, doc, "cambiado", "g")
	prev, err := e.c.Historial.Previsualizar(PuntoRefDTO{PuntoID: pt.ID})
	if err != nil || prev.Texto != original {
		t.Fatalf("previsualizar: %v", err)
	}
	if _, err = e.c.Historial.Restaurar(PuntoRefDTO{PuntoID: pt.ID}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); doc.Texto != original {
		t.Fatal("restaurado")
	}
	puntos, _ := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: idVentas})
	if !slices.ContainsFunc(puntos, func(p PuntoDTO) bool { return p.Etiqueta == "previo-a-operacion" }) {
		t.Fatalf("restaurar crea antes un punto previo: %+v", puntos)
	}
	// Cerrar manteniendo borradores (RF-007).
	reemplazarTodo(t, e, doc, "sin guardar", "g2")
	cierre, err := e.c.Documentos.Cerrar(CerrarDTO{Documentos: []string{idVentas}, Decision: "mantener-borradores"})
	if err != nil || len(cierre.Cerrados) != 1 {
		t.Fatalf("cerrar: %+v %v", cierre, err)
	}
	if _, err = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); !validation.Es(err, documents.CodigoNoEncontrado) {
		t.Fatalf("cerrado: %v", err)
	}
	puntos, _ = e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: idVentas})
	if !slices.ContainsFunc(puntos, func(p PuntoDTO) bool { return p.Clase == "borrador" }) {
		t.Fatalf("borrador conservado: %+v", puntos)
	}
	if err = e.c.Proyectos.QuitarReciente(ClaveDTO{Clave: rec[0].Clave}); err != nil {
		t.Fatal(err)
	}
	if rec, _ = e.c.Proyectos.Recientes(); len(rec) != 0 {
		t.Fatal("quitado")
	}
}

func TestCopiasDesdeLosServicios(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	destino := t.TempDir()
	c, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: destino})
	if err != nil {
		t.Fatal(err)
	}
	lista, _ := e.c.Copias.Listar(ProyectoRefDTO{ProyectoID: p.ID})
	if len(lista) != 1 || lista[0].ID != c.ID {
		t.Fatalf("listar: %+v", lista)
	}
	if err = e.c.Copias.Verificar(CopiaRefDTO{CopiaID: c.ID}); err != nil {
		t.Fatal(err)
	}
	r, err := e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: filepath.Join(t.TempDir(), "r")})
	if err != nil || r.ProyectoID == p.ID {
		t.Fatalf("restaurar: %+v %v", r, err)
	}
}

func TestPaqueteEditadoYReempaquetado(t *testing.T) {
	e := nuevo002(t)
	paquete := filepath.Join(t.TempDir(), "ventas.diagramas")
	b, _ := os.ReadFile("../tests/fixtures/proyectos/hostiles/valido.diagramas")
	_ = os.WriteFile(paquete, b, 0o600)
	p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
	if err != nil || !p.Paquete {
		t.Fatalf("paquete: %+v %v", p, err)
	}
	_, _ = e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto", Lectura: true, Escritura: true})
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, "Table empaquetada {}\n", "g")
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	carpeta := filepath.Join(t.TempDir(), "extraido")
	if err = projects.ExtraerPaquete(paquete, carpeta, projects.TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	if b, _ = os.ReadFile(filepath.Join(carpeta, "modelos", "ventas.dbml")); string(b) != "Table empaquetada {}\n" {
		t.Fatalf("el paquete se actualiza al guardar: %q", b)
	}
}

// T039: las rutas de otra instancia entran por el flujo de apertura.
func TestAbrirRecibidas(t *testing.T) {
	e := nuevo002(t)
	suelto := filepath.Join(t.TempDir(), "suelto.dbml")
	_ = os.WriteFile(suelto, []byte("Table s {}"), 0o600)
	res := e.n.AbrirRecibidas(t.Context(), []string{suelto, filepath.Join(e.carpeta, "manifest.json"), filepath.Join(t.TempDir(), "no.dbml")})
	if len(res.Documentos) != 1 || len(res.Proyectos) != 1 || res.Fallidas != 1 || e.em.cuenta(EventoAbrir) != 1 {
		t.Fatalf("recibidas: %+v", res)
	}
}

func TestRecuperacionRechazaLoNoVerificable(t *testing.T) {
	e := nuevo002(t)
	if err := e.c.Recuperacion.Resolver(ResolverRecuperacionDTO{OperacionID: "nada", Accion: "completar"}); !validation.Es(err, "REC-OPERACION-DESCONOCIDA") {
		t.Fatalf("desconocida: %v", err)
	}
	if _, err := e.c.Documentos.Cerrar(CerrarDTO{Decision: "tirar"}); !validation.Es(err, CodigoDecisionNoValida) {
		t.Fatalf("decisión: %v", err)
	}
	if _, err := e.c.Documentos.GuardarAlcance(AlcanceDTO{Alcance: "galaxia"}); !validation.Es(err, CodigoAlcanceNoValido) {
		t.Fatalf("alcance: %v", err)
	}
	if _, err := e.c.Proyectos.Acceso(ProyectoRefDTO{ProyectoID: "x"}); !validation.Es(err, CodigoProyectoNoAbierto) {
		t.Fatalf("proyecto no abierto: %v", err)
	}
}

// UI-DEC-005: con una operación interrumpida, los documentos de ese proyecto
// abren en solo lectura hasta resolverla; el aviso llega al arrancar.
func TestRecuperacionPendienteRestringe(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	if _, err := e.n.diario.Preparar(t.Context(), recovery.Operacion{ProyectoID: p.ID, Raiz: e.carpeta, Tipo: "guardar",
		Elementos: []recovery.Elemento{{DocumentoID: idVentas, Ruta: "modelos/ventas.dbml", Datos: []byte("final")}}}); err != nil {
		t.Fatal(err)
	}
	e.n.AlArrancar(t.Context())
	if e.em.cuenta(EventoRecuperacionPendiente) != 1 {
		t.Fatalf("aviso: %v", e.em.eventos)
	}
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil || !doc.SoloLectura || doc.Motivo != "recuperacion" {
		t.Fatalf("restringido: %+v %v", doc, err)
	}
	pend, _ := e.c.Recuperacion.Pendientes()
	if len(pend) != 1 || len(pend[0].Opciones) == 0 {
		t.Fatalf("pendientes: %+v", pend)
	}
	if err = e.c.Recuperacion.Resolver(ResolverRecuperacionDTO{OperacionID: pend[0].ID, Accion: pend[0].Opciones[0]}); err != nil {
		t.Fatal(err)
	}
	if doc, _ = e.c.Documentos.Abrir(AbrirDTO{DocumentoID: idVentas}); doc.SoloLectura {
		t.Fatalf("resuelto: %+v", doc)
	}
}

// Reinicio simulado: un núcleo nuevo sobre la misma base y los mismos datos.
func (e *entorno002) reiniciar(t *testing.T) *entorno002 {
	t.Helper()
	d, _ := entorno(t)
	em := &emisorEventos{}
	d.Emisor = em
	n := NuevoNucleo(OpcionesNucleo{Base: e.base.DB(), Datos: e.datos, Reloj: e.reloj, Credenciales: credentials.NuevaMemoria(), Emisor: em,
		Parametros: backups.Parametros{MemoriaKiB: 8 * 1024, Pasadas: 1, Hilos: 1}})
	d.Nucleo = n
	return &entorno002{d: d, c: Nuevos(d), n: n, em: em, reloj: e.reloj, carpeta: e.carpeta, base: e.base, datos: e.datos}
}

// PAR-028 y UI-TEST-013: la sesión conserva las pestañas con su vista y un
// «Sin título» con cambios se recupera de su borrador tras reiniciar.
func TestSesionRestauraPestanasYBorradores(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	nuevo, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, nuevo, "Table borrador {}", "g")
	e.reloj.Avanzar(6 * time.Second)
	e.n.Tic(t.Context())
	vista := `{"ref":{"carpeta":"x"},"seleccion":[1,2]}`
	s := SesionDTO{Pestanas: []PestanaSesionDTO{
		{DocumentoID: idVentas, Vista: vista},
		{DocumentoID: nuevo.ID, Activa: true, Vista: `{"ref":{"sinTitulo":true}}`},
	}}
	if err = e.c.Sesion.Guardar(s); err != nil {
		t.Fatal(err)
	}
	_ = p

	r := e.reiniciar(t)
	c, err := r.c.Sesion.Cargar()
	if err != nil || len(c.Pestanas) != 2 || c.Pestanas[0].Vista != vista || !c.Pestanas[1].Activa {
		t.Fatalf("cargar: %+v %v", c, err)
	}
	doc, err := r.c.Sesion.RecuperarBorrador(BorradorDTO{DocumentoID: nuevo.ID, Nombre: nuevo.Nombre, Tipo: "dbml"})
	if err != nil || doc.ID != nuevo.ID || doc.Texto != "Table borrador {}" || doc.Estado != "modificado" || doc.Nombre != nuevo.Nombre {
		t.Fatalf("borrador: %+v %v", doc, err)
	}
	if _, err = r.c.Sesion.RecuperarBorrador(BorradorDTO{DocumentoID: "7b1d2c3e-4f50-4a6b-8c7d-9e0f1a2b3c44", Nombre: "x", Tipo: "dbml"}); !validation.Es(err, documents.CodigoNoEncontrado) {
		t.Fatalf("sin borrador: %v", err)
	}
	if err = r.c.Sesion.Guardar(SesionDTO{Pestanas: []PestanaSesionDTO{{DocumentoID: "a", Vista: "[]"}}}); !validation.Es(err, "SES-SESION-NO-VALIDA") {
		t.Fatalf("vista no objeto: %v", err)
	}
}

// RF-008: con la base del historial sustituida por una temporal, el núcleo
// avisa al arrancar y repite el aviso cada 5 s para la banda persistente.
func TestNucleoSinProteccionAvisa(t *testing.T) {
	em := &emisorEventos{}
	b, err := storage.Abrir(t.Context(), filepath.Join(t.TempDir(), "historial.db"), storage.MigracionesHistorial)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	reloj := clock.NuevoFijo(time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC))
	n := NuevoNucleo(OpcionesNucleo{Base: b.DB(), Datos: t.TempDir(), Reloj: reloj, Credenciales: credentials.NuevaMemoria(), Emisor: em, SinProteccion: true})
	contar := func() int {
		em.mu.Lock()
		defer em.mu.Unlock()
		c := 0
		for i, e := range em.eventos {
			if e == EventoAlmacenEstado && em.datos[i].(AlmacenEstadoEventoDTO).Estado == "degradado" {
				c++
			}
		}
		return c
	}
	n.AlArrancar(t.Context())
	if contar() != 1 {
		t.Fatalf("al arrancar: %d", contar())
	}
	reloj.Avanzar(time.Second)
	n.Tic(t.Context())
	if contar() != 1 {
		t.Fatalf("antes de 5 s: %d", contar())
	}
	reloj.Avanzar(5 * time.Second)
	n.Tic(t.Context())
	if contar() != 2 {
		t.Fatalf("a los 5 s: %d", contar())
	}
}

// RF-007: cerrar la ventana con cambios se cancela y pide el diálogo de
// cierre agrupado; tras PermitirCierre la ventana se cierra.
func TestCierreDeVentanaConCambios(t *testing.T) {
	e := nuevo002(t)
	if !e.n.SolicitarCierre() {
		t.Fatal("sin documentos debe cerrar")
	}
	e.abrirVentas(t, true)
	if !e.n.SolicitarCierre() {
		t.Fatal("sin cambios debe cerrar")
	}
	nuevo, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, nuevo, "Table x {}", "g")
	if e.n.SolicitarCierre() {
		t.Fatal("con cambios no debe cerrar")
	}
	if !slices.Contains(e.em.nombres(), EventoCerrarVentana) {
		t.Fatalf("eventos %v", e.em.nombres())
	}
	salidas := 0
	e.n.AlSalir(func() { salidas++ })
	e.c.Sesion.PermitirCierre()
	if salidas != 1 || !e.n.SolicitarCierre() {
		t.Fatalf("permitir: %d", salidas)
	}
}

func (e *emisorEventos) nombres() []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	return slices.Clone(e.eventos)
}
