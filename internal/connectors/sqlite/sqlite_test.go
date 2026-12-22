package sqlite

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// 013 T009 y T025 (RF-121, CA-121, R2-22): SQLite en solo lectura, sin
// archivos auxiliares, con contenido y fecha intactos.

const esquemaPrueba = `
CREATE TABLE cliente(id INTEGER PRIMARY KEY, nombre TEXT NOT NULL DEFAULT 'sin nombre', correo TEXT UNIQUE);
CREATE TABLE pedido(
  id INTEGER NOT NULL,
  linea INTEGER NOT NULL,
  cliente_id INTEGER REFERENCES cliente(id) ON DELETE CASCADE,
  total NUMERIC(10,2),
  PRIMARY KEY (id, linea)
);
CREATE INDEX ix_pedido_cliente ON pedido(cliente_id, total);
CREATE INDEX ix_expresion ON pedido(total * 2);
CREATE VIEW v_pedidos AS SELECT p.id, c.nombre FROM pedido p JOIN cliente c ON c.id = p.cliente_id;
CREATE TRIGGER tg_pedido AFTER INSERT ON pedido BEGIN SELECT 1; END;
INSERT INTO cliente(id, nombre) VALUES (1, 'Ana');
`

// crear crea una base de prueba con el modo de diario indicado y la cierra.
func crear(t *testing.T, modo string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "externa.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?mode=rwc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "PRAGMA journal_mode="+modo); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), esquemaPrueba); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	// Fecha antigua para detectar cualquier escritura.
	antes := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(ruta, antes, antes); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// foto resume el directorio: nombres, tamaños, fechas y sumas.
func foto(t *testing.T, dir string) []string {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var r []string
	for _, e := range entradas {
		info, err := e.Info()
		if err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		suma := sha256.Sum256(b)
		r = append(r, e.Name()+"|"+info.ModTime().UTC().Format(time.RFC3339Nano)+"|"+hex.EncodeToString(suma[:]))
	}
	sort.Strings(r)
	return r
}

func igual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func conexion(ruta string) connectors.Conexion {
	return connectors.Conexion{ID: "c-sqlite", Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: ruta}}
}

func TestContratoSinCambiosEnElArchivo(t *testing.T) {
	for _, modo := range []string{"DELETE", "WAL"} {
		t.Run(modo, func(t *testing.T) {
			ruta := crear(t, modo)
			antes := foto(t, filepath.Dir(ruta))
			cat := contratotest.Probar(t, Nuevo(), contratotest.Caso{
				Conexion: conexion(ruta),
				Esperado: []string{"main.cliente", "main.pedido", "main.v_pedidos"},
			})
			despues := foto(t, filepath.Dir(ruta))
			if !igual(antes, despues) {
				t.Fatalf("el directorio cambió:\nantes   %v\ndespués %v", antes, despues)
			}
			comprobarCatalogo(t, cat)
		})
	}
}

func comprobarCatalogo(t *testing.T, cat connectors.Catalogo) {
	t.Helper()
	var pedido, vista *connectors.Objeto
	for i := range cat.Objetos {
		switch cat.Objetos[i].Nombre {
		case "pedido":
			pedido = &cat.Objetos[i]
		case "v_pedidos":
			vista = &cat.Objetos[i]
		}
	}
	if pedido == nil || vista == nil || vista.Tipo != connectors.TipoVista || pedido.Tipo != connectors.TipoTabla {
		t.Fatalf("objetos: %+v", cat.Objetos)
	}
	if len(pedido.Columnas) != 4 || pedido.Columnas[3].Tipo != "NUMERIC(10,2)" || !pedido.Columnas[2].Nula || pedido.Columnas[0].Nula {
		t.Fatalf("columnas: %+v", pedido.Columnas)
	}
	var pk, fk bool
	for _, r := range pedido.Restricciones {
		switch r.Tipo {
		case connectors.RestriccionPrimaria:
			pk = len(r.Columnas) == 2 && r.Columnas[0] == "id" && r.Columnas[1] == "linea"
		case connectors.RestriccionForanea:
			fk = r.TablaReferida == "cliente" && r.ColumnasReferidas[0] == "id" && r.AlBorrar == connectors.AccionCascada
		}
	}
	if !pk || !fk {
		t.Fatalf("restricciones: %+v", pedido.Restricciones)
	}
	var ix, expr bool
	for _, i := range pedido.Indices {
		switch i.Nombre {
		case "ix_pedido_cliente":
			ix = !i.Unico && len(i.Columnas) == 2 && i.Columnas[1] == "total"
		case "ix_expresion":
			expr = len(i.Columnas) == 1 && i.Columnas[0] == ""
		}
	}
	if !ix || !expr {
		t.Fatalf("índices: %+v", pedido.Indices)
	}
}

func TestSesionRechazaEscrituras(t *testing.T) {
	ruta := crear(t, "DELETE")
	db, fallo := abrir(ruta)
	if fallo != nil {
		t.Fatal(fallo)
	}
	defer db.Close()
	for _, s := range []string{"CREATE TABLE intrusa(x)", "INSERT INTO cliente(id) VALUES (9)", "PRAGMA user_version=7"} {
		if _, err := db.ExecContext(t.Context(), s); err == nil {
			t.Errorf("la sesión aceptó %q", s)
		}
	}
}

