package herramientas

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"sistema-barberia/internal/sesion"
)

// Manejador es la ruta /mcp: el guardia del SDK (RequireBearerToken) con
// el mismo token de la API, y el transporte Streamable HTTP.
func Manejador(srv *mcp.Server, tokens *sesion.Tokens) http.Handler {
	return ManejadorConHost(srv, tokens, "")
}

// ManejadorConHost permite un nombre público fijo detrás de un proxy local.
// Cuando se configura, ese nombre reemplaza la comprobación de host del SDK.
func ManejadorConHost(srv *mcp.Server, tokens *sesion.Tokens, host string) http.Handler {
	verificar := func(_ context.Context, token string, _ *http.Request) (*auth.TokenInfo, error) {
		s, err := tokens.Leer(token) // la misma firma y el mismo vencimiento que la API
		if err != nil || s.UsuarioID == 0 || (s.Rol != sesion.RolCliente && s.Rol != sesion.RolProfesional) {
			return nil, auth.ErrInvalidToken // 401
		}
		return &auth.TokenInfo{
			UserID: strconv.Itoa(int(s.UsuarioID)),
			Extra:  map[string]any{"sesion": s},
		}, nil
	}
	guardia := auth.RequireBearerToken(verificar, &auth.RequireBearerTokenOptions{
		AllowMissingExpiration: true, // tokens.Leer ya revisó el vencimiento
	})
	transporte := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv },
		&mcp.StreamableHTTPOptions{
			// Sin sesiones guardadas en memoria: cada petición trae su token
			// y se atiende sola. Si Render reinicia el servicio, nada se pierde.
			Stateless: true,
			// Respuesta JSON dentro del transporte Streamable HTTP, sin SSE persistente.
			JSONResponse:               true,
			MaxRequestBodyBytes:        64 << 10,
			DisableLocalhostProtection: host != "",
		})
	siguiente := http.NewCrossOriginProtection().Handler(tokenEnLaDireccion(guardia(transporte)))
	if host == "" {
		return siguiente
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Se evalúa Host, sin leer X-Forwarded-Host de la petición.
		if !strings.EqualFold(r.Host, host) {
			http.Error(w, "Host MCP no permitido", http.StatusForbidden)
			return
		}
		siguiente.ServeHTTP(w, r)
	})
}

// tokenEnLaDireccion acepta también …/mcp?token=<token>, porque el plan
// gratuito del asistente no siempre deja poner cabeceras. Si la petición
// no trae Authorization, copia el token de la dirección a la cabecera, y
// el guardia lo revisa igual que siempre.
func tokenEnLaDireccion(siguiente http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if t := r.URL.Query().Get("token"); t != "" && r.Header.Get("Authorization") == "" {
			r = r.Clone(r.Context())
			r.Header.Set("Authorization", "Bearer "+t)
		}
		siguiente.ServeHTTP(w, r)
	})
}
