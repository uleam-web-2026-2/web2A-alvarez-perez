package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sistema-barberia/internal/config"
	"sistema-barberia/internal/servidor"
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
		if err := db.Migrator().DropTable(
			&sesion.Usuario{},
			&turnos.Turno{},
			&turnos.Horario{},
			&turnos.Cliente{},
			&turnos.Profesional{},
		); err != nil {
			log.Fatal("reset: ", err)
		}
	}

	err = db.AutoMigrate(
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
	if err := sesion.Sembrar(db, os.Getenv("CLAVE_DEMO_ANA"), os.Getenv("CLAVE_DEMO_LUIS")); err != nil {
		log.Fatal("semilla de usuarios: ", err)
	}

	repo, err := turnos.NuevoRepositorioSQLC(db)
	if err != nil {
		log.Fatal("conexión sqlc: ", err)
	}
	r := servidor.NuevoConRepositorio(db, cfg.ClaveFirma, repo)

	servidor := &http.Server{
		Addr:         ":" + cfg.Puerto,
		Handler:      r,
		ReadTimeout:  cfg.TiempoEspera,
		WriteTimeout: cfg.TiempoEspera,
	}

	log.Println("Servidor ejecutándose en http://localhost:" + cfg.Puerto)

	log.Fatal(servidor.ListenAndServe())
}
