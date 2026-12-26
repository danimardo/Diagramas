package services

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"diagramas/internal/projects"
)

// Defecto D28-B (002): reabrir un paquete no borra lo que solo está en la
// carpeta de trabajo porque el reempaquetado falló.

const textoPendiente = "Table pendiente_de_empaquetar {}\n"

func abrirPaqueteConCambioSinEmpaquetar(t *testing.T, externo bool) (*entorno002, string) {
	t.Helper()
	e := nuevo002(t)
	paquete := filepath.Join(t.TempDir(), "ventas.diagramas")
	if err := projects.Empaquetar(e.carpeta, paquete, projects.TopesIniciales()); err != nil {
		t.Fatal(err)
	}
	p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = e.c.Proyectos.ConcederAcceso(ConcederDTO{ProyectoID: p.ID, Recurso: "proyecto", Lectura: true, Escritura: true}); err != nil {
		t.Fatal(err)
	}
	doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
	if err != nil {
		t.Fatal(err)
	}
	reemplazarTodo(t, e, doc, textoPendiente, "g")
	var estorbo string
	if externo { // otra persona sustituye el paquete
		escribir(t, filepath.Join(e.carpeta, "modelos", "ventas.dbml"), "Table de_fuera {}\n")
		if err = os.Remove(paquete); err != nil {
			t.Fatal(err)
		}
		if err = projects.Empaquetar(e.carpeta, paquete, projects.TopesIniciales()); err != nil {
			t.Fatal(err)
		}
	} else { // el temporal del reempaquetado no se puede crear
		estorbo = filepath.Join(filepath.Dir(paquete), ".ventas.diagramas-"+p.ID[:8]+".tmp")
		escribir(t, filepath.Join(estorbo, "x"), "x")
	}
	if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err == nil {
		t.Fatal("el guardado debía fallar")
	}
	if estorbo != "" {
		if err = os.RemoveAll(estorbo); err != nil {
			t.Fatal(err)
		}
	}
	return e, paquete
}

