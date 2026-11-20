// Package servidor compone las mismas rutas para producción y pruebas.
package servidor

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"gorm.io/gorm"
	"net/http"
	"sistema-barberia/internal/middleware"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

func Nuevo(db *gorm.DB, secreto string) http.Handler {
	return NuevoConRepositorio(db, secreto, turnos.NuevoRepositorio(db))
}

// NuevoConRepositorio permite elegir el adaptador en la composición.
func NuevoConRepositorio(db *gorm.DB, secreto string, repo turnos.Repositorio) http.Handler {
	r := chi.NewRouter()
	// Primero: OPTIONS no exige token y no llega a los manejadores.
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowedHeaders: []string{"Authorization", "Content-Type"},
		MaxAge:         300,
	}))
	r.Use(middleware.Registro, middleware.Recuperacion)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_no_encontrada", "La ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "El método no está permitido")
	})
	tokens := sesion.NuevosTokens(secreto)
	login := &sesion.Manejador{DB: db, Tokens: tokens}
	r.Post("/login", login.Login)
	servicio := turnos.NuevoServicio(repo)
	(&turnos.Manejador{Servicio: servicio}).Rutas(r, tokens)
	return r
}
