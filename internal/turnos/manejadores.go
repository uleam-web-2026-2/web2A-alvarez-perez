package turnos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
)

type Manejador struct {
	DB *gorm.DB
}

func (m *Manejador) Rutas(r chi.Router, tokenList ...*sesion.Tokens) {
	// Lista perfiles y horarios, sin exponer los clientes de sus turnos.
	r.Get("/profesionales", m.listarProfesionales)
	if len(tokenList) == 0 || tokenList[0] == nil {
		r.Post("/turnos", m.crear)
		r.Get("/turnos", m.listar)
		r.Get("/turnos/{id}", m.verUno)
		r.Put("/turnos/{id}", m.actualizar)
		r.Delete("/turnos/{id}", m.borrar)
		r.Patch("/turnos/{id}", m.cambiarEstado)
		return
	}

	conSesion := r.With(tokenList[0].Autenticar)
	conSesion.Post("/turnos", m.crear)
	conSesion.Get("/turnos", m.listar)
	conSesion.Get("/turnos/{id}", m.verUno)
	conSesion.Put("/turnos/{id}", m.actualizar)
	conSesion.Delete("/turnos/{id}", m.borrar)

	soloProfesional := conSesion.With(sesion.SoloRol(sesion.RolProfesional))
	soloProfesional.Patch("/turnos/{id}", m.cambiarEstado)
}

func leerID(w http.ResponseWriter, r *http.Request) (uint, bool) {
	n, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, strconv.IntSize)

	if err != nil || n == 0 {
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
	t.Cliente = strings.TrimSpace(t.Cliente)
	t.Servicio = strings.TrimSpace(t.Servicio)
	t.HoraSolicitud = time.Now().UTC()
	t.AvisadoEn = nil
	if t.Estado == "" {
		t.Estado = "solicitado"
	}

	// Validar estado
	if t.Estado != "solicitado" {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"estado_invalido",
			"Un turno nuevo debe empezar en solicitado",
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
	if t.Canal == "" {
		t.Canal = "app"
	}
	if t.Canal != "app" && t.Canal != "presencial" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "canal_invalido", "El canal debe ser app o presencial")
		return
	}
	if t.ClienteID != nil {
		var cliente Cliente
		if err := m.DB.First(&cliente, *t.ClienteID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				respuesta.Error(w, http.StatusUnprocessableEntity, "cliente_invalido", "El cliente registrado no existe")
			} else {
				respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo verificar el cliente")
			}
			return
		}
		t.Cliente = cliente.Nombre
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
	lista := []Turno{}

	estado := r.URL.Query().Get("estado")

	query := m.DB.Debug().Order("hora_solicitud ASC, id ASC")
	if valor := r.URL.Query().Get("profesional_id"); valor != "" {
		id, err := strconv.ParseUint(valor, 10, strconv.IntSize)
		if err != nil || id == 0 {
			respuesta.Error(w, http.StatusBadRequest, "id_invalido", "profesional_id debe ser un entero positivo")
			return
		}
		query = query.Where("profesional_id = ?", id)
	}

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
	profesionales := []Profesional{}

	if err := m.DB.Debug().
		Preload("Horarios").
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
	datos.Cliente = strings.TrimSpace(datos.Cliente)
	datos.Servicio = strings.TrimSpace(datos.Servicio)

	if !estadosValidos[datos.Estado] {
		respuesta.Error(
			w,
			http.StatusUnprocessableEntity,
			"estado_invalido",
			"Estado no válido",
		)
		return
	}
	if existente.Estado == "finalizado" || existente.Estado == "cancelado" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "turno_cerrado", "Un turno cerrado no se puede modificar")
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

	estadoAnterior := existente.Estado
	// No permitimos cambiar el ID del turno.
	existente.Cliente = datos.Cliente
	existente.Servicio = datos.Servicio
	// HoraSolicitud, ClienteID y ProfesionalID son inmutables.

	// ProfesionalID permanece sin cambios.

	res := m.DB.Debug().Model(&Turno{}).Where("id = ? AND estado = ?", id, estadoAnterior).Updates(map[string]any{
		"cliente": existente.Cliente, "servicio": existente.Servicio,
		"estado": existente.Estado, "avisado_en": existente.AvisadoEn,
	})
	if res.Error != nil {
		respuesta.Error(
			w,
			http.StatusInternalServerError,
			"error_base",
			"No se pudo actualizar el turno",
		)
		return
	}
	if res.RowsAffected == 0 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "turno_modificado", "El turno cambió durante la petición; vuelve a consultarlo")
		return
	}

	respuesta.Exito(w, http.StatusOK, existente)
}
func (m *Manejador) borrar(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)

	if !ok {
		return
	}

	var turno Turno
	if err := m.DB.First(&turno, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			respuesta.Error(w, http.StatusNotFound, "no_encontrado", "No existe un turno con ese id")
		} else {
			respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el turno")
		}
		return
	}
	if turno.Estado != "solicitado" && turno.Estado != "cancelado" {
		respuesta.Error(w, http.StatusUnprocessableEntity, "borrado_prohibido", "Solo se borran turnos solicitados o cancelados")
		return
	}
	res := m.DB.Debug().Where("estado IN ?", []string{"solicitado", "cancelado"}).Delete(&Turno{}, id)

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
