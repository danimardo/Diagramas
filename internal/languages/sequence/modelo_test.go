package sequence

import (
	"slices"
	"testing"
)

func p(linea int) Pos { return Pos{Linea: linea} }

// modeloPrueba: U ->>+ A; activate A; A ->> U; deactivate A; A -->>- U, con
// una nota y un fragmento opt anidado.
func modeloPrueba() *Secuencia {
	s := &Secuencia{Sintaxis: SintaxisMermaid}
	s.Asegurar("U", p(1)).Tipo = ParticipanteActor
	s.Asegurar("A", p(2))
	s.Pasos = []Paso{
		&Mensaje{Origen: "U", Destino: "A", Trazo: TrazoContinuo, Punta: PuntaLlena, Texto: "entrar", Activa: true, Pos: p(3)},
		&Orden{Participante: "A", Activar: true, Pos: p(4)},
		&Nota{Participantes: []string{"U", "A"}, Posicion: NotaSobre, Texto: "n", Pos: p(5)},
		&Fragmento{Tipo: FragmentoOpt, Condicion: "c", Pos: p(6), Pasos: []Paso{
			&Mensaje{Origen: "A", Destino: "U", Trazo: TrazoContinuo, Punta: PuntaAbierta, Texto: "anidado", Pos: p(7)},
		}},
		&Orden{Participante: "A", Activar: false, Pos: p(9)},
		&Mensaje{Origen: "A", Destino: "U", Trazo: TrazoDiscontinuo, Punta: PuntaLlena, Texto: "salir", Desactiva: true, Pos: p(10)},
	}
	return s
}

func TestOrdenDePasosYParticipantes(t *testing.T) {
	t.Parallel()
	s := modeloPrueba()
	var lineas []int
	Recorrer(s.Pasos, func(x Paso) bool { lineas = append(lineas, x.Lugar().Linea); return true })
	if want := []int{3, 4, 5, 6, 7, 9, 10}; !slices.Equal(lineas, want) {
		t.Fatalf("orden de pasos = %v, quiero %v", lineas, want)
	}
	var textos []string
	for _, m := range s.Mensajes() {
		textos = append(textos, m.Texto)
	}
	if want := []string{"entrar", "anidado", "salir"}; !slices.Equal(textos, want) {
		t.Fatalf("mensajes = %v", textos)
	}
	if s.Participantes[0].Orden != 0 || s.Participantes[1].Orden != 1 || s.Participantes[0].Tipo != ParticipanteActor || s.Participantes[1].Tipo != ParticipanteNormal {
		t.Fatalf("participantes = %+v %+v", *s.Participantes[0], *s.Participantes[1])
	}
	// Asegurar no duplica y conserva el orden.
	s.Asegurar("U", p(20))
	if len(s.Participantes) != 2 {
		t.Fatalf("Asegurar duplicó un participante")
	}
	if got := s.Participantes[1].ID(); got != "participante:A" {
		t.Fatalf("ID = %q", got)
	}
	if got := (&Participante{Alias: "Tienda web"}).ID(); !got.Valido() {
		t.Fatalf("ID con espacio no válido: %q", got)
	}
}

func TestTipoDeMensaje(t *testing.T) {
	t.Parallel()
	casos := []struct {
		trazo Trazo
		punta Punta
		want  TipoMensaje
	}{
		{TrazoContinuo, PuntaLlena, MensajeSincrono},
		{TrazoContinuo, PuntaAbierta, MensajeAsincrono},
		{TrazoDiscontinuo, PuntaLlena, MensajeRespuesta},
		{TrazoDiscontinuo, PuntaAbierta, MensajeRespuesta},
		{TrazoContinuo, PuntaCruz, MensajeSincrono},
		{TrazoContinuo, PuntaNinguna, MensajeSincrono},
	}
	for _, c := range casos {
		if got := TipoDe(c.trazo, c.punta); got != c.want {
			t.Errorf("TipoDe(%s, %s) = %s, quiero %s", c.trazo, c.punta, got, c.want)
		}
	}
}

func TestActivacionesReconstruidas(t *testing.T) {
	t.Parallel()
	s := modeloPrueba()
	got := s.Activaciones()
	want := []Activacion{
		{Participante: "A", Inicio: 0, Fin: 1}, // anidada: activate tras el mensaje 0, deactivate tras el 1
		{Participante: "A", Inicio: 0, Fin: 2}, // +A en el mensaje 0, -A en el 2
	}
	if !slices.Equal(got, want) {
		t.Fatalf("activaciones = %+v, quiero %+v", got, want)
	}
}

func TestActivacionesAbiertasYSobrantes(t *testing.T) {
	t.Parallel()
	s := &Secuencia{}
	s.Pasos = []Paso{
		&Orden{Participante: "X", Activar: false}, // sin activación: se ignora
		&Mensaje{Origen: "A", Destino: "B", Activa: true},
	}
	got := s.Activaciones()
	if want := []Activacion{{Participante: "B", Inicio: 0, Fin: -1}}; !slices.Equal(got, want) {
		t.Fatalf("activaciones = %+v, quiero %+v", got, want)
	}
}

func TestNotaYFragmento(t *testing.T) {
	t.Parallel()
	s := modeloPrueba()
	n, ok := s.Pasos[2].(*Nota)
	if !ok || !slices.Equal(n.Participantes, []string{"U", "A"}) || n.Posicion != NotaSobre {
		t.Fatalf("nota = %+v", s.Pasos[2])
	}
	f, ok := s.Pasos[3].(*Fragmento)
	if !ok || f.Tipo != FragmentoOpt || len(f.Pasos) != 1 {
		t.Fatalf("fragmento = %+v", s.Pasos[3])
	}
	alt := &Fragmento{Tipo: FragmentoAlt, Pasos: []Paso{&Mensaje{}}, Ramas: []*Rama{{Condicion: "no", Pasos: []Paso{&Mensaje{}}}}}
	n2 := 0
	Recorrer([]Paso{alt}, func(x Paso) bool {
		if _, es := x.(*Mensaje); es {
			n2++
		}
		return true
	})
	if n2 != 2 {
		t.Fatalf("Recorrer no visita las ramas: %d", n2)
	}
	for _, tipo := range []TipoFragmento{FragmentoAlt, FragmentoLoop, FragmentoOpt, FragmentoPar, FragmentoBreak, FragmentoCritical, FragmentoGroup, FragmentoRef} {
		if !tipo.Valido() {
			t.Errorf("tipo %q no válido", tipo)
		}
	}
	if TipoFragmento("rect2").Valido() {
		t.Error("tipo desconocido aceptado")
	}
}
