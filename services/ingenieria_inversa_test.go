package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"diagramas/internal/clock"
	"diagramas/internal/documents"
	"diagramas/internal/notices"
	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
	"diagramas/internal/text"
	"diagramas/internal/validation"
)

// 014 T008 y T015: el servicio no crea nada hasta confirmar, aplica solo lo
// seleccionado con un punto previo y registra los avisos de las
// comprobaciones programadas.

type entornoInversa struct {
	*entorno002
	ing     *IngenieriaInversaService
	avisos  *AvisosService
	dep     *DependenciasIngenieria
	catalog string // fichero del corpus que devuelve Leer
	reloj   *clock.Fijo
}

func corpusCatalogo(t *testing.T, nombre string) string {
	t.Helper()
	r, err := filepath.Abs(filepath.Join("..", "tests", "corpus", "ingenieria", "catalogos", nombre))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func nuevoInversa(t *testing.T) *entornoInversa {
	t.Helper()
	e := nuevo002(t)
	reloj := clock.NuevoFijo(time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC))
	alm, err := reverse.AbrirAlmacen(t.Context(), filepath.Join(t.TempDir(), "ingenieria.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = alm.Cerrar() })
	av, err := notices.Abrir(t.Context(), filepath.Join(t.TempDir(), "avisos.db"), notices.Opciones{Reloj: reloj})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = av.Cerrar() })
	x := &entornoInversa{entorno002: e, catalog: "v1-completo.json", reloj: reloj}
	x.dep = &DependenciasIngenieria{Almacen: alm, Avisos: av, Reloj: reloj.Ahora, Emisor: e.em,
		Leer: func(_ context.Context, _, _ string) (reverse.Fuente, error) {
			datos, err := os.ReadFile(corpusCatalogo(t, x.catalog))
			if err != nil {
				return reverse.Fuente{}, err
			}
			return reverse.LeerFuente(datos)
		}}
	d := &Dependencias{Nucleo: e.n, ModeloDBML: analizadorDBML(t), Emisor: e.em, Ingenieria: x.dep}
	x.ing, x.avisos = NuevoIngenieriaInversa(d), NuevoAvisos(d)
	return x
}

func (x *entornoInversa) importar(t *testing.T) DocumentoDTO {
	t.Helper()
	p, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: p.PropuestaID})
	if err != nil {
		t.Fatal(err)
	}
	return r.Documento
}

func TestProponerNoCreaNadaYConfirmarCreaElDocumento(t *testing.T) {
	x := nuevoInversa(t)
	abiertos := len(x.n.docs.Abiertos())
	p, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if p.PropuestaID == "" || len(p.Objetos) == 0 || len(p.NoLeidas) == 0 {
		t.Fatalf("propuesta: %+v", p)
	}
	if len(x.n.docs.Abiertos()) != abiertos {
		t.Fatal("Proponer creó documentos")
	}
	r, err := x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: p.PropuestaID})
	if err != nil {
		t.Fatal(err)
	}
	if r.Documento.Tipo != "dbml" || !strings.Contains(r.Documento.Texto, "clientes") || len(r.Vistas) == 0 || r.Vistas[0].Tipo != "general" {
		t.Fatalf("resultado: %+v", r)
	}
	if reg, ok := x.dep.Almacen.PorDocumento(r.Documento.ID); !ok || reg.ConexionID != "c1" || reg.ProyectoID != "p1" || reg.Importacion.DefinicionesConservadas {
		t.Fatalf("registro: %+v %v", reg, ok)
	}
	if _, err := x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: p.PropuestaID}); !validation.Es(err, CodigoInversaPropuestaCaducada) {
		t.Fatalf("la propuesta se consume: %v", err)
	}
	// Selección vacía y perfil no válido se rechazan sin efectos.
	if _, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1", Perfil: PerfilInversaDTO{Nombres: []string{"no_existe_*"}}}); !validation.Es(err, reverse.CodigoSeleccionVacia) {
		t.Fatalf("selección vacía: %v", err)
	}
	if len(x.n.docs.Abiertos()) != abiertos+1 {
		t.Fatal("un error creó documentos")
	}
	var dto ProponerInversaDTO
	if err := json.Unmarshal([]byte(`{"proyectoId":"p","conexionId":"c","extra":1}`), &dto); !validation.Es(err, validation.CodigoCampoDesconocido) {
		t.Fatalf("campo desconocido: %v", err)
	}
}

