package turnos

import (
	"context"
	"errors"
)

var ErrSinPermiso = errors.New("sin permiso")

type Quien struct {
	UsuarioID  uint
	Administra bool
}

func (q Quien) permite(t Turno) bool {
	return q.UsuarioID != 0 && (q.Administra || (t.UsuarioID != nil && *t.UsuarioID == q.UsuarioID))
}
func (s *Servicio) CrearPor(ctx context.Context, q Quien, t Turno) (Turno, error) {
	if q.UsuarioID == 0 {
		return Turno{}, ErrSinPermiso
	}
	id := q.UsuarioID
	t.UsuarioID = &id
	if !q.Administra && t.ClienteID != nil {
		return Turno{}, ErrSinPermiso
	}
	return s.Crear(ctx, t)
}
func (s *Servicio) ListarPara(ctx context.Context, q Quien, f Filtro) ([]Turno, error) {
	if q.UsuarioID == 0 {
		return nil, ErrSinPermiso
	}
	if !q.Administra {
		f.UsuarioID = &q.UsuarioID
	}
	return s.Listar(ctx, f)
}
func (s *Servicio) VerPara(ctx context.Context, q Quien, id uint) (Turno, error) {
	t, e := s.Obtener(ctx, id)
	if e != nil {
		return Turno{}, e
	}
	if !q.permite(t) {
		return Turno{}, ErrSinPermiso
	}
	return t, nil
}

// El adaptador añade la autorización dentro del bloqueo transaccional existente.
type repositorioAutorizado struct {
	Repositorio
	quien Quien
}

func (r repositorioAutorizado) Modificar(ctx context.Context, id uint, f func(*Turno) error) (Turno, error) {
	return r.Repositorio.Modificar(ctx, id, func(t *Turno) error {
		if !r.quien.permite(*t) {
			return ErrSinPermiso
		}
		return f(t)
	})
}
func (r repositorioAutorizado) Borrar(ctx context.Context, id uint, f func(Turno) error) error {
	return r.Repositorio.Borrar(ctx, id, func(t Turno) error {
		if !r.quien.permite(t) {
			return ErrSinPermiso
		}
		return f(t)
	})
}
func (s *Servicio) para(q Quien) *Servicio {
	c := *s
	c.repo = repositorioAutorizado{s.repo, q}
	return &c
}
func (s *Servicio) ActualizarPor(ctx context.Context, q Quien, id uint, d Correccion) (Turno, error) {
	return s.para(q).Actualizar(ctx, id, d)
}
func (s *Servicio) BorrarPor(ctx context.Context, q Quien, id uint) error {
	return s.para(q).Borrar(ctx, id)
}
func (s *Servicio) CambiarEstadoPor(ctx context.Context, q Quien, id uint, e string) (Turno, error) {
	if q.UsuarioID == 0 || !q.Administra {
		return Turno{}, ErrSinPermiso
	}
	return s.CambiarEstado(ctx, id, e)
}
