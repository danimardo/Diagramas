//go:build bases

package bases

import (
	"net"
	"regexp"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// Motor describe la prueba común de un conector contra su base desechable
// (CA-121, CA-123, quickstart escenarios 1, 3 y 8).
type Motor struct {
	Base     *Base
	Conector connectors.Conector
	// Conexion devuelve la conexión para el usuario indicado.
	Conexion func(u Usuario) connectors.Conexion
	Esquema  string
	// Sentencias devuelve lo que registró el monitor para el escritor.
	Sentencias func(t *testing.T) []string
	// Sesion son las sentencias que el controlador envía por su cuenta.
	Sesion []*regexp.Regexp
	// Prefijo de los identificadores del motor en el conjunto fijo.
	Prefijo string
	// Clases esperadas para el usuario bloqueado y el sin permisos.
	Bloqueado, SinPermisos connectors.Clase
	// Ampliado es lo que debe aparecer de la ampliación de 013 (D-EJ-04).
	Ampliado Ampliado
}

// Ampliado describe lo esperado de rutinas, triggers, secuencias,
// vistas materializadas, dependencias y definiciones del esquema sintético.
type Ampliado struct {
	// Rutinas son los nombres que deben empezar por estos prefijos.
	Rutinas []string
	// Triggers son los nombres esperados sobre la tabla pedido.
	Triggers []string
	// Secuencias son los nombres esperados.
	Secuencias []string
	// Materializada es la vista materializada esperada, si el motor la tiene.
	Materializada string
	// DepVista indica que v_pedidos debe depender de pedido y cliente.
	DepVista bool
	// NoSoportadas son las partes que el motor no ofrece.
	NoSoportadas []string
	// SinDefinicionLector indica que un lector sin permiso de definición
	// recibe la parte «definiciones» como no leída por permisos.
	SinDefinicionLector bool
}

var escritura = regexp.MustCompile(`(?i)\b(insert|update|delete|merge|create|alter|drop|truncate|grant|revoke|into)\b`)

func normalizar(s string) string {
	var b strings.Builder
	for linea := range strings.SplitSeq(s, "\n") {
		if i := strings.Index(linea, "--"); i >= 0 {
			linea = linea[:i]
		}
		b.WriteString(linea)
		b.WriteByte(' ')
	}
	return strings.TrimRight(strings.Join(strings.Fields(b.String()), " "), "; ")
}

// PuertoCerrado devuelve un puerto local sin escucha.
func PuertoCerrado(t *testing.T) int {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dir, ok := l.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatal("dirección no TCP")
	}
	p := dir.Port
	_ = l.Close()
	return p
}

