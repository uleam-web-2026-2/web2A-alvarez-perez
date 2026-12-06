package servidor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"sistema-barberia/internal/turnos"
)

type transporteProxy struct {
	base        http.RoundTripper
	host, token string
}

func (t transporteProxy) RoundTrip(r *http.Request) (*http.Response, error) {
	copia := r.Clone(r.Context())
	copia.Host = t.host
	copia.Header.Set("Authorization", "Bearer "+t.token)
	return t.base.RoundTrip(copia)
}

func TestAPIHTTPSDetrasDeProxy(t *testing.T) {
	const origenWeb = "https://web.barbershift.example"
	const hostAPI = "api.barbershift.example"
	const firma = "firma-ficticia-de-tls"
	db := basePrueba(t)
	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		t.Fatal(err)
	}
	backend := httptest.NewServer(NuevoConOpciones(db, firma, repo, Opciones{
		OrigenesPermitidos: []string{origenWeb}, HostPublicoMCP: hostAPI, ContratoHTML: []byte("<h1>Contrato Barbershift</h1>"),
	}))
	defer backend.Close()
	destino, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatal(err)
	}
	proxy := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(destino))
	defer proxy.Close()
	ctx, cancelar := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancelar()
	pedir := func(metodo, ruta, host, origen, token, cuerpo string, esperado int) ([]byte, http.Header) {
		t.Helper()
		req, er := http.NewRequestWithContext(ctx, metodo, proxy.URL+ruta, strings.NewReader(cuerpo))
		if er != nil {
			t.Fatal(er)
		}
		req.Host = host
		req.Header.Set("Origin", origen)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if metodo == http.MethodOptions {
			req.Header.Set("Access-Control-Request-Method", "POST")
			req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		res, er := proxy.Client().Do(req)
		if er != nil {
			t.Fatal(er)
		}
		defer res.Body.Close()
		contenido, er := io.ReadAll(res.Body)
		if er != nil {
			t.Fatal(er)
		}
		if res.StatusCode != esperado {
			t.Fatalf("%s %s obtuvo %d, se esperaba %d", metodo, ruta, res.StatusCode, esperado)
		}
		return contenido, res.Header
	}
	if cuerpo, _ := pedir("GET", "/salud", hostAPI, "", "", "", 200); !strings.Contains(string(cuerpo), `"ok":true`) {
		t.Fatal("salud inválida")
	}
	if cuerpo, h := pedir("GET", "/api.html", hostAPI, "", "", "", 200); !strings.Contains(h.Get("Content-Type"), "text/html") || !strings.Contains(string(cuerpo), "Contrato Barbershift") {
		t.Fatal("contrato no servido")
	}
	for _, origen := range []string{origenWeb, "https://ajeno.example"} {
		_, h := pedir("OPTIONS", "/graphql", hostAPI, origen, "", "", 200)
		esperado := ""
		if origen == origenWeb {
			esperado = origen
		}
		if h.Get("Access-Control-Allow-Origin") != esperado {
			t.Fatalf("CORS incorrecto para %s", origen)
		}
	}
	login := func(usuario string) string {
		t.Helper()
		r, _ := pedir("POST", "/login", hostAPI, origenWeb, "", fmt.Sprintf(`{"usuario":%q,"clave":%q}`, usuario, usuario+"-2026"), 200)
		var datos struct{ Token string }
		if err := json.Unmarshal(r, &datos); err != nil || datos.Token == "" {
			t.Fatal("login de prueba sin JWT")
		}
		return datos.Token
	}
	cliente, profesional := login("ana"), login("luis")
	crear, _ := pedir("POST", "/turnos", hostAPI, origenWeb, cliente, `{"cliente":"Ana","profesional_id":1,"servicio":"Corte"}`, 201)
	var creado struct{ Datos struct{ ID uint } }
	if err := json.Unmarshal(crear, &creado); err != nil || creado.Datos.ID == 0 {
		t.Fatal("no se pudo crear el turno de prueba")
	}
	dia := time.Now().In(time.FixedZone("Ecuador", -5*3600)).Format(time.DateOnly)
	consulta := fmt.Sprintf(`{"query":"query($dia:String!){turnosPorEstado(desde:$dia,hasta:$dia){estado cantidad} turnosPorFecha(desde:$dia,hasta:$dia){fecha cantidad}}","variables":{"dia":%q}}`, dia)
	pedir("POST", "/graphql", hostAPI, origenWeb, "", consulta, 401)
	pedir("POST", "/graphql", hostAPI, origenWeb, cliente, consulta, 403)
	datos, _ := pedir("POST", "/graphql", hostAPI, origenWeb, profesional, consulta, 200)
	if strings.Contains(string(datos), `"errors"`) || !strings.Contains(string(datos), `"turnosPorFecha":[{"fecha":"`+dia) || !strings.Contains(string(datos), `"estado":"solicitado"`) {
		t.Fatalf("reportes sin datos esperados: %s", datos)
	}

	const listar = `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	pedir("POST", "/mcp", hostAPI, "", "", listar, 401)
	pedir("POST", "/mcp", "ajeno.example", "", cliente, listar, 403)
	conToken := &http.Client{Transport: transporteProxy{proxy.Client().Transport, hostAPI, cliente}}
	mcpClient := mcp.NewClient(&mcp.Implementation{Name: "prueba-tls", Version: "1"}, nil)
	ses, err := mcpClient.Connect(ctx, &mcp.StreamableClientTransport{Endpoint: proxy.URL + "/mcp", HTTPClient: conToken, MaxRetries: -1}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ses.Close()
	tools, err := ses.ListTools(ctx, nil)
	if err != nil || len(tools.Tools) != 4 {
		t.Fatalf("listado MCP: %v", err)
	}
	result, err := ses.CallTool(ctx, &mcp.CallToolParams{Name: "mis_turnos", Arguments: map[string]any{}})
	if err != nil || result.IsError {
		t.Fatalf("consulta MCP: %v", err)
	}
	b, err := json.Marshal(result.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var lista struct{ Turnos []struct{ ID uint } }
	if err := json.Unmarshal(b, &lista); err != nil || len(lista.Turnos) != 1 || lista.Turnos[0].ID != creado.Datos.ID {
		t.Fatal("MCP no devolvió el turno del usuario")
	}

	wsURL := "wss" + strings.TrimPrefix(proxy.URL, "https") + "/ws?token=" + url.QueryEscape(cliente)
	ws, _, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPClient: proxy.Client(), HTTPHeader: http.Header{"Origin": {origenWeb}}})
	if err != nil {
		t.Fatal("WebSocket rechazó el origen configurado")
	}
	defer ws.CloseNow()
	ajena, resp, err := websocket.Dial(ctx, wsURL, &websocket.DialOptions{HTTPClient: proxy.Client(), HTTPHeader: http.Header{"Origin": {"https://ajeno.example"}}})
	if ajena != nil {
		ajena.CloseNow()
	}
	if err == nil || resp == nil || resp.StatusCode != 403 {
		t.Fatal("WebSocket aceptó un origen ajeno")
	}
}

func TestLimiteUsaSoloLaCabeceraDelProxyConfiable(t *testing.T) {
	router := NuevoConOpciones(nil, "firma-ficticia", nil, Opciones{CabeceraIP: "CF-Connecting-IP", ProxiesConfiables: []string{"127.0.0.1/32"}})
	pedir := func(peer, ip string) int {
		req := httptest.NewRequest("POST", "/registro", strings.NewReader(`{}`))
		req.RemoteAddr = peer + ":12345"
		req.Header.Set("CF-Connecting-IP", ip)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w.Code
	}
	for i := 1; i <= 6; i++ {
		ip := fmt.Sprintf("192.0.2.%d", i)
		esperado := 422
		if i == 6 {
			esperado = 429
		}
		if codigo := pedir("198.51.100.10", ip); codigo != esperado {
			t.Fatalf("IP directa intento %d: %d", i, codigo)
		}
		if codigo := pedir("127.0.0.1", ip); codigo != 422 {
			t.Fatalf("proxy intento %d: %d", i, codigo)
		}
	}
}
