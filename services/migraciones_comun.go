package services

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"diagramas/internal/compare"
	"diagramas/internal/migrations"
	"diagramas/internal/recovery"
	"diagramas/internal/reverse"
	"diagramas/internal/schema/diff"
	"diagramas/internal/schema/relations"
	"diagramas/internal/validation"
)

// Códigos propios de 015 (contracts/servicios.md).
const (
	CodigoCmpMotorNoAdmitido  = "CMP-MOTOR-NO-ADMITIDO"
	CodigoCmpNoDisponible     = "CMP-NO-DISPONIBLE"
	CodigoCmpModeloConErrores = "CMP-MODELO-CON-ERRORES"
	CodigoCmpNoEncontrada     = "CMP-NO-ENCONTRADA"
	CodigoCmpOrigenNoAdmitido = "CMP-ORIGEN-NO-ADMITIDO"
	CodigoCmpSinImportacion   = "CMP-SIN-IMPORTACION"
	CodigoMigNoEncontrada     = "MIG-NO-ENCONTRADA"
	CodigoMigRutaNoValida     = "MIG-RUTA-NO-VALIDA"
	CodigoMigConfiguracion    = "MIG-CONFIGURACION-NO-VALIDA"
)

// EventoSimulacionProgreso informa del avance de una simulación (RF-063o).
const EventoSimulacionProgreso = "simulacion:progreso"

// SimulacionProgresoEventoDTO es la carga de EventoSimulacionProgreso.
type SimulacionProgresoEventoDTO struct {
	TareaID     string  `json:"tareaId"`
	MigracionID string  `json:"migracionId"`
	Estado      string  `json:"estado"` // en-curso, lenta, completada o cancelada
	Progreso    float64 `json:"progreso"`
}

// OrigenLeido es un origen de comparación ya leído: su estructura, los
// metadatos y la cobertura. No lleva credenciales.
type OrigenLeido struct {
	Instantanea diff.Instantanea
	Cobertura   diff.Cobertura
	// Motor del origen; vacío si no se conoce (un modelo sin dialecto).
	Motor    migrations.Motor
	Version  string
	Etiqueta string
	// Instante de la instantánea del catálogo (RF-128); cero si no aplica.
	Instante time.Time
	// ConexionID de la que salió una importación original; vacío en el resto.
	ConexionID string
	// Importacion original completa (tipo «importacion») y lectura completa
	// del catálogo (tipo «conexion»), para comparar a tres bandas.
	Importacion *reverse.Importacion
	Fuente      *reverse.Fuente
	// Modelo: la instantánea sale de un modelo DBML (documento o vista) y lleva
	// solo lo escrito en él.
	Modelo bool
	// TablasVista son las tablas que nombra una vista guardada, sigan o no en
	// el modelo.
	TablasVista []string
}

// DependenciasMigraciones de 015, inyectadas por la composición. Ninguna
// abre una conexión ejecutora ni ejecuta SQL de migración.
type DependenciasMigraciones struct {
	// Origen lee un origen: un documento, una vista, una revisión o la
	// conexión (con el lector de catálogo de 013).
	Origen func(ctx context.Context, proyectoID string, o OrigenDTO) (OrigenLeido, error)
	// Tablas de equivalencias; nil usa las incrustadas.
	Tablas *migrations.Tablas
	// Biblioteca local de conjuntos de correspondencias; vacío la desactiva.
	DirBiblioteca string
	Emisor        Emisor
	Reloj         func() time.Time
	// Pausa se invoca al empezar una simulación; solo la usan las pruebas.
	Pausa func()
	// Temporizador y Cronometro sustituyen el tiempo real en las pruebas.
	Temporizador func(time.Duration, func()) (parar func() bool)
	Cronometro   func() func() time.Duration

	mu            sync.Mutex
	comparaciones map[string]*comparacionViva
	migraciones   map[string]*migracionViva
	tareas        map[string]context.CancelFunc
	esperas       map[string]chan struct{}
}

func (d *DependenciasMigraciones) ahora() time.Time {
	if d.Reloj != nil {
		return d.Reloj().UTC()
	}
	return time.Now().UTC()
}

