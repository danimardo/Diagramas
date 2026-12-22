package composicion

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"diagramas/internal/diagrams"
	"diagramas/internal/engines/js"
)

func abrir(t *testing.T) *Motores {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("sin Node.js")
	}
	m, err := Abrir(Opciones{JS: js.Opciones{Node: node}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(m.Cerrar)
	return m
}

func TestEscenaYModeloSinWails(t *testing.T) {
	m := abrir(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	r, err := m.Escena(ctx, diagrams.LenguajeDBML, "", "Table t { id int [pk] }")
	if err != nil || r.Escena == nil {
		t.Fatalf("escena: %v %+v", err, r)
	}
	mod, _, err := m.DBML(ctx, "Table t { id int [pk] }")
	if err != nil || mod == nil || len(mod.Tablas) != 1 {
		t.Fatalf("modelo: %v %+v", err, mod)
	}
	// Una fuente inválida no tiene escena, pero la espera termina.
	r, err = m.Escena(ctx, diagrams.LenguajeDBML, "", "Table {{{")
	if err != nil || r.Escena != nil {
		t.Fatalf("inválida: %v %+v", err, r)
	}
}

// 007 H-1: el tipo del documento fija la sintaxis de las secuencias.
func TestEscenaDeSecuenciasUsaLaSintaxisDelTipo(t *testing.T) {
	m := abrir(t)
	ctx, cancelar := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelar()
	const fuente = "A -> B : pedir\n"
	if r, err := m.Escena(ctx, diagrams.LenguajeSecuencias, "plantuml", fuente); err != nil || r.Escena != nil || len(r.Diagnosticos) == 0 {
		t.Fatalf("plantuml sin @startuml: %v %+v", err, r)
	}
	if r, err := m.Escena(ctx, diagrams.LenguajeSecuencias, "diagrams", fuente); err != nil || r.Escena == nil {
		t.Fatalf("diagrams: %v %+v", err, r)
	}
	if r, err := m.Escena(ctx, diagrams.LenguajeSecuencias, "", fuente); err != nil || r.Escena == nil {
		t.Fatalf("sin tipo: %v %+v", err, r)
	}
}

func TestEscenaCanceladaPorContexto(t *testing.T) {
	m := abrir(t)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if _, err := m.Escena(ctx, diagrams.LenguajeDBML, "", "Table t { id int }"); err == nil {
		t.Fatal("un contexto cancelado debe terminar la espera")
	}
}
