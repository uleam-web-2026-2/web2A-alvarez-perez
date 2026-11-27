package turnos

import (
	"context"
	"errors"
	"testing"
)

type repoAviso struct {
	Repositorio
	turno      Turno
	errGuardar error
}

func (r *repoAviso) Modificar(_ context.Context, _ uint, fn func(*Turno) error) (Turno, error) {
	copia := r.turno
	if err := fn(&copia); err != nil {
		return copia, err
	}
	if r.errGuardar != nil {
		return copia, r.errGuardar
	}
	r.turno = copia
	return copia, nil
}

type avisoFalso struct {
	destinatario uint
	mensajes     []Aviso
}

func (a *avisoFalso) Enviar(id uint, mensaje Aviso) {
	a.destinatario = id
	a.mensajes = append(a.mensajes, mensaje)
}

func TestCambiarEstadoAvisaAlDueno(t *testing.T) {
	id := uint(8)
	r := &repoAviso{turno: Turno{ID: 4, UsuarioID: &id, Estado: "solicitado"}}
	a := &avisoFalso{}
	s := NuevoServicio(r)
	s.AvisarCon(a)
	_, err := s.CambiarEstado(context.Background(), 4, "en_cola")
	if err != nil || len(a.mensajes) != 1 || a.destinatario != id || a.mensajes[0] != (Aviso{Tipo: "estado_cambiado", ID: 4, Estado: "en_cola"}) {
		t.Fatalf("aviso incorrecto: %+v, %v", a, err)
	}
}

func TestErrorNoAvisa(t *testing.T) {
	id := uint(8)
	for _, caso := range []struct {
		nombre, estado string
		fallo          error
	}{
		{"transición prohibida", "finalizado", nil}, {"error al guardar", "en_cola", errors.New("fallo al confirmar")},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			r := &repoAviso{turno: Turno{ID: 4, UsuarioID: &id, Estado: "solicitado"}, errGuardar: caso.fallo}
			a := &avisoFalso{}
			s := NuevoServicio(r)
			s.AvisarCon(a)
			if _, err := s.CambiarEstado(context.Background(), 4, caso.estado); err == nil || len(a.mensajes) != 0 {
				t.Fatalf("se esperaba error sin aviso: %v, %+v", err, a)
			}
		})
	}
}
