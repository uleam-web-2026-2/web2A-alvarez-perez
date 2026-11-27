package main

import (
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"sistema-barberia/internal/config"
	"sistema-barberia/internal/migracion"
	"sistema-barberia/internal/servidor"
	"sistema-barberia/internal/turnos"
)

func main() {
	migrar := flag.Bool("migrar", false, "crea/actualiza las tablas y siembra; no inicia la API")
	reset := flag.Bool("reset", false, "con -migrar: borra las tablas antes de crearlas")
	permisos := flag.Bool("permisos-api", false, "con -migrar: aplica los permisos del rol barbershift_api")
	flag.Parse()
	if (*reset || *permisos) && !*migrar {
		log.Fatal("-reset y -permisos-api requieren -migrar; la API no administra tablas")
	}
	if *migrar {
		_ = godotenv.Load()
		err := migracion.Ejecutar(os.Getenv("DATABASE_URL"), os.Getenv("CLAVE_DEMO_ANA"), os.Getenv("CLAVE_DEMO_LUIS"), os.Getenv("CLAVE_DEMO_EVA"), *reset, *permisos)
		if err != nil {
			log.Fatal("migración: ", err)
		}
		log.Println("Migración y siembra terminadas")
		return
	}

	cfg, err := config.Cargar()
	if err != nil {
		log.Fatal("configuración: ", err)
	}
	db, err := gorm.Open(postgres.Open(cfg.DatabaseURL))
	if err != nil {
		log.Fatal(err)
	}
	// En ejecución normal no hay AutoMigrate, siembra ni concesión de permisos.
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
