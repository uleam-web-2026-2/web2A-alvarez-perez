// Package migracion administra el esquema en un proceso separado de la API.
package migracion

import (
	_ "embed"
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"sistema-barberia/internal/sesion"
	"sistema-barberia/internal/turnos"
)

//go:embed permisos_api.sql
var permisosAPI string

//go:embed pagos.sql
var esquemaPagos string

//go:embed pagos_presenciales.sql
var esquemaPagosPresenciales string

func Ejecutar(dsn, claveAna, claveLuis, claveEva string, reset, permisos, sinTurnosDemo bool) error {
	if dsn == "" {
		return fmt.Errorf("falta DATABASE_URL para el usuario migrador")
	}
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		return err
	}
	conexion, err := db.DB()
	if err != nil {
		return err
	}
	defer conexion.Close()
	// PostgreSQL revierte también el DDL si la siembra o los permisos fallan.
	return db.Transaction(func(tx *gorm.DB) error {
		if reset {
			if err := tx.Exec(`DROP TABLE IF EXISTS public.pagos_presenciales, mensajeria.resultados_pago, mensajeria.solicitudes_pago, pagos.procesamientos, public.intentos_pago`).Error; err != nil {
				return err
			}
			if err := tx.Migrator().DropTable(&sesion.Usuario{}, &turnos.Turno{}, &turnos.Horario{}, &turnos.Cliente{}, &turnos.Profesional{}); err != nil {
				return err
			}
		}
		if err := tx.AutoMigrate(&turnos.Profesional{}, &turnos.Cliente{}, &turnos.Horario{}, &turnos.Turno{}, &sesion.Usuario{}); err != nil {
			return err
		}
		sembrar := turnos.Sembrar
		if sinTurnosDemo {
			sembrar = turnos.SembrarCatalogo
		}
		if err := sembrar(tx); err != nil {
			return err
		}
		if err := sesion.Sembrar(tx, claveAna, claveLuis, claveEva); err != nil {
			return err
		}
		if permisos {
			// SQL fijo incorporado al binario; no recibe texto de una petición HTTP.
			if err := tx.Exec(permisosAPI).Error; err != nil {
				return err
			}
		}
		if err := tx.Exec(esquemaPagos).Error; err != nil {
			return err
		}
		return tx.Exec(esquemaPagosPresenciales).Error
	})
}
