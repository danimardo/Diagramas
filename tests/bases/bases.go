//go:build bases

// Package bases prepara las bases locales desechables de TST-006 para 013
// (T003): PostgreSQL, SQL Server, MySQL y MariaDB en contenedores Docker con
// versión fijada, publicados solo en 127.0.0.1, con contraseñas generadas en
// cada ejecución, un esquema sintético, un usuario con escritura, uno de
// solo lectura y uno sin permisos, y un monitor de sentencias por motor.
//
// Se compila solo con la etiqueta `bases` (`wails3 task test:bases`). Con
// DIAGRAMAS_BASES=omitir las pruebas se saltan; si Docker no responde y no
// se ha pedido saltarlas, fallan con un mensaje claro. Los contenedores se
// eliminan al terminar (Terminar en TestMain y, ante una caída, Ryuk).
package bases

import (
	"bufio"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/microsoft/go-mssqldb"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
)

// VariableOmitir salta las pruebas con bases si vale «omitir».
const VariableOmitir = "DIAGRAMAS_BASES"

// Imágenes fijadas (docs/versiones.md, TST-006).
const (
	ImagenPostgres  = "postgres:18-alpine"
	ImagenSQLServer = "mcr.microsoft.com/mssql/server:2022-latest"
	ImagenMySQL     = "mysql:8.4"
	ImagenMariaDB   = "mariadb:11.8"
)

// Usuario de prueba con su contraseña generada.
type Usuario struct {
	Nombre     string
	Contrasena string
}

// Base es una base desechable en marcha.
type Base struct {
	Motor       string
	Imagen      string
	Host        string
	Puerto      int
	NombreBase  string
	Escritor    Usuario
	Lector      Usuario
	SinPermisos Usuario
	Bloqueado   Usuario
	admin       Usuario
	ctr         testcontainers.Container
	db          *sql.DB
}

var (
	mu      sync.Mutex
	activas = map[string]*Base{}
)

// Ryuk, el recolector de testcontainers, no arranca en Docker Desktop para
// Windows (el contenedor pasa a «removing»). Se desactiva y la limpieza la
// hace Terminar; ante una caída del proceso, Limpiar elimina los
// contenedores con la etiqueta de esta suite.
func init() {
	if os.Getenv("TESTCONTAINERS_RYUK_DISABLED") == "" {
		_ = os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true")
	}
}

// EtiquetaSuite marca los contenedores de esta suite.
const EtiquetaSuite = "diagramas.suite"

// Contrasena genera una contraseña aleatoria válida para los cuatro motores.
func Contrasena() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return "Aa1-" + hex.EncodeToString(b)
}

// Requerir salta la prueba si se pidió o falla si Docker no está.
func Requerir(t *testing.T) {
	t.Helper()
	if os.Getenv(VariableOmitir) == "omitir" {
		t.Skip("pruebas con bases omitidas por " + VariableOmitir + "=omitir")
	}
	proveedor, err := testcontainers.ProviderDefault.GetProvider()
	if err == nil {
		defer proveedor.Close()
		err = proveedor.Health(context.Background())
	}
	if err != nil {
		t.Fatalf("Docker no responde (%v). Arranque Docker Desktop o defina %s=omitir para saltar estas pruebas.", err, VariableOmitir)
	}
}

func soloLocal(puerto string) testcontainers.CustomizeRequestOption {
	return testcontainers.WithHostConfigModifier(func(hc *container.HostConfig) {
		hc.PortBindings = network.PortMap{
			network.MustParsePort(puerto): {{HostIP: netip.MustParseAddr("127.0.0.1"), HostPort: ""}},
		}
	})
}

func arrancar(t *testing.T, b *Base, puerto string, opciones ...testcontainers.ContainerCustomizer) {
	t.Helper()
	ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancelar()
	opciones = append(opciones, testcontainers.WithExposedPorts(puerto), soloLocal(puerto),
		testcontainers.WithLabels(map[string]string{EtiquetaSuite: "013"}))
	ctr, err := testcontainers.Run(ctx, b.Imagen, opciones...)
	b.ctr = ctr
	if err != nil {
		_ = testcontainers.TerminateContainer(ctr)
		t.Fatalf("arrancar %s: %v", b.Imagen, err)
	}
	p, err := ctr.MappedPort(ctx, puerto)
	if err != nil {
		t.Fatal(err)
	}
	b.Host = "127.0.0.1"
	b.Puerto = int(p.Num())
}

