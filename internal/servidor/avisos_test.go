package servidor

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

func TestWebSocketSesionOrigenYAviso(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-local-de-prueba")
	avisos := NuevosAvisos(tokens, origenFront)
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", avisos.Conectar)
	servidor := httptest.NewServer(mux)
	defer servidor.Close()
	url := "ws" + strings.TrimPrefix(servidor.URL, "http") + "/ws"
	acceso := func(id uint) string {
		t.Helper()
		token, err := tokens.Emitir(sesion.Usuario{ID: id, Nombre: "cliente", Rol: sesion.RolCliente})
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	conectar := func(token, origen string) (*websocket.Conn, *http.Response, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		header := http.Header{"Origin": []string{origen}}
		return websocket.Dial(ctx, url+"?token="+token, &websocket.DialOptions{HTTPHeader: header})
	}
	if c, resp, err := conectar("", origenFront); err == nil || resp == nil || resp.StatusCode != 401 {
		if c != nil {
			c.CloseNow()
		}
		t.Fatalf("sin token: %v, %v", resp, err)
	}
	if c, resp, err := conectar(acceso(1), "http://malo.example"); err == nil || resp == nil || resp.StatusCode != 403 {
		if c != nil {
			c.CloseNow()
		}
		t.Fatalf("origen ajeno: %v, %v", resp, err)
	}
	ana, _, err := conectar(acceso(1), origenFront)
	if err != nil {
		t.Fatal(err)
	}
	defer ana.CloseNow()
	eva, _, err := conectar(acceso(2), origenFront)
	if err != nil {
		t.Fatal(err)
	}
	defer eva.CloseNow()
	avisos.Enviar(1, turnos.Aviso{Tipo: "estado_cambiado", ID: 7, Estado: "en_cola"})
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelar()
	var mensaje turnos.Aviso
	if err := wsjson.Read(ctx, ana, &mensaje); err != nil || mensaje.ID != 7 || mensaje.Tipo != "estado_cambiado" {
		t.Fatalf("aviso de Ana: %+v, %v", mensaje, err)
	}
	ctxEva, cancelarEva := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelarEva()
	if err := wsjson.Read(ctxEva, eva, &mensaje); err == nil {
		t.Fatalf("Eva recibió un aviso ajeno: %+v", mensaje)
	}
}