// ProbarMotor ejecuta la batería común.
func ProbarMotor(t *testing.T, m Motor) {
	t.Helper()
	t.Run("contrato y monitor con usuario con escritura", func(t *testing.T) {
		t.Helper()
		filtro := connectors.Filtro{Esquemas: []string{m.Esquema}}
		cat := contratotest.Probar(t, m.Conector, contratotest.Caso{
			Conexion: m.Conexion(m.Base.Escritor),
			Secreto:  connectors.NuevoSecreto(m.Base.Escritor.Contrasena),
			Filtro:   filtro,
			Esperado: []string{m.Esquema + ".cliente", m.Esquema + ".pedido", m.Esquema + ".v_pedidos"},
		})
		ComprobarEsquemaSintetico(t, cat, m.Esquema)
		ComprobarAmpliado(t, cat, m.Esquema, m.Ampliado)

		permitidas := map[string]bool{}
		for _, id := range connectors.Consultas() {
			if strings.HasPrefix(id.String(), m.Prefijo+"/") {
				permitidas[normalizar(connectors.TextoDe(id))] = true
			}
		}
		sentencias := m.Sentencias(t)
		if len(sentencias) == 0 {
			t.Fatal("el monitor no registró ninguna sentencia")
		}
		vistas := 0
		for _, s := range sentencias {
			n := normalizar(s)
			if permitidas[n] {
				vistas++
				continue
			}
			if slices.ContainsFunc(m.Sesion, func(r *regexp.Regexp) bool { return r.MatchString(n) }) {
				if escritura.MatchString(n) {
					t.Errorf("sentencia de sesión con escritura: %q", n)
				}
				continue
			}
			t.Errorf("sentencia fuera del conjunto fijo: %q", n)
		}
		if vistas == 0 {
			t.Error("el monitor no registró consultas del conjunto fijo")
		}
		t.Logf("monitor: %d sentencias del escritor, %d del conjunto fijo", len(sentencias), vistas)
	})

	t.Run("lector", func(t *testing.T) {
		t.Helper()
		_, f := m.Conector.LeerCatalogo(t.Context(), m.Conexion(m.Base.Lector), connectors.NuevoSecreto(m.Base.Lector.Contrasena),
			connectors.Filtro{Esquemas: []string{m.Esquema}})
		if f != nil {
			t.Fatalf("lector: %v", f)
		}
	})
	if m.Ampliado.SinDefinicionLector {
		t.Run("lector sin permiso de definición", func(t *testing.T) {
			t.Helper()
			cat, f := m.Conector.LeerCatalogo(t.Context(), m.Conexion(m.Base.Lector), connectors.NuevoSecreto(m.Base.Lector.Contrasena),
				connectors.Filtro{Esquemas: []string{m.Esquema}})
			if f != nil {
				t.Fatalf("lector: %v", f)
			}
			if !slices.Contains(cat.PartesNoLeidas, connectors.ParteNoLeida{Parte: connectors.ParteDefiniciones, Motivo: string(connectors.ClasePermisos)}) {
				t.Errorf("sin la parte «definiciones» no leída por permisos: %v", cat.PartesNoLeidas)
			}
		})
	}

	t.Run("credencial errónea y recuperación", func(t *testing.T) {
		t.Helper()
		malo := "Mala-" + Contrasena()
		_, f := m.Conector.Probar(t.Context(), m.Conexion(m.Base.Escritor), connectors.NuevoSecreto(malo))
		contratotest.ComprobarFallo(t, f, connectors.ClaseCredencialesRechazadas, malo)
		if _, f := m.Conector.Probar(t.Context(), m.Conexion(m.Base.Escritor), connectors.NuevoSecreto(m.Base.Escritor.Contrasena)); f != nil {
			t.Fatalf("recuperación: %v", f)
		}
	})

	t.Run("cuenta bloqueada", func(t *testing.T) {
		t.Helper()
		_, f := m.Conector.Probar(t.Context(), m.Conexion(m.Base.Bloqueado), connectors.NuevoSecreto(m.Base.Bloqueado.Contrasena))
		contratotest.ComprobarFallo(t, f, m.Bloqueado, m.Base.Bloqueado.Contrasena)
	})

	t.Run("sin permisos", func(t *testing.T) {
		t.Helper()
		_, f := m.Conector.LeerCatalogo(t.Context(), m.Conexion(m.Base.SinPermisos), connectors.NuevoSecreto(m.Base.SinPermisos.Contrasena),
			connectors.Filtro{})
		contratotest.ComprobarFallo(t, f, m.SinPermisos, m.Base.SinPermisos.Contrasena)
	})

	t.Run("servidor caído", func(t *testing.T) {
		t.Helper()
		c := m.Conexion(m.Base.Escritor)
		c.Parametros.Puerto = PuertoCerrado(t)
		_, f := m.Conector.Probar(t.Context(), c, connectors.NuevoSecreto(m.Base.Escritor.Contrasena))
		contratotest.ComprobarFallo(t, f, connectors.ClaseConectividad, m.Base.Escritor.Contrasena)
	})
}

// ComprobarEsquemaSintetico revisa el detalle del esquema de prueba.
func ComprobarEsquemaSintetico(t *testing.T, cat connectors.Catalogo, esquema string) {
	t.Helper()
	var pedido, vista *connectors.Objeto
	for i := range cat.Objetos {
		o := &cat.Objetos[i]
		if o.Esquema != esquema {
			continue
		}
		switch o.Nombre {
		case "pedido":
			pedido = o
		case "v_pedidos":
			vista = o
		}
	}
	if pedido == nil || vista == nil || vista.Tipo != connectors.TipoVista {
		t.Fatalf("objetos: %+v", cat.Objetos)
	}
	if len(pedido.Columnas) != 4 || pedido.Columnas[0].Nombre != "id" || !pedido.Columnas[2].Nula || pedido.Columnas[0].Nula {
		t.Errorf("columnas: %+v", pedido.Columnas)
	}
	var pk, fk bool
	for _, r := range pedido.Restricciones {
		switch r.Tipo {
		case connectors.RestriccionPrimaria:
			pk = slices.Equal(r.Columnas, []string{"id", "linea"})
		case connectors.RestriccionForanea:
			fk = r.TablaReferida == "cliente" && slices.Equal(r.ColumnasReferidas, []string{"id"}) && r.AlBorrar == connectors.AccionCascada
		}
	}
	if !pk || !fk {
		t.Errorf("restricciones: %+v", pedido.Restricciones)
	}
	ix := slices.ContainsFunc(pedido.Indices, func(i connectors.Indice) bool {
		return i.Nombre == "ix_pedido_cliente" && slices.Equal(i.Columnas, []string{"cliente_id", "total"})
	})
	if !ix {
		t.Errorf("índices: %+v", pedido.Indices)
	}
}

