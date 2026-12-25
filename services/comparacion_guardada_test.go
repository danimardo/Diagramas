package services

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"diagramas/internal/validation"
)

// RF-062j, CA-062v: una comparación guardada se reabre con la misma lista y
// estructura aunque sus fuentes ya no se puedan leer.
func TestComparacionGuardadaSeReabreSinLasFuentes(t *testing.T) {
	e, dm, pid := entornoMig(t)
	c, _ := prepararMig(t, e, pid)
	g, err := e.c.Comparacion.Guardar(GuardarComparacionDTO{ProyectoID: pid, ComparacionID: c.ID, Nombre: "Antes de publicar"})
	if err != nil || g.ID == "" || g.Nombre != "Antes de publicar" || g.Creada != "2026-12-21T12:00:00Z" {
		t.Fatalf("guardar = %+v, %v", g, err)
	}
	// Sin fuentes y sin la comparación en memoria.
	dm.Origen = func(context.Context, string, OrigenDTO) (OrigenLeido, error) {
		return OrigenLeido{}, errors.New("sin fuentes")
	}
	dm.mu.Lock()
	clear(dm.comparaciones)
	dm.mu.Unlock()
	lista, err := e.c.Comparacion.Guardadas(ProyectoRefDTO{ProyectoID: pid})
	if err != nil || len(lista) != 1 || lista[0] != g {
		t.Fatalf("lista = %+v, %v", lista, err)
	}
	r, err := e.c.Comparacion.Abrir(RefGuardadaDTO{ProyectoID: pid, ID: g.ID})
	if err != nil {
		t.Fatal(err)
	}
	antes, _ := json.Marshal(c)
	despues, _ := json.Marshal(r.Comparacion)
	if string(antes) != string(despues) {
		t.Fatalf("antes: %s\ndespués: %s", antes, despues)
	}
	// Reabierta no se puede migrar: sus fuentes no están.
	if _, err = e.c.Migraciones.Preparar(PrepararDTO{ProyectoID: pid, ComparacionID: r.Comparacion.ID, Motor: "postgres", Version: "16"}); !validation.Es(err, CodigoCmpNoEncontrada) {
		t.Fatalf("preparar = %v", err)
	}
}

func TestComparacionGuardadaConservaNuloYPredeterminado(t *testing.T) {
	e, _, pid := entornoMig(t)
	c, _ := prepararMig(t, e, pid)
	if got := c.Estructura.Despues[0].Partes[0].Atributos["nula"]; got != "false" {
		t.Fatalf("atributos = %+v", c.Estructura.Despues[0].Partes[0])
	}
}

func TestComparacionGuardadaRechazaNombreYReferenciaNoValidos(t *testing.T) {
	e, _, pid := entornoMig(t)
	c, _ := prepararMig(t, e, pid)
	if _, err := e.c.Comparacion.Guardar(GuardarComparacionDTO{ProyectoID: pid, ComparacionID: c.ID, Nombre: "  "}); !validation.Es(err, CodigoCmpNombreNoValido) {
		t.Fatalf("nombre = %v", err)
	}
	if _, err := e.c.Comparacion.Guardar(GuardarComparacionDTO{ProyectoID: pid, ComparacionID: "cmp-no", Nombre: "x"}); !validation.Es(err, CodigoCmpNoEncontrada) {
		t.Fatalf("comparación = %v", err)
	}
	if _, err := e.c.Comparacion.Abrir(RefGuardadaDTO{ProyectoID: pid, ID: "../manifest"}); err == nil {
		t.Fatal("una ruta no es un identificador")
	}
	// Recuperación: la comparación sigue viva y se guarda.
	if _, err := e.c.Comparacion.Guardar(GuardarComparacionDTO{ProyectoID: pid, ComparacionID: c.ID, Nombre: "x"}); err != nil {
		t.Fatal(err)
	}
}
