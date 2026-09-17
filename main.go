package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"inicio-hilo-servidor/internal/middleware"
	"inicio-hilo-servidor/internal/respuesta"
)

func main() {
	r := chi.NewRouter()

	// Registro afuera, Recuperacion adentro: así el 500 de un pánico
	// queda escrito en el log.
	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	// 404 y 405 también responden con la envoltura del curso.
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_no_encontrada", "Esa ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "Ese método no está permitido en esta ruta")
	})

	// Ruta de prueba: borrar cuando agreguen las suyas.
	r.Get("/salud", func(w http.ResponseWriter, req *http.Request) {
		respuesta.Exito(w, http.StatusOK, map[string]string{"estado": "vivo"})
	})

	// Ruta de comprobación: al pedirla, el servidor debe responder 500 con
	// la envoltura Y la línea debe aparecer en el log. Si responde 500 pero
	// no queda en el log, el orden de los middleware está invertido.
	// Pueden borrarla cuando lo hayan comprobado.
	r.Get("/explotar", func(w http.ResponseWriter, req *http.Request) {
		panic("prueba del middleware de recuperación")
	})

	// AQUÍ van las rutas de su negocio. En la semana 3:
	//   (&reservas.Manejador{DB: db}).Rutas(r)

	log.Println("Servidor en http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
