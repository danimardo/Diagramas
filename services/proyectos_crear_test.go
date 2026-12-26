package services

import (
	"os"
	"path/filepath"
	"testing"

	"diagramas/internal/documents"
	"diagramas/internal/projects"
	"diagramas/internal/trust"
	"diagramas/internal/validation"
)

// 002 RF-020a a RF-020c (T087 a T089): crear, convertir y ampliar proyectos.

func escribir(t *testing.T, ruta, texto string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(ruta), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
}

func leer(t *testing.T, ruta string) string {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func entradas(t *testing.T, dir string) int {
	t.Helper()
	l, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return len(l)
}

func exigirCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	if !validation.Es(err, codigo) {
		t.Fatalf("error = %v, se esperaba %s", err, codigo)
	}
}

func TestCrearProyectoEnCarpetaVaciaONueva(t *testing.T) {
	e := nuevo002(t)
	for _, carpeta := range []string{t.TempDir(), filepath.Join(t.TempDir(), "nuevo")} {
		p, err := e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: carpeta, Nombre: "  Ventas  "})
		if err != nil {
			t.Fatal(err)
		}
		if p.Nombre != "Ventas" || p.Ajeno || p.SoloLectura || len(p.Documentos) != 0 || entradas(t, carpeta) != 1 {
			t.Fatalf("proyecto = %+v", p)
		}
		if _, err = projects.AbrirCarpeta(carpeta); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCrearProyectoRechazaSinTocarNada(t *testing.T) {
	e := nuevo002(t)
	llena := t.TempDir()
	escribir(t, filepath.Join(llena, "nota.txt"), "x")
	_, err := e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: llena, Nombre: "A"})
	exigirCodigo(t, err, projects.CodigoCarpetaNoVacia)
	if entradas(t, llena) != 1 {
		t.Fatal("se escribió en una carpeta con contenido")
	}
	for _, nombre := range []string{"", "   ", "a\nb", string(make([]byte, 300))} {
		_, err = e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: t.TempDir(), Nombre: nombre})
		exigirCodigo(t, err, projects.CodigoNombreNoValido)
	}
	for _, ruta := range []string{"relativa", filepath.Join(llena, "nota.txt"), filepath.Join(llena, "no", "existe")} {
		_, err = e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: ruta, Nombre: "A"})
		exigirCodigo(t, err, projects.CodigoRutaNoValida)
	}
}

func carpetaConDiagramas(t *testing.T) string {
	t.Helper()
	raiz := t.TempDir()
	escribir(t, filepath.Join(raiz, "modelos", "ventas.dbml"), "Table a {\n  id int\n}\n")
	escribir(t, filepath.Join(raiz, "flujo.mmd"), "graph TD\n")
	escribir(t, filepath.Join(raiz, "nota.txt"), "no es un diagrama")
	escribir(t, filepath.Join(raiz, ".git", "oculto.dbml"), "Table x {}\n")
	escribir(t, filepath.Join(raiz, "otro", "manifest.json"), "{}")
	escribir(t, filepath.Join(raiz, "otro", "dentro.dbml"), "Table y {}\n")
	return raiz
}

func TestConvertirCarpetaSoloAnadeElManifiesto(t *testing.T) {
	e := nuevo002(t)
	raiz := carpetaConDiagramas(t)
	fuera := t.TempDir()
	escribir(t, filepath.Join(fuera, "ajeno.dbml"), "Table z {}\n")
	enlazado := os.Symlink(fuera, filepath.Join(raiz, "enlace")) == nil // en Windows exige privilegio

	inv, err := e.c.Proyectos.ExplorarCarpeta(RutaDTO{Ruta: raiz})
	if err != nil {
		t.Fatal(err)
	}
	var rutas []string
	for _, d := range inv.Documentos {
		rutas = append(rutas, d.Ruta+":"+d.Tipo)
	}
	if len(rutas) != 2 || rutas[0] != "flujo.mmd:mermaid" || rutas[1] != "modelos/ventas.dbml:dbml" {
		t.Fatalf("documentos = %v", rutas)
	}
	motivos := map[string]string{}
	for _, o := range inv.Omitidos {
		motivos[o.Ruta] = o.Motivo
	}
	if motivos["otro"] != "proyecto-anidado" || enlazado && motivos["enlace"] != "enlace" {
		t.Fatalf("omitidos = %v", motivos)
	}
	if _, err = os.Stat(filepath.Join(raiz, "manifest.json")); !os.IsNotExist(err) {
		t.Fatal("explorar escribió")
	}

	p, err := e.c.Proyectos.CrearDesdeCarpeta(CrearDesdeCarpetaDTO{Ruta: raiz, Nombre: "Mio", Documentos: []string{"flujo.mmd", "modelos/ventas.dbml"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Documentos) != 2 || p.Documentos[0].Pendiente {
		t.Fatalf("proyecto = %+v", p)
	}
	if leer(t, filepath.Join(raiz, "flujo.mmd")) != "graph TD\n" || leer(t, filepath.Join(raiz, "nota.txt")) != "no es un diagrama" {
		t.Fatal("se modificó un archivo existente")
	}
	// RF-022: la carpeta puede ser de un tercero; convertirla no concede nada.
	acc, err := e.c.Proyectos.Acceso(ProyectoRefDTO{ProyectoID: p.ID})
	if err != nil || !p.Ajeno || !acc.Ajeno || len(acc.Recursos) != 0 {
		t.Fatalf("acceso = %+v %v (proyecto ajeno %v)", acc, err, p.Ajeno)
	}
	suelto := nuevoSuelto(t, e, "Table a {}")
	_, err = e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: suelto.ID, Ruta: "a.dbml"}}})
	exigirCodigo(t, err, documents.CodigoSoloLectura)
	_, err = e.c.Proyectos.ExplorarCarpeta(RutaDTO{Ruta: raiz})
	exigirCodigo(t, err, projects.CodigoYaEsProyecto)
}

