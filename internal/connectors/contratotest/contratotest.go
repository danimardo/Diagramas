// Package contratotest reúne la prueba de contrato común de los conectores
// (013 T006). La usan las pruebas de cada motor, con bases desechables.
package contratotest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"diagramas/internal/connectors"
)

// Caso de la prueba de contrato.
type Caso struct {
	Conexion connectors.Conexion
	Secreto  *connectors.Secreto
	Filtro   connectors.Filtro
	// Esperado son los objetos `esquema.nombre` que deben aparecer.
	Esperado []string
}

// SinSecreto indica que texto no contiene el secreto.
func SinSecreto(texto, secreto string) bool {
	return secreto == "" || !strings.Contains(texto, secreto)
}

// Probar aplica el contrato de Conector.
func Probar(t *testing.T, c connectors.Conector, caso Caso) connectors.Catalogo {
	t.Helper()
	if !slices.Contains(connectors.Motores(), c.Motor()) {
		t.Fatalf("motor desconocido: %q", c.Motor())
	}
	secreto := caso.Secreto.Valor()

	// Éxito: probar y leer.
	info, fallo := c.Probar(t.Context(), caso.Conexion, caso.Secreto)
	if fallo != nil {
		t.Fatalf("probar: %v", fallo)
	}
	if info.Version == "" || !info.Admitida {
		t.Fatalf("información del servidor: %+v", info)
	}
	cat, fallo := c.LeerCatalogo(t.Context(), caso.Conexion, caso.Secreto, caso.Filtro)
	if fallo != nil {
		t.Fatalf("leer catálogo: %v", fallo)
	}
	nombres := make([]string, 0, len(cat.Objetos))
	for _, o := range cat.Objetos {
		nombres = append(nombres, o.Esquema+"."+o.Nombre)
		if !caso.Filtro.Incluye(o.Esquema) {
			t.Errorf("objeto fuera del filtro: %s", o.Esquema)
		}
		for i, col := range o.Columnas {
			if col.Nombre == "" || col.Tipo == "" && o.Tipo == connectors.TipoTabla && cat.Motor != connectors.MotorSQLite {
				t.Errorf("%s.%s: columna incompleta %+v", o.Esquema, o.Nombre, col)
			}
			if i > 0 && o.Columnas[i-1].Posicion > col.Posicion {
				t.Errorf("%s.%s: columnas sin ordenar", o.Esquema, o.Nombre)
			}
		}
		for _, r := range o.Restricciones {
			if len(r.Columnas) == 0 || slices.Contains(r.Columnas, "") {
				t.Errorf("%s.%s: restricción %s incompleta", o.Esquema, o.Nombre, r.Nombre)
			}
			if r.Tipo == connectors.RestriccionForanea && (r.TablaReferida == "" || len(r.ColumnasReferidas) != len(r.Columnas)) {
				t.Errorf("%s.%s: clave foránea %s incompleta", o.Esquema, o.Nombre, r.Nombre)
			}
		}
	}
	if !slices.IsSorted(nombres) {
		t.Errorf("objetos sin ordenar: %v", nombres)
	}
	for _, e := range caso.Esperado {
		if !slices.Contains(nombres, e) {
			t.Errorf("falta %s en %v", e, nombres)
		}
	}
	if !SinSecreto(fmt.Sprintf("%+v %#v", cat, cat), secreto) {
		t.Error("el catálogo contiene el secreto")
	}

	// Fallo: contexto cancelado.
	ctx, cancelar := context.WithCancel(t.Context())
	cancelar()
	if _, fallo := c.LeerCatalogo(ctx, caso.Conexion, caso.Secreto, caso.Filtro); fallo == nil {
		t.Error("una lectura cancelada debe fallar")
	} else {
		comprobarFallo(t, fallo, secreto)
	}

	// Recuperación: tras el fallo, la lectura vuelve a funcionar.
	if _, fallo := c.LeerCatalogo(t.Context(), caso.Conexion, caso.Secreto, caso.Filtro); fallo != nil {
		t.Errorf("recuperación tras cancelar: %v", fallo)
	}
	return cat
}

func comprobarFallo(t *testing.T, f *connectors.Fallo, secreto string) {
	t.Helper()
	if !slices.Contains(connectors.Clases(), f.Clase) {
		t.Errorf("clase fuera de RF-123: %q", f.Clase)
	}
	if !SinSecreto(f.Error(), secreto) || !SinSecreto(fmt.Sprintf("%+v", f), secreto) {
		t.Error("el fallo contiene el secreto")
	}
}

// ComprobarFallo comprueba la clase esperada y la ausencia del secreto.
func ComprobarFallo(t *testing.T, f *connectors.Fallo, clase connectors.Clase, secreto string) {
	t.Helper()
	if f == nil {
		t.Fatalf("se esperaba un fallo %s", clase)
	}
	comprobarFallo(t, f, secreto)
	if f.Clase != clase {
		t.Errorf("clase %s, esperada %s (%v)", f.Clase, clase, f)
	}
}