// copiasDe cuenta los archivos de los datos de la aplicación con el texto.
func copiasDe(t *testing.T, dir, texto string) []string {
	t.Helper()
	var out []string
	if err := filepath.WalkDir(dir, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(ruta, ".dbml") {
			return err
		}
		if leer(t, ruta) == texto {
			out = append(out, ruta)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func reiniciar002(t *testing.T, e *entorno002) {
	t.Helper()
	e.n = NuevoNucleo(e.n.op)
	e.c = Nuevos(&Dependencias{Nucleo: e.n, Preferencias: e.n.op.Preferencias, Emisor: e.em})
}

func TestReabrirPaqueteNoPierdeLoSinEmpaquetar(t *testing.T) {
	for nombre, caso := range map[string]struct{ externo, reinicio bool }{
		"fallo de escritura, mismo proceso": {false, false},
		"fallo de escritura, reinicio":      {false, true},
		"conflicto externo, mismo proceso":  {true, false},
		"conflicto externo, reinicio":       {true, true},
	} {
		t.Run(nombre, func(t *testing.T) {
			e, paquete := abrirPaqueteConCambioSinEmpaquetar(t, caso.externo)
			original := leer(t, paquete)
			if caso.reinicio {
				reiniciar002(t, e)
			}
			p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
			if err != nil {
				t.Fatal(err)
			}
			if len(copiasDe(t, e.datos, textoPendiente)) != 1 {
				t.Fatal("se perdió lo que no llegó al paquete")
			}
			if leer(t, paquete) != original {
				t.Fatal("reabrir modificó el paquete")
			}
			if p.Pendiente == nil {
				t.Fatal("no se avisa de lo pendiente")
			}
			quiero := PendienteRecuperado
			if caso.externo {
				quiero = PendienteApartado
			}
			if p.Pendiente.Tipo != quiero {
				t.Fatalf("aviso = %+v", p.Pendiente)
			}
			if _, err = os.Stat(p.Pendiente.Carpeta); err != nil {
				t.Fatal(err)
			}
			doc, err := e.c.Documentos.Abrir(AbrirDTO{ProyectoID: p.ID, DocumentoID: idVentas})
			if err != nil {
				t.Fatal(err)
			}
			if caso.externo {
				return
			}
			if doc.Texto != textoPendiente {
				t.Fatalf("texto recuperado = %q", doc.Texto)
			}
			// Guardar lo lleva al paquete y el aviso desaparece al reabrir.
			if _, err = e.c.Documentos.Guardar(RefDocumentoDTO{DocumentoID: idVentas}); err != nil {
				t.Fatal(err)
			}
			reiniciar002(t, e)
			p, err = e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
			if err != nil || p.Pendiente != nil {
				t.Fatalf("tras guardar: %+v %v", p.Pendiente, err)
			}
			destino := filepath.Join(t.TempDir(), "x")
			if err = projects.ExtraerPaquete(paquete, destino, projects.TopesIniciales()); err != nil {
				t.Fatal(err)
			}
			if leer(t, filepath.Join(destino, "modelos", "ventas.dbml")) != textoPendiente {
				t.Fatal("el paquete no recibió lo recuperado")
			}
		})
	}
}

func TestConvertirConLoSinEmpaquetarNoLoDejaAtras(t *testing.T) {
	e, paquete := abrirPaqueteConCambioSinEmpaquetar(t, false)
	p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
	if err != nil {
		t.Fatal(err)
	}
	destino := filepath.Join(t.TempDir(), "carpeta")
	_, err = e.c.Proyectos.Convertir(ConvertirDTO{ProyectoID: p.ID, Destino: destino})
	exigirCodigo(t, err, CodigoProyectoConCambios)
}

// Sin nada pendiente no hay aviso ni copias apartadas, tampoco si el paquete
// cambió fuera entre dos aperturas.
func TestReabrirPaqueteSinPendientesNoAvisa(t *testing.T) {
	e := nuevo002(t)
	paquete := filepath.Join(t.TempDir(), "ventas.diagramas")
	for i, texto := range []string{"Table uno {}\n", "Table dos {}\n"} {
		escribir(t, filepath.Join(e.carpeta, "modelos", "ventas.dbml"), texto)
		_ = os.Remove(paquete)
		if err := projects.Empaquetar(e.carpeta, paquete, projects.TopesIniciales()); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
			if err != nil || p.Pendiente != nil {
				t.Fatalf("vuelta %d: %+v %v", i, p.Pendiente, err)
			}
		}
	}
}

// Sin sello (instalación anterior o sello no escrito) o desde otra ruta con el
// mismo proyecto, lo pendiente se aparta: nunca se mezcla ni se borra.
func TestLoPendienteSinSelloODeOtraRutaSeAparta(t *testing.T) {
	for _, otraRuta := range []bool{false, true} {
		e, paquete := abrirPaqueteConCambioSinEmpaquetar(t, false)
		reiniciar002(t, e)
		if otraRuta {
			copia := filepath.Join(t.TempDir(), "copia.diagramas")
			escribir(t, copia, leer(t, paquete))
			paquete = copia
		} else {
			sellos, _ := filepath.Glob(filepath.Join(e.datos, "trabajo", "*.sello"))
			if len(sellos) != 1 {
				t.Fatalf("sellos: %v", sellos)
			}
			if err := os.Remove(sellos[0]); err != nil {
				t.Fatal(err)
			}
		}
		p, err := e.c.Proyectos.AbrirPaquete(RutaDTO{Ruta: paquete})
		if err != nil {
			t.Fatal(err)
		}
		if p.Pendiente == nil || p.Pendiente.Tipo != PendienteApartado || len(copiasDe(t, p.Pendiente.Carpeta, textoPendiente)) != 1 {
			t.Fatalf("otra ruta=%v: %+v", otraRuta, p.Pendiente)
		}
	}
}
