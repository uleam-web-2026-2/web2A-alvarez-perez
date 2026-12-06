package turnos

import "time"

// CrearTurnoPeticion contiene solo los campos que el cliente puede definir.
type CrearTurnoPeticion struct {
	ProfesionalID uint   `json:"profesional_id"`
	ClienteID     *uint  `json:"cliente_id"`
	Cliente       string `json:"cliente"`
	Servicio      string `json:"servicio"`
	Canal         string `json:"canal"`
}

func (p CrearTurnoPeticion) entidad() Turno {
	return Turno{ProfesionalID: p.ProfesionalID, ClienteID: p.ClienteID, Cliente: p.Cliente, Servicio: p.Servicio, Canal: p.Canal}
}

// TurnoRespuesta es la representación pública, independiente de la entidad.
type TurnoRespuesta struct {
	ID            uint       `json:"id"`
	ProfesionalID uint       `json:"profesional_id"`
	ClienteID     *uint      `json:"cliente_id"`
	Cliente       string     `json:"cliente"`
	Servicio      string     `json:"servicio"`
	Estado        string     `json:"estado"`
	Canal         string     `json:"canal"`
	HoraSolicitud time.Time  `json:"hora_solicitud"`
	AvisadoEn     *time.Time `json:"avisado_en"`
}

func nuevaRespuesta(t Turno) TurnoRespuesta {
	return TurnoRespuesta{t.ID, t.ProfesionalID, t.ClienteID, t.Cliente, t.Servicio, t.Estado, t.Canal, t.HoraSolicitud, t.AvisadoEn}
}

func respuestasTurnos(turnos []Turno) []TurnoRespuesta {
	lista := make([]TurnoRespuesta, 0, len(turnos))
	for _, t := range turnos {
		lista = append(lista, nuevaRespuesta(t))
	}
	return lista
}
