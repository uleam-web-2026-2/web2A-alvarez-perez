package turnos

// Aviso describe un cambio persistido, independientemente del transporte.
type Aviso struct {
	Tipo      string `json:"tipo"`
	ID        uint   `json:"id"`
	Estado    string `json:"estado,omitempty"`
	IntentoID string `json:"intento_id,omitempty"`
}

type Avisador interface {
	Enviar(usuarioID uint, aviso Aviso)
}

// AvisadorNuevos expresa un evento del negocio sin conocer roles ni transporte.
type AvisadorNuevos interface {
	AvisarNuevo(creador uint, aviso Aviso)
}