func TestConvertirCarpetaRechazaLoQueNoSeMostro(t *testing.T) {
	e := nuevo002(t)
	raiz := carpetaConDiagramas(t)
	for _, docs := range [][]string{{"../x.dbml"}, {"no-existe.dbml"}, {"otro/dentro.dbml"}, {"flujo.mmd", "flujo.mmd"}, {}} {
		_, err := e.c.Proyectos.CrearDesdeCarpeta(CrearDesdeCarpetaDTO{Ruta: raiz, Nombre: "A", Documentos: docs})
		if err == nil {
			t.Fatalf("aceptó %v", docs)
		}
	}
	if _, err := os.Stat(filepath.Join(raiz, "manifest.json")); !os.IsNotExist(err) {
		t.Fatal("quedó un manifiesto")
	}
}

func nuevoSuelto(t *testing.T, e *entorno002, texto string) DocumentoDTO {
	t.Helper()
	d, err := e.c.Documentos.Nuevo(NuevoDTO{Tipo: "dbml"})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, d, texto, "g")
	return d
}

func TestIncorporarDocumentosNuevosYSueltos(t *testing.T) {
	e := nuevo002(t)
	carpeta := t.TempDir()
	p, err := e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: carpeta, Nombre: "A"})
	if err != nil {
		t.Fatal(err)
	}
	nuevo := nuevoSuelto(t, e, "Table n {}\n")
	original := filepath.Join(t.TempDir(), "suelto.dbml")
	escribir(t, original, "Table s {}\n")
	suelto, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: original})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, suelto, "Table editada {}\n", "g2")

	r, err := e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{
		{DocumentoID: nuevo.ID, Ruta: "modelos/n.dbml"}, {DocumentoID: suelto.ID, Ruta: "suelto.dbml"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Proyecto.Documentos) != 2 || len(r.Documentos) != 2 || r.Documentos[0].Anterior != nuevo.ID {
		t.Fatalf("resultado = %+v", r)
	}
	d := r.Documentos[1].Documento
	if d.ProyectoID != p.ID || d.Texto != "Table editada {}\n" || d.Estado != string(documents.Limpio) || d.SoloLectura || d.ID == suelto.ID {
		t.Fatalf("documento = %+v", d)
	}
	if leer(t, original) != "Table s {}\n" || leer(t, filepath.Join(carpeta, "suelto.dbml")) != "Table editada {}\n" || leer(t, filepath.Join(carpeta, "modelos", "n.dbml")) != "Table n {}\n" {
		t.Fatal("archivos inesperados")
	}
	m, err := projects.AbrirCarpeta(carpeta)
	if err != nil || len(m.Manifiesto.Documentos) != 2 || len(m.Faltan) != 0 {
		t.Fatalf("manifiesto = %+v %v", m, err)
	}
}

func TestIncorporarNoSobrescribeSinConfirmar(t *testing.T) {
	e := nuevo002(t)
	carpeta := t.TempDir()
	p, _ := e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: carpeta, Nombre: "A"})
	escribir(t, filepath.Join(carpeta, "ya.dbml"), "previo")
	a, b := nuevoSuelto(t, e, "Table a {}"), nuevoSuelto(t, e, "Table b {}")
	peticion := IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: a.ID, Ruta: "a.dbml"}, {DocumentoID: b.ID, Ruta: "ya.dbml"}}}
	_, err := e.c.Proyectos.IncorporarDocumentos(peticion)
	exigirCodigo(t, err, projects.CodigoDestinoExiste)
	if leer(t, filepath.Join(carpeta, "ya.dbml")) != "previo" || entradas(t, carpeta) != 2 {
		t.Fatal("escribió antes de confirmar")
	}
	peticion.Documentos[1].Sobrescribir = true
	if _, err = e.c.Proyectos.IncorporarDocumentos(peticion); err != nil {
		t.Fatal(err)
	}
	if leer(t, filepath.Join(carpeta, "ya.dbml")) != "Table b {}" {
		t.Fatal("no sobrescribió")
	}
	// Una ruta del manifiesto no se pisa ni con confirmación.
	c := nuevoSuelto(t, e, "Table c {}")
	_, err = e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: c.ID, Ruta: "A.dbml", Sobrescribir: true}}})
	exigirCodigo(t, err, projects.CodigoDuplicado)
	for _, ruta := range []string{"../fuera.dbml", "manifest.json", "c.mmd", "con.dbml", `a\b.dbml`, "a.dbml/b.dbml"} {
		_, err = e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: c.ID, Ruta: ruta}}})
		exigirCodigo(t, err, projects.CodigoRutaNoValida)
	}
}