func TestNoSeAbreSiNoPuedeLeerseSinModificar(t *testing.T) {
	t.Run("diario en caliente", func(t *testing.T) {
		ruta := crear(t, "DELETE")
		if err := os.WriteFile(ruta+"-journal", []byte("diario pendiente"), 0o600); err != nil {
			t.Fatal(err)
		}
		antes := foto(t, filepath.Dir(ruta))
		_, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(ruta), nil, connectors.Filtro{})
		contratotest.ComprobarFallo(t, fallo, connectors.ClasePermisos, "")
		if fallo.CodigoBase != CodigoNoSoloLectura {
			t.Fatalf("código: %v", fallo)
		}
		if !igual(antes, foto(t, filepath.Dir(ruta))) {
			t.Fatal("el directorio cambió")
		}
	})
	t.Run("WAL con escritor activo", func(t *testing.T) {
		ruta := crear(t, "WAL")
		escritor, err := sql.Open("sqlite", "file:"+filepath.ToSlash(ruta)+"?mode=rw")
		if err != nil {
			t.Fatal(err)
		}
		defer escritor.Close()
		if _, err := escritor.ExecContext(t.Context(), "INSERT INTO cliente(id, nombre) VALUES (2, 'Bea')"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(ruta + "-wal"); err != nil {
			t.Fatalf("se esperaba un -wal vivo: %v", err)
		}
		_, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(ruta), nil, connectors.Filtro{})
		contratotest.ComprobarFallo(t, fallo, connectors.ClasePermisos, "")
		// Recuperación: al cerrar el escritor, el -wal desaparece y se lee.
		if err := escritor.Close(); err != nil {
			t.Fatal(err)
		}
		if _, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(ruta), nil, connectors.Filtro{}); fallo != nil {
			t.Fatalf("tras cerrar el escritor: %v", fallo)
		}
	})
}

func TestFallosClasificados(t *testing.T) {
	dir := t.TempDir()
	_, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(filepath.Join(dir, "no-existe.db")), nil, connectors.Filtro{})
	contratotest.ComprobarFallo(t, fallo, connectors.ClaseConectividad, "")
	if _, err := os.Stat(filepath.Join(dir, "no-existe.db")); !os.IsNotExist(err) {
		t.Fatal("se creó el archivo")
	}

	texto := filepath.Join(dir, "texto.db")
	if err := os.WriteFile(texto, []byte("no es una base"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, fallo = Nuevo().LeerCatalogo(t.Context(), conexion(texto), nil, connectors.Filtro{})
	contratotest.ComprobarFallo(t, fallo, connectors.ClaseControlador, "")

	_, fallo = Nuevo().Probar(t.Context(), connectors.Conexion{Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: "relativa.db"}}, nil)
	contratotest.ComprobarFallo(t, fallo, connectors.ClaseDesconocido, "")
}

func TestTiempoAgotado(t *testing.T) {
	ruta := crear(t, "DELETE")
	// Plazo ya vencido al crear el contexto: queda cancelado en el acto. Con un
	// plazo de 1 ns y una espera, la cancelación la hace un temporizador que
	// bajo carga puede no haber corrido todavía y la lectura acaba bien.
	ctx, cancelar := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancelar()
	_, fallo := Nuevo().LeerCatalogo(ctx, conexion(ruta), nil, connectors.Filtro{})
	contratotest.ComprobarFallo(t, fallo, connectors.ClaseTiempoDeEspera, "")
}

func TestFiltroDeEsquemas(t *testing.T) {
	ruta := crear(t, "DELETE")
	cat, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(ruta), nil, connectors.Filtro{Esquemas: []string{"otro"}})
	if fallo != nil || len(cat.Objetos) != 0 {
		t.Fatalf("filtro: %v %+v", fallo, cat.Objetos)
	}
}

// 013 ampliación (D-EJ-04): definiciones de vistas y triggers, y partes que
// SQLite no ofrece anotadas como no soportadas, sin tocar el archivo.
func TestCatalogoAmpliado(t *testing.T) {
	ruta := crear(t, "delete")
	antes := foto(t, filepath.Dir(ruta))
	cat, fallo := Nuevo().LeerCatalogo(t.Context(), conexion(ruta), nil, connectors.Filtro{})
	if fallo != nil {
		t.Fatal(fallo)
	}
	var vista *connectors.Objeto
	for i := range cat.Objetos {
		if cat.Objetos[i].Nombre == "v_pedidos" {
			vista = &cat.Objetos[i]
		}
	}
	if vista == nil || !strings.Contains(vista.Definicion, "JOIN cliente") || vista.Materializada {
		t.Fatalf("vista sin definición: %+v", vista)
	}
	if len(cat.Triggers) != 1 || cat.Triggers[0].Nombre != "tg_pedido" || cat.Triggers[0].Tabla != "pedido" ||
		!strings.Contains(cat.Triggers[0].Definicion, "AFTER INSERT") {
		t.Fatalf("triggers: %+v", cat.Triggers)
	}
	no := map[string]string{}
	for _, p := range cat.PartesNoLeidas {
		no[p.Parte] = p.Motivo
	}
	for _, parte := range []string{connectors.ParteRutinas, connectors.ParteSecuencias, connectors.ParteDependencias, connectors.ParteMaterializadas} {
		if no[parte] != connectors.MotivoNoSoportado {
			t.Errorf("%s debería ser no soportada: %v", parte, no)
		}
	}
	if _, ok := no[connectors.ParteTriggers]; ok {
		t.Errorf("los triggers sí se leen: %v", no)
	}
	if !slices.Equal(antes, foto(t, filepath.Dir(ruta))) {
		t.Fatal("la lectura modificó el directorio")
	}
}
