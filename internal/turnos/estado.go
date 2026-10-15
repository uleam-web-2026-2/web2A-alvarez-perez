package turnos

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"

	"sistema-barberia/internal/respuesta"
)

var siguientes = map[string][]string{
	"solicitado":  {"en_cola", "cancelado"},
	"en_cola":     {"avisado", "cancelado"},
	"avisado":     {"en_atencion", "cancelado"},
	"en_atencion": {"finalizado"},
	"finalizado":  {},
	"cancelado":   {},
}

func puedePasar(de, a string) bool {
	for _, siguiente := range siguientes[de] {
		if siguiente == a {
			return true
		}
	}
	return false
}

func (m *Manejador) cambiarEstado(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		respuesta.Error(w, http.StatusBadRequest, "id_invalido", "El id debe ser un número entero positivo")
		return
	}
	var pedido struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "El cuerpo no es un JSON válido")
		return
	}
	if _, existe := siguientes[pedido.Estado]; !existe {
		respuesta.Error(w, http.StatusUnprocessableEntity, "estado_invalido", "Estado no permitido: "+pedido.Estado)
		return
	}
	var t Turno
	err = m.DB.First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		respuesta.Error(w, http.StatusNotFound, "no_encontrado", "No existe un turno con ese id")
		return
	}
	if err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo obtener el turno")
		return
	}
	if !puedePasar(t.Estado, pedido.Estado) {
		respuesta.Error(w, http.StatusUnprocessableEntity, "transicion_prohibida",
			"De "+t.Estado+" no se puede pasar a "+pedido.Estado)
		return
	}
	t.Estado = pedido.Estado
	if pedido.Estado == "avisado" {
		ahora := time.Now().UTC()
		t.AvisadoEn = &ahora
	}
	if err := m.DB.Save(&t).Error; err != nil {
		respuesta.Error(w, http.StatusInternalServerError, "error_base", "No se pudo guardar el turno")
		return
	}
	respuesta.Exito(w, http.StatusOK, t)
}
