package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

var ahoraPrueba = time.Date(2026, 12, 21, 9, 5, 7, 0, time.Local)

func tres() []EntradaNombre {
	return []EntradaNombre{
		{Indice: 1, Relativa: "clientes/modelo.dbml", Carpeta: "clientes", Proyecto: "ventas", Tipo: "dbml"},
		{Indice: 2, Relativa: "pedidos/modelo.dbml", Carpeta: "pedidos", Proyecto: "ventas", Tipo: "dbml"},
		{Indice: 3, Relativa: "stock/modelo.dbml", Carpeta: "stock", Proyecto: "ventas", Tipo: "dbml"},
	}
}

func rutas(ds []Destino) map[string]string {
	m := map[string]string{}
	for _, d := range ds {
		m[d.Relativa] = d.Ruta
	}
	return m
}

// CA-031 · EV-031: tres modelo.dbml con --flatten y cada estrategia.
func TestColisionesConAplanado(t *testing.T) {
	hash := func(rel string) string {
		s := sha256.Sum256([]byte(rel))
		return hex.EncodeToString(s[:])[:8]
	}
	casos := map[string]map[string]string{
		"number": {
			"clientes/modelo.dbml": "modelo_001.svg", "pedidos/modelo.dbml": "modelo_002.svg", "stock/modelo.dbml": "modelo_003.svg",
		},
		"folder": {
			"clientes/modelo.dbml": "clientes_modelo.svg", "pedidos/modelo.dbml": "pedidos_modelo.svg", "stock/modelo.dbml": "stock_modelo.svg",
		},
		"hash": {
			"clientes/modelo.dbml": "modelo_" + hash("clientes/modelo.dbml") + ".svg",
			"pedidos/modelo.dbml":  "modelo_" + hash("pedidos/modelo.dbml") + ".svg",
			"stock/modelo.dbml":    "modelo_" + hash("stock/modelo.dbml") + ".svg",
		},
	}
	for estrategia, quiere := range casos {
		t.Run(estrategia, func(t *testing.T) {
			plan := PlanNombres{Colision: estrategia, Aplanar: true, Ahora: ahoraPrueba}
			a, err := ResolverNombres(tres(), []string{"svg"}, plan)
			if err != nil {
				t.Fatal(err)
			}
			got := rutas(a)
			for rel, ruta := range quiere {
				if got[rel] != ruta {
					t.Errorf("%s: %q, quiero %q", rel, got[rel], ruta)
				}
			}
			// Deterministas: el orden de entrada no cambia el resultado.
			inv := tres()
			slices.Reverse(inv)
			b, err := ResolverNombres(inv, []string{"svg"}, plan)
			if err != nil {
				t.Fatal(err)
			}
			if gb := rutas(b); !mapasIguales(got, gb) {
				t.Errorf("no determinista: %v frente a %v", got, gb)
			}
			sinCompartidos(t, a)
		})
	}
}