func (d *DependenciasMigraciones) tablas() (*migrations.Tablas, error) {
	if d.Tablas != nil {
		return d.Tablas, nil
	}
	t, err := migrations.CargarTablas()
	if err != nil {
		return nil, err
	}
	d.Tablas = t
	return t, nil
}

func (d *DependenciasMigraciones) emitir(nombre string, datos any) {
	if d.Emisor != nil {
		d.Emisor.Emitir(nombre, datos)
	}
}

func migracionesDe(d *Dependencias) (*DependenciasMigraciones, error) {
	if d == nil || d.Migraciones == nil || d.Migraciones.Origen == nil {
		return nil, validation.Nuevo(CodigoCmpNoDisponible, nil)
	}
	m := d.Migraciones
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.comparaciones == nil {
		m.comparaciones, m.migraciones = map[string]*comparacionViva{}, map[string]*migracionViva{}
		m.tareas, m.esperas = map[string]context.CancelFunc{}, map[string]chan struct{}{}
	}
	return m, nil
}

func nuevoIDMig(prefijo string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return prefijo + "-" + hex.EncodeToString(b)
}

// OrigenDTO identifica un origen de comparación.
//   - documento: el modelo de un documento (y su revisión);
//   - vista: una vista guardada de un documento;
//   - conexion: el catálogo de una conexión de 013 (solo lectura);
//   - importacion: la importación original guardada en el proyecto.
type OrigenDTO struct {
	Tipo        string `json:"tipo"`
	DocumentoID string `json:"documentoId,omitempty"`
	VistaID     string `json:"vistaId,omitempty"`
	ConexionID  string `json:"conexionId,omitempty"`
	Revision    *int64 `json:"revision,omitempty"`
	// Motor declara el dialecto de un modelo sin dialecto propio.
	Motor string `json:"motor,omitempty"`
}

// ---- persistencia en el proyecto (RF-127) ----

func rutaProyectoJSON(raiz, carpeta, id string) string {
	return filepath.Join(raiz, carpeta, id+".json")
}

func (n *Nucleo) guardarJSON(proyectoID, carpeta, id string, v any) error {
	if !reIDArchivo.MatchString(id) {
		return validation.Nuevo(CodigoMigNoEncontrada, nil)
	}
	p, err := n.proyecto(proyectoID)
	if err != nil {
		return err
	}
	datos, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err = recovery.EscribirSeguro(rutaProyectoJSON(p.raiz, carpeta, id), datos); err != nil {
		return err
	}
	return n.reempaquetar(p)
}

func (n *Nucleo) leerJSON(proyectoID, carpeta, id string, v any) error {
	if !reIDArchivo.MatchString(id) {
		return validation.Nuevo(CodigoMigNoEncontrada, nil)
	}
	p, err := n.proyecto(proyectoID)
	if err != nil {
		return err
	}
	datos, err := os.ReadFile(rutaProyectoJSON(p.raiz, carpeta, id))
	if err != nil {
		return validation.Nuevo(CodigoMigNoEncontrada, nil)
	}
	return validation.DecodificarEstricto(datos, v, 64<<20)
}

// ---- instantáneas ----

