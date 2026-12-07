package turnos

import (
	"context"
	"net/http"
	"sistema-barberia/internal/respuesta"
)

type RepositorioCatalogos interface {
	Clientes(context.Context) ([]Cliente, error)
	Horarios(context.Context, uint) ([]Horario, error)
}

type ServicioCatalogo struct {
	Codigo        string `json:"codigo"`
	Nombre        string `json:"nombre"`
	MontoCentavos int    `json:"monto_centavos"`
}

var serviciosCatalogo = []ServicioCatalogo{
	{Codigo: "corte", Nombre: "Corte", MontoCentavos: 1000},
	{Codigo: "barba", Nombre: "Barba", MontoCentavos: 500},
	{Codigo: "corte_barba", Nombre: "Corte y barba", MontoCentavos: 1400},
	{Codigo: "corte_tijera", Nombre: "Corte a tijera (demostración)", MontoCentavos: 1000},
	{Codigo: "flequillo", Nombre: "Flequillo (demostración)", MontoCentavos: 500},
	{Codigo: "tinte", Nombre: "Tinte (demostración)", MontoCentavos: 1500},
}

// ServiciosPublicos devuelve una copia del catálogo compartido con IA.
func ServiciosPublicos() []ServicioCatalogo {
	return append([]ServicioCatalogo(nil), serviciosCatalogo...)
}

func (m *Manejador) listarServicios(w http.ResponseWriter, r *http.Request) {
	respuesta.Exito(w, http.StatusOK, ServiciosPublicos())
}

func (s *Servicio) ClientesPara(ctx context.Context, q Quien) ([]Cliente, error) {
	if q.UsuarioID == 0 || !q.Administra {
		return nil, ErrSinPermiso
	}
	c, ok := s.repo.(RepositorioCatalogos)
	if !ok {
		return nil, ErrNoEncontrado
	}
	return c.Clientes(ctx)
}
func (s *Servicio) HorariosPara(ctx context.Context, q Quien, id uint) ([]Horario, error) {
	if q.UsuarioID == 0 {
		return nil, ErrSinPermiso
	}
	c, ok := s.repo.(RepositorioCatalogos)
	if !ok {
		return nil, ErrNoEncontrado
	}
	return c.Horarios(ctx, id)
}
func (m *Manejador) listarClientes(w http.ResponseWriter, r *http.Request) {
	datos, e := m.Servicio.ClientesPara(r.Context(), quien(r))
	if e != nil {
		responderError(w, e)
		return
	}
	respuesta.Exito(w, 200, datos)
}
func (m *Manejador) listarHorarios(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	datos, e := m.Servicio.HorariosPara(r.Context(), quien(r), id)
	if e != nil {
		responderError(w, e)
		return
	}
	respuesta.Exito(w, 200, datos)
}
