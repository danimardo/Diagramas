package documents

import (
	"testing"

	"diagramas/internal/validation"
)

// 002 T030 (R1-02): una operación multidocumento aplica o revierte todos los
// documentos del grupo o ninguno.

func tresDocumentos(t *testing.T, a *Almacen) []Instantanea {
	t.Helper()
	var docs []Instantanea
	for _, c := range []string{"Ref: a.clientes_id > clientes.id", "Table clientes {}", "// clientes"} {
		d, err := a.Abrir(escribirArchivo(t, c), "dbml")
		if err != nil {
			t.Fatal(err)
		}
		docs = append(docs, d)
	}
	return docs
}

func renombrar(docs []Instantanea, a *Almacen) []Solicitud {
	var s []Solicitud
	for _, d := range docs {
		txt, rev := a.Texto(d.ID)
		i := indiceUTF16(txt, "clientes")
		s = append(s, Solicitud{DocumentoID: d.ID, RevisionBase: rev, Grupo: "renombrar-1", Origen: OrigenRefactor,
			Cambios: []Cambio{{Desde: i, Hasta: i + len("clientes"), Texto: "customers"}}})
	}
	return s
}

func indiceUTF16(s, sub string) int {
	for i := range len(s) - len(sub) + 1 {
		if s[i:i+len(sub)] == sub {
			return len([]rune(s[:i]))
		}
	}
	return -1
}

func TestGrupoSeAplicaEnTodosONinguno(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	docs := tresDocumentos(t, a)
	sol := renombrar(docs, a)
	sol[1].RevisionBase = 7 // una vista atrasada
	if _, err := a.AplicarGrupo(sol); !validation.Es(err, CodigoRevisionObsoleta) {
		t.Fatalf("una revisión atrasada debe rechazar el grupo: %v", err)
	}
	for _, d := range docs {
		if txt, rev := a.Texto(d.ID); rev != 0 || indiceUTF16(txt, "customers") >= 0 {
			t.Fatalf("ningún documento debe cambiar: %q %d", txt, rev)
		}
	}
	res, err := a.AplicarGrupo(renombrar(docs, a))
	if err != nil || len(res) != 3 {
		t.Fatalf("grupo válido: %v %d", err, len(res))
	}
	for _, d := range docs {
		if txt, rev := a.Texto(d.ID); rev != 1 || indiceUTF16(txt, "customers") < 0 {
			t.Fatalf("todos deben cambiar: %q %d", txt, rev)
		}
	}
}

func TestRestaurarGrupoRevierteTodos(t *testing.T) {
	a, _ := nuevoAlmacen(t, nil)
	docs := tresDocumentos(t, a)
	previos := map[string]string{}
	for _, d := range docs {
		previos[d.ID], _ = a.Texto(d.ID)
	}
	if _, err := a.AplicarGrupo(renombrar(docs, a)); err != nil {
		t.Fatal(err)
	}
	if err := a.RestaurarGrupo(previos, "deshacer-renombrar-1", OrigenRefactor); err != nil {
		t.Fatal(err)
	}
	for _, d := range docs {
		if txt, rev := a.Texto(d.ID); txt != previos[d.ID] || rev != 2 {
			t.Fatalf("restaurado: %q %d", txt, rev)
		}
	}
	if err := a.RestaurarGrupo(map[string]string{docs[0].ID: "x", "nada": "y"}, "g", OrigenRefactor); !validation.Es(err, CodigoNoEncontrado) {
		t.Fatalf("un documento desconocido rechaza el grupo: %v", err)
	}
	if txt, _ := a.Texto(docs[0].ID); txt != previos[docs[0].ID] {
		t.Fatal("ningún documento debe cambiar si el grupo falla")
	}
}
