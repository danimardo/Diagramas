package services

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"diagramas/internal/diagrams"
)

// 002 T093 (RF-088, CA-088): vaciar las cachés de dibujo y los índices de
// búsqueda no toca originales, borradores, puntos protegidos ni copias.

type cacheDePrueba struct{ n int }

func (c *cacheDePrueba) EnMemoria() int { return c.n }
func (c *cacheDePrueba) Vaciar()        { c.n = 0 }

// archivos devuelve el contenido de cada archivo de la carpeta.
func archivos(t *testing.T, raiz string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(raiz, func(ruta string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(ruta)
		out[ruta] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLimpiarCachesConservaOriginalesBorradoresPuntosYCopias(t *testing.T) {
	a, b := &cacheDePrueba{n: 3}, &cacheDePrueba{n: 2}
	e := nuevo002(t)
	e.d.CachesRenderizado = []CacheRenderizado{a, b}
	if err := e.c.Busqueda.reg.Registrar(diagrams.LenguajeDBML, simbolosServicio{}); err != nil {
		t.Fatal(err)
	}
	p := e.abrirVentas(t, true)
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.c.Historial.CrearPunto(CrearPuntoDTO{DocumentoID: idVentas}); err != nil {
		t.Fatal(err)
	}
	destino := t.TempDir()
	if _, err = e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: destino}); err != nil {
		t.Fatal(err)
	}
	// Cambio sin guardar, con su borrador.
	reemplazarTodo(t, e, doc, "Table sin_guardar {\n  id int\n}\n", "g1")
	e.reloj.Avanzar(10 * time.Second)
	e.n.Tic(t.Context())
	consulta := ConsultaBusquedaDTO{Texto: "sin_guardar", Modo: "definicion", Ambito: "abiertos"}
	antes := cuentaCoincidencias(buscarServicio(t, e, consulta))

	originales, copias := archivos(t, e.carpeta), archivos(t, destino)
	puntos, _ := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: idVentas})
	if !slices.ContainsFunc(puntos, func(x PuntoDTO) bool { return x.Clase == "borrador" }) {
		t.Fatalf("la prueba necesita un borrador: %+v", puntos)
	}
	uso, err := e.c.Historial.Caches()
	if err != nil || uso.Dibujos != 5 || uso.Indices != 1 {
		t.Fatalf("consumo %+v %v", uso, err)
	}
	hecho, err := e.c.Historial.LimpiarCaches()
	if err != nil || hecho != uso {
		t.Fatalf("limpiar %+v %v", hecho, err)
	}
	if uso, _ = e.c.Historial.Caches(); uso != (CachesDTO{}) {
		t.Fatalf("tras limpiar %+v", uso)
	}
	if !maps.Equal(originales, archivos(t, e.carpeta)) || !maps.Equal(copias, archivos(t, destino)) {
		t.Fatal("limpiar cambió los originales o las copias")
	}
	quedan, _ := e.c.Historial.Puntos(RefDocumentoDTO{DocumentoID: idVentas})
	if !slices.Equal(quedan, puntos) {
		t.Fatalf("puntos %+v", quedan)
	}
	// El índice se reconstruye bajo demanda, con el cambio aún sin guardar.
	if despues := cuentaCoincidencias(buscarServicio(t, e, consulta)); despues != antes || antes != 1 {
		t.Fatalf("antes %d, después %d", antes, despues)
	}
}