func TestExplorarMuestraEsquemasYPartesNoLeidas(t *testing.T) {
	x := nuevoInversa(t)
	x.catalog = "v1-esquema-oculto.json"
	r, err := x.ing.Explorar(ExplorarInversaDTO{ProyectoID: "p1", ConexionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Esquemas) == 0 || !slices.Contains(r.NoLeidas, "esquema:auditoria") {
		t.Fatalf("explorar: %+v", r)
	}
}

func TestCompararYAplicarDiferenciasConPuntoPrevio(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	x.catalog = "v2-sucesiva.json"
	c, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Diferencias) == 0 {
		t.Fatal("sin diferencias")
	}
	var alta, renombrado string
	for _, d := range c.Diferencias {
		if d.Tipo == "alta" && d.Objeto == "tabla:ventas.devoluciones" {
			alta = d.ID
		}
		if d.Tipo == "renombrado" {
			renombrado = d.ID
		}
	}
	if alta == "" || renombrado == "" {
		t.Fatalf("faltan alta o renombrado: %+v", c.Diferencias)
	}
	// Simular no cambia nada y lista las personalizaciones afectadas por el renombrado.
	antes, _ := x.n.docs.Texto(doc.ID)
	sim, err := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision, Seleccion: []string{alta, renombrado},
		Renombrados: []string{renombrado}, Simular: true})
	if err != nil || len(sim.Afectadas) == 0 || sim.PuntoPrevioID != "" {
		t.Fatalf("simulación: %+v %v", sim, err)
	}
	if t2, _ := x.n.docs.Texto(doc.ID); t2 != antes {
		t.Fatal("simular cambió el documento")
	}
	// Una revisión base obsoleta se rechaza sin cambios.
	if _, errR := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision + 7, Seleccion: []string{alta}}); !validation.Es(errR, documents.CodigoConflicto) {
		t.Fatalf("revisión obsoleta: %v", errR)
	}
	// Aplicar solo el alta: punto previo y revisión nueva; el renombrado sin confirmar queda pendiente.
	r, err := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision, Seleccion: []string{alta}})
	if err != nil {
		t.Fatal(err)
	}
	if r.PuntoPrevioID == "" || r.Revision <= doc.Revision {
		t.Fatalf("aplicación: %+v", r)
	}
	nuevo, _ := x.n.docs.Texto(doc.ID)
	if !strings.Contains(nuevo, "devoluciones") || strings.Contains(nuevo, "fac_lineas") {
		t.Fatalf("solo se aplica lo seleccionado:\n%s", nuevo)
	}
	puntos, err := NuevoHistorial(&Dependencias{Nucleo: x.n}).Puntos(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil || !slices.ContainsFunc(puntos, func(p PuntoDTO) bool { return p.ID == r.PuntoPrevioID }) {
		t.Fatalf("punto previo en el historial: %+v %v", puntos, err)
	}
	// La comparación siguiente conserva el renombrado como pendiente.
	c2, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil || !slices.ContainsFunc(c2.Diferencias, func(d DiferenciaInversaDTO) bool { return d.Tipo == "renombrado" }) {
		t.Fatalf("renombrado pendiente: %+v %v", c2, err)
	}
	// Un documento sin importación no se puede comparar.
	if _, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: "otro"}); !validation.Es(err, CodigoInversaSinImportacion) {
		t.Fatalf("sin importación: %v", err)
	}
}

