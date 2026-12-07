package turnos

import (
	"gorm.io/gorm"
	"time"
)

// Sembrar solo agrega datos de demostración a una base sin profesionales.
func Sembrar(db *gorm.DB) error { return sembrar(db, true) }

// SembrarCatalogo carga los profesionales y sus horarios sin visitas ficticias.
func SembrarCatalogo(db *gorm.DB) error { return sembrar(db, false) }

func sembrar(db *gorm.DB, datosDemo bool) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var total int64
		if err := tx.Model(&Profesional{}).Count(&total).Error; err != nil {
			return err
		}
		if total > 0 {
			return sembrarEspecialistaDemo(tx)
		}
		profesionales := []Profesional{
			{Nombre: "Carlos", Especialidades: "Fade y barba", Horario: "Lunes a sábado, 10:00 a 18:00"},
			{Nombre: "Miguel", Especialidades: "Corte moderno y diseño", Horario: "Lunes a sábado, 12:00 a 20:00"},
			{Nombre: "Andrés", Especialidades: "Barba y corte infantil", Horario: "Lunes a sábado, 09:00 a 17:00"},
		}
		if err := tx.Create(&profesionales).Error; err != nil {
			return err
		}
		horarios := []Horario{}
		for i, p := range profesionales {
			inicio := []int{600, 720, 540}[i]
			for dia := 1; dia <= 6; dia++ {
				horarios = append(horarios, Horario{ProfesionalID: p.ID, DiaSemana: dia, InicioMinuto: inicio, FinMinuto: inicio + 480})
			}
		}
		if err := tx.Create(&horarios).Error; err != nil {
			return err
		}
		if err := sembrarEspecialistaDemo(tx); err != nil {
			return err
		}
		if !datosDemo {
			return nil
		}
		clientes := []Cliente{{Nombre: "Cliente de prueba 1"}, {Nombre: "Cliente de prueba 2"}}
		if err := tx.Create(&clientes).Error; err != nil {
			return err
		}
		ahora := time.Now().UTC()
		turnos := []Turno{
			{ProfesionalID: profesionales[0].ID, ClienteID: &clientes[0].ID, Cliente: clientes[0].Nombre, Servicio: "Corte fade", Estado: "en_cola", Canal: "app", HoraSolicitud: ahora.Add(-10 * time.Minute)},
			{ProfesionalID: profesionales[0].ID, ClienteID: &clientes[1].ID, Cliente: clientes[1].Nombre, Servicio: "Barba", Estado: "solicitado", Canal: "presencial", HoraSolicitud: ahora.Add(-5 * time.Minute)},
		}
		return tx.Create(&turnos).Error
	})
}

// Añade la especialista de demostración también a instalaciones existentes.
func sembrarEspecialistaDemo(tx *gorm.DB) error {
	var existentes int64
	if err := tx.Model(&Profesional{}).Where("nombre = ?", "Valeria (demostración)").Count(&existentes).Error; err != nil {
		return err
	}
	if existentes > 0 {
		return nil
	}
	p := Profesional{Nombre: "Valeria (demostración)", Especialidades: "Corte a tijera, flequillo y tinte", Horario: "Lunes a sábado, 10:00 a 18:00"}
	if err := tx.Create(&p).Error; err != nil {
		return err
	}
	horarios := make([]Horario, 0, 6)
	for dia := 1; dia <= 6; dia++ {
		horarios = append(horarios, Horario{ProfesionalID: p.ID, DiaSemana: dia, InicioMinuto: 600, FinMinuto: 1080})
	}
	return tx.Create(&horarios).Error
}
