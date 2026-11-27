package turnos

// Aviso describe un cambio persistido, independientemente del transporte.
type Aviso struct {
	Tipo   string `json:"tipo"`
	ID     uint   `json:"id"`
	Estado string `json:"estado,omitempty"`
}

type Avisador interface {
	Enviar(usuarioID uint, aviso Aviso)
}