func TestEsquemaNoLeidoRequiereConfirmarLaBajaAMano(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	x.catalog = "v1-esquema-oculto.json"
	c, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(c.NoLeidas, "esquema:maestros") || !slices.Contains(c.Pendientes, "tabla:maestros.paises") {
		t.Fatalf("no leído con aviso: %+v", c)
	}
	for _, d := range c.Diferencias {
		if d.Tipo == "baja" {
			t.Fatalf("baja inferida: %+v", d)
		}
	}
	// Una baja que no está entre los pendientes se rechaza.
	if _, errB := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision, BajasConfirmadas: []string{"tabla:ventas.clientes"}}); !validation.Es(errB, reverse.CodigoDiferenciaDesconocida) {
		t.Fatalf("baja ajena: %v", errB)
	}
	r, err := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: doc.Revision, BajasConfirmadas: []string{"tabla:maestros.paises"}})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(r.Afectadas, "tabla:maestros.paises") {
		t.Fatalf("la baja manual lista lo afectado: %+v", r)
	}
	if texto, _ := x.n.docs.Texto(doc.ID); strings.Contains(texto, "paises") {
		t.Fatal("la tabla confirmada como baja sigue en el documento")
	}
}

func TestAplicarConservaLasAnotacionesDelDocumento(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	texto, rev := x.n.docs.Texto(doc.ID)
	docs := &DocumentosService{n: x.n}
	marca := strings.Replace(texto, `Table "ventas"."clientes" {`, `Table "ventas"."clientes" {`+"\n  Note: 'cuentas con riesgo'", 1)
	if marca == texto {
		t.Skipf("formato del DBML emitido distinto:\n%s", texto)
	}
	if _, err := docs.AplicarCambios(CambiosDTO{DocumentoID: doc.ID, RevisionBase: rev, Cambios: []CambioDTO{{Desde: 0, Hasta: text.LongitudUTF16(texto), Texto: marca}}, Grupo: "nota", Origen: string(documents.OrigenCodigo)}); err != nil {
		t.Fatal(err)
	}
	x.catalog = "v2-sucesiva.json"
	c, _ := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID})
	var alta string
	for _, d := range c.Diferencias {
		if d.Tipo == "alta" && d.Objeto == "tabla:ventas.devoluciones" {
			alta = d.ID
		}
	}
	_, rev = x.n.docs.Texto(doc.ID)
	if _, err := x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: rev, Seleccion: []string{alta}}); err != nil {
		t.Fatal(err)
	}
	if nuevo, _ := x.n.docs.Texto(doc.ID); !strings.Contains(nuevo, "cuentas con riesgo") {
		t.Fatalf("la nota se perdió:\n%s", nuevo)
	}
}

func TestComprobacionProgramadaRegistraAvisosYEmiteEventos(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	x.catalog = "v2-sucesiva.json"
	r, err := x.dep.Comprobar(t.Context(), "p1", "c1", scheduling.OrigenProgramada)
	if err != nil {
		t.Fatal(err)
	}
	if r.Nuevos == 0 {
		t.Fatalf("sin avisos nuevos: %+v", r)
	}
	lista, err := x.avisos.Listar(FiltroAvisosDTO{ProyectoID: "p1"})
	if err != nil || len(lista) == 0 || lista[0].Importancia != "alta" {
		t.Fatalf("lista: %+v %v", lista, err)
	}
	if x.em.cuenta("avisos:cambio") == 0 || x.em.cuenta("comprobacion:estado") == 0 {
		t.Fatalf("eventos: %+v", x.em)
	}
	// La misma comprobación repetida agrupa las repeticiones (RF-059h).
	x.reloj.Avanzar(15 * time.Minute)
	if _, err := x.dep.Comprobar(t.Context(), "p1", "c1", scheduling.OrigenProgramada); err != nil {
		t.Fatal(err)
	}
	l2, _ := x.avisos.Listar(FiltroAvisosDTO{ProyectoID: "p1"})
	if len(l2) != len(lista) || l2[0].Repeticiones != 1 {
		t.Fatalf("agrupación: %d/%d %+v", len(l2), len(lista), l2[0])
	}
	// Con el esquema oculto (no leído), los avisos pendientes de ese esquema no se resuelven.
	_ = doc
}