// esperar abre la conexión de administración hasta que responda.
func (b *Base) esperar(t *testing.T, driver, dsn string) {
	t.Helper()
	limite := time.Now().Add(4 * time.Minute)
	for {
		db, err := sql.Open(driver, dsn)
		if err == nil {
			ctx, cancelar := context.WithTimeout(context.Background(), 5*time.Second)
			err = db.PingContext(ctx)
			cancelar()
			if err == nil {
				b.db = db
				return
			}
			_ = db.Close()
		}
		if time.Now().After(limite) {
			t.Fatalf("%s no responde: %v", b.Motor, err)
		}
		time.Sleep(time.Second)
	}
}

// Ejecutar ejecuta sentencias de preparación como administrador. Solo para
// la base desechable de la prueba.
func (b *Base) Ejecutar(t *testing.T, sentencias ...string) {
	t.Helper()
	for _, s := range sentencias {
		if _, err := b.db.ExecContext(context.Background(), s); err != nil {
			t.Fatalf("%s: preparación fallida en %.60q: %v", b.Motor, s, err)
		}
	}
}

// Admin devuelve la conexión de administración (solo pruebas).
func (b *Base) Admin() *sql.DB { return b.db }

func compartida(t *testing.T, motor string, crear func(*testing.T) *Base) *Base {
	t.Helper()
	Requerir(t)
	mu.Lock()
	defer mu.Unlock()
	if b, ok := activas[motor]; ok {
		return b
	}
	b := crear(t)
	activas[motor] = b
	return b
}

// Terminar detiene y elimina los contenedores creados por este proceso.
func Terminar() {
	mu.Lock()
	defer mu.Unlock()
	for motor, b := range activas {
		if b.db != nil {
			_ = b.db.Close()
		}
		if err := testcontainers.TerminateContainer(b.ctr); err != nil {
			fmt.Fprintf(os.Stderr, "no se pudo eliminar el contenedor de %s: %v\n", motor, err)
		}
		delete(activas, motor)
	}
}

func usuarios(b *Base) {
	b.Escritor = Usuario{"escritor", Contrasena()}
	b.Lector = Usuario{"lector", Contrasena()}
	b.SinPermisos = Usuario{"sinpermisos", Contrasena()}
	b.Bloqueado = Usuario{"bloqueado", Contrasena()}
}

// --- PostgreSQL ---------------------------------------------------------------

