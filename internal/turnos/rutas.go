package turnos

import (
	"github.com/go-chi/chi/v5"
	"sistema-barberia/internal/sesion"
)

// No existe un modo de registrar las rutas de turnos sin guardia.
func (m *Manejador) Rutas(r chi.Router, tokens *sesion.Tokens) {
	if tokens == nil {
		panic("las rutas de turnos requieren Tokens")
	}
	r.Get("/profesionales", m.listarProfesionales)
	r.Get("/servicios", m.listarServicios)
	conSesion := r.With(tokens.Autenticar)
	conSesion.Post("/turnos", m.crear)
	conSesion.Get("/clientes", m.listarClientes)
	conSesion.Get("/profesionales/{id}/horarios", m.listarHorarios)
	conSesion.Get("/turnos", m.listar)
	conSesion.Get("/turnos/{id}", m.verUno)
	conSesion.Put("/turnos/{id}", m.actualizar)
	conSesion.Delete("/turnos/{id}", m.borrar)
	conSesion.With(sesion.SoloRol(sesion.RolProfesional)).Patch("/turnos/{id}", m.cambiarEstado)
}
