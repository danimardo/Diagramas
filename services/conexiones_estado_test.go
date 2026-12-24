package services

import (
	"context"
	"testing"
	"time"

	"diagramas/internal/connectors"
	"diagramas/internal/reverse"
	"diagramas/internal/scheduling"
)

// 013 T032: estado de la conexión para la interfaz (reintento pendiente,
// suspensión al reabrir y lectura en curso) y «Comprobar ahora» (RF-CRED-05).

func estadoDe(t *testing.T, p *pruebaConexiones, id string) (ConexionEstadoEventoDTO, bool) {
	t.Helper()
	for _, e := range p.s.Estados("A") {
		if e.ConexionID == id {
			return e, true
		}
	}
	return ConexionEstadoEventoDTO{}, false
}

func TestEstadosReintentoPendiente(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	red := &conRed{conectorFalso: p.falso, caida: true}
	p.d.Conexiones.Conectores = map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: red}
	p.d.Conexiones.Reloj = p.reloj
	id := conexionDePrueba(t, p, sembradoServicio)
	if _, hay := estadoDe(t, p, id); hay {
		t.Fatal("sin lecturas no hay estado")
	}
	_ = leerProgramada(t, p, id)
	e, _ := estadoDe(t, p, id)
	quiere := p.reloj.Ahora().Add(time.Minute).UTC().Format(time.RFC3339)
	if e.ClaseFallo != "conectividad" || e.Intento != 1 || e.Intentos != 3 || e.Proximo != quiere || e.Suspendida || e.EnCurso {
		t.Fatalf("primer fallo: %+v", e)
	}
	avanzarYProcesar(p, time.Minute)
	if e, _ = estadoDe(t, p, id); e.Intento != 2 || e.Intentos != 3 {
		t.Fatalf("tras el primer reintento: %+v", e)
	}
	red.caida = false
	avanzarYProcesar(p, 5*time.Minute)
	if _, hay := estadoDe(t, p, id); hay {
		t.Fatal("el éxito retira el estado de fallo")
	}
}

func TestEstadosSuspensionAlReabrir(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	id := conexionDePrueba(t, p, "mala")
	_ = leerProgramada(t, p, id)
	// Otra ejecución de la aplicación con la misma biblioteca.
	p.d.Conexiones = &DependenciasConexiones{Biblioteca: p.d.Conexiones.Biblioteca, Credenciales: p.d.Conexiones.Credenciales,
		Conectores: p.d.Conexiones.Conectores}
	e, hay := estadoDe(t, p, id)
	if !hay || !e.Suspendida || e.ClaseFallo != "credenciales-rechazadas" || e.Proximo != "" {
		t.Fatalf("al reabrir: %v %+v", hay, e)
	}
	if n := p.falso.envios(); n != 1 {
		t.Fatalf("consultar el estado no envía credenciales: %d", n)
	}
}

// bloqueado retiene la lectura hasta que se cierre soltar.
type bloqueado struct {
	*conectorFalso
	dentro, soltar chan struct{}
}

func (b *bloqueado) LeerCatalogo(ctx context.Context, cx connectors.Conexion, s *connectors.Secreto, f connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	b.dentro <- struct{}{}
	<-b.soltar
	return b.conectorFalso.LeerCatalogo(ctx, cx, s, f)
}

func TestEstadosLecturaEnCurso(t *testing.T) {
	p := nuevaPruebaConexiones(t)
	lento := &bloqueado{conectorFalso: p.falso, dentro: make(chan struct{}), soltar: make(chan struct{})}
	p.d.Conexiones.Conectores = map[connectors.Motor]connectors.Conector{connectors.MotorPostgres: lento}
	id := conexionDePrueba(t, p, sembradoServicio)
	fin := make(chan error)
	go func() {
		_, err := LeerFuenteConexiones(p.d)(t.Context(), "A", id)
		fin <- err
	}()
	<-lento.dentro
	if e, _ := estadoDe(t, p, id); !e.EnCurso {
		t.Fatalf("en curso: %+v", e)
	}
	close(lento.soltar)
	if err := <-fin; err != nil {
		t.Fatal(err)
	}
	if _, hay := estadoDe(t, p, id); hay {
		t.Fatal("al terminar no queda estado")
	}
}

func TestComprobarAhora(t *testing.T) {
	x := nuevoInversa(t)
	x.importar(t)
	p := nuevaPruebaConexiones(t)
	p.d.Ingenieria = x.dep
	x.dep.Emisor = p.em
	leidas := 0
	leer := x.dep.Leer
	x.dep.Leer = func(ctx context.Context, pr, c string) (reverse.Fuente, error) {
		leidas++
		return leer(ctx, pr, c)
	}
	cat := p.s.Categorias()[0].ID
	nueva := func(id string) {
		if _, err := p.s.Guardar(ConexionDTO{ID: id, Nombre: "Ventas " + id, Ambito: "global", Motor: "postgres", CategoriaID: cat,
			Parametros: ParametrosDTO{Servidor: "db.local", Base: "ventas", Usuario: "lector"}}); err != nil {
			t.Fatal(err)
		}
	}
	// Sin importaciones de la conexión se lee igualmente, sin comparar.
	nueva("sin-importar")
	r, err := p.s.ComprobarAhora("p1", "sin-importar")
	if err != nil || r.Comparada || leidas != 1 {
		t.Fatalf("sin importaciones: %+v %v lecturas=%d", r, err, leidas)
	}
	// Con importación se compara y el turno programado sigue pendiente (RF-CRED-05).
	nueva("c1")
	x.catalog = "v2-sucesiva.json"
	pr := x.dep.programador()
	if err = pr.Registrar(scheduling.Programacion{ProyectoID: "p1", ConexionID: "c1", AlAbrir: true}, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if n := len(pr.ProyectoAbierto("p1")); n != 1 {
		t.Fatalf("al abrir: %d", n)
	}
	r, err = p.s.ComprobarAhora("p1", "c1")
	if err != nil || !r.Comparada || r.Nuevos == 0 {
		t.Fatalf("comparada: %+v %v", r, err)
	}
	if !pr.Estado("c1", "p1").Pendiente {
		t.Fatal("la comprobación manual consumió el turno ordinario")
	}
	if _, err := p.s.ComprobarAhora("", "c1"); codigoDe(err) != "CON-NO-VALIDA" {
		t.Fatalf("sin proyecto: %v", err)
	}
	if _, err := p.s.ComprobarAhora("p1", "no-existe"); codigoDe(err) != "CON-NO-ENCONTRADA" {
		t.Fatalf("inexistente: %v", err)
	}
	x.catalog = "no-existe.json"
	if _, err := p.s.ComprobarAhora("p1", "c1"); err == nil {
		t.Fatal("se esperaba el fallo de la lectura")
	}
}