// Postgres arranca (una vez por proceso) PostgreSQL con log_statement=all.
func Postgres(t *testing.T) *Base {
	t.Helper()
	return compartida(t, "postgres", func(t *testing.T) *Base {
		t.Helper()
		b := &Base{Motor: "postgres", Imagen: ImagenPostgres, NombreBase: "prueba", admin: Usuario{"postgres", Contrasena()}}
		usuarios(b)
		arrancar(t, b, "5432/tcp",
			testcontainers.WithEnv(map[string]string{"POSTGRES_PASSWORD": b.admin.Contrasena, "POSTGRES_DB": b.NombreBase}),
			testcontainers.WithCmd("postgres", "-c", "log_statement=all", "-c", "log_line_prefix=%u|"),
		)
		b.esperar(t, "pgx", b.URLPostgres(b.admin))
		b.Ejecutar(t,
			`CREATE SCHEMA ventas`,
			`CREATE TABLE ventas.cliente(id int PRIMARY KEY, nombre text NOT NULL DEFAULT 'sin nombre', correo text UNIQUE)`,
			`CREATE TABLE ventas.pedido(id int NOT NULL, linea int NOT NULL, cliente_id int REFERENCES ventas.cliente(id) ON DELETE CASCADE, total numeric(10,2), PRIMARY KEY (id, linea))`,
			`CREATE INDEX ix_pedido_cliente ON ventas.pedido(cliente_id, total)`,
			`CREATE VIEW ventas.v_pedidos AS SELECT p.id, c.nombre FROM ventas.pedido p JOIN ventas.cliente c ON c.id = p.cliente_id`,
			`CREATE MATERIALIZED VIEW ventas.mv_totales AS SELECT cliente_id, sum(total) AS total FROM ventas.pedido GROUP BY cliente_id`,
			`CREATE FUNCTION ventas.doble(x int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x * 2'`,
			`CREATE PROCEDURE ventas.limpiar() LANGUAGE sql AS 'SELECT 1'`,
			`CREATE FUNCTION ventas.tg_auditar() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END'`,
			`CREATE TRIGGER tg_pedido BEFORE INSERT ON ventas.pedido FOR EACH ROW EXECUTE FUNCTION ventas.tg_auditar()`,
			`CREATE SEQUENCE ventas.sec_pedido`,
			`INSERT INTO ventas.cliente(id, nombre) VALUES (1, 'Ana')`,
			`REVOKE CONNECT ON DATABASE prueba FROM PUBLIC`,
			`CREATE ROLE escritor LOGIN PASSWORD '`+b.Escritor.Contrasena+`'`,
			`GRANT CONNECT ON DATABASE prueba TO escritor`,
			`GRANT ALL ON SCHEMA ventas TO escritor`,
			`GRANT ALL ON ALL TABLES IN SCHEMA ventas TO escritor`,
			`CREATE ROLE lector LOGIN PASSWORD '`+b.Lector.Contrasena+`'`,
			`GRANT CONNECT ON DATABASE prueba TO lector`,
			`GRANT USAGE ON SCHEMA ventas TO lector`,
			`GRANT SELECT ON ALL TABLES IN SCHEMA ventas TO lector`,
			`CREATE ROLE sinpermisos LOGIN PASSWORD '`+b.SinPermisos.Contrasena+`'`,
			`CREATE ROLE bloqueado NOLOGIN PASSWORD '`+b.Bloqueado.Contrasena+`'`,
		)
		return b
	})
}

// URLPostgres devuelve la URL de administración (solo pruebas).
func (b *Base) URLPostgres(u Usuario) string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable", u.Nombre, url.QueryEscape(u.Contrasena), b.Host, b.Puerto, b.NombreBase)
}

var prefijoPostgres = regexp.MustCompile(`^([a-z_]*)\|(LOG|ERROR|STATEMENT|FATAL|DETAIL|HINT):\s+(.*)$`)

// SentenciasPostgres devuelve las sentencias registradas para el usuario.
func (b *Base) SentenciasPostgres(t *testing.T, usuario string) []string {
	t.Helper()
	r, err := b.ctr.Logs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var sentencias []string
	actual := -1
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 1<<20), 1<<24)
	for s.Scan() {
		linea := s.Text()
		m := prefijoPostgres.FindStringSubmatch(linea)
		if m == nil {
			if actual >= 0 {
				sentencias[actual] += "\n" + linea
			}
			continue
		}
		actual = -1
		if m[1] != usuario {
			continue
		}
		texto := m[3]
		switch {
		case strings.HasPrefix(texto, "statement: "):
			texto = strings.TrimPrefix(texto, "statement: ")
		case strings.HasPrefix(texto, "execute "):
			_, texto, _ = strings.Cut(texto, ": ")
		default:
			continue
		}
		sentencias = append(sentencias, texto)
		actual = len(sentencias) - 1
	}
	return sentencias
}

// --- MySQL y MariaDB ---------------------------------------------------------

// MySQL arranca MySQL 8.4 con el registro general.
func MySQL(t *testing.T) *Base {
	t.Helper()
	return compartida(t, "mysql", func(t *testing.T) *Base {
		t.Helper()
		return mysqlComun(t, "mysql", ImagenMySQL)
	})
}

// MariaDB arranca MariaDB 11.8 con el registro general.
func MariaDB(t *testing.T) *Base {
	t.Helper()
	return compartida(t, "mariadb", func(t *testing.T) *Base {
		t.Helper()
		return mysqlComun(t, "mariadb", ImagenMariaDB)
	})
}

