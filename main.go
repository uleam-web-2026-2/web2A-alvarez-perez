package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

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

	dsn := "host=localhost port=5432 user=postgres password=postgres dbname=barberia"

	db, err := gorm.Open(postgres.Open(dsn))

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

	log.Println("Servidor ejecutándose en http://localhost:8083")

	log.Fatal(
		http.ListenAndServe(":8083", r),
	)
}
