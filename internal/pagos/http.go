package pagos

import (
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
)

var uuidValido = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func (s *Servicio) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.AutenticarJSON).Get("/turnos/{id}/pago", s.atender)
	r.With(tokens.AutenticarJSON).Post("/turnos/{id}/pago", s.atender)
}

func responderError(w http.ResponseWriter, err error) {
	var p *problema
	if errors.As(err, &p) {
		respuesta.Error(w, p.http, p.codigo, p.mensaje)
		return
	}
	respuesta.Error(w, 500, "pago_error", "No se pudo consultar o confirmar el pago")
}

func (s *Servicio) atender(w http.ResponseWriter, r *http.Request) {
	u, ok := sesion.De(r)
	if !ok || u.Rol != sesion.RolCliente {
		responderError(w, sinPermiso)
		return
	}
	id, e := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
	if e != nil || id == 0 {
		responderError(w, sinTurno)
		return
	}
	if r.Method == http.MethodGet {
		d, e := s.Consultar(r.Context(), u.UsuarioID, uint(id))
		if e != nil {
			responderError(w, e)
			return
		}
		s.despertarSiPendiente(d)
		respuesta.Exito(w, http.StatusOK, d)
		return
	}
	var p peticion
	clave := strings.ToLower(r.Header.Get("Idempotency-Key"))
	if !uuidValido.MatchString(clave) {
		responderError(w, solicitudInvalida)
		return
	}
	if !respuesta.LeerJSON(w, r, &p) {
		return
	}
	if p.Cupon != "" && p.Cupon != codigoCupon {
		responderError(w, cuponInvalido)
		return
	}
	if p.Metodo != "aprobacion" && p.Metodo != "rechazo" {
		responderError(w, solicitudInvalida)
		return
	}
	d, nueva, e := s.Confirmar(r.Context(), u.UsuarioID, uint(id), clave, p)
	if e != nil {
		responderError(w, e)
		return
	}
	status := http.StatusOK
	if nueva {
		status = http.StatusAccepted
	}
	s.despertarSiPendiente(d)
	respuesta.Exito(w, status, d)
}
