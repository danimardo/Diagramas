//go:build bases && windows

package odbc

import (
	"os"
	"regexp"
	"slices"
	"testing"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
	"diagramas/tests/bases"
)

// 013 T013 con controladores ODBC instalados en el equipo y bases reales
// (TST-006). El controlador «SQL Server» viene con Windows; el de MySQL es
// el instalado por la persona. Si falta, la prueba se salta con su motivo.

func TestMain(m *testing.M) {
	codigo := m.Run()
	bases.Terminar()
	os.Exit(codigo)
}

var escritura = regexp.MustCompile(`(?i)\b(insert|update|delete|merge|create|alter|drop|truncate|grant|revoke|into)\b`)

func probar(t *testing.T, b *bases.Base, controlador string, filtro string, sentencias func() []string) {
	t.Helper()
	cx := connectors.Conexion{ID: "odbc", Motor: connectors.MotorODBC, Parametros: connectors.Parametros{
		Controlador: controlador, Servidor: b.Host, Puerto: b.Puerto, Base: b.NombreBase, Usuario: b.Escritor.Nombre,
	}}
	if _, f := Nuevo().Probar(t.Context(), cx, connectors.NuevoSecreto(b.Escritor.Contrasena)); f != nil {
		switch f.Clase {
		case connectors.ClaseControlador:
			t.Skipf("controlador %q no disponible: %v", controlador, f)
		case connectors.ClaseTLS:
			t.Skipf("el controlador %q exige TLS con este método de autenticación y la base de prueba no lo ofrece: %v", controlador, f)
		}
	}
	cat := contratotest.Probar(t, Nuevo(), contratotest.Caso{
		Conexion: cx, Secreto: connectors.NuevoSecreto(b.Escritor.Contrasena),
		Filtro:   connectors.Filtro{Esquemas: []string{filtro}},
		Esperado: []string{filtro + ".cliente", filtro + ".pedido", filtro + ".v_pedidos"},
	})
	for _, parte := range []string{connectors.ParteRutinas, connectors.ParteTriggers, connectors.ParteSecuencias,
		connectors.ParteMaterializadas, connectors.ParteDependencias, connectors.ParteDefiniciones} {
		if !slices.Contains(cat.PartesNoLeidas, connectors.ParteNoLeida{Parte: parte, Motivo: connectors.MotivoNoSoportado}) {
			t.Errorf("%s debería ser no soportada en ODBC: %v", parte, cat.PartesNoLeidas)
		}
	}
	var pedido *connectors.Objeto
	for i := range cat.Objetos {
		if cat.Objetos[i].Nombre == "pedido" {
			pedido = &cat.Objetos[i]
		}
	}
	if pedido == nil || len(pedido.Columnas) != 4 {
		t.Fatalf("pedido: %+v", pedido)
	}
	var pk, fk bool
	for _, r := range pedido.Restricciones {
		pk = pk || r.Tipo == connectors.RestriccionPrimaria && slices.Equal(r.Columnas, []string{"id", "linea"})
		fk = fk || r.Tipo == connectors.RestriccionForanea && r.TablaReferida == "cliente" && r.AlBorrar == connectors.AccionCascada
	}
	if !pk || !fk {
		t.Errorf("restricciones: %+v", pedido.Restricciones)
	}
	malo := "Mala-" + bases.Contrasena()
	_, f := Nuevo().Probar(t.Context(), cx, connectors.NuevoSecreto(malo))
	contratotest.ComprobarFallo(t, f, connectors.ClaseCredencialesRechazadas, malo)
	if sentencias != nil {
		todas := sentencias()
		for _, s := range todas {
			if escritura.MatchString(s) {
				t.Errorf("sentencia con escritura enviada por el controlador: %q", s)
			}
		}
		t.Logf("monitor: %d sentencias del escritor, ninguna de escritura", len(todas))
	}
}

func TestODBCConSQLServer(t *testing.T) {
	b := bases.SQLServer(t)
	probar(t, b, "SQL Server", "ventas", func() []string { return b.SentenciasSQLServer(t) })
}

func TestODBCConMySQL(t *testing.T) {
	b := bases.MySQL(t)
	probar(t, b, "MySQL ODBC 8.0 Unicode Driver", "prueba", func() []string { return b.SentenciasMySQL(t, "escritor") })
}
