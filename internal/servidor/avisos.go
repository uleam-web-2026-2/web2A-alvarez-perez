package servidor

import (
	"context"
	"net/http"
	"slices"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

// Avisos conserva las conexiones de cada identidad en este proceso.
type Avisos struct {
	tokens   *sesion.Tokens
	origenes []string
	mu       sync.Mutex
	canales  map[uint]map[chan turnos.Aviso]string
}

func NuevosAvisos(tokens *sesion.Tokens, origenes ...string) *Avisos {
	return &Avisos{tokens: tokens, origenes: origenes, canales: make(map[uint]map[chan turnos.Aviso]string)}
}

func (a *Avisos) suscribir(id uint, rol string) chan turnos.Aviso {
	c := make(chan turnos.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.canales[id] == nil {
		a.canales[id] = make(map[chan turnos.Aviso]string)
	}
	a.canales[id][c] = rol
	return c
}

func (a *Avisos) quitar(id uint, c chan turnos.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.canales[id], c)
	if len(a.canales[id]) == 0 {
		delete(a.canales, id)
	}
}

func (a *Avisos) Enviar(id uint, aviso turnos.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.canales[id] {
		select {
		case c <- aviso:
		default:
		} // Una conexión lenta pierde el aviso.
	}
}

// AvisarNuevo decide el destinatario aquí, sin filtrar en el navegador.
func (a *Avisos) AvisarNuevo(creador uint, aviso turnos.Aviso) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, conexiones := range a.canales {
		if id == creador {
			continue
		}
		for c, rol := range conexiones {
			if rol == sesion.RolProfesional {
				select {
				case c <- aviso:
				default:
				}
			}
		}
	}
}

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil || s.UsuarioID == 0 {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "Falta un token válido")
		return
	}
	if !slices.Contains(a.origenes, r.Header.Get("Origin")) {
		respuesta.Error(w, http.StatusForbidden, "origen_no_permitido", "Origen no permitido")
		return
	}
	canal := a.suscribir(s.UsuarioID, s.Rol)
	defer a.quitar(s.UsuarioID, canal)
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: a.origenes})
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx := conn.CloseRead(context.Background())
	for {
		select {
		case <-ctx.Done():
			return
		case av := <-canal:
			if err := wsjson.Write(ctx, conn, av); err != nil {
				return
			}
		}
	}
}
