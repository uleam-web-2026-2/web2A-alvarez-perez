package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sistema-barberia/internal/config"
	"sistema-barberia/internal/middleware"
	"sistema-barberia/internal/respuesta"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

func main() {
	reset := flag.Bool(
		"reset",
		false,
		"borra las tablas y arranca con la base vacía",
	)

	flag.Parse()

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}

	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL))

	if err != nil {
		log.Fatal(err)
	}

	if *reset {
		db.Migrator().DropTable(
			&turnos.Turno{},
			&turnos.Horario{},
			&turnos.Cliente{},
			&turnos.Profesional{},
		)
	}

	err = db.Debug().AutoMigrate(
		&turnos.Profesional{},
		&turnos.Cliente{},
		&turnos.Horario{},
		&turnos.Turno{},
		&sesion.Usuario{},
	)

	if err != nil {
		log.Fatal(err)
	}

	if err := turnos.Sembrar(db); err != nil {
		log.Fatal("semilla: ", err)
	}
	if err := sesion.Sembrar(db); err != nil {
		log.Fatal("semilla de usuarios: ", err)
	}

	r := chi.NewRouter()

	// Middleware de la semana 2
	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusNotFound, "ruta_no_encontrada", "La ruta no existe")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		respuesta.Error(w, http.StatusMethodNotAllowed, "metodo_no_permitido", "El método no está permitido")
	})

	tokens := sesion.NuevosTokens(cfg.ClaveFirma)
	login := &sesion.Manejador{DB: db, Tokens: tokens}
	r.Post("/login", login.Login)

	(&turnos.Manejador{DB: db}).Rutas(r, tokens)

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}

	log.Println("Servidor ejecutándose en http://localhost:" + cfg.Puerto)

	log.Fatal(servidor.ListenAndServe())
}
