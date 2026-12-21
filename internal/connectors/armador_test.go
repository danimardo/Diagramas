package connectors_test

import (
	"strings"
	"testing"

	"diagramas/internal/connectors"
)

// Ampliación de 013 (D-EJ-04): rutinas, triggers, secuencias, dependencias y
// definiciones del armador, con filtro, topes y partes no leídas.

func motivo(cat connectors.Catalogo, parte string) string {
	for _, p := range cat.PartesNoLeidas {
		if p.Parte == parte {
			return p.Motivo
		}
	}
	return ""
}

func TestArmadorAmpliacionRespetaElFiltro(t *testing.T) {
	a := connectors.NuevoArmador(connectors.MotorPostgres, "18", connectors.Filtro{Esquemas: []string{"ventas"}})
	a.Objeto("ventas", "v", connectors.TipoVista)
	a.Objeto("otro", "w", connectors.TipoVista)
	a.Definicion("ventas", "v", "SELECT 1", true)
	a.Definicion("otro", "w", "SELECT 2", true)
	a.Materializada("ventas", "v")
	a.Rutina(connectors.Rutina{Esquema: "ventas", Nombre: "f()", Funcion: true, Definicion: "x"}, true)
	a.Rutina(connectors.Rutina{Esquema: "otro", Nombre: "g()"}, true)
	a.Trigger(connectors.Trigger{Esquema: "ventas", Nombre: "t", Tabla: "v", Definicion: "y"}, true)
	a.Secuencia(connectors.Secuencia{Esquema: "otro", Nombre: "s"})
	a.Dependencia(connectors.Dependencia{
		Origen:  connectors.Referencia{Categoria: connectors.RefVista, Esquema: "ventas", Nombre: "v"},
		Destino: connectors.Referencia{Categoria: connectors.RefObjeto, Esquema: "otro", Nombre: "w"}})
	cat := a.Catalogo()
	if len(cat.Objetos) != 1 || cat.Objetos[0].Definicion != "SELECT 1" || !cat.Objetos[0].Materializada {
		t.Fatalf("objetos: %+v", cat.Objetos)
	}
	if len(cat.Rutinas) != 1 || len(cat.Triggers) != 1 || len(cat.Secuencias) != 0 || len(cat.Dependencias) != 0 {
		t.Fatalf("fuera del filtro: %+v", cat)
	}
	if len(cat.PartesNoLeidas) != 0 {
		t.Fatalf("no debe haber partes no leídas: %v", cat.PartesNoLeidas)
	}
}

func TestArmadorDefinicionSinPermisoYTope(t *testing.T) {
	a := connectors.NuevoArmador(connectors.MotorSQLServer, "2022", connectors.Filtro{})
	a.Objeto("s", "v", connectors.TipoVista)
	a.Definicion("s", "v", "", false) // nulo: sin permiso
	a.Rutina(connectors.Rutina{Esquema: "s", Nombre: "p", Definicion: strings.Repeat("x", connectors.MaxDefinicionBytes+1)}, true)
	cat := a.Catalogo()
	if motivo(cat, connectors.ParteDefiniciones) == "" {
		t.Fatalf("faltan las partes de definiciones: %v", cat.PartesNoLeidas)
	}
	var permisos, tope bool
	for _, p := range cat.PartesNoLeidas {
		if p.Parte == connectors.ParteDefiniciones {
			permisos = permisos || p.Motivo == string(connectors.ClasePermisos)
			tope = tope || p.Motivo == connectors.MotivoTope
		}
	}
	if !permisos || !tope {
		t.Fatalf("permisos=%v tope=%v: %v", permisos, tope, cat.PartesNoLeidas)
	}
	if len(cat.Rutinas) != 1 || cat.Rutinas[0].Definicion != "" {
		t.Fatalf("la definición excesiva no debe guardarse: %+v", cat.Rutinas)
	}
}

func TestArmadorTopeDeRutinas(t *testing.T) {
	a := connectors.NuevoArmador(connectors.MotorMySQL, "8.4", connectors.Filtro{})
	for i := range connectors.MaxObjetos + 3 {
		a.Rutina(connectors.Rutina{Esquema: "s", Nombre: "r" + strings.Repeat("a", i%7) + string(rune('A'+i%26)) + string(rune('a'+(i/26)%26)) + string(rune('0'+(i/676)%10))}, true)
	}
	cat := a.Catalogo()
	if len(cat.Rutinas) != connectors.MaxObjetos {
		t.Fatalf("%d rutinas", len(cat.Rutinas))
	}
	if motivo(cat, connectors.ParteRutinas) != connectors.MotivoTope {
		t.Fatalf("falta el tope: %v", cat.PartesNoLeidas)
	}
}

func TestArmadorNoSoportada(t *testing.T) {
	a := connectors.NuevoArmador(connectors.MotorODBC, "x", connectors.Filtro{})
	a.NoSoportada(connectors.ParteRutinas)
	if got := motivo(a.Catalogo(), connectors.ParteRutinas); got != connectors.MotivoNoSoportado {
		t.Fatalf("motivo %q", got)
	}
}
