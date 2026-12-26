package services

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// 016 T023 (R2-01, RF-130): barrido. Toda acción de los servicios expuestos a
// la interfaz que modifica algo, importa, convierte, conecta, compara o
// migra llama a `exigir` (la guarda de política) o está en la lista de
// exentas con su motivo. Los servicios que lleguen después (015) no pasan
// desapercibidos: un método nuevo con un verbo de acción sin guarda ni
// exención hace fallar la prueba.

// verbos que indican una acción bloqueable (prefijo del nombre del método).
var reAccion = regexp.MustCompile(`^(Aplicar|Crear|Guardar|Eliminar|Borrar|Renombrar|Mover|Duplicar|Importar|Convertir|Conectar|Comparar|Migrar|Generar|Restaurar|Deshacer|Rehacer|Fijar|Establecer|Anadir|Añadir|Quitar|Vincular|Desvincular|Editar|Cambiar|Reemplazar|Programar|Ejecutar|Confirmar|Descartar|Aceptar|Rechazar|Marcar|Exportar|Reconstruir|Regenerar|Resolver|Corregir|Escribir|Publicar|Sincronizar|Reparar|Reordenar|Insertar|Agrupar|Actualizar|Instalar|Desinstalar|Olvidar|Borrar)`)

// exentas son acciones de la interfaz que no se bloquean aunque tengan verbo
// de acción: las permitidas siempre (RF-130) y las que no modifican el
// trabajo del usuario.
var exentas = map[string]string{
	"DocumentosService.Guardar":   "terminar: guardar lo ya editado (RF-ACL-073)",
	"ExportacionService.Exportar": "exportar-copia: permitido siempre (RF-130)",
	"ConexionesService.Olvidar":   "olvidar credenciales protege al usuario: permitido siempre",
	// Terminar el trabajo en curso: permitido siempre (RF-130, RF-ACL-073).
	"DocumentosService.GuardarComo":       "terminar: guardar lo ya editado (RF-ACL-073)",
	"DocumentosService.GuardarAlcance":    "terminar: guardar lo ya editado (RF-ACL-073)",
	"DocumentosService.ResolverConflicto": "terminar: resolver un conflicto de guardado del trabajo en curso",
	"HistorialService.CrearPunto":         "terminar: un punto manual protege el trabajo en curso",
	"SesionService.Guardar":               "terminar: guardar la sesión protege el trabajo en curso",
	// Ajustes y estado local de la propia aplicación, sin tocar documentos
	// ni conectar con bases externas.
	"ActualizacionService.FijarPreferencias": "preferencias de actualización: la actualización es la salida del modo restringido",
	"AplicacionService.FijarMenu":            "estado del menú",
	"AplicacionService.FijarMenuHabilitado":  "estado del menú",
	"AplicacionService.Salir":                "cerrar la ventana",
	"VentanaLienzoService.FijarDocumento":    "qué documento muestra la otra ventana: no modifica nada",
	"VentanaLienzoService.FijarSeleccion":    "selección visible en la otra ventana: no modifica nada",
	"AvisosService.BorrarExclusion":          "ajuste local de los avisos",
	"AvisosService.BorrarRegla":              "ajuste local de los avisos",
	"AvisosService.GuardarRegla":             "ajuste local de los avisos",
	"ExportacionService.GuardarPerfil":       "perfiles de exportación: exportar copia está permitido siempre",
	"ExportacionService.BorrarPerfil":        "perfiles de exportación: exportar copia está permitido siempre",
	"ProyectosService.QuitarReciente":        "lista de recientes local",
	// No modifican nada o no ejecutan la acción bloqueable.
	"ComplementoService.ResolverEstilo":  "solo lectura: calcula el estilo efectivo",
	"ComparacionService.DescartarModelo": "olvida una propuesta: no modifica nada",
	"ConexionesService.Guardar":          "guardar la configuración no conecta: usarla se bloquea en ingeniería inversa (OpImportar, OpComparar)",
	"ConexionesService.BorrarCategoria":  "configuración local de entornos: no toca documentos ni conecta, como Guardar",
	"IngenieriaInversaService.Programar": "guarda la programación: cada ejecución exige OpComparar al correr",
}

type metodo struct {
	servicio, nombre string
	guardas          []string
}

