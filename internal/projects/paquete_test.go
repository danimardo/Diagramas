package projects

import (
	"archive/zip"
	"bytes"
	"hash/crc32"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/validation"
)

// 002 T013 y T036 (RF-097, CA-097): el paquete se valida antes de extraer
// nada, con los topes de D-002-2.

const hostiles = "../../tests/fixtures/proyectos/hostiles/"

type ent struct {
	nombre string
	datos  []byte
	modo   fs.FileMode
}

var manifiestoMinimo = []byte(`{"formato":1,"producto":"0.1.0","proyecto":{"id":"5f0c7a52-3f7e-4c1e-9a55-0c6f4d2a9b11","nombre":"P"},"documentos":[],"vistas":[]}`)

func zipDe(tb testing.TB, entradas ...ent) []byte {
	tb.Helper()
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, e := range entradas {
		h := &zip.FileHeader{Name: e.nombre, Method: zip.Deflate}
		if e.modo != 0 {
			h.SetMode(e.modo)
		}
		f, err := w.CreateHeader(h)
		if err != nil {
			tb.Fatal(err)
		}
		if _, err = f.Write(e.datos); err != nil {
			tb.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		tb.Fatal(err)
	}
	return b.Bytes()
}

func conManifiesto(entradas ...ent) []ent {
	return append([]ent{{nombre: "manifest.json", datos: manifiestoMinimo}}, entradas...)
}

func validar(tb testing.TB, datos []byte, topes Topes) error {
	tb.Helper()
	_, err := ValidarPaquete(bytes.NewReader(datos), int64(len(datos)), topes)
	return err
}

func TestFixturesHostiles(t *testing.T) {
	casos := map[string]string{
		"valido.diagramas":                "",
		"ruta-relativa-fuera.diagramas":   CodigoRutaNoValida,
		"ruta-absoluta.diagramas":         CodigoRutaNoValida,
		"enlace-simbolico.diagramas":      CodigoRutaNoValida,
		"mayusculas-duplicadas.diagramas": CodigoDuplicado,
		"entrada-excesiva.diagramas":      CodigoTopeSuperado,
		"flujo-alternativo.diagramas":     CodigoRutaNoValida,
		"punto-final.diagramas":           CodigoRutaNoValida,
		"nombre-reservado.diagramas":      CodigoRutaNoValida,
		"nombre-corto.diagramas":          CodigoRutaNoValida,
		"prefijo-extendido.diagramas":     CodigoRutaNoValida,
	}
	for nombre, codigo := range casos {
		datos, err := os.ReadFile(hostiles + nombre)
		if err != nil {
			t.Fatal(err)
		}
		err = validar(t, datos, TopesIniciales())
		if codigo == "" && err != nil || codigo != "" && !validation.Es(err, codigo) {
			t.Fatalf("%s: %v", nombre, err)
		}
	}
}

// T036: nombres que Windows interpreta de otra forma.
func TestNombresDeWindowsRechazados(t *testing.T) {
	for _, nombre := range []string{
		"modelos/a.dbml:flujo", "modelos/a.dbml.", "modelos/a.dbml ", "con.txt", "Aux/x.dbml",
		"com1.dbml", "lpt9", "PROGRA~1/x.dbml", `\\?\C:\x.dbml`, "//?/C:/x.dbml", "C:x.dbml",
		`modelos\x.dbml`, "/x.dbml", "./x.dbml", "a//b.dbml", "a/./b.dbml", "",
		"modelos/\x00.dbml", "modelos/a<b.dbml", "modelos/a|b.dbml", "modelos/a?.dbml",
	} {
		if err := validar(t, zipDe(t, conManifiesto(ent{nombre: nombre, datos: []byte("x")})...), TopesIniciales()); !validation.Es(err, CodigoRutaNoValida) {
			t.Fatalf("%q: %v", nombre, err)
		}
	}
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "modelos/", datos: nil}, ent{nombre: "modelos/ventas 2.dbml", datos: []byte("x")})...), TopesIniciales()); err != nil {
		t.Fatalf("nombres corrientes: %v", err)
	}
}

