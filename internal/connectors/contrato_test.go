package connectors_test

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"diagramas/internal/connectors"
	"diagramas/internal/connectors/contratotest"
)

// 013 T006 (RF-121, CA-121): contrato de Conector y único punto de ejecución.

// doble es un conector en memoria que cumple el contrato.
type doble struct{ falla *connectors.Fallo }

func (doble) Motor() connectors.Motor { return connectors.MotorSQLite }

func (d doble) Probar(ctx context.Context, _ connectors.Conexion, _ *connectors.Secreto) (connectors.InfoServidor, *connectors.Fallo) {
	if err := ctx.Err(); err != nil {
		return connectors.InfoServidor{}, connectors.FalloDeContexto(err)
	}
	if d.falla != nil {
		return connectors.InfoServidor{}, d.falla
	}
	return connectors.InfoServidor{Motor: connectors.MotorSQLite, Version: "3.54.1", Admitida: true}, nil
}

func (d doble) LeerCatalogo(ctx context.Context, c connectors.Conexion, s *connectors.Secreto, f connectors.Filtro) (connectors.Catalogo, *connectors.Fallo) {
	info, fallo := d.Probar(ctx, c, s)
	if fallo != nil {
		return connectors.Catalogo{}, fallo
	}
	cat := connectors.NuevoArmador(connectors.MotorSQLite, info.Version, f)
	cat.Objeto("main", "pedido", connectors.TipoTabla)
	cat.Columna("main", "pedido", connectors.Columna{Nombre: "id", Posicion: 1, Tipo: "INTEGER"})
	cat.Columna("main", "pedido", connectors.Columna{Nombre: "cliente_id", Posicion: 2, Tipo: "INTEGER", Nula: true})
	cat.Objeto("main", "cliente", connectors.TipoTabla)
	cat.Columna("main", "cliente", connectors.Columna{Nombre: "id", Posicion: 1, Tipo: "INTEGER"})
	cat.Restriccion("main", "pedido", "pk_pedido", connectors.RestriccionPrimaria, 1, "id", "", "", "", "", "")
	cat.Restriccion("main", "pedido", "fk_cliente", connectors.RestriccionForanea, 1, "cliente_id", "main", "cliente", "id", "NO ACTION", "CASCADE")
	return cat.Catalogo(), nil
}

func TestContratoConDoble(t *testing.T) {
	contratotest.Probar(t, doble{}, contratotest.Caso{
		Conexion: connectors.Conexion{ID: "c1", Motor: connectors.MotorSQLite, Parametros: connectors.Parametros{Ruta: "x.db"}},
		Secreto:  connectors.NuevoSecreto("secreto-sembrado-123"),
		Esperado: []string{"main.cliente", "main.pedido"},
	})
}

func TestContratoDetectaFalloConSecreto(t *testing.T) {
	// El contrato rechaza un fallo cuyo texto contiene el secreto sembrado.
	f := connectors.NuevoFallo(connectors.ClaseConectividad, "X1")
	if strings.Contains(f.Error(), "secreto") {
		t.Fatal("un fallo construido sin texto no puede contener el secreto")
	}
	if !contratotest.SinSecreto("CON-CONECTIVIDAD (codigo=X1)", "secreto-sembrado-123") {
		t.Fatal("falso positivo")
	}
	if contratotest.SinSecreto("fallo secreto-sembrado-123", "secreto-sembrado-123") {
		t.Fatal("no detecta el secreto")
	}
}

