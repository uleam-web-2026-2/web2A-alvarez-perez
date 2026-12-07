// Package transporte expone el caso de uso de sugerencias por HTTP.
package transporte

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"sistema-barberia/internal/asistente"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
)

const limiteIA = 10
const periodoIA = time.Hour

type Asistente struct {
	Servicio *asistente.Servicio
	mu       sync.Mutex
	llamadas map[uint][]time.Time
	reloj    func() time.Time
}

func NuevoAsistente(servicio *asistente.Servicio) *Asistente {
	return &Asistente{Servicio: servicio, llamadas: make(map[uint][]time.Time), reloj: time.Now}
}

// Rutas monta POST /turnos/interpretar detrás de la misma autenticación JWT.
func (a *Asistente) Rutas(r chi.Router, tokens *sesion.Tokens) {
	r.With(tokens.Autenticar).Post("/turnos/interpretar", a.interpretar)
}

func (a *Asistente) interpretar(w http.ResponseWriter, r *http.Request) {
	s, ok := sesion.De(r)
	if !ok || s.UsuarioID == 0 {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "Inicia sesión para pedir una sugerencia")
		return
	}
	if !a.permitir(s.UsuarioID) {
		respuesta.Error(w, http.StatusTooManyRequests, "limite_ia", "Alcanzaste el límite horario de sugerencias. Inténtalo más tarde")
		return
	}
	var entrada struct {
		Texto string `json:"texto"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	d.DisallowUnknownFields()
	if err := d.Decode(&entrada); err != nil {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "Envía una frase válida")
		return
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		respuesta.Error(w, http.StatusBadRequest, "json_invalido", "Envía una sola solicitud")
		return
	}
	if strings.TrimSpace(entrada.Texto) == "" || len([]rune(strings.TrimSpace(entrada.Texto))) > 300 {
		respuesta.Error(w, http.StatusUnprocessableEntity, "frase_invalida", "Escribe una frase de hasta 300 caracteres")
		return
	}
	sugerencia, err := a.Servicio.Interpretar(r.Context(), entrada.Texto)
	switch {
	case errors.Is(err, asistente.ErrFraseInvalida), errors.Is(err, asistente.ErrNoEntendio):
		respuesta.Error(w, http.StatusUnprocessableEntity, "eleccion_no_interpretada", "No pude identificar una elección. Puedes elegir profesional y servicio manualmente")
	case errors.Is(err, asistente.ErrNoDisponible):
		motivo := "proveedor"
		if errors.Is(err, context.DeadlineExceeded) {
			motivo = "tiempo_agotado"
		}
		if errors.Is(err, context.Canceled) {
			motivo = "cancelado"
		}
		slog.Warn("sugerencia IA no disponible", "usuario_id", s.UsuarioID, "resultado", "error", "motivo", motivo)
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", "La sugerencia no está disponible ahora. Puedes continuar con la selección manual")
	case err != nil:
		slog.Error("falló la sugerencia", "usuario_id", s.UsuarioID, "resultado", "error")
		respuesta.Error(w, http.StatusServiceUnavailable, "ia_no_disponible", "La sugerencia no está disponible ahora. Puedes continuar con la selección manual")
	default:
		slog.Info("sugerencia IA", "usuario_id", s.UsuarioID, "resultado", "ok")
		respuesta.Exito(w, http.StatusOK, sugerencia)
	}
}

func (a *Asistente) permitir(id uint) bool {
	ahora := a.reloj()
	limite := ahora.Add(-periodoIA)
	a.mu.Lock()
	defer a.mu.Unlock()
	for uid, registros := range a.llamadas {
		vivos := registros[:0]
		for _, t := range registros {
			if t.After(limite) {
				vivos = append(vivos, t)
			}
		}
		if len(vivos) == 0 {
			delete(a.llamadas, uid)
		} else {
			a.llamadas[uid] = vivos
		}
	}
	if len(a.llamadas[id]) >= limiteIA {
		return false
	}
	a.llamadas[id] = append(a.llamadas[id], ahora)
	return true
}