func TestTopesDelPaquete(t *testing.T) {
	topes := TopesIniciales()
	topes.Entradas = 3
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "a", datos: []byte("1")}, ent{nombre: "b", datos: []byte("2")}, ent{nombre: "c", datos: []byte("3")})...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("entradas: %v", err)
	}
	topes = TopesIniciales()
	topes.Profundidad = 3
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "a/b/c/d.dbml", datos: []byte("1")})...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("profundidad: %v", err)
	}
	topes = TopesIniciales()
	topes.LongitudRuta = 10
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "ñññññ/ñññññ.d", datos: []byte("1")})...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("longitud en caracteres: %v", err)
	}
	topes = TopesIniciales()
	topes.BytesEntrada = 1000
	aleatorio := bytes.Repeat([]byte("abcdefghijklmnopqrstuvwxyz0123456789"), 40)
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "a", datos: aleatorio})...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("bytes por entrada: %v", err)
	}
	topes = TopesIniciales()
	topes.BytesTotales = 1000
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "a", datos: aleatorio[:600]}, ent{nombre: "b", datos: aleatorio[:600]})...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("bytes totales: %v", err)
	}
	topes = TopesIniciales()
	topes.BytesManifiesto = 10
	if err := validar(t, zipDe(t, conManifiesto()...), topes); !validation.Es(err, CodigoTopeSuperado) {
		t.Fatalf("manifiesto: %v", err)
	}
	// Un archivo pequeño y repetitivo no es una bomba: la proporción solo se
	// aplica a partir de 1 MiB descomprimido.
	if err := validar(t, zipDe(t, conManifiesto(ent{nombre: "a", datos: bytes.Repeat([]byte{' '}, 64<<10)})...), TopesIniciales()); err != nil {
		t.Fatalf("archivo pequeño repetitivo: %v", err)
	}
}

// Un encabezado que declara menos bytes de los que contiene no engaña al
// recuento: se cuentan los bytes realmente descomprimidos (T036).
func TestTamanoDeclaradoFalso(t *testing.T) {
	real := bytes.Repeat([]byte("0123456789abcdef"), 4096) // 64 KiB
	var comprimido bytes.Buffer
	zw := zip.NewWriter(&comprimido)
	f, _ := zw.CreateHeader(&zip.FileHeader{Name: "x", Method: zip.Store})
	_, _ = f.Write(real)
	_ = zw.Close()

	var b bytes.Buffer
	w := zip.NewWriter(&b)
	m, _ := w.Create("manifest.json")
	_, _ = m.Write(manifiestoMinimo)
	h := &zip.FileHeader{Name: "x", Method: zip.Store, CRC32: crc32.ChecksumIEEE(real[:100]),
		CompressedSize64: uint64(len(real)), UncompressedSize64: 100}
	raw, err := w.CreateRaw(h)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = raw.Write(real)
	_ = w.Close()
	topes := TopesIniciales()
	topes.BytesEntrada = 1000
	if err = validar(t, b.Bytes(), topes); err == nil {
		t.Fatal("un tamaño declarado falso debe rechazarse")
	}
}

func TestSinManifiestoOMalformado(t *testing.T) {
	if err := validar(t, zipDe(t, ent{nombre: "a.dbml", datos: []byte("x")}), TopesIniciales()); !validation.Es(err, CodigoManifiestoIlegible) {
		t.Fatalf("sin manifiesto: %v", err)
	}
	if err := validar(t, []byte("no es un zip"), TopesIniciales()); !validation.Es(err, CodigoPaqueteIlegible) {
		t.Fatalf("no zip: %v", err)
	}
}

