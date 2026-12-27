package services

import (
	"reflect"
	"sort"
	"testing"
)

// superficie es la lista de contracts/servicios.md de 001 y de 002. Un método nuevo
// que no figure aquí hace fallar la prueba (principio IV: superficie mínima).
var superficie = map[string][]string{
	"AplicacionService":   {"Estado", "FijarMenu", "FijarMenuHabilitado", "Salir"},
	"PreferenciasService": {"Actualizar", "Obtener", "Restablecer"},
	"RegistroService":     {"Registrar"},
	// 002 · contracts/servicios.md
	"DocumentosService":   {"Abrir", "AplicarCambios", "Cerrar", "Deshacer", "Guardar", "GuardarAlcance", "GuardarComo", "Nuevo", "PasarAUTF8", "Rehacer", "ResolverConflicto"},
	"ProyectosService":    {"AbrirCarpeta", "AbrirPaquete", "Acceso", "CerrarProyecto", "ConcederAcceso", "Convertir", "CrearDesdeCarpeta", "CrearProyecto", "EtiquetarDocumento", "ExplorarCarpeta", "IncorporarDocumentos", "QuitarReciente", "Recientes", "Relocalizar"},
	"HistorialService":    {"AbrirApartado", "Almacenamiento", "Caches", "CambiosApartados", "CrearPunto", "EliminarApartado", "Entradas", "GuardarLimites", "Liberar", "LimpiarCaches", "Previsualizar", "PrevisualizarLiberacion", "PrevisualizarLimites", "Puntos", "Restaurar"},
	"RecuperacionService": {"Pendientes", "Resolver"},
	"CopiasService":       {"Ajustes", "AtenderAvisoNube", "Configurar", "Crear", "FijarDefiniciones", "Listar", "Restaurar", "Verificar"},
	"SesionService":       {"Cargar", "Guardar", "PermitirCierre", "RecuperarBorrador"},
	// 003 · contracts/escena.md
	"RenderizadoService": {"Cancelar", "Resultado", "Solicitar"},
	// 004 · contracts/servicios.md
	"BusquedaService": {"Buscar", "Cancelar", "Resultado"},
	// 006 · contracts/servicios.md (T009; GuardarVista, DiferenciasVista y
	// NivelDetalle llegan con T010 a T012)
	"ModeloService":       {"AbrirVista", "AceptarDiferenciasVista", "BorrarVista", "DecidirSugerencia", "DetalleTablas", "DiferenciasVista", "Explorar", "GuardarVista", "RelacionesLogicas", "RenombrarVista", "Sugerencias", "Vistas", "VistasGuardadas"},
	"ReglasService":       {"Activar", "Listar"},
	"CorreccionesService": {"Aplicar", "Proponer"},
	// 007 · contracts/servicios.md
	"ConversionService":    {"Crear", "Previsualizar"},
	"MotorPlantUMLService": {"Configurar", "Estado"},
	// 010 · contracts/servicios.md
	"EdicionService": {"Aplicar", "Capacidades", "Descartar", "DeshacerOperacion", "Proponer", "Renombrar"},
	// 013 · contracts/servicios.md
	"ConexionesService": {"Actividad", "Autorizacion", "Autorizar", "Borrar", "BorrarCategoria", "Categorias", "ComprobarAhora", "Credenciales", "Estados", "Guardar", "GuardarCategoria", "Listar", "Olvidar", "Probar", "ProbarReutilizando", "Suspender"},
	// 016 · contracts/servicios.md
	"PoliticaService":      {"Actualizar", "Estado", "Importar"},
	"ActualizacionService": {"AvisoRestauracion", "Buscar", "Cancelar", "Descargar", "Estado", "FijarPreferencias", "Instalar"},
	"DiagnosticoService":   {"AcercaDe", "GenerarPaquete", "Registros", "VistaPreviaPaquete"},
	// 005 · contracts/servicios.md (T018 y T008)
	"ComplementoService":  {"AplicarCambiosVisuales", "Deshacer", "Estilos", "GuardarEstilos", "Obtener", "QuitarAjuste", "Rehacer", "ResolverEstilo"},
	"DistribucionService": {"Aplicar", "Cancelar", "Distribuir", "Resultado"},
	// 011 · contracts/servicios.md (T021)
	"ImportacionService": {"Analizar", "Confirmar", "ExportarDDL", "ExportarDrawio"},
	// 014 · contracts/servicios.md (T015)
	"IngenieriaInversaService": {"AplicarDiferencias", "Comparar", "Confirmar", "Definiciones", "Explorar", "Linaje", "Pausar", "Programar", "Proponer", "Reanudar", "RetirarDefiniciones", "VistasBase"},
	"AvisosService":            {"BorrarExclusion", "BorrarRegla", "ConfiguracionRecordatorios", "ConfigurarRecordatorio", "Descartar", "Exclusiones", "GuardarRegla", "Listar", "Reglas", "Resolver"},
	// 017 · contracts/rendimiento.md
	"RendimientoService": {"Estado", "Muestras"},
	// 005 T012 · contracts/servicios.md
	"VentanaLienzoService": {"Abrir", "Cerrar", "Escena", "Estado", "FijarDocumento", "FijarSeleccion"},
	// 011 · contracts/servicios.md (T014)
	// 015 · contracts/servicios.md
	"ComparacionService": {"Abrir", "AplicarModelo", "Comparar", "CompararVistas", "Correspondencias", "DescartarModelo", "DeshacerModelo", "Exportar", "Guardadas", "Guardar", "Importar", "ProponerModelo", "Publicar", "Resolver", "Vincular"},
	"MigracionesService": {"CancelarSimulacion", "Configurar", "DescartarSimulacion", "Generar", "Obtener", "Preparar", "Simular"},
	"ExportacionService": {"BorrarPerfil", "Dimensiones", "Exportar", "GuardarPerfil", "Perfiles", "Planificar", "Plantillas", "Previsualizar", "Seleccion"},
}

// ciclo son los métodos de ciclo de vida que Wails no expone como bindings.
var ciclo = map[string]bool{"ServiceStartup": true, "ServiceShutdown": true, "ServiceName": true, "ServeHTTP": true}

func metodos(v any) []string {
	t := reflect.TypeOf(v)
	var out []string
	for method := range t.Methods() {
		if !ciclo[method.Name] {
			out = append(out, method.Name)
		}
	}
	sort.Strings(out)
	return out
}

func TestSuperficieIgualAlContrato(t *testing.T) {
	registrados := map[string]any{}
	c := reflect.ValueOf(Nuevos(nil))
	for _, field := range c.Fields() {
		s := field.Interface()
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
