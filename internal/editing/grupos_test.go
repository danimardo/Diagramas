package editing

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/diagrams"
	"diagramas/internal/documents"
	"diagramas/internal/languages"
)

// masivo50 prepara 50 documentos en diez grupos de cuatro que comparten un
// símbolo y diez documentos independientes. d03 y d21 están en conflicto con
// el disco y d45 es de solo lectura.
func masivo50(t *testing.T) (*Servicio, *almacenPrueba, []CambioMasivo) {
	t.Helper()
	var docs []Documento
	var cs []CambioMasivo
	for i := range 50 {
		d := Documento{ID: fmt.Sprintf("d%02d", i), Lenguaje: diagrams.LenguajeDBML, Revision: 1, Texto: "viejo"}
		d.EnConflicto = i == 3 || i == 21
		d.SoloLectura = i == 45
		docs = append(docs, d)
		c := CambioMasivo{DocumentoID: d.ID, RevisionBase: 1, Cambios: []languages.Cambio{{Desde: 0, Hasta: 5, Texto: "nuevo"}}}
		if i < 40 {
			c.Claves = []string{fmt.Sprintf("simbolo-%d", i/4)}
		}
		cs = append(cs, c)
	}
	s, a := servicioPrueba(t, docs...)
	return s, a, cs
}

func (a *almacenPrueba) conTexto(texto string) []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for id, d := range a.docs {
		if d.Texto == texto {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// T011 · RF-089: con 50 documentos, dos conflictos y uno de solo lectura, los
// grupos con un documento bloqueado se omiten enteros y se informan.
func TestGruposDeCincuentaDocumentos(t *testing.T) {
	s, a, cs := masivo50(t)
	p, err := s.ProponerMasivo("renombrar", cs)
	if err != nil {
		t.Fatal(err)
	}
	estados := map[EstadoGrupo]int{}
	motivos := map[string]string{}
	for _, g := range p.Grupos {
		estados[g.Estado]++
		if g.Estado == GrupoBloqueado {
			motivos[g.ID] = g.Motivo
		}
	}
	if len(p.Grupos) != 20 || estados[GrupoAplicable] != 8 || estados[GrupoIndependiente] != 9 || estados[GrupoBloqueado] != 3 {
		t.Fatalf("grupos: %d %v", len(p.Grupos), estados)
	}
	if motivos["grupo:d00"] != MotivoConflicto || motivos["grupo:d20"] != MotivoConflicto || motivos["grupo:d45"] != MotivoSoloLectura {
		t.Fatalf("motivos: %v", motivos)
	}
	if n := len(a.conTexto("viejo")); n != 50 {
		t.Fatalf("proponer no aplica: %d", n)
	}
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{})
	if err != nil {
		t.Fatal(err)
	}
	sin := []string{"d00", "d01", "d02", "d03", "d20", "d21", "d22", "d23", "d45"}
	if got := a.conTexto("viejo"); !slices.Equal(got, sin) {
		t.Fatalf("un grupo bloqueado se omite entero, sin referencias rotas: %v", got)
	}
	if len(r.Revisiones) != 41 || len(r.Grupos) != 20 {
		t.Fatalf("resultado: %d revisiones, %d grupos", len(r.Revisiones), len(r.Grupos))
	}
	for _, g := range r.Grupos {
		_, bloqueado := motivos[g.GrupoID]
		if bloqueado != (g.Estado == ResultadoOmitido) || bloqueado != (g.Error != nil) || bloqueado != (g.Motivo != "") {
			t.Fatalf("grupo %s: %+v", g.GrupoID, g)
		}
		if bloqueado && g.Motivo == MotivoConflicto {
			esCodigo(t, g.Error, documents.CodigoConflicto)
		}
	}
	for _, d := range a.deshacer {
		if !strings.HasPrefix(d, p.ID+"/grupo:") {
			t.Fatalf("cada grupo comparte la operación: %s", d)
		}
	}
}

// T011 · Un grupo que falla se revierte entero y no impide los demás.
func TestGrupoQueFallaSeRevierte(t *testing.T) {
	s, a, cs := masivo50(t)
	a.falloGrupo = "grupo:d08"
	p, err := s.ProponerMasivo("renombrar", cs)
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.Aplicar(t.Context(), p.ID, Seleccion{Grupos: []string{"grupo:d04", "grupo:d08", "grupo:d49"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := a.conTexto("nuevo"); !slices.Equal(got, []string{"d04", "d05", "d06", "d07", "d49"}) {
		t.Fatalf("aplicados: %v", got)
	}
	estados := map[string]string{}
	for _, g := range r.Grupos {
		estados[g.GrupoID] = g.Estado
	}
	if a.restaurados != 1 || estados["grupo:d08"] != ResultadoRevertido || estados["grupo:d04"] != ResultadoAplicado {
		t.Fatalf("estados: %v, restaurados %d", estados, a.restaurados)
	}
}

// T011 · Una selección que no existe no aplica nada, y tras resolver el
// conflicto una propuesta nueva sí aplica el grupo.
func TestGruposSeleccionYRecuperacion(t *testing.T) {
	s, a, cs := masivo50(t)
	p, err := s.ProponerMasivo("renombrar", cs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{Grupos: []string{"grupo:otro"}}); err == nil {
		t.Fatal("grupo desconocido")
	}
	if n := len(a.conTexto("nuevo")); n != 0 {
		t.Fatalf("aplicados: %d", n)
	}
	a.docs["d03"].EnConflicto = false
	if p, err = s.ProponerMasivo("renombrar", cs); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Aplicar(t.Context(), p.ID, Seleccion{Grupos: []string{"grupo:d00"}}); err != nil {
		t.Fatal(err)
	}
	if got := a.conTexto("nuevo"); !slices.Equal(got, []string{"d00", "d01", "d02", "d03"}) {
		t.Fatalf("recuperado: %v", got)
	}
}