func mysqlComun(t *testing.T, motor, imagen string) *Base {
	t.Helper()
	b := &Base{Motor: motor, Imagen: imagen, NombreBase: "prueba", admin: Usuario{"root", Contrasena()}}
	usuarios(b)
	env := map[string]string{"MYSQL_ROOT_PASSWORD": b.admin.Contrasena, "MYSQL_DATABASE": b.NombreBase}
	if motor == "mariadb" {
		env = map[string]string{"MARIADB_ROOT_PASSWORD": b.admin.Contrasena, "MARIADB_DATABASE": b.NombreBase}
	}
	arrancar(t, b, "3306/tcp", testcontainers.WithEnv(env),
		testcontainers.WithCmdArgs("--general-log=1", "--general-log-file=/tmp/general.log"))
	b.esperar(t, "mysql", fmt.Sprintf("root:%s@tcp(%s:%d)/%s", b.admin.Contrasena, b.Host, b.Puerto, b.NombreBase))
	bloquear := `ALTER USER 'bloqueado'@'%' ACCOUNT LOCK`
	if motor == "mariadb" {
		b.Ejecutar(t, `CREATE SEQUENCE prueba.sec_pedido`)
	}
	b.Ejecutar(t,
		`CREATE TABLE prueba.cliente(id int PRIMARY KEY, nombre varchar(80) NOT NULL DEFAULT 'sin nombre', correo varchar(120) UNIQUE)`,
		`CREATE TABLE prueba.pedido(id int NOT NULL, linea int NOT NULL, cliente_id int, total decimal(10,2), PRIMARY KEY (id, linea), CONSTRAINT fk_cliente FOREIGN KEY (cliente_id) REFERENCES prueba.cliente(id) ON DELETE CASCADE)`,
		`CREATE INDEX ix_pedido_cliente ON prueba.pedido(cliente_id, total)`,
		`CREATE VIEW prueba.v_pedidos AS SELECT p.id, c.nombre FROM prueba.pedido p JOIN prueba.cliente c ON c.id = p.cliente_id`,
		`CREATE FUNCTION prueba.doble(x INT) RETURNS INT DETERMINISTIC RETURN x * 2`,
		`CREATE PROCEDURE prueba.limpiar() SELECT 1`,
		`CREATE TRIGGER prueba.tg_pedido BEFORE INSERT ON prueba.pedido FOR EACH ROW SET NEW.total = IFNULL(NEW.total, 0)`,
		`INSERT INTO prueba.cliente(id, nombre) VALUES (1, 'Ana')`,
		`CREATE USER 'escritor'@'%' IDENTIFIED BY '`+b.Escritor.Contrasena+`'`,
		`GRANT ALL ON prueba.* TO 'escritor'@'%'`,
		`CREATE USER 'lector'@'%' IDENTIFIED BY '`+b.Lector.Contrasena+`'`,
		`GRANT SELECT, SHOW VIEW ON prueba.* TO 'lector'@'%'`,
		`CREATE USER 'sinpermisos'@'%' IDENTIFIED BY '`+b.SinPermisos.Contrasena+`'`,
		`CREATE USER 'bloqueado'@'%' IDENTIFIED BY '`+b.Bloqueado.Contrasena+`'`,
		bloquear,
	)
	if motor == "mysql" {
		// MySQL oculta el texto de las rutinas ajenas sin SHOW_ROUTINE.
		b.Ejecutar(t, `GRANT SHOW_ROUTINE ON *.* TO 'escritor'@'%'`)
	}
	return b
}

// lineaGeneral admite los prefijos de MySQL (instante ISO) y de MariaDB
// («261220  0:30:59», fecha y hora con la hora de una cifra).
var lineaGeneral = regexp.MustCompile(`^(?:\d{6}\s+\d{1,2}:\d{2}:\d{2}\s+|\S+\s+)?(\d+)\s+(Connect|Query|Quit|Init DB|Execute|Prepare|Close stmt|Field List|Statistics|Ping)\t?(.*)$`)

