package turnos

import (
	"time"

	"gorm.io/gorm"
)

func Sembrar(db *gorm.DB) {
	var total int64

	db.Model(&Profesional{}).Count(&total)

	if total > 0 {
		return
	}

	profesionales := []Profesional{
		{
			Nombre:         "Carlos",
			Especialidades: "Fade, Barba, Corte fade bajo con degradado tijera arriba",
			Horario:        "14:00 - 16:00",
		},
		{
			Nombre:         "Miguel",
			Especialidades: "Corte moderno, Diseño",
			Horario:        "16:00 - 18:00",
		},
		{
			Nombre:         "Andrés",
			Especialidades: "Barba, Corte infantil",
			Horario:        "10:00 - 12:00",
		},
	}

	db.Create(&profesionales)

	var carlos Profesional
	db.First(&carlos, "nombre = ?", "Carlos")

	turnos := []Turno{
		{
			ProfesionalID: carlos.ID,
			Cliente:       "Juan Pérez",
			Servicio:      "Corte Fade",
			Estado:        "en_cola",
			HoraSolicitud: time.Now(),
		},
		{
			ProfesionalID: carlos.ID,
			Cliente:       "Pedro López",
			Servicio:      "Barba",
			Estado:        "solicitado",
			HoraSolicitud: time.Now(),
		},
	}

	db.Create(&turnos)
}
