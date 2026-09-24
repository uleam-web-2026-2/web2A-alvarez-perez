package turnos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"sistema-barberia/internal/respuesta"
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

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.Atoi(chi.URLParam(r, "id"))

	if err != nil || n <= 0 {
		respuesta.Error(
			w,
			http.StatusBadRequest,
			"id_invalido",
			"El id debe ser un número positivo",
		)

		return 0, false
	}

	return uint(n), true
}
func (m *Manejador) crear(w http.ResponseWriter, r *http.Request) {
	var t Turno

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		respuesta.Error(
			w,
			http.StatusBadRequest,
			"json_invalido",
			"El cuerpo no es un JSON válido",
		)
		return
	}

	t.ID = 0

	// Validar estado
	if !estadosValidos[t.Estado] {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"estado_invalido",
			"Estado no válido",
		)
		return
	}

	if t.ProfesionalID == 0 {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"profesional_obligatorio",
			"El profesional es obligatorio",
		)
		return
	}

	if t.Cliente == "" {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"cliente_obligatorio",
			"El cliente es obligatorio",
		)
		return
	}

	if t.Servicio == "" {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"servicio_obligatorio",
			"El servicio es obligatorio",
		)
		return
	}

	var profesional Profesional

	if err := m.DB.First(&profesional, t.ProfesionalID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respuesta.Error(
				w,
				http.StatusUnprocessableEntity,
				"profesional_invalido",
				"El profesional no existe",
			)
			return
		}

		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo verificar el profesional",
		)
		return
	}

	if err := m.DB.Debug().Create(&t).Error; err != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo guardar el turno",
		)
		return
	}

	respuesta.Exito(w, http.StatusCreated, t)
}

func (m *Manejador) listar(w http.ResponseWriter, r *http.Request) {
	var lista []Turno

	estado := r.URL.Query().Get("estado")

	query := m.DB.Debug()

	if estado != "" {
		if !estadosValidos[estado] {
			respuesta.Error(
				w,
				http.StatusUnprocessableEntity,
				"estado_invalido",
				"Estado no válido",
			)
			return
		}

		query = query.Where("estado = ?", estado)
	}

	if err := query.Find(&lista).Error; err != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudieron obtener los turnos",
		)
		return
	}

	respuesta.Exito(w, http.StatusOK, lista)
}

func (m *Manejador) listarProfesionales(w http.ResponseWriter, r *http.Request) {
	var profesionales []Profesional

	if err := m.DB.Debug().
		Preload("Turnos").
		Find(&profesionales).Error; err != nil {

		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudieron obtener los profesionales",
		)
		return
	}

	respuesta.Exito(w, http.StatusOK, profesionales)
}

func (m *Manejador) verUno(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)

	if !ok {
		return
	}

	var turno Turno

	err := m.DB.Debug().First(&turno, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"no_encontrado",
			"No existe un turno con ese id",
		)
		return
	}

	if err != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo obtener el turno",
		)
		return
	}

	respuesta.Exito(w, http.StatusOK, turno)
}

func (m *Manejador) actualizar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)

	if !ok {
		return
	}

	var existente Turno

	err := m.DB.First(&existente, id).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"no_encontrado",
			"No existe un turno con ese id",
		)
		return
	}

	if err != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo obtener el turno",
		)
		return
	}

	var datos Turno

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		respuesta.Error(
			w,
			http.StatusBadRequest,
			"json_invalido",
			"El cuerpo no es un JSON válido",
		)
		return
	}

	if !estadosValidos[datos.Estado] {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"estado_invalido",
			"Estado no válido",
		)
		return
	}

	if datos.Cliente == "" {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"cliente_obligatorio",
			"El cliente es obligatorio",
		)
		return
	}

	if datos.Servicio == "" {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"servicio_obligatorio",
			"El servicio es obligatorio",
		)
		return
	}

	// No permitimos cambiar el ID del turno.
	existente.Cliente = datos.Cliente
	existente.Servicio = datos.Servicio
	existente.Estado = datos.Estado
	existente.HoraSolicitud = datos.HoraSolicitud

	// ProfesionalID permanece sin cambios.

	if err := m.DB.Debug().Save(&existente).Error; err != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo actualizar el turno",
		)
		return
	}

	respuesta.Exito(w, http.StatusOK, existente)
}
func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)

	if !ok {
		return
	}

	res := m.DB.Debug().Delete(&Turno{}, id)

	if res.Error != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo borrar el turno",
		)
		return
	}

	if res.RowsAffected == 0 {
		respuesta.Error(
			w,
			http.StatusNotFound,
			"no_encontrado",
			"No existe un turno con ese id",
		)
		return
	}

	respuesta.Exito(
		w,
		http.StatusOK,
		map[string]string{
			"mensaje": "Turno eliminado correctamente",
		},
	)
}
