package turnos

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Filtro struct {
	UsuarioID     *uint
	ProfesionalID uint
	Estado        string
}

// Modificar y Borrar evalúan su función dentro de una operación atómica.
type Repositorio interface {
	Profesionales(context.Context) ([]Profesional, error)
	Profesional(context.Context, uint) (Profesional, error)
	Cliente(context.Context, uint) (Cliente, error)
	Crear(context.Context, *Turno) error
	Listar(context.Context, Filtro) ([]Turno, error)
	Obtener(context.Context, uint) (Turno, error)
	Modificar(context.Context, uint, func(*Turno) error) (Turno, error)
	Borrar(context.Context, uint, func(Turno) error) error
}

type RepositorioGORM struct{ db *gorm.DB }

func NuevoRepositorio(db *gorm.DB) *RepositorioGORM { return &RepositorioGORM{db: db} }

func traducir(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNoEncontrado
	}
	return err
}

func (r *RepositorioGORM) Profesionales(ctx context.Context) ([]Profesional, error) {
	lista := []Profesional{}
	err := r.db.WithContext(ctx).Preload("Horarios", func(db *gorm.DB) *gorm.DB {
		return db.Order("dia_semana, inicio_minuto, id")
	}).Order("id").Find(&lista).Error
	return lista, err
}

func (r *RepositorioGORM) Profesional(ctx context.Context, id uint) (Profesional, error) {
	var p Profesional
	err := r.db.WithContext(ctx).First(&p, id).Error
	return p, traducir(err)
}

func (r *RepositorioGORM) Cliente(ctx context.Context, id uint) (Cliente, error) {
	var c Cliente
	err := r.db.WithContext(ctx).First(&c, id).Error
	return c, traducir(err)
}

func (r *RepositorioGORM) Crear(ctx context.Context, t *Turno) error {
	return r.db.WithContext(ctx).Create(t).Error
}

func (r *RepositorioGORM) Listar(ctx context.Context, f Filtro) ([]Turno, error) {
	lista := []Turno{}
	q := r.db.WithContext(ctx).Order("hora_solicitud ASC, id ASC")
	if f.UsuarioID != nil {
		q = q.Where("usuario_id = ?", *f.UsuarioID)
	}
	if f.ProfesionalID != 0 {
		q = q.Where("profesional_id = ?", f.ProfesionalID)
	}
	if f.Estado != "" {
		q = q.Where("estado = ?", f.Estado)
	}
	err := q.Find(&lista).Error
	return lista, err
}

func (r *RepositorioGORM) Obtener(ctx context.Context, id uint) (Turno, error) {
	var t Turno
	err := r.db.WithContext(ctx).First(&t, id).Error
	return t, traducir(err)
}

func (r *RepositorioGORM) Modificar(ctx context.Context, id uint, aplicar func(*Turno) error) (Turno, error) {
	var t Turno
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// La siguiente petición espera y lee el estado confirmado, no una copia anterior.
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error; err != nil {
			return traducir(err)
		}
		if err := aplicar(&t); err != nil {
			return err
		}
		return tx.Save(&t).Error
	})
	return t, err
}

func (r *RepositorioGORM) Borrar(ctx context.Context, id uint, permitir func(Turno) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var t Turno
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error; err != nil {
			return traducir(err)
		}
		if err := permitir(t); err != nil {
			return err
		}
		return tx.Delete(&t).Error
	})
}

func (r *RepositorioGORM) Clientes(ctx context.Context) ([]Cliente, error) {
	lista := []Cliente{}
	e := r.db.WithContext(ctx).Order("id").Find(&lista).Error
	return lista, e
}
func (r *RepositorioGORM) Horarios(ctx context.Context, id uint) ([]Horario, error) {
	if _, e := r.Profesional(ctx, id); e != nil {
		return nil, e
	}
	lista := []Horario{}
	e := r.db.WithContext(ctx).Where("profesional_id = ?", id).Order("dia_semana, inicio_minuto, id").Find(&lista).Error
	return lista, e
}