// SentenciasMySQL devuelve las sentencias del registro general del usuario.
func (b *Base) SentenciasMySQL(t *testing.T, usuario string) []string {
	t.Helper()
	r, err := b.ctr.CopyFileFromContainer(context.Background(), "/tmp/general.log")
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	texto, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	hilos := map[string]bool{}
	var sentencias []string
	actual := -1
	for linea := range strings.SplitSeq(string(texto), "\n") {
		linea = strings.TrimRight(linea, "\r")
		m := lineaGeneral.FindStringSubmatch(strings.TrimSpace(linea))
		if m == nil {
			if actual >= 0 && linea != "" {
				sentencias[actual] += "\n" + linea
			}
			continue
		}
		actual = -1
		hilo, orden, resto := m[1], m[2], strings.TrimSpace(m[3])
		switch orden {
		case "Connect":
			if strings.HasPrefix(resto, usuario+"@") {
				hilos[hilo] = true
			}
		case "Query", "Execute", "Prepare":
			if hilos[hilo] {
				sentencias = append(sentencias, resto)
				actual = len(sentencias) - 1
			}
		}
	}
	return sentencias
}

// --- SQL Server ----------------------------------------------------------------

// SQLServer arranca SQL Server 2022 con una sesión de Extended Events que
// registra los lotes y llamadas del usuario escritor.
func SQLServer(t *testing.T) *Base {
	t.Helper()
	return compartida(t, "sqlserver", func(t *testing.T) *Base {
		t.Helper()
		b := &Base{Motor: "sqlserver", Imagen: ImagenSQLServer, NombreBase: "prueba", admin: Usuario{"sa", Contrasena()}}
		usuarios(b)
		arrancar(t, b, "1433/tcp", testcontainers.WithEnv(map[string]string{
			"ACCEPT_EULA": "Y", "MSSQL_SA_PASSWORD": b.admin.Contrasena, "MSSQL_PID": "Developer",
		}))
		b.esperar(t, "sqlserver", b.URLSQLServer(b.admin, "master"))
		b.Ejecutar(t, `CREATE DATABASE prueba`)
		for _, u := range []Usuario{b.Escritor, b.Lector, b.SinPermisos, b.Bloqueado} {
			b.Ejecutar(t, `CREATE LOGIN `+u.Nombre+` WITH PASSWORD = '`+u.Contrasena+`', CHECK_POLICY = OFF`)
		}
		b.Ejecutar(t,
			`ALTER LOGIN bloqueado DISABLE`,
			`CREATE EVENT SESSION monitor013 ON SERVER
			 ADD EVENT sqlserver.sql_batch_completed(ACTION(sqlserver.server_principal_name) WHERE sqlserver.server_principal_name = N'escritor'),
			 ADD EVENT sqlserver.rpc_completed(ACTION(sqlserver.server_principal_name) WHERE sqlserver.server_principal_name = N'escritor')
			 ADD TARGET package0.ring_buffer(SET max_memory = 65536, max_events_limit = 0)
			 WITH (MAX_DISPATCH_LATENCY = 1 SECONDS)`,
			`ALTER EVENT SESSION monitor013 ON SERVER STATE = START`,
		)
		_ = b.db.Close()
		b.esperar(t, "sqlserver", b.URLSQLServer(b.admin, "prueba"))
		b.Ejecutar(t,
			`CREATE SCHEMA ventas`,
			`CREATE TABLE ventas.cliente(id int PRIMARY KEY, nombre nvarchar(80) NOT NULL DEFAULT N'sin nombre', correo nvarchar(120) CONSTRAINT uq_correo UNIQUE)`,
			`CREATE TABLE ventas.pedido(id int NOT NULL, linea int NOT NULL, cliente_id int, total decimal(10,2), CONSTRAINT pk_pedido PRIMARY KEY (id, linea), CONSTRAINT fk_cliente FOREIGN KEY (cliente_id) REFERENCES ventas.cliente(id) ON DELETE CASCADE)`,
			`CREATE INDEX ix_pedido_cliente ON ventas.pedido(cliente_id, total)`,
			`CREATE VIEW ventas.v_pedidos AS SELECT p.id, c.nombre FROM ventas.pedido p JOIN ventas.cliente c ON c.id = p.cliente_id`,
			`CREATE FUNCTION ventas.doble(@x int) RETURNS int AS BEGIN RETURN @x * 2; END`,
			`CREATE PROCEDURE ventas.limpiar AS SELECT 1 AS uno`,
			`CREATE TRIGGER ventas.tg_pedido ON ventas.pedido AFTER INSERT AS BEGIN SET NOCOUNT ON; END`,
			`CREATE SEQUENCE ventas.sec_pedido AS int START WITH 1`,
			`INSERT INTO ventas.cliente(id, nombre) VALUES (1, N'Ana')`,
			`CREATE USER escritor FOR LOGIN escritor`,
			`ALTER ROLE db_owner ADD MEMBER escritor`,
			`CREATE USER lector FOR LOGIN lector`,
			`ALTER ROLE db_datareader ADD MEMBER lector`,
		)
		return b
	})
}

