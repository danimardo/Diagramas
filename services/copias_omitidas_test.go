package services

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"diagramas/internal/backups"
)

// 002 T098 (RF-082, CA-082b): la copia que deja fuera una referencia ilegible
// lo dice, en la respuesta de la manual y con un aviso en la automática.

const refRota = "ingenieria/doc-roto.json"

func (e *entorno002) omitidosCopia() []CopiaOmitidosEventoDTO {
	e.em.mu.Lock()
	defer e.em.mu.Unlock()
	var r []CopiaOmitidosEventoDTO
	for i, nombre := range e.em.eventos {
		if nombre == EventoCopiaOmitidos {
			r = append(r, e.em.datos[i].(CopiaOmitidosEventoDTO))
		}
	}
	return r
}

func TestCopiaManualDiceQueReferenciaNoEntra(t *testing.T) {
	e := nuevo002(t)
	p := e.abrirVentas(t, true)
	escribir(t, filepath.Join(e.carpeta, filepath.FromSlash(refRota)), "{rota")
	c, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()})
	quiero := []OmitidoDTO{{Ruta: refRota, Motivo: backups.MotivoReferenciaIlegible}}
	if err != nil || !slices.Equal(c.Omitidos, quiero) {
		t.Fatalf("copia: %+v %v", c, err)
	}
}

func TestCopiaAutomaticaAvisaDeLaReferenciaQueNoEntra(t *testing.T) {
	e := nuevo002(t)
	e.n.op.CarpetaDocumentos = t.TempDir()
	p := e.abrirVentas(t, true)
	escribir(t, filepath.Join(e.carpeta, filepath.FromSlash(refRota)), "{rota")
	e.pasoCopias(t, time.Second)
	e.cambiarFuente(t, "Table a {\n id int\n}\n")
	e.pasoCopias(t, time.Minute)
	a := e.omitidosCopia()
	if len(a) != 1 || a[0].ProyectoID != p.ID || a[0].Nombre != "Ventas" ||
		!slices.Equal(a[0].Archivos, []OmitidoDTO{{Ruta: refRota, Motivo: backups.MotivoReferenciaIlegible}}) {
		t.Fatalf("aviso: %+v", a)
	}
	if f := e.fallosCopia(); len(f) != 0 {
		t.Fatalf("la copia no falla: %+v", f)
	}
	// La ventana puede no escuchar aún: el aviso se repite.
	e.pasoCopias(t, 6*time.Second)
	if n := len(e.omitidosCopia()); n != 2 {
		t.Fatalf("repetido: %d", n)
	}
	// Una copia posterior completa lo retira.
	if _, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	escribir(t, filepath.Join(e.carpeta, filepath.FromSlash(refRota)), `{"formato":"otro"}`)
	if _, err := e.c.Copias.Crear(CrearCopiaDTO{ProyectoID: p.ID, Destino: t.TempDir()}); err != nil {
		t.Fatal(err)
	}
	a = e.omitidosCopia()
	if u := a[len(a)-1]; u.ProyectoID != p.ID || len(u.Archivos) != 0 {
		t.Fatalf("retirada: %+v", a)
	}
}
