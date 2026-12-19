package services

import (
	"reflect"
	"sort"
	"testing"
)

// superficie es la lista de contracts/servicios.md de 001. Un método nuevo
// que no figure aquí hace fallar la prueba (principio IV: superficie mínima).
var superficie = map[string][]string{
	"AplicacionService":   {"Estado"},
	"PreferenciasService": {"Actualizar", "Obtener", "Restablecer"},
	"RegistroService":     {"Registrar"},
}

// ciclo son los métodos de ciclo de vida que Wails no expone como bindings.
var ciclo = map[string]bool{"ServiceStartup": true, "ServiceShutdown": true, "ServiceName": true, "ServeHTTP": true}

func metodos(v any) []string {
	t := reflect.TypeOf(v)
	var out []string
	for i := 0; i < t.NumMethod(); i++ {
		if !ciclo[t.Method(i).Name] {
			out = append(out, t.Method(i).Name)
		}
	}
	sort.Strings(out)
	return out
}

func TestSuperficieIgualAlContrato(t *testing.T) {
	registrados := map[string]any{}
	c := reflect.ValueOf(Nuevos(nil))
	for i := 0; i < c.NumField(); i++ {
		s := c.Field(i).Interface()
		registrados[reflect.TypeOf(s).Elem().Name()] = s
	}
	if len(Registrados(nil)) != c.NumField() {
		t.Fatal("Registrados debe devolver todos los campos de Conjunto")
	}
	if len(registrados) != len(superficie) {
		t.Fatalf("servicios registrados %v, contrato %v", keys(registrados), keys(superficie))
	}
	for nombre, esperados := range superficie {
		s, ok := registrados[nombre]
		if !ok {
			t.Fatalf("falta el servicio %s", nombre)
		}
		if got := metodos(s); !reflect.DeepEqual(got, esperados) {
			t.Fatalf("%s expone %v, el contrato dice %v", nombre, got, esperados)
		}
	}
}

func keys[T any](m map[string]T) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
