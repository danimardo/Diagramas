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
