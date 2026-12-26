package services

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"diagramas/internal/policy"
	"diagramas/internal/reverse"
	"diagramas/internal/updates"
	"diagramas/internal/validation"
)

// 016 T041 (RF-073, RF-ACL-073; decisión del promotor del 26-12-2026): los
// trabajos largos se cuentan en la guarda desde que empiezan hasta que
// terminan, fallan o se cancelan.

type trabajosVistos struct {
	g     *policy.Guarda
	mu    sync.Mutex
	serie []int
}

// observarTrabajos conecta una guarda al núcleo y anota cada cambio. Con
// subir, la mínima se eleva en cuanto empieza el primer trabajo.
func observarTrabajos(n *Nucleo, subir bool) *trabajosVistos {
	v := &trabajosVistos{g: policy.NuevaGuarda("1.0.0")}
	n.FijarGuarda(v.g)
	v.g.AlCambiar(func(e policy.Estado) {
		v.mu.Lock()
		v.serie = append(v.serie, e.EnCurso)
		v.mu.Unlock()
		if subir && e.EnCurso > 0 && e.Minima == "" {
			v.g.FijarMinima("9.0.0")
		}
	})
	return v
}

// unTrabajo exige que se haya contado algún trabajo y que no quede ninguno.
func (v *trabajosVistos) unTrabajo(t *testing.T, caso string) {
	t.Helper()
	v.mu.Lock()
	defer v.mu.Unlock()
	if !slices.Contains(v.serie, 1) || v.g.Estado().EnCurso != 0 {
		t.Errorf("%s: serie de trabajos en curso %v, quedan %d", caso, v.serie, v.g.Estado().EnCurso)
	}
	v.serie = nil
}

func TestTrabajoEnCursoExportar(t *testing.T) {
	e := nuevoExportacion(t)
	v := observarTrabajos(e.n, false)
	exportar := func() ProgresoExportacionDTO {
		plan, err := e.s.Planificar(e.solicitud("svg"))
		if err != nil {
			t.Fatal(err)
		}
		tarea, err := e.s.Exportar(ExportarDTO{PlanID: plan.PlanID})
		if err != nil {
			t.Fatal(err)
		}
		return e.esperar(t, tarea.TareaID)
	}
	exportar()
	esperarSinTrabajos(t, v.g)
	v.unTrabajo(t, "exportar")
	// Fallo por archivo (destino existente): también libera.
	exportar()
	esperarSinTrabajos(t, v.g)
	v.unTrabajo(t, "exportar con conflicto")
	// Plan caducado o ya usado: no queda nada contado.
	if _, err := e.s.Exportar(ExportarDTO{PlanID: "no-existe"}); err == nil || v.g.Estado().EnCurso != 0 {
		t.Errorf("plan inexistente: %v", err)
	}
}

func TestTrabajoEnCursoExportarDocumentos(t *testing.T) {
	x := nuevoInversa(t)
	doc := x.importar(t)
	an := analizadorDBML(t)
	s := NuevoImportacion(&Dependencias{Nucleo: x.n, ModeloDBML: an})
	v := observarTrabajos(x.n, false)
	if _, err := s.ExportarDDL(ExportarDDLDTO{DocumentoID: doc.ID, Dialecto: "sqlite", Ruta: filepath.Join(t.TempDir(), "a.sql")}); err != nil {
		t.Fatal(err)
	}
	v.unTrabajo(t, "exportar DDL")
	if _, err := s.ExportarDDL(ExportarDDLDTO{DocumentoID: doc.ID, Dialecto: "sqlite", Ruta: t.TempDir()}); err == nil {
		t.Fatal("escribir sobre una carpeta debía fallar")
	}
	v.unTrabajo(t, "exportar DDL con fallo")
	if _, err := s.ExportarDrawio(ExportarDrawioDTO{DocumentoID: doc.ID, Ruta: filepath.Join(t.TempDir(), "a.drawio")}); err == nil {
		t.Fatal("sin escena debía fallar")
	}
	v.unTrabajo(t, "exportar Draw.io con fallo")
}

