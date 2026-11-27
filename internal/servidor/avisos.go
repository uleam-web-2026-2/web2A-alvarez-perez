package servidor

import (
	"context"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

// Avisos conserva las conexiones de cada identidad en este proceso.
type Avisos struct {
	tokens  *sesion.Tokens
	origen  string
	mu      sync.Mutex
	canales map[uint]map[chan turnos.Aviso]struct{}
}

func NuevosAvisos(tokens *sesion.Tokens, origen string) *Avisos {
	return &Avisos{tokens: tokens, origen: origen, canales: make(map[uint]map[chan turnos.Aviso]struct{})}
}

func (a *Avisos) suscribir(id uint) chan turnos.Aviso {
	c := make(chan turnos.Aviso, 8)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.canales[id] == nil {
		a.canales[id] = make(map[chan turnos.Aviso]struct{})
	}
	a.canales[id][c] = struct{}{}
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

func (a *Avisos) Conectar(w http.ResponseWriter, r *http.Request) {
	s, err := a.tokens.Leer(r.URL.Query().Get("token"))
	if err != nil || s.UsuarioID == 0 {
		respuesta.Error(w, http.StatusUnauthorized, "sin_sesion", "Falta un token válido")
		return
	}
	if r.Header.Get("Origin") != a.origen {
		respuesta.Error(w, http.StatusForbidden, "origen_no_permitido", "Origen no permitido")
		return
	}
	canal := a.suscribir(s.UsuarioID)
	defer a.quitar(s.UsuarioID, canal)
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{a.origen}})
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
