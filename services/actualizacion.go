package services

import (
	"context"
	"os"
	"strconv"
	"sync"

	"diagramas/internal/inuse"
	"diagramas/internal/logging"
	"diagramas/internal/updates"
	"diagramas/internal/validation"
)

// EventoActualizacion lleva el estado del actualizador; el progreso llega
// como máximo cada 250 ms (internal/updates).
const EventoActualizacion = "actualizacion:estado"

// BloqueoActualizacionDTO es un trabajo que difiere la actualización.
type BloqueoActualizacionDTO struct {
	Tipo    string `json:"tipo"`
	Detalle string `json:"detalle,omitempty"`
}

// EstadoActualizacionDTO es EstadoActualizacion más las preferencias.
type EstadoActualizacionDTO struct {
	// Disponible es falso si el producto no lleva clave pública de
	// actualización (T001 pendiente): no se busca nada.
	Disponible       bool                      `json:"disponible"`
	VersionInstalada string                    `json:"versionInstalada"`
	Estado           string                    `json:"estado"`
	Version          string                    `json:"version,omitempty"`
	Notas            string                    `json:"notas,omitempty"`
	Escrito          int64                     `json:"escrito"`
	Total            int64                     `json:"total"`
	Intentos         int                       `json:"intentos"`
	Error            string                    `json:"error,omitempty"`
	Bloqueos         []BloqueoActualizacionDTO `json:"bloqueos"`
	Canal            string                    `json:"canal"`
	Automatica       bool                      `json:"automatica"`
}

