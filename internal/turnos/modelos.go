package turnos

import "time"

type Profesional struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Nombre         string    `gorm:"not null" json:"nombre"`
	Especialidades string    `gorm:"not null" json:"especialidades"`
	Horario        string    `gorm:"not null" json:"horario"`
	Horarios       []Horario `json:"horarios"`
	Turnos         []Turno   `json:"-"`
}

// Horario almacena una franja semanal; domingo=0, lunes=1, ..., sábado=6.
type Horario struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	ProfesionalID uint `gorm:"not null;index" json:"profesional_id"`
	DiaSemana     int  `gorm:"not null;check:dia_semana >= 0 AND dia_semana <= 6" json:"dia_semana"`
	InicioMinuto  int  `gorm:"not null;check:inicio_minuto >= 0 AND inicio_minuto < 1440" json:"inicio_minuto"`
	FinMinuto     int  `gorm:"not null;check:fin_minuto > inicio_minuto AND fin_minuto <= 1440" json:"fin_minuto"`
}

type Cliente struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Nombre   string  `gorm:"not null" json:"nombre"`
	Telefono string  `json:"telefono"`
	Turnos   []Turno `json:"-"`
}

type Turno struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	ProfesionalID uint       `gorm:"not null;index" json:"profesional_id"`
	ClienteID     *uint      `gorm:"index" json:"cliente_id"`
	Cliente       string     `gorm:"not null" json:"cliente"`
	Servicio      string     `gorm:"not null" json:"servicio"`
	Estado        string     `gorm:"not null;default:solicitado" json:"estado"`
	Canal         string     `gorm:"not null;default:app" json:"canal"`
	HoraSolicitud time.Time  `gorm:"not null" json:"hora_solicitud"`
	AvisadoEn     *time.Time `json:"avisado_en"`
}

var estadosValidos = map[string]bool{
	"solicitado":  true,
	"en_cola":     true,
	"avisado":     true,
	"en_atencion": true,
	"finalizado":  true,
	"cancelado":   true,
}

func transicionPermitida(de, a string) bool {
	if de == a {
		return estadosValidos[de]
	}
	switch de {
	case "solicitado":
		return a == "en_cola" || a == "cancelado"
	case "en_cola":
		return a == "avisado" || a == "cancelado"
	case "avisado":
		return a == "en_atencion" || a == "cancelado"
	case "en_atencion":
		return a == "finalizado"
	default:
		return false
	}
}
