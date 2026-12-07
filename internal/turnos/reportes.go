package turnos

import (
	"context"
	"time"
)

type TotalPorEstado struct {
	Estado   string
	Cantidad int32
}

type TotalPorMedioPago struct {
	Medio    string
	Cantidad int32
}

type TotalPorFecha struct {
	Fecha    string
	Cantidad int32
}

// RepositorioReportes agrega los turnos dentro de la base, sin cargar sus datos personales.
type RepositorioReportes interface {
	ContarPorEstado(context.Context, time.Time, time.Time) ([]TotalPorEstado, error)
	ContarPorFecha(context.Context, time.Time, time.Time) ([]TotalPorFecha, error)
}

func (s *Servicio) TurnosPorEstado(ctx context.Context, q Quien, desde, hasta string) ([]TotalPorEstado, error) {
	repo, inicio, fin, err := s.reporte(q, desde, hasta)
	if err != nil {
		return nil, err
	}
	return repo.ContarPorEstado(ctx, inicio, fin)
}

func (s *Servicio) TurnosPorFecha(ctx context.Context, q Quien, desde, hasta string) ([]TotalPorFecha, error) {
	repo, inicio, fin, err := s.reporte(q, desde, hasta)
	if err != nil {
		return nil, err
	}
	return repo.ContarPorFecha(ctx, inicio, fin)
}

func (s *Servicio) TurnosPorMedioPago(ctx context.Context, q Quien, desde, hasta string) ([]TotalPorMedioPago, error) {
	repo, inicio, fin, err := s.reporte(q, desde, hasta)
	if err != nil {
		return nil, err
	}
	pagos, ok := repo.(interface {
		ContarPorMedioPago(context.Context, time.Time, time.Time) ([]TotalPorMedioPago, error)
	})
	if !ok {
		return nil, ErrNoEncontrado
	}
	return pagos.ContarPorMedioPago(ctx, inicio, fin)
}

func (s *Servicio) reporte(q Quien, desde, hasta string) (RepositorioReportes, time.Time, time.Time, error) {
	if q.UsuarioID == 0 || !q.Administra {
		return nil, time.Time{}, time.Time{}, ErrSinPermiso
	}
	// Barbershift opera en Manta. Los días del informe son civiles, en UTC-05:00.
	zona := time.FixedZone("Ecuador continental", -5*60*60)
	inicio, errInicio := time.ParseInLocation(time.DateOnly, desde, zona)
	ultimo, errUltimo := time.ParseInLocation(time.DateOnly, hasta, zona)
	fin := ultimo.AddDate(0, 0, 1)
	if errInicio != nil || errUltimo != nil || inicio.Year() < 1 || ultimo.Year() < 1 || !fin.After(inicio) || fin.After(inicio.AddDate(0, 0, 366)) {
		return nil, time.Time{}, time.Time{}, regla("periodo_invalido", "Elige un periodo válido de hasta 366 días (AAAA-MM-DD)")
	}
	repo, ok := s.repo.(RepositorioReportes)
	if !ok {
		return nil, time.Time{}, time.Time{}, ErrNoEncontrado
	}
	return repo, inicio.UTC(), fin.UTC(), nil
}
