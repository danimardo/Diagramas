package services

// Preferencias › Almacenamiento (002 T093, RF-088 y CA-088): lo que hay de
// cachés de dibujo e índices de búsqueda. Solo viven en memoria y se rehacen
// bajo demanda; la aplicación no guarda miniaturas ni cachés en disco.

// CacheRenderizado es un conjunto de análisis que se puede descartar.
type CacheRenderizado interface {
	EnMemoria() int
	Vaciar()
}

// CachesDTO cuenta los dibujos e índices en memoria, o los que se vaciaron.
type CachesDTO struct {
	Dibujos int `json:"dibujos"`
	Indices int `json:"indices"`
}

func (s *HistorialService) dibujos() int {
	n := 0
	if s.d != nil {
		for _, c := range s.d.CachesRenderizado {
			n += c.EnMemoria()
		}
	}
	return n
}

// Caches dice cuántos dibujos e índices hay en memoria.
func (s *HistorialService) Caches() (CachesDTO, error) {
	out := CachesDTO{Dibujos: s.dibujos()}
	if s.d != nil && s.d.buscador != nil {
		out.Indices = s.d.buscador.Indices()
	}
	return out, nil
}

// LimpiarCaches los descarta y dice cuántos eran. No toca archivos ni la base
// local, así que también se permite en modo restringido.
func (s *HistorialService) LimpiarCaches() (CachesDTO, error) {
	out := CachesDTO{Dibujos: s.dibujos()}
	if s.d == nil {
		return out, nil
	}
	for _, c := range s.d.CachesRenderizado {
		c.Vaciar()
	}
	if s.d.buscador != nil {
		out.Indices = s.d.buscador.VaciarIndices()
	}
	return out, nil
}
