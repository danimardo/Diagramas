package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSembrarYContar(t *testing.T) {
	raiz := t.TempDir()
	datos := filepath.Join(raiz, "Roaming", "Diagramas")
	proyecto := filepath.Join(raiz, "Documentos", "ventas")
	var o, e bytes.Buffer
	if c := ejecutar(context.Background(), []string{"contar", "--datos", datos}, &o, &e); c != 0 {
		t.Fatalf("contar sin datos: %d %s", c, e.String())
	}
	var cuenta Cuenta
	if err := json.Unmarshal(o.Bytes(), &cuenta); err != nil || cuenta.Existe {
		t.Fatalf("sin datos no existe nada: %+v %v", cuenta, err)
	}
	o.Reset()
	if c := ejecutar(context.Background(), []string{"sembrar", "--datos", datos, "--proyecto", proyecto}, &o, &e); c != 0 {
		t.Fatalf("sembrar: %d %s", c, e.String())
	}
	o.Reset()
	if c := ejecutar(context.Background(), []string{"contar", "--datos", datos}, &o, &e); c != 0 {
		t.Fatalf("contar: %d %s", c, e.String())
	}
	if err := json.Unmarshal(o.Bytes(), &cuenta); err != nil || !cuenta.Existe || cuenta.Borradores != 2 || cuenta.Manuales != 1 {
		t.Fatalf("%+v %v", cuenta, err)
	}
	if _, err := os.Stat(filepath.Join(proyecto, "modelo.dbml")); err != nil {
		t.Fatal(err)
	}
}

func TestRechazaRutasQueNoSonDeDiagramas(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"otra"},
		{"contar", "--datos", "relativa\\Diagramas"},
		{"contar", "--datos", filepath.Join(t.TempDir(), "OtraCosa")},
		{"sembrar", "--datos", filepath.Join(t.TempDir(), "Diagramas"), "--proyecto", "relativa"},
	} {
		var o, e bytes.Buffer
		if c := ejecutar(context.Background(), args, &o, &e); c != 2 {
			t.Errorf("%v: código %d, quiero 2", args, c)
		}
	}
}