func TestTrabajoEnCursoConvertirProyecto(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	v := observarTrabajos(e.n, false)
	if _, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: "relativa"}); err == nil {
		t.Fatal("ruta relativa")
	}
	v.unTrabajo(t, "convertir con fallo")
	// La mínima sube con el trabajo empezado: termina, y el siguiente no empieza.
	v = observarTrabajos(e.n, true)
	q, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: filepath.Join(t.TempDir(), "v.diagramas")})
	if err != nil {
		t.Fatalf("el trabajo en curso debía terminar: %v", err)
	}
	v.unTrabajo(t, "convertir")
	if _, err = e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: q.ID, Destino: filepath.Join(t.TempDir(), "c")}); !validation.Es(err, policy.CodigoRestringido) {
		t.Errorf("trabajo nuevo: %v", err)
	}
	if v.g.Estado().EnCurso != 0 {
		t.Error("un rechazo no cuenta")
	}
}

func TestTrabajoEnCursoCopias(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	v := observarTrabajos(e.n, false)
	c, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	v.unTrabajo(t, "crear copia")
	if _, err = e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: "relativa"}); err == nil {
		t.Fatal("ruta relativa")
	}
	v.unTrabajo(t, "crear copia con fallo")
	if _, err = e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: "relativa"}); err == nil {
		t.Fatal("ruta relativa")
	}
	v.unTrabajo(t, "restaurar con fallo")
	v = observarTrabajos(e.n, true)
	if _, err = e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: filepath.Join(t.TempDir(), "r")}); err != nil {
		t.Fatalf("la restauración en curso debía terminar: %v", err)
	}
	v.unTrabajo(t, "restaurar")
	if _, err = e.c.Copias.Restaurar(RestaurarCopiaDTO{CopiaID: c.ID, Destino: filepath.Join(t.TempDir(), "s")}); !validation.Es(err, policy.CodigoRestringido) {
		t.Errorf("restauración nueva: %v", err)
	}
}

func TestTrabajoEnCursoCopiaAutomatica(t *testing.T) {
	e := nuevo002(t)
	e.n.op.CarpetaDocumentos = t.TempDir()
	p := e.abrirVentas(t, true)
	usb := filepath.Join(t.TempDir(), "usb")
	if err := os.Mkdir(usb, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := e.c.Copias.Configurar(ConfigurarCopiasDTO{ProyectoID: p.ID, Activas: true, Carpeta: usb}); err != nil {
		t.Fatal(err)
	}
	v := observarTrabajos(e.n, false)
	e.pasoCopias(t, 0)
	// Sin cambios no hay copia ni trabajo: la banda no parpadea.
	if len(v.serie) != 0 {
		t.Errorf("sin nada que copiar: %v", v.serie)
	}
	e.cambiarFuente(t, "Table a {\n id int\n}\n")
	e.pasoCopias(t, revisarCopias)
	if lista, err := e.c.Copias.Listar(ProyectoRefDTO{ProyectoID: p.ID}); err != nil || len(lista) != 1 {
		t.Fatalf("copia: %+v %v", lista, err)
	}
	v.unTrabajo(t, "copia automática")
}

func TestTrabajoEnCursoImportarDeBaseDeDatos(t *testing.T) {
	x := nuevoInversa(t)
	leer := x.dep.Leer
	v := observarTrabajos(x.n, false)
	x.dep.Leer = func(context.Context, string, string) (reverse.Fuente, error) {
		return reverse.Fuente{}, os.ErrDeadlineExceeded
	}
	if _, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1"}); err == nil {
		t.Fatal("la lectura debía fallar")
	}
	v.unTrabajo(t, "proponer con fallo")
	x.dep.Leer = leer
	// Explorar es conectar: no cuenta.
	if _, err := x.ing.Explorar(ExplorarInversaDTO{ProyectoID: "p1", ConexionID: "c1"}); err != nil {
		t.Fatal(err)
	}
	if len(v.serie) != 0 {
		t.Errorf("explorar no cuenta: %v", v.serie)
	}
	v = observarTrabajos(x.n, true)
	pr, err := x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1"})
	if err != nil {
		t.Fatalf("la lectura en curso debía terminar: %v", err)
	}
	v.unTrabajo(t, "proponer")
	if _, err = x.ing.Proponer(ProponerInversaDTO{ProyectoID: "p1", ConexionID: "c1"}); !validation.Es(err, policy.CodigoRestringido) {
		t.Errorf("lectura nueva: %v", err)
	}
	// Confirmar en curso: crea el documento aunque la mínima suba entretanto.
	observarTrabajos(x.n, false)
	v = observarTrabajos(x.n, true)
	if _, err = x.ing.Confirmar(ConfirmarInversaDTO{PropuestaID: pr.PropuestaID}); err != nil {
		t.Fatalf("la importación en curso debía terminar: %v", err)
	}
	v.unTrabajo(t, "confirmar")
}