// ComprobarAmpliado revisa la ampliación de 013 sobre el esquema sintético.
func ComprobarAmpliado(t *testing.T, cat connectors.Catalogo, esquema string, a Ampliado) {
	t.Helper()
	nombres := func(n int, f func(i int) (string, string)) []string {
		var r []string
		for i := range n {
			if e, nombre := f(i); e == esquema {
				r = append(r, nombre)
			}
		}
		return r
	}
	rut := nombres(len(cat.Rutinas), func(i int) (string, string) { return cat.Rutinas[i].Esquema, cat.Rutinas[i].Nombre })
	for _, p := range a.Rutinas {
		if !slices.ContainsFunc(rut, func(n string) bool { return strings.HasPrefix(n, p) }) {
			t.Errorf("falta la rutina %s en %v", p, rut)
		}
	}
	for _, r := range cat.Rutinas {
		if r.Esquema == esquema && r.Definicion == "" && !slices.Contains(a.NoSoportadas, "definiciones") && !a.SinDefinicionLector {
			t.Errorf("rutina %s sin definición", r.Nombre)
		}
	}
	tr := nombres(len(cat.Triggers), func(i int) (string, string) { return cat.Triggers[i].Esquema, cat.Triggers[i].Nombre })
	for _, n := range a.Triggers {
		if !slices.Contains(tr, n) {
			t.Errorf("falta el trigger %s en %v", n, tr)
		}
	}
	for _, g := range cat.Triggers {
		if g.Esquema == esquema && g.Tabla != "pedido" {
			t.Errorf("trigger sobre %s", g.Tabla)
		}
	}
	sec := nombres(len(cat.Secuencias), func(i int) (string, string) { return cat.Secuencias[i].Esquema, cat.Secuencias[i].Nombre })
	if !slices.Equal(sec, a.Secuencias) {
		t.Errorf("secuencias %v, esperadas %v", sec, a.Secuencias)
	}
	for _, o := range cat.Objetos {
		if o.Esquema != esquema {
			continue
		}
		if o.Nombre == "v_pedidos" && (o.Definicion == "" || !strings.Contains(strings.ToLower(o.Definicion), "select")) && !a.SinDefinicionLector {
			t.Errorf("vista sin definición: %q", o.Definicion)
		}
		if o.Materializada != (o.Nombre == a.Materializada && a.Materializada != "") {
			t.Errorf("%s: materializada=%v", o.Nombre, o.Materializada)
		}
	}
	if a.DepVista {
		var destinos []string
		for _, d := range cat.Dependencias {
			if d.Origen.Esquema == esquema && d.Origen.Nombre == "v_pedidos" {
				destinos = append(destinos, d.Destino.Nombre)
			}
		}
		slices.Sort(destinos)
		if !slices.Equal(destinos, []string{"cliente", "pedido"}) {
			t.Errorf("dependencias de v_pedidos: %v", destinos)
		}
	} else if len(cat.Dependencias) != 0 {
		t.Errorf("dependencias inesperadas: %v", cat.Dependencias)
	}
	no := map[string]string{}
	for _, p := range cat.PartesNoLeidas {
		no[p.Parte] = p.Motivo
	}
	for _, p := range a.NoSoportadas {
		if no[p] != connectors.MotivoNoSoportado {
			t.Errorf("%s debería ser no soportada: %v", p, no)
		}
	}
	for p, m := range no {
		if m == connectors.MotivoNoSoportado && !slices.Contains(a.NoSoportadas, p) {
			t.Errorf("%s no soportada sin esperarlo", p)
		}
	}
}