// PreferenciasActualizacionDTO cambia canal e instalación automática.
type PreferenciasActualizacionDTO struct {
	Canal      string `json:"canal"`
	Automatica bool   `json:"automatica"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (p *PreferenciasActualizacionDTO) UnmarshalJSON(datos []byte) error {
	type alias PreferenciasActualizacionDTO
	var a alias
	if err := validation.DecodificarEstricto(datos, &a, 1024); err != nil {
		return err
	}
	*p = PreferenciasActualizacionDTO(a)
	return nil
}

// ActualizacionService expone el actualizador sin diálogos que interrumpan
// (UI-DEC-016): la interfaz muestra un indicador y un panel.
type ActualizacionService struct{ d *Dependencias }

// NuevoActualizacion crea el servicio.
func NuevoActualizacion(d *Dependencias) *ActualizacionService { return &ActualizacionService{d: d} }

// ConectarActualizacion crea la máquina de estados sobre fuente, con los
// bloqueos de RF-073 y el aviso actualizacion:estado. La llama la composición
// cuando hay clave pública de actualización.
func ConectarActualizacion(d *Dependencias, fuente updates.Fuente, espacio func() (uint64, error)) {
	if d.PrefsActualizacion == nil {
		d.PrefsActualizacion = updates.NuevoAlmacenPreferencias(os.DevNull)
	}
	var mu sync.Mutex
	anterior := ""
	d.Actualizador = updates.Nuevo(updates.Opciones{
		Version:      d.Version,
		Fuente:       fuente,
		Bloqueos:     func() []updates.Bloqueo { return bloqueosActualizacion(d) },
		EspacioLibre: espacio,
		Preferencias: d.PrefsActualizacion.Obtener,
		Notificar: func(e updates.Estado) {
			mu.Lock()
			cambio := string(e.Estado) != anterior
			anterior = string(e.Estado)
			mu.Unlock()
			if d.Registro != nil && cambio {
				d.Registro.Registrar(EventoActEstado, "", logging.Campos{"estado": string(e.Estado), "version": e.Version, "motivo": e.Error})
			}
			if d.Emisor != nil {
				d.Emisor.Emitir(EventoActualizacion, estadoActualizacion(d, e))
			}
		},
	})
}

// bloqueosActualizacion reúne los trabajos que difieren la actualización:
// trabajos en curso de la guarda, documentos sin guardar o en conflicto y
// procesos de escritorio o CLI vivos en la instalación.
func bloqueosActualizacion(d *Dependencias) []updates.Bloqueo {
	var b []updates.Bloqueo
	if d.Politica != nil {
		if n := d.Politica.Guarda().Estado().EnCurso; n > 0 {
			b = append(b, updates.Bloqueo{Tipo: updates.BloqueoTrabajo, Detalle: strconv.Itoa(n)})
		}
	}
	if d.Nucleo != nil {
		if ids := d.Nucleo.conCambios(); len(ids) > 0 {
			b = append(b, updates.Bloqueo{Tipo: updates.BloqueoSinGuardar, Detalle: strconv.Itoa(len(ids))})
		}
	}
	if d.DatosInstalacion != "" {
		vivos, _, err := inuse.Detectar(d.DatosInstalacion, os.Getpid())
		if err != nil {
			b = append(b, updates.Bloqueo{Tipo: updates.BloqueoProcesoCLI, Detalle: "desconocido"})
		}
		for _, p := range vivos {
			tipo := updates.BloqueoProcesoCLI
			if p.Tipo == inuse.TipoEscritorio {
				tipo = updates.BloqueoEscritorio
			}
			b = append(b, updates.Bloqueo{Tipo: tipo, Detalle: strconv.Itoa(p.PID)})
		}
	}
	return b
}

func estadoActualizacion(d *Dependencias, e updates.Estado) EstadoActualizacionDTO {
	out := EstadoActualizacionDTO{
		Disponible: d.Actualizador != nil, VersionInstalada: d.Version, Estado: string(e.Estado), Version: e.Version,
		Notas: e.Notas, Escrito: e.Escrito, Total: e.Total, Intentos: e.Intentos, Error: e.Error,
		Bloqueos: []BloqueoActualizacionDTO{}, Canal: string(updates.CanalEstable),
	}
	for _, b := range e.Bloqueos {
		out.Bloqueos = append(out.Bloqueos, BloqueoActualizacionDTO(b))
	}
	if d.PrefsActualizacion != nil {
		p := d.PrefsActualizacion.Obtener()
		out.Canal, out.Automatica = string(p.Canal), p.Automatica
	}
	return out
}

func (s *ActualizacionService) sinConfigurar() error {
	return validation.Nuevo(updates.CodigoBloqueada, map[string]string{"motivo": "sin-configurar"})
}

// Estado devuelve el estado actual.
func (s *ActualizacionService) Estado() EstadoActualizacionDTO {
	if s.d.Actualizador == nil {
		return estadoActualizacion(s.d, updates.Estado{Estado: updates.EstadoInactivo})
	}
	return estadoActualizacion(s.d, s.d.Actualizador.Estado())
}

// Buscar es «Buscar actualizaciones»: reinicia el contador de intentos.
func (s *ActualizacionService) Buscar() error {
	if s.d.Actualizador == nil {
		return s.sinConfigurar()
	}
	return s.d.Actualizador.Buscar(context.Background())
}

// Descargar reintenta la descarga de la versión disponible.
func (s *ActualizacionService) Descargar() error {
	if s.d.Actualizador == nil {
		return s.sinConfigurar()
	}
	return s.d.Actualizador.Descargar(context.Background())
}

// Cancelar detiene la descarga en curso.
func (s *ActualizacionService) Cancelar() {
	if s.d.Actualizador != nil {
		s.d.Actualizador.Cancelar()
	}
}

// Instalar es «Reiniciar e instalar»: con bloqueos los lista y espera.
func (s *ActualizacionService) Instalar() error {
	if s.d.Actualizador == nil {
		return s.sinConfigurar()
	}
	return s.d.Actualizador.Instalar(context.Background())
}

// FijarPreferencias cambia el canal y la instalación automática.
func (s *ActualizacionService) FijarPreferencias(p PreferenciasActualizacionDTO) (EstadoActualizacionDTO, error) {
	if s.d.PrefsActualizacion == nil {
		return s.Estado(), s.sinConfigurar()
	}
	err := s.d.PrefsActualizacion.Fijar(updates.Preferencias{Canal: updates.Canal(p.Canal), Automatica: p.Automatica})
	return s.Estado(), err
}

// AvisoRestauracionDTO es el aviso de que se volvió a la versión anterior
// porque la nueva no llegó a arrancar bien (T026). No lleva nada del usuario.
type AvisoRestauracionDTO struct {
	Hay               bool   `json:"hay"`
	VersionFallida    string `json:"versionFallida,omitempty"`
	VersionRestaurada string `json:"versionRestaurada,omitempty"`
}

// AvisoRestauracion lo da UNA sola vez: tras leerlo se borra. La interfaz lo
// pide al arrancar y lo muestra sin bloquear nada.
func (s *ActualizacionService) AvisoRestauracion() AvisoRestauracionDTO {
	if s.d.Recuperador == nil {
		return AvisoRestauracionDTO{}
	}
	a, ok := s.d.Recuperador.TomarAviso()
	if !ok {
		return AvisoRestauracionDTO{}
	}
	if s.d.Registro != nil {
		s.d.Registro.Registrar(EventoActRestauracion, "", logging.Campos{"fallida": a.VersionFallida, "restaurada": a.VersionRestaurada})
	}
	return AvisoRestauracionDTO{Hay: true, VersionFallida: a.VersionFallida, VersionRestaurada: a.VersionRestaurada}
}
