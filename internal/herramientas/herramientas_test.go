package herramientas

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

// Repositorio protegido para verificar comportamiento del protocolo sin PostgreSQL.
type repoEnMemoria struct {
	turnos.Repositorio
	mu    sync.Mutex
	todas []turnos.Turno
}

func (r *repoEnMemoria) Listar(_ context.Context, f turnos.Filtro) ([]turnos.Turno, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := []turnos.Turno{}
	for _, x := range r.todas {
		if (f.UsuarioID == nil || (x.UsuarioID != nil && *x.UsuarioID == *f.UsuarioID)) && (f.Estado == "" || x.Estado == f.Estado) {
			out = append(out, x)
		}
	}
	return out, nil
}
func (r *repoEnMemoria) Obtener(_ context.Context, id uint) (turnos.Turno, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == 0 || int(id) > len(r.todas) {
		return turnos.Turno{}, turnos.ErrNoEncontrado
	}
	return r.todas[id-1], nil
}
func (r *repoEnMemoria) Modificar(_ context.Context, id uint, f func(*turnos.Turno) error) (turnos.Turno, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if id == 0 || int(id) > len(r.todas) {
		return turnos.Turno{}, turnos.ErrNoEncontrado
	}
	x := r.todas[id-1]
	if err := f(&x); err != nil {
		return turnos.Turno{}, err
	}
	r.todas[id-1] = x
	return x, nil
}
func (r *repoEnMemoria) Crear(_ context.Context, x *turnos.Turno) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	x.ID = uint(len(r.todas) + 1)
	r.todas = append(r.todas, *x)
	return nil
}
func (r *repoEnMemoria) Profesional(_ context.Context, id uint) (turnos.Profesional, error) {
	if id != 1 {
		return turnos.Profesional{}, turnos.ErrNoEncontrado
	}
	return turnos.Profesional{ID: 1}, nil
}
func uid(n uint) *uint { return &n }

var tokensDePrueba = sesion.NuevosTokens("secreto-de-las-pruebas-mcp")

func servidorMCP(t *testing.T) (string, *repoEnMemoria) {
	t.Helper()
	repo := &repoEnMemoria{todas: []turnos.Turno{
		{ID: 1, UsuarioID: uid(1), ProfesionalID: 1, Cliente: "ana", Servicio: "corte", Estado: "solicitado"},
		{ID: 2, UsuarioID: uid(2), ProfesionalID: 1, Cliente: "eva", Servicio: "corte", Estado: "solicitado"},
	}}
	srv := httptest.NewServer(Manejador(Nuevo(turnos.NuevoServicio(repo)), tokensDePrueba))
	t.Cleanup(srv.Close)
	return srv.URL + "/mcp", repo
}

func token(t *testing.T, nombre, rol string) string {
	id := uint(1)
	if nombre == "eva" {
		id = 2
	}
	if nombre == "luis" {
		id = 3
	}
	tk, err := tokensDePrueba.Emitir(sesion.Usuario{ID: id, Nombre: nombre, Rol: rol})
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// conBearer agrega la cabecera a cada petición, como el programa del hito.
type conBearer struct{ token string }

func (c conBearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+c.token)
	return http.DefaultTransport.RoundTrip(r)
}

// conectar abre una sesión con el cliente del SDK oficial. Con bearer,
// el token va en la cabecera; si no, en la dirección (?token=).
func conectar(t *testing.T, url, tk string, bearer bool) (*mcp.ClientSession, error) {
	t.Helper()
	transporte := &mcp.StreamableClientTransport{Endpoint: url, MaxRetries: -1}
	if bearer {
		transporte.HTTPClient = &http.Client{Transport: conBearer{tk}}
	} else if tk != "" {
		transporte.Endpoint += "?token=" + tk
	}
	cliente := mcp.NewClient(&mcp.Implementation{Name: "prueba", Version: "1"}, nil)
	sesion, err := cliente.Connect(context.Background(), transporte, nil)
	if err == nil {
		t.Cleanup(func() { sesion.Close() })
	}
	return sesion, err
}

