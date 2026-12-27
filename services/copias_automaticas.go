package services

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"diagramas/internal/backups"
	"diagramas/internal/policy"
	"diagramas/internal/validation"
)

// EventoCopiaFallo avisa de que la copia automática de un proyecto falla
// (RF-081). Con Codigo vacío retira el aviso.
const EventoCopiaFallo = "copia:fallo"

// EventoCopiaNube avisa la primera vez de que las copias automáticas de un
// proyecto van a OneDrive (RF-081). Con Activo falso retira el aviso.
const EventoCopiaNube = "copia:nube"

// CopiaNubeEventoDTO es la carga de copia:nube.
type CopiaNubeEventoDTO struct {
	ProyectoID string `json:"proyectoId"`
	Nombre     string `json:"nombre"`
	Activo     bool   `json:"activo"`
}

// EventoCopiaOmitidos avisa de que la copia automática de un proyecto ha
// dejado fuera referencias de ingeniería (RF-082). Sin archivos retira el aviso.
const EventoCopiaOmitidos = "copia:omitidos"

// CopiaOmitidosEventoDTO es la carga de copia:omitidos.
type CopiaOmitidosEventoDTO struct {
	ProyectoID string       `json:"proyectoId"`
	Nombre     string       `json:"nombre"`
	Archivos   []OmitidoDTO `json:"archivos"`
}

// Cada cuánto se mira si toca la copia y cuánto se espera tras un fallo.
const (
	revisarCopias  = time.Minute
	reintentoCopia = 10 * time.Minute
)

// CopiaFalloEventoDTO es la carga de copia:fallo.
type CopiaFalloEventoDTO struct {
	ProyectoID string `json:"proyectoId"`
	Nombre     string `json:"nombre"`
	Codigo     string `json:"codigo"`
}

// AjustesCopiaDTO son los ajustes de copia de un proyecto. Carpeta vacía es
// la carpeta por omisión; CarpetaEfectiva es la que se usa.
type AjustesCopiaDTO struct {
	Activas         bool   `json:"activas"`
	Carpeta         string `json:"carpeta"`
	CarpetaEfectiva string `json:"carpetaEfectiva"`
	Cifrar          bool   `json:"cifrar"`
	ClaveGuardada   bool   `json:"claveGuardada"`
	// IncluirDefiniciones: las copias llevan las definiciones SQL completas.
	IncluirDefiniciones bool `json:"incluirDefiniciones"`
	// EnOneDrive: la carpeta efectiva está dentro de OneDrive.
	EnOneDrive bool `json:"enOneDrive"`
}