func TestPoliticaPorClase(t *testing.T) {
	casos := map[connectors.Clase]connectors.Politica{
		connectors.ClaseConectividad:           {Reintentar: true},
		connectors.ClaseTiempoDeEspera:         {Reintentar: true},
		connectors.ClaseCredencialesRechazadas: {Suspender: true},
		connectors.ClaseCuentaBloqueada:        {Suspender: true},
		connectors.ClaseTLS:                    {AccionPersona: true},
		connectors.ClaseControlador:            {AccionPersona: true},
		connectors.ClaseVersionNoAdmitida:      {AccionPersona: true},
		connectors.ClasePermisos:               {AccionPersona: true},
		connectors.ClaseDesconocido:            {Notificar: true},
	}
	for clase, esperada := range casos {
		if got := connectors.PoliticaDe(clase); got != esperada {
			t.Errorf("%s: %+v, esperada %+v", clase, got, esperada)
		}
	}
	if got := connectors.PoliticaDe("inventada"); got != (connectors.Politica{Notificar: true}) {
		t.Errorf("una clase sin traducción es desconocida: %+v", got)
	}
	if len(connectors.Clases()) != len(casos) {
		t.Fatalf("clases de RF-123: %v", connectors.Clases())
	}
}

func TestFalloSoloConCodigos(t *testing.T) {
	f := connectors.NuevoFallo(connectors.ClaseControlador, "IM002").ConParametro("controlador", "ODBC Driver 99")
	if f.Codigo() != "CON-CONTROLADOR" {
		t.Fatalf("código: %s", f.Codigo())
	}
	if got := f.Error(); got != "CON-CONTROLADOR (codigo=IM002, controlador=ODBC Driver 99)" {
		t.Fatalf("texto: %q", got)
	}
}

func TestSecretoSeBorraYNoSeImprime(t *testing.T) {
	s := connectors.NuevoSecreto("contraseña-ñ")
	for _, v := range []string{s.String(), s.GoString()} {
		if strings.Contains(v, "contraseña") {
			t.Fatalf("el secreto se imprime: %q", v)
		}
	}
	if s.Valor() != "contraseña-ñ" {
		t.Fatal("valor")
	}
	s.Borrar()
	if s.Valor() != "" || !s.Vacio() {
		t.Fatal("el secreto sigue en memoria")
	}
	var nulo *connectors.Secreto
	if !nulo.Vacio() || nulo.Valor() != "" {
		t.Fatal("secreto nulo")
	}
}

// --- RF-121: único punto de ejecución ---------------------------------------

// metodosDeEjecucion son los métodos de database/sql y de los controladores
// que envían texto al servidor.
var metodosDeEjecucion = map[string]bool{
	"Query": true, "QueryContext": true, "QueryRow": true, "QueryRowContext": true,
	"Exec": true, "ExecContext": true, "Prepare": true, "PrepareContext": true,
	"SendBatch": true, "CopyFrom": true,
}

// sentenciaSQL reconoce un literal que empieza como una sentencia SQL.
var sentenciaSQL = regexp.MustCompile(`(?is)^\s*(select|with|insert|update|delete|merge|create|alter|drop|truncate|grant|revoke|exec|execute|call|set|pragma|attach|detach|vacuum|reindex|begin|commit|rollback|use|declare|copy|load|lock|kill|shutdown|replace|analyze)\b`)