func TestIncorporarElPropioArchivoYProyectoRestringido(t *testing.T) {
	e := nuevo002(t)
	ajeno := e.abrirVentas(t, false)
	doc := nuevoSuelto(t, e, "Table a {}")
	_, err := e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: ajeno.ID, Documentos: []IncorporadoDTO{{DocumentoID: doc.ID, Ruta: "a.dbml"}}})
	exigirCodigo(t, err, documents.CodigoSoloLectura)

	carpeta := t.TempDir()
	p, _ := e.c.Proyectos.CrearProyecto(CrearProyectoDTO{Ruta: carpeta, Nombre: "B"})
	propio := filepath.Join(carpeta, "propio.dbml")
	escribir(t, propio, "Table p {}\n")
	s, err := e.c.Documentos.Abrir(AbrirDTO{RutaLocal: propio})
	if err != nil {
		t.Fatal(err)
	}
	r := reemplazarTodo(t, e, s, "Table q {}\n", "g")
	peticion := IncorporarDTO{ProyectoID: p.ID, Documentos: []IncorporadoDTO{{DocumentoID: s.ID, Ruta: "propio.dbml"}}}
	_, err = e.c.Proyectos.IncorporarDocumentos(peticion)
	exigirCodigo(t, err, CodigoProyectoConCambios)
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: s.ID}); err != nil || r.Revision == 0 {
		t.Fatal(err)
	}
	if _, err = e.c.Proyectos.IncorporarDocumentos(peticion); err != nil {
		t.Fatal(err)
	}
}

func TestIncorporarEnPaqueteReempaqueta(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	paquete := filepath.Join(t.TempDir(), "ventas.diagramas")
	q, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: paquete})
	if err != nil {
		t.Fatal(err)
	}
	doc := nuevoSuelto(t, e, "Table a {}")
	if _, err = e.c.Proyectos.IncorporarDocumentos(IncorporarDTO{ProyectoID: q.ID, Documentos: []IncorporadoDTO{{DocumentoID: doc.ID, Ruta: "a.dbml"}}}); err != nil {
		t.Fatal(err)
	}
	salida := filepath.Join(t.TempDir(), "x")
	if err = projects.ExtraerPaquete(paquete, salida, projects.TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	if leer(t, filepath.Join(salida, "a.dbml")) != "Table a {}" {
		t.Fatal("el paquete no lleva el documento")
	}
}

// RF-020b (26-12-2026): las casillas de concesión se aplican en Go y la
// escritura sin lectura se rechaza antes de escribir nada.
func TestConvertirCarpetaConcedeSoloLoMarcado(t *testing.T) {
	docs := []string{"flujo.mmd", "modelos/ventas.dbml"}
	for _, c := range []struct{ lectura, escritura bool }{{true, false}, {true, true}} {
		e := nuevo002(t)
		raiz := carpetaConDiagramas(t)
		p, err := e.c.Proyectos.CrearDesdeCarpeta(CrearDesdeCarpetaDTO{Ruta: raiz, Nombre: "Mio", Documentos: docs,
			ConcederLectura: c.lectura, ConcederEscritura: c.escritura})
		if err != nil {
			t.Fatal(err)
		}
		acc, err := e.c.Proyectos.Acceso(ProyectoRefDTO{ProyectoID: p.ID})
		if err != nil || len(acc.Recursos) != 1 || acc.Recursos[0].Lectura != c.lectura || acc.Recursos[0].Escritura != c.escritura {
			t.Fatalf("acceso = %+v %v", acc, err)
		}
	}
	e := nuevo002(t)
	raiz := carpetaConDiagramas(t)
	_, err := e.c.Proyectos.CrearDesdeCarpeta(CrearDesdeCarpetaDTO{Ruta: raiz, Nombre: "Mio", Documentos: docs, ConcederEscritura: true})
	exigirCodigo(t, err, trust.CodigoPermisoNoValido)
	if _, errM := os.Lstat(filepath.Join(raiz, projects.ArchivoManifiesto)); !os.IsNotExist(errM) {
		t.Fatalf("se escribió el manifiesto: %v", errM)
	}
}
