package turnos

import (
	"errors"
	"github.com/go-chi/chi/v5"
	"net/http"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"strconv"
)

// El adaptador HTTP solo habla con el servicio; no importa GORM.
type Manejador struct{ Servicio *Servicio }

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
	if err != nil || id == 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id debe ser un entero positivo")
		return 0, false
	}
	return uint(id), true
}
func responderError(w http.ResponseWriter, err error) {
	var e *ErrorRegla
	switch {
	case errors.Is(err, ErrSinPermiso):
		respuesta.Error(w, http.StatusForbidden, "sin_permiso", "No tiene permiso para esta operación")
	case errors.Is(err, ErrNoEncontrado):
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "No existe un turno con ese id")
	case errors.As(err, &e):
		respuesta.Error(w, http.StatusUnprocessableEntity, e.Codigo, e.Mensaje)
	default:
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo completar la operación")
	}
}
func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	var datos CrearTurnoPeticion
	if !respuesta.LeerJSONPermisivo(w, r, &datos) {
		return
	}
	nuevo := datos.entidad()
	if s, ok := sesion.De(r); ok {
		id := s.UsuarioID
		nuevo.UsuarioID = &id
	}
	t, err := m.Servicio.CrearPor(r.Context(), quien(r), nuevo)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusCreated, nuevaRespuesta(t))
}
func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	f := Filtro{Estado: r.URL.Query().Get("estado")}
	if valor := r.URL.Query().Get("profesional_id"); valor != "" {
		id, err := strconv.ParseUint(valor, 10, 63)
		if err != nil || id == 0 {
			respuesta.Error(w, http.StatusBadRequest, "id_invalido", "profesional_id debe ser un entero positivo")
			return
		}
		f.ProfesionalID = uint(id)
	}
	lista, err := m.Servicio.ListarPara(r.Context(), quien(r), f)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, respuestasTurnos(lista))
}
func (m *Manejador) listarProfesionales(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		respuesta.Error(w, http.StatusBadRequest, "consulta_invalida", "El catálogo de profesionales no admite filtros")
		return
	}
	lista, err := m.Servicio.Profesionales(r.Context())
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, lista)
}
func (m *Manejador) verUno(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	t, err := m.Servicio.VerPara(r.Context(), quien(r), id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaRespuesta(t))
}
func (m *Manejador) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var datos Correccion
	if !respuesta.LeerJSON(w, r, &datos) {
		return
	}
	t, err := m.Servicio.ActualizarPor(r.Context(), quien(r), id, datos)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaRespuesta(t))
}
func (m *Manejador) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	var datos struct {
		Estado string `json:"estado"`
	}
	if !respuesta.LeerJSON(w, r, &datos) {
		return
	}
	t, err := m.Servicio.CambiarEstadoPor(r.Context(), quien(r), id, datos.Estado)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, nuevaRespuesta(t))
}
func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	if err := m.Servicio.BorrarPor(r.Context(), quien(r), id); err != nil {
		responderError(w, err)
		return
	}
	respuesta.Exito(w, http.StatusOK, map[string]string{"mensaje": "Turno eliminado correctamente"})
}

func quien(r *http.Request) Quien {
	s, _ := sesion.De(r)
	return Quien{UsuarioID: s.UsuarioID, Administra: s.Rol == sesion.RolProfesional}
}
