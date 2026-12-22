package notices

// Notificacion es el contenido mínimo de una notificación del sistema: sin
// definiciones, valores ni datos de conexión (RF-059h). El texto visible se
// compone en la interfaz a partir de estos códigos.
type Notificacion struct {
	ID           string
	ProyectoID   string
	Importancia  Importancia
	Tipo         string
	ElementoTipo string
}

// Notificador entrega las notificaciones del sistema. Lo implementa el
// adaptador de la plataforma; internal/ no conoce Wails.
type Notificador interface {
	Notificar(Notificacion) error
}
