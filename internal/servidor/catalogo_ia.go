package servidor

import (
	"context"
	"sistema-barberia/internal/asistente"
	"sistema-barberia/internal/turnos"
)

type catalogoIA struct{ servicio *turnos.Servicio }

func (c catalogoIA) Profesionales(ctx context.Context) ([]asistente.Profesional, error) {
	filas, err := c.servicio.Profesionales(ctx)
	if err != nil {
		return nil, err
	}
	salida := make([]asistente.Profesional, 0, len(filas))
	for _, fila := range filas {
		salida = append(salida, asistente.Profesional{ID: fila.ID, Nombre: fila.Nombre})
	}
	return salida, nil
}

func (catalogoIA) Servicios(context.Context) ([]asistente.ServicioCatalogo, error) {
	filas := turnos.ServiciosPublicos()
	salida := make([]asistente.ServicioCatalogo, 0, len(filas))
	for _, fila := range filas {
		salida = append(salida, asistente.ServicioCatalogo{Codigo: fila.Codigo, Nombre: fila.Nombre})
	}
	return salida, nil
}