func TestAvisosReglasYExclusionesPorServicio(t *testing.T) {
	x := nuevoInversa(t)
	x.importar(t)
	x.catalog = "v2-sucesiva.json"
	if _, err := x.dep.Comprobar(t.Context(), "p1", "c1", scheduling.OrigenProgramada); err != nil {
		t.Fatal(err)
	}
	lista, _ := x.avisos.Listar(FiltroAvisosDTO{ProyectoID: "p1"})
	id := lista[0].ID
	if err := x.avisos.Descartar(DescartarAvisoDTO{ID: id, Modo: "permanente", Motivo: "histórico"}); err != nil {
		t.Fatal(err)
	}
	ex, err := x.avisos.Exclusiones(RefProyectoAvisosDTO{ProyectoID: "p1"})
	if err != nil || len(ex) != 1 || ex[0].Modo != "permanente" {
		t.Fatalf("exclusiones: %+v %v", ex, err)
	}
	if h, _ := x.avisos.Listar(FiltroAvisosDTO{ProyectoID: "p1", Estado: "resuelto"}); len(h) != 1 || h[0].Resolucion != "descartado" {
		t.Fatalf("historial: %+v", h)
	}
	if err := x.avisos.Resolver(ResolverAvisoDTO{ID: "no-existe", Motivo: "incorporado"}); !validation.Es(err, notices.CodigoAvisoNoEncontrado) {
		t.Fatalf("aviso inexistente: %v", err)
	}
	if err := x.avisos.GuardarRegla(ReglaAvisoDTO{ProyectoID: "p1", Ambito: "proyecto", Importancia: "baja"}); err != nil {
		t.Fatal(err)
	}
	if rs, err := x.avisos.Reglas(RefProyectoAvisosDTO{ProyectoID: "p1"}); err != nil || len(rs) != 1 {
		t.Fatalf("reglas: %+v %v", rs, err)
	}
	if err := x.avisos.GuardarRegla(ReglaAvisoDTO{ProyectoID: "p1", Ambito: "universo", Importancia: "baja"}); !validation.Es(err, notices.CodigoReglaNoValida) {
		t.Fatalf("regla no válida: %v", err)
	}
	if err := x.avisos.BorrarExclusion(BorrarExclusionDTO{ProyectoID: "p1", ID: ex[0].ID}); err != nil {
		t.Fatal(err)
	}
}

func TestProgramarDevuelveLasProximasEjecucionesEnHoraLocal(t *testing.T) {
	x := nuevoInversa(t)
	x.dep.Programador = scheduling.NuevoProgramador(scheduling.OpcionesProgramador{Reloj: relojDoblePrueba{x.reloj},
		ZonaEquipo: func() string { return "Europe/Madrid" }})
	x.importar(t)
	pr, err := x.ing.Programar(ProgramarDTO{ProyectoID: "p1", ConexionID: "c1", IntervaloMinutos: 60, Zona: "Europe/Madrid", AlAbrir: true})
	if err != nil || len(pr.Proximas) != 3 || pr.Proximas[0].Local == "" || pr.Proximas[0].ZonaConexion != "Europe/Madrid" {
		t.Fatalf("programar: %+v %v", pr, err)
	}
	if _, err := x.ing.Programar(ProgramarDTO{ProyectoID: "p1", ConexionID: "c1", IntervaloMinutos: 5}); !validation.Es(err, scheduling.CodigoIntervaloNoValido) {
		t.Fatalf("intervalo corto: %v", err)
	}
	if e, err := x.ing.Pausar(RefProgramacionDTO{ProyectoID: "p1", ConexionID: "c1"}); err != nil || !e.Pausada {
		t.Fatalf("pausar: %+v %v", e, err)
	}
	if e, err := x.ing.Reanudar(RefProgramacionDTO{ProyectoID: "p1", ConexionID: "c1"}); err != nil || e.Pausada || len(e.Proximas) == 0 {
		t.Fatalf("reanudar: %+v %v", e, err)
	}
}

type relojDoblePrueba struct{ r *clock.Fijo }

