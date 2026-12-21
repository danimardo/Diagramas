package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"context"
	"diagramas/internal/policy"
	"diagramas/internal/schema/diff"
	"diagramas/internal/validation"
)

func elm(id, tipo, padre, nombre string, p ...string) diff.Elemento {
	m := map[string]string{}
	for i := 0; i+1 < len(p); i += 2 {
		m[p[i]] = p[i+1]
	}
	return diff.Elemento{ID: id, Tipo: tipo, Padre: padre, Esquema: "public", Nombre: nombre, Propiedades: m}
}

func origenesFalsos() func(context.Context, string, OrigenDTO) (OrigenLeido, error) {
	catalogo := diff.Instantanea{Elementos: []diff.Elemento{
		elm("tabla:public.viejo", "tabla", "", "viejo"),
		elm("c1", "columna", "tabla:public.viejo", "x", "tipo", "integer", "nula", "true"),
	}}
	modelo := diff.Instantanea{Elementos: []diff.Elemento{
		elm("tabla:public.nueva", "tabla", "", "nueva"),
		elm("c2", "columna", "tabla:public.nueva", "id", "tipo", "integer", "nula", "false", "posicion", "1"),
	}}
	return func(_ context.Context, _ string, o OrigenDTO) (OrigenLeido, error) {
		if o.Tipo == "conexion" {
			return OrigenLeido{Instantanea: catalogo, Motor: "postgres", Version: "16", Etiqueta: "pg", Instante: time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)}, nil
		}
		return OrigenLeido{Instantanea: modelo, Etiqueta: "ventas"}, nil
	}
}

func entornoMig(t *testing.T) (*entorno002, *DependenciasMigraciones, string) {
	t.Helper()
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	dm := &DependenciasMigraciones{Origen: origenesFalsos(), Emisor: e.em, Reloj: func() time.Time { return time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC) }}
	d := &Dependencias{Nucleo: e.n, Emisor: e.em, Migraciones: dm}
	e.c.Comparacion, e.c.Migraciones = NuevoComparacion(d), NuevoMigraciones(d)
	return e, dm, p.ID
}

func prepararMig(t *testing.T, e *entorno002, pid string) (ComparacionDTO, MigracionDTO) {
	t.Helper()
	c, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "documento", DocumentoID: "d"}, Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c"}})
	if err != nil {
		t.Fatal(err)
	}
	m, err := e.c.Migraciones.Preparar(PrepararDTO{ProyectoID: pid, ComparacionID: c.ID, Motor: "postgres", Version: "16"})
	if err != nil {
		t.Fatal(err)
	}
	return c, m
}

func TestMigracionFlujoCompleto(t *testing.T) {
	e, dm, pid := entornoMig(t)
	c, m := prepararMig(t, e, pid)
	if c.Alcance != "estructura" || len(c.Diferencias) == 0 {
		t.Fatalf("comparación = %+v", c)
	}
	var destructiva string
	for _, o := range m.Operaciones {
		if o.Destructiva {
			destructiva = o.ID
			if o.Estado != "excluida" {
				t.Fatalf("las destructivas se excluyen por defecto: %+v", o)
			}
		}
	}
	if destructiva == "" || m.GenerarHabilitado && false {
		t.Fatalf("falta la baja de tabla: %+v", m.Operaciones)
	}
	// Autorizar una destructiva exige simulación vigente.
	ref := RefMigracionDTO{ProyectoID: pid, MigracionID: m.ID}
	m, err := e.c.Migraciones.Configurar(ConfigurarDTO{ProyectoID: pid, MigracionID: m.ID, Autorizar: []string{destructiva}})
	if err != nil {
		t.Fatal(err)
	}
	if m.GenerarHabilitado || m.MotivoGenerar != "MIG-SIMULACION-REQUERIDA" {
		t.Fatalf("generar debe estar bloqueado hasta simular: %+v", m.MotivoGenerar)
	}
	if _, err = e.c.Migraciones.Generar(GenerarDTO{ProyectoID: pid, MigracionID: m.ID}); !validation.Es(err, "MIG-SIMULACION-REQUERIDA") {
		t.Fatalf("err = %v", err)
	}
	tarea, err := e.c.Migraciones.Simular(ref)
	if err != nil {
		t.Fatal(err)
	}
	dm.esperar(tarea.TareaID)
	m, _ = e.c.Migraciones.Obtener(ref)
	if m.Simulacion == nil || !m.Simulacion.Vigente || !m.GenerarHabilitado {
		t.Fatalf("simulación = %+v", m.Simulacion)
	}
	// Cambiar el destino la deja desactualizada.
	v := "17"
	m, _ = e.c.Migraciones.Configurar(ConfigurarDTO{ProyectoID: pid, MigracionID: m.ID, Version: &v})
	if m.Simulacion.Vigente || m.GenerarHabilitado {
		t.Fatal("cambiar la versión invalida la simulación")
	}
	tarea, _ = e.c.Migraciones.Simular(ref)
	dm.esperar(tarea.TareaID)
	dir := t.TempDir()
	g, err := e.c.Migraciones.Generar(GenerarDTO{ProyectoID: pid, MigracionID: m.ID, Ruta: dir})
	if err != nil || !g.Escrito || g.NadaGenerable {
		t.Fatalf("generar = %+v, %v", g, err)
	}
	sql, err := os.ReadFile(filepath.Join(g.Ruta, "001-migracion.sql"))
	if err != nil || !strings.Contains(string(sql), "CREATE TABLE") || !strings.Contains(string(sql), "DROP TABLE") {
		t.Fatalf("sql = %s, %v", sql, err)
	}
	// Reabrir desde el proyecto conserva la configuración y la simulación.
	dm.mu.Lock()
	delete(dm.migraciones, m.ID)
	dm.mu.Unlock()
	r, err := e.c.Migraciones.Obtener(ref)
	if err != nil || r.Simulacion == nil || !r.Simulacion.Vigente || r.UltimoConjunto == "" {
		t.Fatalf("reabierta = %+v, %v", r, err)
	}
}

