package services

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/reverse"
	"diagramas/internal/validation"
)

// tresBandas deja un proyecto con un documento recién importado y el catálogo
// (v1) que los casos pueden alterar antes de comparar. Ningún SQL: el lector
// es un doble sobre el corpus.
type tresBandas struct {
	*entornoInversa
	cmp      *ComparacionService
	mig      *MigracionesService
	proyecto string
	doc      DocumentoDTO
	cambiar  func(map[string]any)
}

func nuevoTresBandas(t *testing.T) *tresBandas {
	t.Helper()
	x := &tresBandas{entornoInversa: nuevoInversa(t)}
	x.dep.Leer = func(context.Context, string, string) (reverse.Fuente, error) {
		datos, err := os.ReadFile(corpusCatalogo(t, x.catalog))
		if err != nil {
			return reverse.Fuente{}, err
		}
		if x.cambiar != nil {
			var m map[string]any
			if err = json.Unmarshal(datos, &m); err != nil {
				return reverse.Fuente{}, err
			}
			x.cambiar(m)
			if datos, err = json.Marshal(m); err != nil {
				return reverse.Fuente{}, err
			}
		}
		return reverse.LeerFuente(datos)
	}
	p := x.abrirVentas(t, true)
	x.proyecto, x.doc = p.ID, x.importarEn(t, p.ID)
	d := &Dependencias{Nucleo: x.n, ModeloDBML: analizadorDBML(t), Emisor: x.em, Ingenieria: x.dep}
	d.Migraciones = &DependenciasMigraciones{Origen: OrigenesMigraciones(d), Emisor: x.em}
	x.cmp, x.mig = NuevoComparacion(d), NuevoMigraciones(d)
	return x
}

func (x *tresBandas) editar(t *testing.T, antes, despues string) {
	t.Helper()
	texto, rev := x.n.docs.Texto(x.doc.ID)
	if !strings.Contains(texto, antes) {
		t.Fatalf("el DBML no contiene %q:\n%s", antes, texto)
	}
	docs := &DocumentosService{n: x.n}
	if _, err := docs.AplicarCambios(CambiosDTO{DocumentoID: x.doc.ID, RevisionBase: rev, Grupo: "prueba", Origen: "codigo",
		Cambios: []CambioDTO{{Desde: 0, Hasta: len([]rune(texto)), Texto: strings.Replace(texto, antes, despues, 1)}}}); err != nil {
		t.Fatal(err)
	}
}

func (x *tresBandas) pedir(conexion string) (ComparacionDTO, error) {
	base := OrigenDTO{Tipo: "importacion", DocumentoID: x.doc.ID}
	return x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: OrigenDTO{Tipo: "documento", DocumentoID: x.doc.ID},
		Destino: OrigenDTO{Tipo: "conexion", ConexionID: conexion}, Base: &base})
}

// columna devuelve la columna de una tabla del catálogo JSON.
func columnaCatalogo(m map[string]any, tabla, columna string) map[string]any {
	for _, o := range m["objetos"].([]any) {
		obj := o.(map[string]any)
		if obj["nombre"] != tabla {
			continue
		}
		for _, c := range obj["columnas"].([]any) {
			if col := c.(map[string]any); col["nombre"] == columna {
				return col
			}
		}
	}
	return nil
}

// Lo que el modelo no sabe expresar (vistas, nulos, predeterminados) no puede
// figurar como cambio local: sin tocar nada, no hay diferencias.
func TestTresBandasSinCambiosNoMuestraDiferencias(t *testing.T) {
	x := nuevoTresBandas(t)
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if !r.SinDiferencias {
		t.Fatalf("diferencias: %+v\nconflictos: %+v", r.Diferencias, r.Conflictos)
	}
}