// InstantaneaDeEsquema convierte el esquema de un documento (006) en una
// instantánea estructural con solo lo que el documento escribe: tablas,
// columnas, clave primaria, índices, únicas y claves foráneas físicas. Las
// columnas no llevan «nula» ni «predeterminado» si no se escriben; antes de
// comparar se completan (completarLados).
func InstantaneaDeEsquema(e relations.Esquema) diff.Instantanea {
	var r diff.Instantanea
	add := func(x diff.Elemento) { r.Elementos = append(r.Elementos, x) }
	for _, t := range e.Tablas {
		add(diff.Elemento{ID: t.ID, Tipo: "tabla", Esquema: t.Esquema, Nombre: t.Nombre, Propiedades: map[string]string{}})
		var clave []string
		hechos := map[string]bool{}
		// Los identificadores son los de la ingeniería inversa (reverse).
		parte := func(tipo, nombre, id string, p map[string]string) {
			_, resto, _ := strings.Cut(t.ID, ":")
			if id = tipo + ":" + resto + "." + id; !hechos[id] {
				hechos[id] = true
				add(diff.Elemento{ID: id, Tipo: tipo, Padre: t.ID, Esquema: t.Esquema, Nombre: nombre, Propiedades: p})
			}
		}
		unica := func(cols []string) {
			parte("unica", "uq_"+t.Nombre+"_"+strings.Join(cols, "_"), join(cols), map[string]string{"columnas": join(cols)})
		}
		for i, c := range t.Columnas {
			p := map[string]string{"tipo": c.Tipo, diff.PropiedadPosicion: itoa(i + 1)}
			if c.PK {
				clave = append(clave, c.Nombre)
			}
			if c.Nulo != nil {
				p["nula"] = strconv.FormatBool(*c.Nulo && !c.PK)
			}
			if c.Predeterminado != nil {
				p["predeterminado"] = predeterminadoSQL(*c.Predeterminado)
			}
			add(diff.Elemento{ID: reverse.IDColumna(t.Esquema, t.Nombre, c.Nombre), Tipo: "columna", Padre: t.ID, Esquema: t.Esquema, Nombre: c.Nombre, Propiedades: p})
		}
		if len(clave) > 0 {
			add(diff.Elemento{ID: "clave:" + t.ID, Tipo: "clave", Padre: t.ID, Esquema: t.Esquema, Nombre: "clave", Propiedades: map[string]string{"columnas": join(clave)}})
		}
		for _, c := range t.Columnas {
			if c.Unica {
				unica([]string{c.Nombre})
			}
		}
		for _, x := range t.Indices {
			switch {
			case x.PK:
			case x.Unico && x.Nombre == "":
				unica(x.Columnas)
			default:
				nombre := cmp.Or(x.Nombre, "ix_"+t.Nombre+"_"+strings.Join(x.Columnas, "_"))
				parte("indice", nombre, nombre, map[string]string{"columnas": join(x.Columnas), "unico": strconv.FormatBool(x.Unico)})
			}
		}
	}
	for _, rel := range e.Relaciones {
		if !rel.EsClaveForanea() {
			continue
		}
		add(diff.Elemento{ID: "foranea:" + rel.ID, Tipo: "foranea", Padre: rel.Origen.Tabla, Nombre: rel.ID,
			Propiedades: map[string]string{"columnas": join(rel.Origen.Columnas), "referencia": rel.Destino.Tabla + "(" + join(rel.Destino.Columnas) + ")"}})
	}
	return r
}

func join(s []string) string { return strings.Join(s, ",") }

func itoa(n int) string { return strconv.Itoa(n) }

func motorDe(s string) (migrations.Motor, bool) {
	switch s {
	case "sqlserver", "mssql":
		return "mssql", true
	case "postgres", "postgresql":
		return "postgres", true
	case "mysql":
		return "mysql", true
	case "mariadb":
		return "mariadb", true
	case "sqlite":
		return "sqlite", true
	}
	return "", false
}

type comparacionViva struct {
	ID         string
	ProyectoID string
	Origen     OrigenLeido
	Destino    OrigenLeido
	// CrudoOrigen y CrudoDestino son las instantáneas tal como se leyeron; las
	// de Origen y Destino van completadas (completarLados).
	CrudoOrigen  diff.Instantanea
	CrudoDestino diff.Instantanea
	OrigenRef    OrigenDTO
	DestinoRef   OrigenDTO
	// Resultado de diff del destino actual (antes) al modelo (después).
	Res         diff.Resultado
	Confirmados map[string]bool
	// Vinculos son los elegidos por la persona: ID actual → ID del modelo.
	Vinculos map[string]string
	Cob      diff.Cobertura
	ModoTres bool
	Tres     compare.Comparacion
	// Local y Remoto son los lados que se compararon con la base.
	Local  diff.Instantanea
	Remoto diff.Instantanea
	// HuellaModelo es la del texto comparado a tres versiones (RF-060b).
	HuellaModelo string
	Creada       time.Time
	// Vistas: solo al comparar dos vistas guardadas.
	Vistas *datosVistas
}

type datosVistas struct {
	Informe             string
	Fuera, SinConfirmar []string
}