func metodosDeServicios(t *testing.T) []metodo {
	t.Helper()
	ficheros, _ := filepath.Glob("*.go")
	var servicios []metodo
	// guardasPorNombre agrupa lo que garantiza cada función o método del
	// paquete por su nombre y lo que llama (aproximación por nombre: basta
	// para seguir un método expuesto hasta el ayudante interno que exige).
	guardasPorNombre := map[string][]string{}
	llamadasPorNombre := map[string][]string{}
	fset := token.NewFileSet()
	for _, f := range ficheros {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		arbol, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range arbol.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			var guardas, llama []string
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				c, esLlamada := n.(*ast.CallExpr)
				if !esLlamada {
					return true
				}
				switch fun := c.Fun.(type) {
				case *ast.SelectorExpr:
					if (fun.Sel.Name == "exigir" || fun.Sel.Name == "iniciarTrabajo") && len(c.Args) == 1 {
						if a, esSel := c.Args[0].(*ast.SelectorExpr); esSel {
							guardas = append(guardas, a.Sel.Name)
						}
					} else {
						llama = append(llama, fun.Sel.Name)
					}
				case *ast.Ident:
					llama = append(llama, fun.Name)
				}
				return true
			})
			nombre := fd.Name.Name
			guardasPorNombre[nombre] = append(guardasPorNombre[nombre], guardas...)
			llamadasPorNombre[nombre] = append(llamadasPorNombre[nombre], llama...)
			if fd.Recv == nil || !fd.Name.IsExported() {
				continue
			}
			star, ok := fd.Recv.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			if id, ok := star.X.(*ast.Ident); ok && strings.HasSuffix(id.Name, "Service") {
				servicios = append(servicios, metodo{servicio: id.Name, nombre: nombre})
			}
		}
	}
	// Cierre transitivo hasta tres saltos por ayudantes internos.
	alcanzan := func(nombre string) []string {
		vistos := map[string]bool{nombre: true}
		front := []string{nombre}
		var gs []string
		for salto := 0; salto <= 3 && len(front) > 0; salto++ {
			var sig []string
			for _, f := range front {
				gs = append(gs, guardasPorNombre[f]...)
				for _, l := range llamadasPorNombre[f] {
					if !vistos[l] && !ast.IsExported(l) || !vistos[l] && salto == 0 {
						vistos[l] = true
						sig = append(sig, l)
					}
				}
			}
			front = sig
		}
		return gs
	}
	for i := range servicios {
		servicios[i].guardas = alcanzan(servicios[i].nombre)
	}
	sort.Slice(servicios, func(i, j int) bool {
		return servicios[i].servicio+servicios[i].nombre < servicios[j].servicio+servicios[j].nombre
	})
	return servicios
}

func TestTodaAccionBloqueableLlamaALaGuardaOEstaExenta(t *testing.T) {
	var sinGuarda, vistas []string
	guardadas := 0
	for _, m := range metodosDeServicios(t) {
		id := m.servicio + "." + m.nombre
		vistas = append(vistas, id)
		if len(m.guardas) > 0 {
			guardadas++
			continue
		}
		if !reAccion.MatchString(m.nombre) {
			continue
		}
		if _, ok := exentas[id]; !ok {
			sinGuarda = append(sinGuarda, id)
		}
	}
	if guardadas < 10 {
		t.Fatalf("el barrido solo encuentra %d acciones con guarda: ¿cambió la forma de llamarla?", guardadas)
	}
	if len(sinGuarda) > 0 {
		t.Errorf("acciones sin guarda ni exención (llame a exigir o añádalas a exentas con su motivo):\n  %s", strings.Join(sinGuarda, "\n  "))
	}
	// Una exención que ya no existe es una exención muerta.
	for id := range exentas {
		if !slices.Contains(vistas, id) {
			t.Errorf("exención sin método: %s", id)
		}
	}
}

// Cada operación bloqueable se rechaza en modo restringido y las permitidas
// no (R2-01), comprobado sobre el núcleo real y la guarda real.
func TestExigirEnModoRestringido(t *testing.T) {
	n := &Nucleo{}
	n.FijarGuarda(policy.NuevaGuarda("1.0.0"))
	for _, op := range []policy.Operacion{policy.OpEditar, policy.OpImportar, policy.OpConectar, policy.OpComparar, policy.OpMigrar, policy.OpConvertir} {
		if err := n.exigir(op); err != nil {
			t.Fatalf("%s sin mínima superior: %v", op, err)
		}
	}
	g := policy.NuevaGuarda("1.0.0")
	g.FijarMinima("1.1.0")
	n.FijarGuarda(g)
	for _, op := range []policy.Operacion{policy.OpEditar, policy.OpImportar, policy.OpConectar, policy.OpComparar, policy.OpMigrar, policy.OpConvertir} {
		if err := n.exigir(op); !validation.Es(err, policy.CodigoRestringido) {
			t.Errorf("%s debía dar %s: %v", op, policy.CodigoRestringido, err)
		}
	}
	for _, op := range []policy.Operacion{policy.OpLeer, policy.OpExportarCopia, policy.OpDiagnostico, policy.OpActualizar, policy.OpSalir, policy.OpCancelar, policy.OpTerminar} {
		if err := n.exigir(op); err != nil {
			t.Errorf("%s debe permitirse siempre: %v", op, err)
		}
	}
}