// CA-060: se muestran las tres longitudes y dejar pendiente no toca el modelo.
func TestTresBandasConflictoConLasTresLongitudes(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `"character varying(80)"`, `"character varying(150)"`)
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "clientes", "nombre")["tipo"] = "character varying(200)" }
	antes, _ := x.n.docs.Texto(x.doc.ID)
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Conflictos) != 1 || len(r.Diferencias) != 0 {
		t.Fatalf("diferencias: %+v\nconflictos: %+v", r.Diferencias, r.Conflictos)
	}
	c := r.Conflictos[0]
	if c.Base != "character varying(80)" || c.Local != "character varying(150)" || c.Remoto != "character varying(200)" || c.Resolucion != "pendiente" {
		t.Fatalf("conflicto: %+v", c)
	}
	if _, err = x.cmp.Resolver(ResolverConflictosDTO{ComparacionID: r.ID, Conflictos: []string{c.ID}, Resolucion: "pendiente"}); err != nil {
		t.Fatal(err)
	}
	if despues, _ := x.n.docs.Texto(x.doc.ID); despues != antes {
		t.Fatal("comparar no debe tocar el modelo")
	}
}

// Los cambios independientes de cada parte son compatibles.
func TestTresBandasCambiosIndependientes(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, `Ref fk_clientes_pais: "ventas"."clientes"."pais" > "maestros"."paises"."codigo" [delete: set null]`, "Table aviso {\n  id integer [pk]\n}")
	x.cambiar = func(m map[string]any) { columnaCatalogo(m, "lineas", "cantidad")["tipo"] = "bigint" }
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Conflictos) != 0 {
		t.Fatalf("conflictos: %+v", r.Conflictos)
	}
	tiene := func(tipo, elemento, origen string) bool {
		for _, d := range r.Diferencias {
			if d.Tipo == tipo && d.ElementoTipo == elemento && d.Origen == origen {
				return true
			}
		}
		return false
	}
	if !tiene("alta", "tabla", "local") || !tiene("baja", "foranea", "local") || !tiene("cambio", "columna", "remoto") {
		t.Fatalf("diferencias: %+v", r.Diferencias)
	}
	for _, d := range r.Diferencias {
		if d.ElementoTipo == "vista" || d.ElementoTipo == "indice" || d.Aspecto == "nula" && !strings.Contains(d.Objeto, "aviso") {
			t.Fatalf("cambio local falso: %+v", d)
		}
	}
}

func TestTresBandasSinImportacionOConOtraConexion(t *testing.T) {
	x := nuevoTresBandas(t)
	if _, err := x.pedir("c2"); !validation.Es(err, CodigoCmpSinImportacion) {
		t.Fatalf("otra conexión: %v", err)
	}
	doc := OrigenDTO{Tipo: "documento", DocumentoID: x.doc.ID}
	base := OrigenDTO{Tipo: "importacion", DocumentoID: x.doc.ID}
	if _, err := x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: doc, Destino: doc, Base: &base}); !validation.Es(err, CodigoCmpOrigenNoAdmitido) {
		t.Fatalf("sin conexión: %v", err)
	}
	if err := os.Remove(filepath.Join(x.carpeta, "ingenieria", x.doc.ID+".json")); err != nil {
		t.Fatal(err)
	}
	if _, err := x.pedir("c1"); !validation.Es(err, CodigoCmpSinImportacion) {
		t.Fatalf("sin importación: %v", err)
	}
	// Recuperación: sin la opción, la comparación de siempre sigue funcionando.
	if _, err := x.cmp.Comparar(CompararDTO{ProyectoID: x.proyecto, Origen: doc, Destino: OrigenDTO{Tipo: "conexion", ConexionID: "c1"}}); err != nil {
		t.Fatal(err)
	}
}

// Las resoluciones no se trasladan aún a las operaciones: no se prepara una
// migración que las ignoraría (CA-060).
func TestTresBandasNoPreparaMigracion(t *testing.T) {
	x := nuevoTresBandas(t)
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.mig.Preparar(PrepararDTO{ProyectoID: x.proyecto, ComparacionID: r.ID, Motor: "postgres", Version: "16"}); !validation.Es(err, CodigoMigTresBandas) {
		t.Fatalf("preparar: %v", err)
	}
}

// Quitar un «not null» escrito es ambiguo en DBML: se conserva el de la base.
func TestTresBandasQuitarNotNullNoEsUnCambio(t *testing.T) {
	x := nuevoTresBandas(t)
	x.editar(t, " [not null]", "")
	r, err := x.pedir("c1")
	if err != nil {
		t.Fatal(err)
	}
	if !r.SinDiferencias {
		t.Fatalf("diferencias: %+v", r.Diferencias)
	}
}