func TestExtraerSoloTrasValidar(t *testing.T) {
	dir := t.TempDir()
	destino := filepath.Join(dir, "ventas")
	if err := ExtraerPaquete(hostiles+"ruta-relativa-fuera.diagramas", destino, TopesIniciales()); err == nil {
		t.Fatal("hostil aceptado")
	}
	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 0 {
		t.Fatalf("un paquete rechazado no deja nada: %v", entradas)
	}
	if err := ExtraerPaquete(hostiles+"valido.diagramas", destino, TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(destino, "modelos", "ventas.dbml")); err != nil {
		t.Fatal(err)
	}
	if err := ExtraerPaquete(hostiles+"valido.diagramas", destino, TopesIniciales()); !validation.Es(err, CodigoRutaNoValida) {
		t.Fatalf("no se sobrescribe un destino existente: %v", err)
	}
	if entradas, _ = os.ReadDir(dir); len(entradas) != 1 {
		t.Fatalf("sin temporales sobrantes: %v", entradas)
	}
}

func TestConversionConservaIdentificadores(t *testing.T) {
	dir := t.TempDir()
	paquete := filepath.Join(dir, "ventas.diagramas")
	if err := Empaquetar("../../tests/fixtures/proyectos/ventas", paquete, TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	carpeta := filepath.Join(dir, "ventas")
	if err := ExtraerPaquete(paquete, carpeta, TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	p, err := AbrirCarpeta(carpeta)
	if err != nil {
		t.Fatal(err)
	}
	original, _ := LeerManifiesto(leerVentas(t))
	if p.Manifiesto.Proyecto.ID != original.Proyecto.ID || p.Manifiesto.Documentos[0].ID != original.Documentos[0].ID {
		t.Fatal("la conversión cambia identificadores")
	}
	for _, rel := range []string{"manifest.json", "modelos/ventas.dbml", "vistas/ventas-resumen.json"} {
		a, _ := os.ReadFile(filepath.Join("../../tests/fixtures/proyectos/ventas", rel))
		b, _ := os.ReadFile(filepath.Join(carpeta, rel))
		if !bytes.Equal(a, b) {
			t.Fatalf("%s cambia al convertir", rel)
		}
	}
	// Un enlace simbólico en la carpeta no se empaqueta.
	if err = os.Symlink(filepath.Join(dir, "fuera.txt"), filepath.Join(carpeta, "enlace.dbml")); err == nil {
		if err = Empaquetar(carpeta, filepath.Join(dir, "otro.diagramas"), TopesIniciales()); !validation.Es(err, CodigoRutaNoValida) {
			t.Fatalf("enlace simbólico empaquetado: %v", err)
		}
	}
}

func TestAbrirCarpetaInforma(t *testing.T) {
	p, err := AbrirCarpeta("../../tests/fixtures/proyectos/ventas")
	if err != nil {
		t.Fatal(err)
	}
	if p.Manifiesto.Proyecto.Nombre != "Ventas" || len(p.Faltan) != 0 || p.SoloLectura {
		t.Fatalf("%+v", p)
	}
	dir := t.TempDir()
	m := strings.Replace(string(leerVentas(t)), `"formato": 1`, `"formato": 9`, 1)
	_ = os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(m), 0o600)
	if p, err = AbrirCarpeta(dir); err != nil || !p.SoloLectura || len(p.Faltan) != 1 {
		t.Fatalf("posterior y sin archivos: %+v %v", p, err)
	}
}

func FuzzPaquete(f *testing.F) {
	for _, n := range []string{"valido", "ruta-relativa-fuera", "ruta-absoluta", "enlace-simbolico", "mayusculas-duplicadas", "flujo-alternativo", "punto-final", "nombre-reservado", "nombre-corto", "prefijo-extendido"} {
		datos, err := os.ReadFile(hostiles + n + ".diagramas")
		if err != nil {
			f.Fatal(err)
		}
		f.Add(datos)
	}
	f.Add(zipDe(f, conManifiesto(ent{nombre: "con.txt", datos: []byte("x")})...))
	f.Fuzz(func(t *testing.T, datos []byte) {
		topes := TopesIniciales()
		topes.BytesTotales = 8 << 20
		inf, err := ValidarPaquete(bytes.NewReader(datos), int64(len(datos)), topes)
		if err != nil {
			return
		}
		for _, r := range inf.Rutas {
			if err := ValidarRuta(strings.TrimSuffix(r, "/")); err != nil {
				t.Fatalf("ruta aceptada que no supera la validación: %q", r)
			}
		}
	})
}