// URLSQLServer devuelve la URL de administración (solo pruebas).
func (b *Base) URLSQLServer(u Usuario, base string) string {
	q := url.Values{"database": {base}, "encrypt": {"disable"}}
	return (&url.URL{Scheme: "sqlserver", User: url.UserPassword(u.Nombre, u.Contrasena),
		Host: b.Host + ":" + strconv.Itoa(b.Puerto), RawQuery: q.Encode()}).String()
}

type eventosXE struct {
	Eventos []struct {
		Nombre string `xml:"name,attr"`
		Datos  []struct {
			Nombre string `xml:"name,attr"`
			Valor  string `xml:"value"`
		} `xml:"data"`
	} `xml:"event"`
}

// SentenciasSQLServer devuelve los lotes y llamadas registrados del escritor.
func (b *Base) SentenciasSQLServer(t *testing.T) []string {
	t.Helper()
	time.Sleep(3 * time.Second) // MAX_DISPATCH_LATENCY
	var texto string
	err := b.db.QueryRowContext(context.Background(), `SELECT CAST(t.target_data AS nvarchar(max))
		FROM sys.dm_xe_session_targets AS t JOIN sys.dm_xe_sessions AS s ON s.address = t.event_session_address
		WHERE s.name = N'monitor013' AND t.target_name = N'ring_buffer'`).Scan(&texto)
	if err != nil {
		t.Fatal(err)
	}
	var ev eventosXE
	if err := xml.Unmarshal([]byte(texto), &ev); err != nil {
		t.Fatal(err)
	}
	var sentencias []string
	for _, e := range ev.Eventos {
		for _, d := range e.Datos {
			if d.Nombre == "batch_text" || d.Nombre == "statement" {
				sentencias = append(sentencias, d.Valor)
			}
		}
	}
	return sentencias
}

// --- Catálogo grande (T014) ----------------------------------------------------

// CrearTablas crea n tablas con 8 columnas y una clave foránea encadenada
// en el esquema o base `masivo`.
func (b *Base) CrearTablas(t *testing.T, n int) {
	t.Helper()
	esquema := "masivo"
	switch b.Motor {
	case "mysql", "mariadb":
		b.Ejecutar(t, `CREATE DATABASE IF NOT EXISTS masivo`, `GRANT ALL ON masivo.* TO 'escritor'@'%'`)
	default:
		b.Ejecutar(t, `CREATE SCHEMA masivo`)
		if b.Motor == "postgres" {
			b.Ejecutar(t, `GRANT USAGE ON SCHEMA masivo TO escritor`)
		}
	}
	for i := range n {
		fk := ""
		if i > 0 {
			fk = fmt.Sprintf(", ref int REFERENCES %s.t%04d(id)", esquema, i-1)
		}
		b.Ejecutar(t, fmt.Sprintf(`CREATE TABLE %s.t%04d(id int PRIMARY KEY, a varchar(40), c decimal(10,2), d int, e varchar(10), f int, g int%s)`, esquema, i, fk))
	}
	if b.Motor == "postgres" {
		b.Ejecutar(t, `GRANT SELECT ON ALL TABLES IN SCHEMA masivo TO escritor`)
	}
}