func TestTrabajoEnCursoSimular(t *testing.T) {
	e, dm, pid := entornoMig(t)
	_, m := prepararMig(t, e, pid)
	ref := RefMigracionDTO{ProyectoID: pid, MigracionID: m.ID}
	soltar := make(chan struct{})
	dm.Pausa = func() { <-soltar }
	v := observarTrabajos(e.n, false)
	tarea, err := e.c.Migraciones.Simular(ref)
	if err != nil {
		t.Fatal(err)
	}
	if n := v.g.Estado().EnCurso; n != 1 {
		t.Errorf("simulando: %d en curso", n)
	}
	v.g.FijarMinima("9.0.0")
	// El trabajo en curso se puede cancelar; uno nuevo se rechaza.
	if err = e.c.Migraciones.CancelarSimulacion(tarea); err != nil {
		t.Fatal(err)
	}
	close(soltar)
	dm.esperar(tarea.TareaID)
	esperarSinTrabajos(t, v.g)
	v.unTrabajo(t, "simular y cancelar")
	if _, err = e.c.Migraciones.Simular(ref); !validation.Es(err, policy.CodigoRestringido) {
		t.Errorf("simulación nueva: %v", err)
	}
	// Terminada con normalidad.
	dm.Pausa = nil
	v = observarTrabajos(e.n, false)
	tarea, err = e.c.Migraciones.Simular(ref)
	if err != nil {
		t.Fatal(err)
	}
	dm.esperar(tarea.TareaID)
	esperarSinTrabajos(t, v.g)
	v.unTrabajo(t, "simular")
}

// RF-073: un trabajo real aplaza la instalación mientras dura.
func TestTrabajoEnCursoAplazaLaActualizacion(t *testing.T) {
	_, d, e, _ := actualizacionDePrueba(t)
	p := e.abrirVentas(t, true)
	var durante []updates.Bloqueo
	d.Politica.Guarda().AlCambiar(func(x policy.Estado) {
		if x.EnCurso > 0 {
			durante = bloqueosActualizacion(d)
		}
	})
	if _, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	trabajo := func(b updates.Bloqueo) bool { return b.Tipo == updates.BloqueoTrabajo }
	if !slices.ContainsFunc(durante, trabajo) || slices.ContainsFunc(bloqueosActualizacion(d), trabajo) {
		t.Errorf("bloqueos durante %+v, después %+v", durante, bloqueosActualizacion(d))
	}
}

// esperarSinTrabajos espera a que la tarea en segundo plano libere la guarda.
func esperarSinTrabajos(t *testing.T, g *policy.Guarda) {
	t.Helper()
	for limite := time.Now().Add(10 * time.Second); g.Estado().EnCurso != 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(limite) {
			t.Fatal("el trabajo no se liberó")
		}
	}
}
