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
			&turnos.Profesional{},
		)
	}

	err = db.Debug().AutoMigrate(
		&turnos.Profesional{},
		&turnos.Turno{},
	)

	if err != nil {
		log.Fatal(err)
	}

	turnos.Sembrar(db)

	r := chi.NewRouter()

	// Middleware de la semana 2
	r.Use(middleware.Registro)
	r.Use(middleware.Recuperacion)

	(&turnos.Manejador{DB: db}).Rutas(r)

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}

	log.Println("Servidor ejecutándose en http://localhost:" + cfg.Puerto)

	log.Fatal(servidor.ListenAndServe())
}
