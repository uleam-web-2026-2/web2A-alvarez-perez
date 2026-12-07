// Package servidor compone las mismas rutas para producción y pruebas.
package servidor

import (
	"context"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"gorm.io/gorm"
	"log/slog"
	"net/http"
	"sistema-barberia/internal/asistente"
	"sistema-barberia/internal/herramientas"
	"sistema-barberia/internal/middleware"
	"sistema-barberia/internal/modelos"
	"sistema-barberia/internal/pagos"
	"sistema-barberia/internal/reportes"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/transporte"
	"sistema-barberia/internal/turnos"
	"time"
)

const origenFront = "http://localhost:5173"

type Opciones struct {
	OrigenesPermitidos []string
	HostPublicoMCP     string
	CabeceraIP         string
	ProxiesConfiables  []string
	ContratoHTML       []byte
	TiempoEsperaIA     time.Duration
	Pagos              *pagos.Servicio
	ContextoPagos      context.Context
}

func Nuevo(db *gorm.DB, secreto string) http.Handler {
	return NuevoConRepositorio(db, secreto, turnos.NuevoRepositorio(db))
}

// NuevoConRepositorio permite elegir el adaptador en la composición.
func NuevoConRepositorio(db *gorm.DB, secreto string, repo turnos.Repositorio) http.Handler {
	return NuevoConOpciones(db, secreto, repo, Opciones{})
}

func NuevoConOpciones(db *gorm.DB, secreto string, repo turnos.Repositorio, opciones Opciones) http.Handler {
	origenes := opciones.OrigenesPermitidos
	if len(origenes) == 0 {
		origenes = []string{origenFront}
	}
	r := chi.NewRouter()
	// Primero: OPTIONS no exige token y no llega a los manejadores.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: origenes,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Idempotency-Key"},
		MaxAge:         300,
	}))
	r.Use(chimiddleware.ClientIPFromRemoteAddr)
	if opciones.CabeceraIP != "" && len(opciones.ProxiesConfiables) != 0 {
		r.Use(chimiddleware.ClientIPFromHeader(opciones.CabeceraIP, opciones.ProxiesConfiables...))
	}
	r.Use(middleware.Registro, middleware.Recuperacion)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_no_encontrada", "La ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "El método no está permitido")
	})
	tokens := sesion.NuevosTokens(secreto)
	login := &sesion.Manejador{DB: db, Tokens: tokens}
	// Cuenta también los accesos correctos; no limita las demás rutas.
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/login", login.Login)
	r.With(httprate.LimitBy(5, time.Minute, porIP)).Post("/registro", login.Registro)
	r.With(tokens.Autenticar).Get("/sesion", login.Actual)
	servicio := turnos.NuevoServicio(repo)
	avisos := NuevosAvisos(tokens, origenes...)
	servicio.AvisarCon(avisos)
	if opciones.Pagos != nil {
		presencial := pagosPresenciales{db: db, avisos: avisos}
		opciones.Pagos.Rutas(r.With(tokens.AutenticarJSON, presencial.validarTarjeta), tokens)
		r.With(tokens.AutenticarJSON).Post("/turnos/{id}/pago/efectivo", presencial.atender("efectivo"))
		r.With(tokens.AutenticarJSON).Post("/turnos/{id}/pago/efectivo/{intento}/confirmar", presencial.atender("efectivo"))
		r.With(tokens.AutenticarJSON).Post("/turnos/{id}/pago/deuna", presencial.atender("deuna"))
		r.With(tokens.AutenticarJSON).Post("/turnos/{id}/pago/deuna/{intento}/confirmar", presencial.atender("deuna"))
		servicio.PermitirCancelarConPago()
		if opciones.ContextoPagos != nil {
			go pagos.Consumir(opciones.ContextoPagos, "resultados", func(ctx context.Context) (bool, error) { return opciones.Pagos.AplicarResultado(ctx, avisos) })
		}
	}
	(&turnos.Manejador{Servicio: servicio}).Rutas(r, tokens)
	modelo, err := modelos.Elegir()
	if err != nil {
		slog.Info("IA sin configurar", "motivo", err.Error())
		modelo = nil
	}
	transporte.NuevoAsistente(asistente.Nuevo(modelo, catalogoIA{servicio}, opciones.TiempoEsperaIA)).Rutas(r, tokens)
	r.With(tokens.Autenticar).Method(http.MethodPost, "/graphql", reportes.Nuevo(servicio))
	r.Get("/ws", avisos.Conectar)
	r.Handle("/mcp", herramientas.ManejadorConHost(herramientas.Nuevo(servicio), tokens, opciones.HostPublicoMCP))
	if len(opciones.ContratoHTML) != 0 {
		r.Get("/api.html", func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(opciones.ContratoHTML)
		})
	}
	r.Get("/salud", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	})
	return r
}

// La IP proviene del socket o de la cabecera del proxy explícitamente confiable.
func porIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(chimiddleware.GetClientIP(r.Context())), nil
}
