package turnos

import (
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

type Manejador struct {
	DB *gorm.DB
}

func (m *Manejador) Rutas(r chi.Router) {
	r.Post("/turnos", m.crear)
	r.Get("/turnos", m.listar)
	r.Get("/turnos/{id}", m.verUno)
	r.Put("/turnos/{id}", m.actualizar)
	r.Delete("/turnos/{id}", m.borrar)

	// Lista profesionales incluyendo sus turnos.
	r.Get("/profesionales", m.listarProfesionales)
}
