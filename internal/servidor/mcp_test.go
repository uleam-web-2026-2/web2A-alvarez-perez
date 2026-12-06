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
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

type repoMCP struct{ turnos.Repositorio }

func (repoMCP) Modificar(_ context.Context, id uint, cambiar func(*turnos.Turno) error) (turnos.Turno, error) {
	propietario := uint(1)
	turno := turnos.Turno{ID: id, UsuarioID: &propietario, Estado: "solicitado"}
	return turno, cambiar(&turno)
}

func TestMCPEnRouterNotificaAlPropietario(t *testing.T) {
	const secreto = "secreto-local-mcp"
	srv := httptest.NewServer(NuevoConRepositorio(nil, secreto, repoMCP{}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	token := func(id uint, rol string) string {
		t.Helper()
		valor, err := sesion.NuevosTokens(secreto).Emitir(sesion.Usuario{ID: id, Rol: rol})
		if err != nil {
			t.Fatal(err)
		}
		return valor
	}
	conectar := func(id uint) *websocket.Conn {
		t.Helper()
		c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws?token="+token(id, sesion.RolCliente), &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origenFront}}})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	propietario := conectar(1)
	defer propietario.CloseNow()
	otro := conectar(2)
	defer otro.CloseNow()
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	ses, err := cliente.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: srv.URL + "/mcp?token=" + token(3, sesion.RolProfesional), MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal("no se pudo iniciar MCP en el router")
	}
	defer ses.Close()
	res, err := ses.CallTool(ctx, &mcp.CallToolParams{Name: "cambiar_estado", Arguments: map[string]any{"id": 7, "estado": "en_cola"}})
	if err != nil || res.IsError {
		t.Fatalf("cambio de estado: %v, %+v", err, res)
	}
	var aviso turnos.Aviso
	if err := wsjson.Read(ctx, propietario, &aviso); err != nil || aviso.ID != 7 || aviso.Estado != "en_cola" || aviso.Tipo != "estado_cambiado" {
		t.Fatalf("aviso: %+v, %v", aviso, err)
	}
	espera, fin := context.WithTimeout(ctx, 200*time.Millisecond)
	defer fin()
	if err := wsjson.Read(espera, otro, &aviso); err == nil || espera.Err() != context.DeadlineExceeded {
		t.Fatalf("conexión ajena: %+v, %v", aviso, err)
	}
	resp, err := srv.Client().Get(srv.URL + "/salud")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("salud: %d", resp.StatusCode)
	}
}
