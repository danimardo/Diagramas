package services

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// T006 (RF-130, CA-130, RF-ACL-073): PoliticaService sobre el núcleo real con
// claves efímeras; ninguna se escribe fuera de t.TempDir().

func escribirPolitica(t *testing.T, dir string, priv ed25519.PrivateKey, emitida, minima string) string {
	t.Helper()
	js := []byte(`{"formato":1,"emitida":"` + emitida + `","min_version":"` + minima + `","avisos":[{"tipo":"seguridad","texto":"Actualice <b>ya</b>"}]}`)
	ruta := filepath.Join(dir, "p-"+minima+".json")
	if err := os.WriteFile(ruta, js, 0o600); err != nil {
		t.Fatal(err)
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, js))
	if err := os.WriteFile(ruta+".sig", []byte(sig), 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func politicaDePrueba(t *testing.T, version string) (*Dependencias, *emisorEventos, ed25519.PrivateKey, *entorno002) {
	t.Helper()
	e := nuevo002(t)
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	g, err := policy.AbrirGestor(filepath.Join(t.TempDir(), "Politica"), policy.NuevoVerificador(policy.ClavePublica{ID: "prueba", Clave: pub}), version)
	if err != nil {
		t.Fatal(err)
	}
	d := &Dependencias{Version: version, Politica: g, Emisor: e.em, Nucleo: e.n}
	ConectarPolitica(d)
	return d, e.em, priv, e
}

func TestPoliticaRestringeAccionesDelEscritorio(t *testing.T) {
	d, em, priv, e := politicaDePrueba(t, "1.0.0")
	s := NuevoPolitica(d)
	if st := s.Estado(); st.Modo != "normal" || len(st.Bloqueadas) != 0 {
		t.Fatalf("sin política: %+v", st)
	}
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	r := reemplazarTodo(t, e, doc, "Table a {\n  id int\n}\n", "g1")

	st, err := s.Importar(escribirPolitica(t, t.TempDir(), priv, "2026-12-10T00:00:00Z", "1.1.0"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Modo != "restringido" || st.Minima != "1.1.0" || st.Origen != "importada" {
		t.Fatalf("estado %+v", st)
	}
	if !slices.ContainsFunc(st.Bloqueadas, func(b OperacionBloqueadaDTO) bool {
		return b.Operacion == "editar" && b.Motivo == policy.CodigoRestringido
	}) || slices.ContainsFunc(st.Bloqueadas, func(b OperacionBloqueadaDTO) bool { return b.Operacion == "exportar-copia" }) {
		t.Fatalf("bloqueadas %+v", st.Bloqueadas)
	}
	if len(st.Avisos) != 1 || st.Avisos[0].Texto != "Actualice <b>ya</b>" {
		t.Fatalf("avisos como texto plano: %+v", st.Avisos)
	}
	if em.cuenta(EventoPolitica) == 0 {
		t.Fatal("falta el evento politica:estado")
	}
	_, err = e.c.Documentos.AplicarCambios(CambiosDTO{DocumentoID: doc.ID, RevisionBase: r.Revision,
		Cambios: []CambioDTO{{Desde: 0, Hasta: 0, Texto: "// x\n"}}, Grupo: "g2", Origen: "codigo"})
	if !validation.Es(err, policy.CodigoRestringido) {
		t.Fatalf("editar en modo restringido: %v", err)
	}
	// RF-ACL-073: lo ya editado se puede guardar.
	if _, err := e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: doc.ID}); err != nil {
		t.Fatalf("guardar el trabajo en curso: %v", err)
	}
	if _, err := e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID}); !validation.Es(err, policy.CodigoRestringido) {
		t.Fatalf("convertir en modo restringido: %v", err)
	}
}

func TestPoliticaImportarRechazos(t *testing.T) {
	d, _, priv, _ := politicaDePrueba(t, "1.0.0")
	s := NuevoPolitica(d)
	if _, err := s.Importar("relativa.json"); err == nil {
		t.Fatal("una ruta relativa se rechaza")
	}
	_, ajena, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := s.Importar(escribirPolitica(t, t.TempDir(), ajena, "2026-12-10T00:00:00Z", "9.0.0")); !validation.Es(err, policy.CodigoFirmaNoValida) {
		t.Fatalf("firma ajena: %v", err)
	}
	if st := s.Estado(); st.Modo != "normal" {
		t.Fatalf("un rechazo no restringe: %+v", st)
	}
	if _, err := s.Importar(escribirPolitica(t, t.TempDir(), priv, "2026-12-10T00:00:00Z", "0.5.0")); err != nil {
		t.Fatal(err)
	}
}

func TestPoliticaActualizarPorRed(t *testing.T) {
	d, _, priv, _ := politicaDePrueba(t, "1.0.0")
	s := NuevoPolitica(d)
	if _, err := s.Actualizar(); !validation.Es(err, policy.CodigoSinRed) {
		t.Fatalf("sin dirección configurada: %v", err)
	}
	ruta := escribirPolitica(t, t.TempDir(), priv, "2026-12-11T00:00:00Z", "1.0.1")
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		archivo := ruta
		if filepath.Ext(r.URL.Path) == ".sig" {
			archivo += ".sig"
		}
		datos, _ := os.ReadFile(archivo)
		_, _ = w.Write(datos)
	}))
	defer srv.Close()
	d.URLPolitica = srv.URL + "/diagramas-policy.json"
	d.ClientePolitica = srv.Client()
	st, err := s.Actualizar()
	if err != nil || st.Modo != "restringido" || st.Origen != "red" {
		t.Fatalf("actualizar: %+v %v", st, err)
	}
	// Un fallo de red por sí solo no impone ni retira una mínima (CA-016-A).
	srv.Close()
	st, err = s.Actualizar()
	if !validation.Es(err, policy.CodigoSinRed) || st.Minima != "1.0.1" {
		t.Fatalf("sin red: %+v %v", st, err)
	}
}