func llamar(t *testing.T, s *mcp.ClientSession, nombre string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := s.CallTool(context.Background(), &mcp.CallToolParams{Name: nombre, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func texto(r *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range r.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

func TestListaLasHerramientasConDescripcionYParametros(t *testing.T) {
	url, _ := servidorMCP(t)
	s, err := conectar(t, url, token(t, "ana", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	lista, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista.Tools) < 3 {
		t.Fatalf("hay %d herramientas", len(lista.Tools))
	}
	for _, h := range lista.Tools {
		esquema, _ := json.Marshal(h.InputSchema)
		if h.Description == "" || !strings.Contains(string(esquema), `"properties"`) {
			t.Errorf("%s: sin descripción o sin parámetros: %s", h.Name, esquema)
		}
	}
}

func TestCadaQuienVeSoloLoSuyo(t *testing.T) {
	url, _ := servidorMCP(t)
	for _, bearer := range []bool{true, false} { // con la cabecera y con ?token=
		s, err := conectar(t, url, token(t, "eva", sesion.RolCliente), bearer)
		if err != nil {
			t.Fatalf("bearer=%v: %v", bearer, err)
		}
		res := llamar(t, s, "mis_turnos", map[string]any{})
		if res.IsError || !strings.Contains(texto(res), `"cliente":"eva"`) || strings.Contains(texto(res), `"ana"`) {
			t.Fatalf("bearer=%v, eva ve: %s", bearer, texto(res))
		}
		if res := llamar(t, s, "ver_turno", map[string]any{"id": 1}); !res.IsError || !strings.HasPrefix(texto(res), "403") {
			t.Fatalf("bearer=%v, eva abrió la reserva de ana: %s", bearer, texto(res))
		}
	}
}

func TestSinTokenSeRechaza(t *testing.T) {
	url, _ := servidorMCP(t)
	if _, err := conectar(t, url, "", false); err == nil {
		t.Fatal("sin token se conectó")
	}
	if _, err := conectar(t, url, "token-inventado", true); err == nil {
		t.Fatal("con un token inventado se conectó")
	}
}

func TestLaIANoPuedeMasQueLaPersona(t *testing.T) {
	url, repo := servidorMCP(t)
	ana, _ := conectar(t, url, token(t, "ana", sesion.RolCliente), true)
	res := llamar(t, ana, "cambiar_estado", map[string]any{"id": 1, "estado": "en_cola"})
	if !res.IsError || !strings.HasPrefix(texto(res), "403") || estado(t, repo, 1) != "solicitado" {
		t.Fatalf("ana: %s · la reserva quedó %s", texto(res), estado(t, repo, 1))
	}
	luis, _ := conectar(t, url, token(t, "luis", sesion.RolProfesional), false)
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "en_cola"}); res.IsError {
		t.Fatalf("luis: %s", texto(res))
	}
	// La misma máquina de estados: de confirmada no se vuelve a pendiente.
	if res := llamar(t, luis, "cambiar_estado", map[string]any{"id": 1, "estado": "solicitado"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatalf("luis, transición prohibida: %s", texto(res))
	}
}

func estado(t *testing.T, r *repoEnMemoria, id uint) string {
	t.Helper()
	x, e := r.Obtener(context.Background(), id)
	if e != nil {
		t.Fatal(e)
	}
	return x.Estado
}

func TestCrearTurnoPropiedadYValidacion(t *testing.T) {
	url, repo := servidorMCP(t)
	s, err := conectar(t, url, token(t, "eva", sesion.RolCliente), true)
	if err != nil {
		t.Fatal(err)
	}
	res := llamar(t, s, "crear_turno", map[string]any{"profesional_id": 1, "cliente": "ana", "servicio": "corte"})
	if res.IsError {
		t.Fatal(texto(res))
	}
	x, err := repo.Obtener(context.Background(), 3)
	if err != nil || x.UsuarioID == nil || *x.UsuarioID != 2 || x.Estado != "solicitado" || x.Canal != "app" {
		t.Fatalf("propiedad %+v %v", x, err)
	}
	if res = llamar(t, s, "crear_turno", map[string]any{"profesional_id": 999, "cliente": "eva", "servicio": "corte"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatal(texto(res))
	}
	if res = llamar(t, s, "mis_turnos", map[string]any{"estado": "invalido"}); !res.IsError || !strings.HasPrefix(texto(res), "422") {
		t.Fatal(texto(res))
	}
	if res = llamar(t, s, "ver_turno", map[string]any{"id": 999}); !res.IsError || !strings.HasPrefix(texto(res), "404") {
		t.Fatal(texto(res))
	}
}

func TestPuertaValidaCadaPeticionYPriorizaCabecera(t *testing.T) {
	url, _ := servidorMCP(t)
	expirado, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"sub": "1", "rol": "cliente", "exp": time.Now().Add(-time.Hour).Unix()}).SignedString([]byte("secreto-de-las-pruebas-mcp"))
	if err != nil {
		t.Fatal(err)
	}
	invalidoRol, err := tokensDePrueba.Emitir(sesion.Usuario{ID: 1, Rol: "otro"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range []string{"", "falso", expirado, invalidoRol} {
		req, _ := http.NewRequest("POST", url, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
		if tk != "" {
			req.Header.Set("Authorization", "Bearer "+tk)
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 401 {
			t.Fatalf("autenticacion: %d", res.StatusCode)
		}
	}
	if _, err := conectar(t, url+"?token="+token(t, "ana", sesion.RolCliente), "invalido", true); err == nil {
		t.Fatal("query reemplazó cabecera inválida")
	}
}

func TestErroresInternosNoExponenDetalles(t *testing.T) {
	err := registrar("prueba", turnos.Quien{UsuarioID: 1}, fmt.Errorf("password=secreto"))
	if err.Error() != "500: error_interno" {
		t.Fatal(err)
	}
}