func mapasIguales(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func sinCompartidos(t *testing.T, ds []Destino) {
	t.Helper()
	vistos := map[string]string{}
	for _, d := range ds {
		if d.Motivo != "" {
			continue
		}
		k := strings.ToLower(d.Ruta)
		if otro, ok := vistos[k]; ok {
			t.Errorf("%s y %s comparten destino %s", otro, d.Relativa, d.Ruta)
		}
		vistos[k] = d.Relativa
	}
}

// Por defecto (error) los afectados se omiten con error y el resto sigue.
func TestColisionPorDefectoEsError(t *testing.T) {
	es := append(tres(), EntradaNombre{Indice: 4, Relativa: "unico.dbml", Carpeta: "raiz", Tipo: "dbml"})
	ds, err := ResolverNombres(es, []string{"svg"}, PlanNombres{Aplanar: true, Ahora: ahoraPrueba})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range ds {
		if d.Relativa == "unico.dbml" {
			if d.Motivo != "" || d.Ruta != "unico.svg" {
				t.Errorf("el no afectado debe resolverse: %+v", d)
			}
			continue
		}
		if d.Motivo != MotivoColision {
			t.Errorf("%s: motivo %q", d.Relativa, d.Motivo)
		}
	}
	// Sin aplanar no hay colisión: cada archivo conserva su carpeta.
	ds, _ = ResolverNombres(tres(), []string{"svg"}, PlanNombres{Ahora: ahoraPrueba})
	if got := rutas(ds); got["pedidos/modelo.dbml"] != "pedidos/modelo.svg" {
		t.Errorf("estructura: %v", got)
	}
}

// Ningún destino compartido ni siquiera tras una estrategia (número que
// choca con otro nombre) ni entre mayúsculas y minúsculas.
func TestNingunDestinoCompartido(t *testing.T) {
	es := []EntradaNombre{
		{Indice: 1, Relativa: "x/m.dbml", Carpeta: "x", Tipo: "dbml"},
		{Indice: 2, Relativa: "y/m.dbml", Carpeta: "y", Tipo: "dbml"},
		{Indice: 3, Relativa: "z/m_001.dbml", Carpeta: "z", Tipo: "dbml"},
		{Indice: 4, Relativa: "w/M.dbml", Carpeta: "w", Tipo: "dbml"},
	}
	for _, c := range Colisiones {
		ds, err := ResolverNombres(es, []string{"svg", "png"}, PlanNombres{Colision: c, Aplanar: true, Ahora: ahoraPrueba})
		if err != nil {
			t.Fatal(err)
		}
		sinCompartidos(t, ds)
		if len(ds) != 8 {
			t.Fatalf("%s: %d destinos, quiero 8 (4 por formato)", c, len(ds))
		}
	}
}

// CA-030: plantilla con todas las marcas y rechazo de destinos que escapan.
func TestPlantillaDeNombre(t *testing.T) {
	plan := PlanNombres{Plantilla: "{project}_{folder}_{name}_{date}", Ahora: ahoraPrueba}
	ds, err := ResolverNombres(tres()[:1], []string{"png"}, plan)
	if err != nil {
		t.Fatal(err)
	}
	if got := ds[0].Ruta; got != "clientes/ventas_clientes_modelo_2026-12-21.png" {
		t.Fatalf("ruta %q", got)
	}
	plan.Plantilla = "{type}-{format}-{index}-{time}"
	ds, err = ResolverNombres(tres()[1:2], []string{"svg"}, plan)
	if err != nil || ds[0].Ruta != "pedidos/dbml-svg-002-090507.svg" {
		t.Fatalf("%+v %v", ds, err)
	}
	plan.Aplanar = true
	plan.Plantilla = "{project}/{name}"
	ds, _ = ResolverNombres(tres()[:1], []string{"svg"}, plan)
	if ds[0].Ruta != "ventas/modelo.svg" {
		t.Fatalf("subcarpeta de plantilla: %q", ds[0].Ruta)
	}

	for _, mala := range []string{"../{name}", "{name}/../../x", `..\{name}`, "/abs/{name}", `C:\{name}`, "C:{name}", "{name}/", "{nombre}", "{name", "name}", "{name}:flujo", "{name}?", "con", "{name}/NUL", "", "a//{name}", "{name}."} {
		plan.Plantilla = mala
		_, err := ResolverNombres(tres()[:1], []string{"svg"}, plan)
		if mala == "" {
			if err != nil {
				t.Errorf("la plantilla vacía usa la predeterminada: %v", err)
			}
			continue
		}
		if _, ok := errors.AsType[*ErrUso](err); !ok {
			t.Errorf("%q debía rechazarse con error de uso: %v", mala, err)
		}
	}
}

// Un nombre de proyecto o carpeta con caracteres peligrosos no puede sacar
// la salida de su carpeta.
func TestValoresPeligrososSeNeutralizan(t *testing.T) {
	e := EntradaNombre{Indice: 1, Relativa: "a.dbml", Carpeta: "..", Proyecto: `..\..\x/y:z`, Tipo: "dbml"}
	ds, err := ResolverNombres([]EntradaNombre{e}, []string{"svg"}, PlanNombres{Plantilla: "{project}-{folder}-{name}", Aplanar: true, Ahora: ahoraPrueba})
	if err != nil {
		t.Fatal(err)
	}
	r := ds[0].Ruta
	if strings.Contains(r, "..") && strings.Contains(r, "/") || strings.ContainsAny(r, `\:`) {
		t.Fatalf("ruta peligrosa %q", r)
	}
	if strings.HasPrefix(r, "/") || strings.HasPrefix(r, "../") {
		t.Fatalf("escapa: %q", r)
	}
}

// RF-029: un resultado por par documento-formato; --group-by format.
func TestMultiformatoYAgrupado(t *testing.T) {
	es := tres()[:1]
	ds, err := ResolverNombres(es, []string{"png", "svg", "fuente"}, PlanNombres{Ahora: ahoraPrueba})
	if err != nil {
		t.Fatal(err)
	}
	var rs []string
	for _, d := range ds {
		rs = append(rs, d.Formato+"="+d.Ruta)
	}
	if !slices.Equal(rs, []string{"png=clientes/modelo.png", "svg=clientes/modelo.svg", "fuente=clientes/modelo.dbml"}) {
		t.Fatalf("%v", rs)
	}
	ds, _ = ResolverNombres(es, []string{"png", "svg"}, PlanNombres{Ahora: ahoraPrueba, AgruparPorFormato: true, Aplanar: true})
	if ds[0].Ruta != "png/modelo.png" || ds[1].Ruta != "svg/modelo.svg" {
		t.Fatalf("group-by: %+v", ds)
	}
	// Por defecto, sin formato, se usa svg? No: sin formatos no hay destinos.
	if ds, err = ResolverNombres(es, nil, PlanNombres{}); err != nil || len(ds) != 0 {
		t.Fatalf("sin formatos: %v %v", ds, err)
	}
}
