package services

import (
	"context"
	"path/filepath"
	"sync"

	"diagramas/internal/logging"
	"diagramas/internal/policy"
	"diagramas/internal/policy/fetch"
	"diagramas/internal/validation"
)

// EventoPolitica avisa de cada cambio de modo, mínima o trabajos en curso.
const EventoPolitica = "politica:estado"

// OperacionBloqueadaDTO es una acción deshabilitada con su motivo.
type OperacionBloqueadaDTO struct {
	Operacion string `json:"operacion"`
	Motivo    string `json:"motivo"`
}

// AvisoPoliticaDTO es un aviso informativo en texto plano (T037).
type AvisoPoliticaDTO struct {
	Tipo      string `json:"tipo"`
	Texto     string `json:"texto"`
	Versiones string `json:"versiones,omitempty"`
}

// EstadoPoliticaDTO resume la política vigente y el modo (contracts/servicios.md de 016).
type EstadoPoliticaDTO struct {
	Modo    string `json:"modo"`
	Version string `json:"version"`
	Minima  string `json:"minima,omitempty"`
	Emitida string `json:"emitida,omitempty"`
	Origen  string `json:"origen,omitempty"`
	// EnCurso, en modo restringido, cuenta solo los trabajos que ya estaban
	// en marcha al subir la mínima.
	EnCurso    int                     `json:"enCurso"`
	Bloqueadas []OperacionBloqueadaDTO `json:"bloqueadas"`
	Avisos     []AvisoPoliticaDTO      `json:"avisos"`
}

// PoliticaService consulta, importa y actualiza la política firmada.
type PoliticaService struct{ d *Dependencias }

// NuevoPolitica crea el servicio.
func NuevoPolitica(d *Dependencias) *PoliticaService { return &PoliticaService{d: d} }

// ConectarPolitica une la guarda al núcleo de 002 y emite politica:estado en
// cada cambio. La llama la composición una vez.
func ConectarPolitica(d *Dependencias) {
	if d == nil || d.Politica == nil {
		return
	}
	g := d.Politica.Guarda()
	d.Nucleo.FijarGuarda(g)
	// Los trabajos terminan a la vez: leer y emitir juntos evita que un estado
	// antiguo («en curso») llegue después del último.
	var orden sync.Mutex
	g.AlCambiar(func(policy.Estado) {
		orden.Lock()
		defer orden.Unlock()
		if d.Emisor != nil {
			d.Emisor.Emitir(EventoPolitica, estadoPolitica(d))
		}
	})
}

func estadoPolitica(d *Dependencias) EstadoPoliticaDTO {
	out := EstadoPoliticaDTO{Modo: string(policy.ModoNormal), Bloqueadas: []OperacionBloqueadaDTO{}, Avisos: []AvisoPoliticaDTO{}}
	if d == nil || d.Politica == nil {
		if d != nil {
			out.Version = d.Version
		}
		return out
	}
	e := d.Politica.Guarda().Estado()
	out.Modo, out.Version, out.Minima, out.EnCurso = string(e.Modo), e.Version, e.Minima, e.Anteriores
	for _, op := range e.Bloqueadas {
		out.Bloqueadas = append(out.Bloqueadas, OperacionBloqueadaDTO{Operacion: string(op), Motivo: policy.CodigoRestringido})
	}
	if v := d.Politica.Vigente(); v != nil {
		out.Emitida = v.Emitida.UTC().Format("2006-01-02T15:04:05Z")
		out.Origen = string(v.Origen)
		for _, a := range v.Avisos {
			out.Avisos = append(out.Avisos, AvisoPoliticaDTO(a))
		}
	}
	return out
}

// Estado devuelve el modo, la mínima y las operaciones bloqueadas con motivo.
func (s *PoliticaService) Estado() EstadoPoliticaDTO { return estadoPolitica(s.d) }

// Importar verifica e importa una política elegida por el usuario. ruta debe
// ser absoluta; su .sig se busca junto a ella.
func (s *PoliticaService) Importar(ruta string) (EstadoPoliticaDTO, error) {
	if err := validation.TextoMax("ruta", ruta, 4096); err != nil {
		return s.Estado(), err
	}
	if !filepath.IsAbs(ruta) {
		return s.Estado(), validation.Nuevo(policy.CodigoFormato, map[string]string{"motivo": "ruta-relativa"})
	}
	if s.d.Politica == nil {
		return s.Estado(), validation.Nuevo(policy.CodigoFirmaNoValida, map[string]string{"motivo": "sin-claves"})
	}
	_, err := s.d.Politica.ImportarRuta(ruta, policy.OrigenImportada)
	s.registrar("importada", err)
	return s.Estado(), err
}

// Actualizar descarga la política de la red: solo accede a la red para ella.
// Un fallo devuelve POL-SIN-RED y no cambia la mínima.
func (s *PoliticaService) Actualizar() (EstadoPoliticaDTO, error) {
	if s.d.Politica == nil || s.d.URLPolitica == "" {
		return s.Estado(), validation.Nuevo(policy.CodigoSinRed, map[string]string{"motivo": "sin-configurar"})
	}
	datos, firma, err := fetch.Descargar(context.Background(), s.d.URLPolitica, fetch.Opciones{Cliente: s.d.ClientePolitica})
	if err == nil {
		_, err = s.d.Politica.Importar(datos, firma, policy.OrigenRed)
	}
	s.registrar("red", err)
	return s.Estado(), err
}

func (s *PoliticaService) registrar(origen string, err error) {
	if s.d.Registro == nil {
		return
	}
	if err != nil {
		var codigo string
		if e, ok := err.(*validation.Error); ok { //nolint:errorlint // los errores de policy no se envuelven
			codigo = e.Codigo
		}
		s.d.Registro.Registrar(EventoPolRechazada, "", logging.Campos{"origen": origen, "motivo": codigoRegistro(codigo)})
		return
	}
	e := s.d.Politica.Guarda().Estado()
	s.d.Registro.Registrar(EventoPolAceptada, "", logging.Campos{"origen": origen, "modo": string(e.Modo)})
}