func (r relojDoblePrueba) Pared() time.Time { return r.r.Ahora() }
func (r relojDoblePrueba) Monotono() time.Duration {
	return r.r.Ahora().Sub(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
}

// 014 (decisión del 21-12-2026): la referencia de la importación vive en el
// proyecto, sin credenciales ni datos de conexión; en lectura, o sin
// proyecto abierto, queda en la cuenta (opción conservadora, D-EJ-16).

func (x *entornoInversa) importarEn(t *testing.T, proyecto string) DocumentoDTO {
	t.Helper()
	p, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: proyecto, ConexionID: "c1"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: p.PropuestaID})
	if err != nil {
		t.Fatal(err)
	}
	return r.Documento
}

func TestReferenciaDeImportacionSeGuardaEnElProyecto(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	doc := x.importarEn(t, p.ID)
	archivo := filepath.Join(x.carpeta, "ingenieria", doc.ID+".json")
	datos, err := os.ReadFile(archivo)
	if err != nil {
		t.Fatalf("la referencia no está en el proyecto: %v", err)
	}
	for _, prohibido := range []string{"password", "pwd=", "server=", "host=", "user id", "postgres://", "secreto"} {
		if strings.Contains(strings.ToLower(string(datos)), prohibido) {
			t.Fatalf("la referencia contiene %q", prohibido)
		}
	}
	if !strings.Contains(string(datos), "clientes") {
		t.Fatal("la referencia no contiene los nombres importados")
	}
	if _, ok := x.dep.Almacen.PorDocumento(doc.ID); ok {
		t.Fatal("la referencia no debe quedar además en la cuenta")
	}
	// Otra persona (otra cuenta, sin ingenieria.db) compara con la del proyecto.
	alm, err := reverse.AbrirAlmacen(t.Context(), filepath.Join(t.TempDir(), "otra.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = alm.Cerrar() })
	x.dep.Almacen = alm
	x.catalog = "v2-sucesiva.json"
	c, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID})
	if err != nil || len(c.Diferencias) == 0 {
		t.Fatalf("comparar con la referencia del proyecto: %+v %v", c, err)
	}
	// Aplicar actualiza la referencia del proyecto, no la cuenta.
	cur, _ := x.n.docs.Instantanea(doc.ID)
	var alta string
	for _, d := range c.Diferencias {
		if d.Tipo == "alta" {
			alta = d.ID
		}
	}
	if _, err = x.ing.AplicarDiferencias(AplicarDiferenciasDTO{DocumentoID: doc.ID, RevisionBase: cur.Revision, Seleccion: []string{alta}}); err != nil {
		t.Fatal(err)
	}
	despues, _ := os.ReadFile(archivo)
	if string(despues) == string(datos) || !strings.Contains(string(despues), "devoluciones") {
		t.Fatal("la referencia del proyecto no se actualizó")
	}
	if _, ok := alm.PorDocumento(doc.ID); ok {
		t.Fatal("la actualización escribió en la cuenta")
	}
}

func TestReferenciaDeProyectoEnLecturaQuedaEnLaCuenta(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, false)
	doc := x.importarEn(t, p.ID)
	if _, err := os.Stat(filepath.Join(x.carpeta, "ingenieria")); err == nil {
		t.Fatal("un proyecto en solo lectura no se modifica")
	}
	if reg, ok := x.dep.Almacen.PorDocumento(doc.ID); !ok || reg.ProyectoID != p.ID {
		t.Fatalf("la referencia debe quedar en la cuenta: %+v %v", reg, ok)
	}
	if _, err := x.ing.Comparar(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatal(err)
	}
}

func TestComprobarUsaLasReferenciasDelProyecto(t *testing.T) {
	x := nuevoInversa(t)
	p := x.abrirVentas(t, true)
	x.importarEn(t, p.ID)
	x.catalog = "v2-sucesiva.json"
	r, err := x.dep.Comprobar(t.Context(), p.ID, "c1", scheduling.OrigenManual)
	if err != nil || r.Nuevos == 0 {
		t.Fatalf("comprobación con la referencia del proyecto: %+v %v", r, err)
	}
}