func archivosGo(t *testing.T) []string {
	t.Helper()
	var rutas []string
	err := filepath.WalkDir(".", func(ruta string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(ruta, ".go") && !strings.HasSuffix(ruta, "_test.go") {
			rutas = append(rutas, ruta)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(rutas) == 0 {
		t.Fatal("sin archivos")
	}
	return rutas
}

func TestUnicoPuntoDeEjecucion(t *testing.T) {
	fset := token.NewFileSet()
	puntos := 0
	for _, ruta := range archivosGo(t) {
		if strings.HasPrefix(filepath.ToSlash(ruta), "contratotest/") {
			continue
		}
		f, err := parser.ParseFile(fset, ruta, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range f.Decls {
			fn, _ := decl.(*ast.FuncDecl)
			ast.Inspect(decl, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.CallExpr:
					sel, ok := x.Fun.(*ast.SelectorExpr)
					if !ok || !metodosDeEjecucion[sel.Sel.Name] {
						return true
					}
					if filepath.ToSlash(ruta) == "consultas.go" && fn != nil && fn.Name.Name == "Consultar" {
						puntos++
						return true
					}
					t.Errorf("%s: llamada a %s fuera de connectors.Consultar", fset.Position(x.Pos()), sel.Sel.Name)
				case *ast.BasicLit:
					if x.Kind == token.STRING && sentenciaSQL.MatchString(strings.Trim(x.Value, "`\"")) {
						t.Errorf("%s: texto SQL en el código: %s", fset.Position(x.Pos()), x.Value)
					}
				}
				return true
			})
		}
	}
	if puntos != 1 {
		t.Fatalf("debe haber exactamente un punto de ejecución, hay %d", puntos)
	}
}

func TestConsultarSoloAceptaIdentificadores(t *testing.T) {
	// La firma de Consultar recibe un IDConsulta, un tipo sin campos
	// exportados: no hay forma de pasarle texto SQL desde fuera del paquete.
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "consultas.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	encontrada := false
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Consultar" {
			continue
		}
		encontrada = true
		var tipos []string
		for _, p := range fn.Type.Params.List {
			switch tp := p.Type.(type) {
			case *ast.Ident:
				tipos = append(tipos, tp.Name)
			case *ast.SelectorExpr:
				tipos = append(tipos, tp.Sel.Name)
			case *ast.Ellipsis:
				tipos = append(tipos, "...")
			}
		}
		if strings.Join(tipos, ",") != "Context,Consultor,IDConsulta,..." {
			t.Fatalf("firma de Consultar: %v", tipos)
		}
	}
	if !encontrada {
		t.Fatal("falta Consultar")
	}
	var id connectors.IDConsulta
	if _, err := connectors.Consultar(context.Background(), nil, id); err == nil {
		t.Fatal("un identificador vacío no puede ejecutarse")
	}
}

// --- D-013-2: conjunto fijo de consultas -------------------------------------

var prohibidas = regexp.MustCompile(`(?i)\b(insert|update|delete|merge|create|alter|drop|truncate|grant|revoke|exec|execute|call|attach|detach|vacuum|reindex|replace|into|lock|load|copy|set|declare|begin|commit|rollback|kill|shutdown|nextval|setval|pg_sleep|pg_terminate_backend|pg_cancel_backend|xp_\w+|sp_\w+|openrowset|opendatasource|openquery|load_file|outfile|dumpfile|sleep|benchmark)\b`)

func TestConsultasRegistradasYDeLectura(t *testing.T) {
	contrato, err := os.ReadFile(filepath.Join("..", "..", "specs", "013-conectores", "contracts", "consultas.md"))
	if err != nil {
		t.Fatal(err)
	}
	ids := connectors.Consultas()
	if len(ids) < 16 {
		t.Fatalf("conjunto incompleto: %d", len(ids))
	}
	vistos := map[string]bool{}
	for _, id := range ids {
		texto := connectors.TextoDe(id)
		if texto == "" {
			t.Errorf("%s sin texto incrustado", id)
			continue
		}
		vistos[id.String()] = true
		sinComentarios := quitarComentarios(texto)
		if !regexp.MustCompile(`(?is)^\s*(select|with)\b`).MatchString(sinComentarios) {
			t.Errorf("%s no empieza por SELECT o WITH", id)
		}
		if strings.Contains(strings.TrimRight(strings.TrimSpace(sinComentarios), ";"), ";") {
			t.Errorf("%s contiene más de una sentencia", id)
		}
		if m := prohibidas.FindString(sinComentarios); m != "" {
			t.Errorf("%s contiene una palabra no admitida: %s", id, m)
		}
		if !strings.Contains(string(contrato), "`"+id.String()+"`") {
			t.Errorf("%s no figura en contracts/consultas.md", id)
		}
	}
	incrustadas, err := connectors.ArchivosIncrustados()
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range incrustadas {
		if !vistos[nombre] {
			t.Errorf("consulta incrustada sin identificador: %s", nombre)
		}
	}
}

func quitarComentarios(s string) string {
	var b strings.Builder
	for linea := range strings.SplitSeq(s, "\n") {
		if i := strings.Index(linea, "--"); i >= 0 {
			linea = linea[:i]
		}
		b.WriteString(linea)
		b.WriteByte('\n')
	}
	return b.String()
}