// FijarDefinicionesDTO es la casilla «Incluir definiciones completas en las
// copias» (RF-082).
type FijarDefinicionesDTO struct {
	ProyectoID string `json:"proyectoId"`
	Incluir    bool   `json:"incluir"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *FijarDefinicionesDTO) UnmarshalJSON(d []byte) error {
	type alias FijarDefinicionesDTO
	a, err := decodificar[alias](d, topeRef)
	*x = FijarDefinicionesDTO(a)
	return err
}

// ConfigurarCopiasDTO fija los ajustes. Para cifrar hay que consentir que la
// contraseña se guarde en el llavero; vacía conserva la ya guardada.
type ConfigurarCopiasDTO struct {
	ProyectoID       string `json:"proyectoId"`
	Activas          bool   `json:"activas"`
	Carpeta          string `json:"carpeta,omitempty"`
	Cifrar           bool   `json:"cifrar,omitempty"`
	Contrasena       string `json:"contrasena,omitempty"`
	GuardarEnLlavero bool   `json:"guardarEnLlavero,omitempty"`
}

// UnmarshalJSON rechaza los campos desconocidos (VAL-002).
func (x *ConfigurarCopiasDTO) UnmarshalJSON(d []byte) error {
	type alias ConfigurarCopiasDTO
	a, err := decodificar[alias](d, topeRef)
	*x = ConfigurarCopiasDTO(a)
	return err
}

// Ajustes devuelve cómo se copia el proyecto abierto.
func (s *CopiasService) Ajustes(r ProyectoRefDTO) (AjustesCopiaDTO, error) {
	p, err := s.n.proyecto(r.ProyectoID)
	if err != nil {
		return AjustesCopiaDTO{}, err
	}
	ctx := context.Background()
	pr, err := s.n.copias.Programacion(ctx, p.id)
	if err != nil {
		return AjustesCopiaDTO{}, err
	}
	aj, err := s.n.copias.Ajustes(ctx, p.id)
	if err != nil {
		return AjustesCopiaDTO{}, err
	}
	incluir, err := s.n.copias.IncluirDefiniciones(ctx, p.id)
	if err != nil {
		return AjustesCopiaDTO{}, err
	}
	out := AjustesCopiaDTO{IncluirDefiniciones: incluir, Activas: pr.Activas, Carpeta: pr.Carpeta, CarpetaEfectiva: pr.Carpeta, Cifrar: aj.Cifrar, ClaveGuardada: aj.ClaveEnLlavero}
	if out.CarpetaEfectiva == "" && s.n.op.CarpetaDocumentos != "" {
		out.CarpetaEfectiva = backups.CarpetaPorDefecto(s.n.op.CarpetaDocumentos, s.n.nombreProyecto(p))
	}
	out.EnOneDrive = backups.EnOneDrive(out.CarpetaEfectiva, s.n.op.Entorno)
	return out, nil
}

// AtenderAvisoNube retira para siempre el aviso de OneDrive del proyecto.
func (s *CopiasService) AtenderAvisoNube(r ProyectoRefDTO) error {
	p, err := s.n.proyecto(r.ProyectoID)
	if err != nil {
		return err
	}
	if err = s.n.copias.AtenderAvisoNube(context.Background(), p.id); err != nil {
		return err
	}
	s.n.anotarNube(CopiaNubeEventoDTO{ProyectoID: p.id, Nombre: s.n.nombreProyecto(p)})
	return nil
}

// FijarDefiniciones guarda si las copias del proyecto abierto llevan las
// definiciones SQL completas.
func (s *CopiasService) FijarDefiniciones(c FijarDefinicionesDTO) error {
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return err
	}
	if p.copia {
		return validation.Nuevo(CodigoProyectoNoAbierto, map[string]string{"motivo": "copia-duplicada"})
	}
	return s.n.copias.FijarDefiniciones(context.Background(), p.id, c.Incluir)
}

// Configurar guarda los ajustes de copia del proyecto abierto.
func (s *CopiasService) Configurar(c ConfigurarCopiasDTO) error {
	p, err := s.n.proyecto(c.ProyectoID)
	if err != nil {
		return err
	}
	if p.copia {
		return validation.Nuevo(CodigoProyectoNoAbierto, map[string]string{"motivo": "copia-duplicada"})
	}
	if c.Cifrar && !c.GuardarEnLlavero {
		return validation.Nuevo(backups.CodigoClaveNoDisponible, nil)
	}
	ctx := context.Background()
	// El cifrado primero: si no se puede, no se guarda nada.
	if err = s.n.copias.Configurar(ctx, p.id, backups.Ajustes{Cifrar: c.Cifrar, GuardarEnLlavero: c.GuardarEnLlavero, Contrasena: c.Contrasena}); err != nil {
		return err
	}
	if err = s.n.copias.Programar(ctx, p.id, backups.Programacion{Activas: c.Activas, Carpeta: c.Carpeta}, p.raiz); err != nil {
		return err
	}
	s.n.mu.Lock()
	delete(s.n.proximaCopia, p.id) // se vuelve a mirar en el próximo paso
	s.n.mu.Unlock()
	return nil
}

func (n *Nucleo) nombreProyecto(p *proyectoAbierto) string {
	n.mu.Lock()
	defer n.mu.Unlock()
	return p.m.Proyecto.Nombre
}

// copiasPendientes lista los proyectos abiertos que toca revisar.
func (n *Nucleo) copiasPendientes(ahora time.Time) []backups.Automatico {
	n.mu.Lock()
	defer n.mu.Unlock()
	var r []backups.Automatico
	for id, p := range n.proyectos {
		// Un duplicado es de solo lectura y uno en recuperación está a medias.
		if p.copia || n.enRecuperacion[id] || ahora.Before(n.proximaCopia[id]) {
			continue
		}
		n.proximaCopia[id] = ahora.Add(revisarCopias)
		r = append(r, backups.Automatico{ID: id, Nombre: p.m.Proyecto.Nombre, Origen: p.raiz, Documentos: n.op.CarpetaDocumentos})
	}
	slices.SortFunc(r, func(a, b backups.Automatico) int { return strings.Compare(a.ID, b.ID) })
	return r
}

// copiarProgramadas hace en segundo plano las copias que toquen, para no
// retrasar el borrador ni el guardado si el destino es lento. Solo una tanda
// a la vez.
func (n *Nucleo) copiarProgramadas(ctx context.Context, ahora time.Time) {
	n.repetirFallosCopia(ahora)
	n.repetirAvisosNube(ahora)
	n.repetirOmitidos(ahora)
	if !n.copiando.CompareAndSwap(false, true) {
		return
	}
	lista := n.copiasPendientes(ahora)
	if len(lista) == 0 {
		n.copiando.Store(false)
		return
	}
	n.tandas.Go(func() {
		defer n.copiando.Store(false)
		for _, p := range lista {
			// Solo cuenta cuando de verdad copia (016 T041).
			p.AlCopiar = func() (func(), error) { return n.iniciarTrabajo(policy.OpExportarCopia) }
			p.AlCopiada = func(c backups.Copia) {
				n.anotarOmitidos(CopiaOmitidosEventoDTO{ProyectoID: p.ID, Nombre: p.Nombre, Archivos: omitidosDTO(c.Informe)})
			}
			_, err := n.copias.Automatica(ctx, p)
			n.anotarCopia(ctx, p, err)
			n.revisarNube(ctx, p)
		}
	})
}

// esperarCopias espera la tanda en curso (pruebas).
func (n *Nucleo) esperarCopias() { n.tandas.Wait() }

func codigoCopia(err error) string {
	if v, ok := errors.AsType[*validation.Error](err); ok {
		return v.Codigo
	}
	return backups.CodigoNoDisponible
}

func (n *Nucleo) anotarCopia(ctx context.Context, p backups.Automatico, err error) {
	n.mu.Lock()
	if ab := n.proyectos[p.ID]; ab == nil || ab.raiz != p.Origen {
		n.mu.Unlock() // se cerró o se relocalizó mientras se copiaba
		return
	}
	previo, habia := n.fallosCopia[p.ID]
	var emitir *CopiaFalloEventoDTO
	switch {
	case err != nil && ctx.Err() == nil:
		f := CopiaFalloEventoDTO{ProyectoID: p.ID, Nombre: p.Nombre, Codigo: codigoCopia(err)}
		n.fallosCopia[p.ID] = f
		n.proximaCopia[p.ID] = n.op.Reloj.Ahora().Add(reintentoCopia)
		if !habia || previo != f {
			emitir = &f
			n.ultimoAvisoCopia = n.op.Reloj.Ahora()
		}
	case err == nil && habia:
		delete(n.fallosCopia, p.ID)
		emitir = &CopiaFalloEventoDTO{ProyectoID: p.ID, Nombre: p.Nombre}
	}
	n.mu.Unlock()
	if emitir != nil {
		n.emitir(EventoCopiaFallo, *emitir)
	}
}

// repetirFallosCopia vuelve a avisar: la ventana puede no estar escuchando
// cuando falló.
func (n *Nucleo) repetirFallosCopia(ahora time.Time) {
	n.mu.Lock()
	var r []CopiaFalloEventoDTO
	if len(n.fallosCopia) > 0 && ahora.Sub(n.ultimoAvisoCopia) >= intervaloAviso {
		n.ultimoAvisoCopia = ahora
		for _, f := range n.fallosCopia {
			r = append(r, f)
		}
	}
	n.mu.Unlock()
	for _, f := range r {
		n.emitir(EventoCopiaFallo, f)
	}
}

// anotarOmitidos recuerda lo que le falta a la última copia del proyecto y
// emite los cambios; sin archivos retira el aviso.
func (n *Nucleo) anotarOmitidos(a CopiaOmitidosEventoDTO) {
	n.mu.Lock()
	previo, habia := n.omitidosCopia[a.ProyectoID]
	cambia := habia != (len(a.Archivos) > 0) || !slices.Equal(previo.Archivos, a.Archivos)
	if len(a.Archivos) == 0 {
		a.Archivos = []OmitidoDTO{}
		delete(n.omitidosCopia, a.ProyectoID)
	} else {
		n.omitidosCopia[a.ProyectoID] = a
		if cambia {
			n.ultimoAvisoOmitidos = n.op.Reloj.Ahora()
		}
	}
	n.mu.Unlock()
	if cambia {
		n.emitir(EventoCopiaOmitidos, a)
	}
}

// repetirOmitidos vuelve a avisar: la ventana puede no estar escuchando
// cuando se hizo la copia.
func (n *Nucleo) repetirOmitidos(ahora time.Time) {
	n.mu.Lock()
	var r []CopiaOmitidosEventoDTO
	if len(n.omitidosCopia) > 0 && ahora.Sub(n.ultimoAvisoOmitidos) >= intervaloAviso {
		n.ultimoAvisoOmitidos = ahora
		for id, a := range n.omitidosCopia {
			if _, abierto := n.proyectos[id]; abierto {
				r = append(r, a)
			}
		}
	}
	n.mu.Unlock()
	for _, a := range r {
		n.emitir(EventoCopiaOmitidos, a)
	}
}

// revisarNube avisa si las copias activadas del proyecto van a OneDrive y el
// aviso no se ha atendido; si ya no procede, lo retira.
func (n *Nucleo) revisarNube(ctx context.Context, p backups.Automatico) {
	pr, err := n.copias.Programacion(ctx, p.ID)
	if err != nil {
		return // el fallo del almacén ya lo informa la copia
	}
	atendido, err := n.copias.AvisoNubeAtendido(ctx, p.ID)
	if err != nil {
		return
	}
	carpeta := pr.Carpeta
	if carpeta == "" && p.Documentos != "" {
		carpeta = backups.CarpetaPorDefecto(p.Documentos, p.Nombre)
	}
	n.anotarNube(CopiaNubeEventoDTO{ProyectoID: p.ID, Nombre: p.Nombre,
		Activo: pr.Activas && !atendido && backups.EnOneDrive(carpeta, n.op.Entorno)})
}

// anotarNube emite solo los cambios del aviso.
func (n *Nucleo) anotarNube(a CopiaNubeEventoDTO) {
	n.mu.Lock()
	_, habia := n.avisosNube[a.ProyectoID]
	if a.Activo {
		n.avisosNube[a.ProyectoID] = a
		if !habia {
			n.ultimoAvisoNube = n.op.Reloj.Ahora()
		}
	} else {
		delete(n.avisosNube, a.ProyectoID)
	}
	n.mu.Unlock()
	if a.Activo != habia {
		n.emitir(EventoCopiaNube, a)
	}
}

// repetirAvisosNube vuelve a avisar: la ventana puede no estar escuchando
// cuando se detectó.
func (n *Nucleo) repetirAvisosNube(ahora time.Time) {
	n.mu.Lock()
	var r []CopiaNubeEventoDTO
	if len(n.avisosNube) > 0 && ahora.Sub(n.ultimoAvisoNube) >= intervaloAviso {
		n.ultimoAvisoNube = ahora
		for id, a := range n.avisosNube {
			if _, abierto := n.proyectos[id]; abierto {
				r = append(r, a)
			}
		}
	}
	n.mu.Unlock()
	for _, a := range r {
		n.emitir(EventoCopiaNube, a)
	}
}
