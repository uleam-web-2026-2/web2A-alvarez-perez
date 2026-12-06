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

func TestRetoAvisaALosProfesionales(t *testing.T) {
	tokens := sesion.NuevosTokens("secreto-local-de-prueba")
	avisos := NuevosAvisos(tokens, origenFront)
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", avisos.Conectar)
	servidor := httptest.NewServer(mux)
	defer servidor.Close()
	url := "ws" + strings.TrimPrefix(servidor.URL, "http") + "/ws"
	conectar := func(id uint, rol string) *websocket.Conn {
		t.Helper()
		token, err := tokens.Emitir(sesion.Usuario{ID: id, Nombre: "prueba", Rol: rol})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancelar()
		c, _, err := websocket.Dial(ctx, url+"?token="+token, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": []string{origenFront}}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.CloseNow() })
		return c
	}
	prof1 := conectar(10, sesion.RolProfesional)
	prof2 := conectar(11, sesion.RolProfesional)
	cliente := conectar(12, sesion.RolCliente)
	avisos.AvisarNuevo(12, turnos.Aviso{Tipo: "turno_nuevo", ID: 42})
	for _, c := range []*websocket.Conn{prof1, prof2} {
		ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
		var av turnos.Aviso
		err := wsjson.Read(ctx, c, &av)
		cancelar()
		if err != nil || av.Tipo != "turno_nuevo" || av.ID != 42 {
			t.Fatalf("aviso profesional: %+v %v", av, err)
		}
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancelar()
	var av turnos.Aviso
	if err := wsjson.Read(ctx, cliente, &av); err == nil {
		t.Fatalf("cliente recibió aviso ajeno: %+v", av)
	}
}

func TestRetoNoAvisaAlCreadorProfesional(t *testing.T) {
	a := NuevosAvisos(sesion.NuevosTokens("secreto-de-prueba"), origenFront)
	creador := a.suscribir(10, sesion.RolProfesional)
	otro := a.suscribir(11, sesion.RolProfesional)
	defer a.quitar(10, creador)
	defer a.quitar(11, otro)
	a.AvisarNuevo(10, turnos.Aviso{Tipo: "turno_nuevo", ID: 42})
	select {
	case <-creador:
		t.Fatal("no debe avisarse al creador")
	default:
	}
	select {
	case <-otro:
	default:
		t.Fatal("falta aviso para el otro profesional")
	}
}
