package turnos

import (
	"context"
	"database/sql"
	"errors"

	"gorm.io/gorm"
	"sistema-barberia/internal/turnos/filas"
)

// RepositorioSQLC hereda las operaciones que aún se realizan con GORM.
type RepositorioSQLC struct {
	*RepositorioGORM
	conexion  *sql.DB
	consultas *filas.Queries
}

var _ Repositorio = (*RepositorioSQLC)(nil)

func NuevoRepositorioSQLC(db *gorm.DB) (*RepositorioSQLC, error) {
	conexion, err := db.DB()
	if err != nil {
		return nil, err
	}
	return &RepositorioSQLC{NuevoRepositorio(db), conexion, filas.New(conexion)}, nil
}

func turnoDeFila(f filas.Turno) Turno {
	t := Turno{ID: uint(f.ID), ProfesionalID: uint(f.ProfesionalID), Cliente: f.Cliente, Servicio: f.Servicio, Estado: f.Estado, Canal: f.Canal, HoraSolicitud: f.HoraSolicitud}
	if f.UsuarioID.Valid {
		id := uint(f.UsuarioID.Int64)
		t.UsuarioID = &id
	}
	if f.ClienteID.Valid {
		id := uint(f.ClienteID.Int64)
		t.ClienteID = &id
	}
	if f.AvisadoEn.Valid {
		fecha := f.AvisadoEn.Time
		t.AvisadoEn = &fecha
	}
	return t
}

func (r *RepositorioSQLC) Obtener(ctx context.Context, id uint) (Turno, error) {
	f, err := r.consultas.BuscarTurno(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return Turno{}, ErrNoEncontrado
	}
	if err != nil {
		return Turno{}, err
	}
	return turnoDeFila(f), nil
}

func (r *RepositorioSQLC) Modificar(ctx context.Context, id uint, aplicar func(*Turno) error) (Turno, error) {
	tx, err := r.conexion.BeginTx(ctx, nil)
	if err != nil {
		return Turno{}, err
	}
	defer tx.Rollback()
	q := r.consultas.WithTx(tx)
	f, err := q.BloquearTurno(ctx, int64(id))
	if errors.Is(err, sql.ErrNoRows) {
		return Turno{}, ErrNoEncontrado
	}
	if err != nil {
		return Turno{}, err
	}
	t := turnoDeFila(f)
	if err := aplicar(&t); err != nil {
		return t, err
	}
	fecha := sql.NullTime{}
	if t.AvisadoEn != nil {
		fecha = sql.NullTime{Time: *t.AvisadoEn, Valid: true}
	}
	n, err := q.GuardarTurno(ctx, filas.GuardarTurnoParams{ID: int64(id), Cliente: t.Cliente, Servicio: t.Servicio, Estado: t.Estado, AvisadoEn: fecha})
	if err != nil {
		return Turno{}, err
	}
	if n == 0 {
		return Turno{}, ErrNoEncontrado
	}
	if err := tx.Commit(); err != nil {
		return Turno{}, err
	}
	return t, nil
}
