package rendering

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"diagramas/internal/diagrams"
)

// motorPrueba produce una escena por revisión con un retraso configurable.
type motorPrueba struct {
	mu       sync.Mutex
	llamadas int
	retraso  map[int64]time.Duration
	// ignorarCancelacion simula un motor que no atiende al contexto.
	ignorarCancelacion bool
	sintaxis           map[int64]bool
	fallo              map[int64]error
	elementos          int
	escribirTemporal   bool
	temporal           string
	idRoto             bool
}

func (m *motorPrueba) Capacidades() diagrams.Capacidades {
	return diagrams.Capacidades{Motor: diagrams.MotorInfo{Nombre: "prueba", Version: "1"}, Lenguajes: []diagrams.Lenguaje{diagrams.LenguajeDBML}}
}

func (m *motorPrueba) Renderizar(ctx context.Context, s diagrams.SolicitudEscena) (diagrams.ResultadoEscena, error) {
	m.mu.Lock()
	m.llamadas++
	espera := m.retraso[s.Revision]
	m.mu.Unlock()
	if m.escribirTemporal {
		dir := Temporal(ctx)
		m.mu.Lock()
		m.temporal = dir
		m.mu.Unlock()
		_ = os.WriteFile(filepath.Join(dir, "trabajo.tmp"), []byte("x"), 0o600)
	}
	if espera > 0 {
		if m.ignorarCancelacion {
			time.Sleep(espera)
		} else {
			select {
			case <-time.After(espera):
			case <-ctx.Done():
				return diagrams.ResultadoEscena{}, ctx.Err()
			}
		}
	}
	if err := m.fallo[s.Revision]; err != nil {
		return diagrams.ResultadoEscena{}, err
	}
	if m.sintaxis[s.Revision] {
		return diagrams.ResultadoEscena{Diagnosticos: []diagrams.Diagnostico{{Codigo: "DBML-SINTAXIS", Gravedad: diagrams.Error, Clase: diagrams.Sintaxis, DocumentoID: s.DocumentoID}}}, nil
	}
	e := diagrams.Escena{DocumentoID: s.DocumentoID, Revision: s.Revision, Estado: diagrams.Vigente, Motor: m.Capacidades().Motor}
	n := max(m.elementos, 1)
	for i := range n {
		e.Elementos = append(e.Elementos, diagrams.Elemento{ID: diagrams.NuevoID("tabla", string(rune('a'+i%26)), itoa(i)), Tipo: "tabla"})
	}
	if m.idRoto {
		e.Elementos[0].ID = "sin-prefijo"
	}
	return diagrams.ResultadoEscena{Escena: &e}, nil
}

func (m *motorPrueba) veces() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.llamadas
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	var b []byte
	for ; i > 0; i /= 10 {
		b = append([]byte{byte('0' + i%10)}, b...)
	}
	return string(b)
}

func sol(rev int64) diagrams.SolicitudEscena {
	return diagrams.SolicitudEscena{DocumentoID: "d1", Revision: rev, Lenguaje: diagrams.LenguajeDBML, Fuente: "Table a {}"}
}