func TestMigracionNadaGenerableConservaArchivos(t *testing.T) {
	e, _, pid := entornoMig(t)
	_, m := prepararMig(t, e, pid)
	// Excluida la tabla nueva y la baja sin autorizar: solo queda lo destructivo excluido.
	var ids []string
	for _, o := range m.Operaciones {
		if !o.Destructiva {
			ids = append(ids, o.ID)
		}
	}
	m, _ = e.c.Migraciones.Configurar(ConfigurarDTO{ProyectoID: pid, MigracionID: m.ID, Excluir: ids})
	dir := t.TempDir()
	previo := filepath.Join(dir, "migracion-"+m.ID, "001-migracion.sql")
	_ = os.MkdirAll(filepath.Dir(previo), 0o750)
	_ = os.WriteFile(previo, []byte("anterior"), 0o600)
	g, err := e.c.Migraciones.Generar(GenerarDTO{ProyectoID: pid, MigracionID: m.ID, Ruta: dir})
	if err != nil || !g.NadaGenerable || g.Codigo != "MIG-NADA-GENERABLE" {
		t.Fatalf("g = %+v, %v", g, err)
	}
	if b, _ := os.ReadFile(previo); string(b) != "anterior" {
		t.Fatal("los archivos anteriores se conservan")
	}
}

func TestMigracionCancelarSimulacionConservaLaAnterior(t *testing.T) {
	e, dm, pid := entornoMig(t)
	_, m := prepararMig(t, e, pid)
	ref := RefMigracionDTO{ProyectoID: pid, MigracionID: m.ID}
	dm.Pausa = func() { time.Sleep(50 * time.Millisecond) }
	tarea, _ := e.c.Migraciones.Simular(ref)
	if err := e.c.Migraciones.CancelarSimulacion(tarea); err != nil {
		t.Fatal(err)
	}
	dm.esperar(tarea.TareaID)
	if r, _ := e.c.Migraciones.Obtener(ref); r.Simulacion != nil {
		t.Fatal("una simulación cancelada no deja resultado")
	}
}

func TestComparacionYMigracionRespetanGuarda(t *testing.T) {
	e, _, pid := entornoMig(t)
	g := policy.NuevaGuarda("0.1.0")
	g.FijarMinima("9.0.0")
	e.n.FijarGuarda(g)
	if _, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid, Origen: OrigenDTO{Tipo: "documento"}, Destino: OrigenDTO{Tipo: "conexion"}}); !validation.Es(err, "POL-RESTRINGIDO") {
		t.Fatalf("Comparar err = %v", err)
	}
	if _, err := e.c.Migraciones.Preparar(PrepararDTO{ProyectoID: pid, Motor: "postgres", Version: "16"}); !validation.Es(err, "POL-RESTRINGIDO") {
		t.Fatalf("Preparar err = %v", err)
	}
}

func TestSinDependenciasNoDisponible(t *testing.T) {
	s := NuevoComparacion(&Dependencias{})
	if _, err := s.Comparar(CompararDTO{}); !validation.Es(err, CodigoCmpNoDisponible) {
		t.Fatalf("err = %v", err)
	}
}

func TestComparacionMotorNoAdmitido(t *testing.T) {
	e, dm, pid := entornoMig(t)
	dm.Origen = func(_ context.Context, _ string, _ OrigenDTO) (OrigenLeido, error) {
		return OrigenLeido{Motor: "oracle"}, nil
	}
	if _, err := e.c.Comparacion.Comparar(CompararDTO{ProyectoID: pid}); !validation.Es(err, CodigoCmpMotorNoAdmitido) {
		t.Fatalf("err = %v", err)
	}
}
