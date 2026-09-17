package turnos

import "time"

type Profesional struct {
	ID             uint
	Nombre         string
	Especialidades string
	Horario        string
	Turnos         []Turno
}

type Turno struct {
	ID            uint
	ProfesionalID uint
	Cliente       string
	Servicio      string
	Estado        string
	HoraSolicitud time.Time
}

var estadosValidos = map[string]bool{
	"solicitado":  true,
	"en_cola":     true,
	"avisado":     true,
	"en_atencion": true,
	"finalizado":  true,
}
