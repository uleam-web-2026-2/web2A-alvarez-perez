package turnos

import (
	"context"
	"errors"
	"strings"
	"time"
)

type Servicio struct {
	repo            Repositorio
	avisos          Avisador
	cancelarConPago bool
}

func NuevoServicio(repo Repositorio) *Servicio { return &Servicio{repo: repo} }

// AvisarCon se configura antes de atender peticiones.
func (s *Servicio) AvisarCon(a Avisador) { s.avisos = a }

// PermitirCancelarConPago habilita la transición que protege la migración de pagos.
func (s *Servicio) PermitirCancelarConPago() { s.cancelarConPago = true }

func (s *Servicio) Crear(ctx context.Context, t Turno) (Turno, error) {
	t.ID, t.AvisadoEn = 0, nil
	t.HoraSolicitud = time.Now().UTC()
	t.Cliente, t.Servicio = strings.TrimSpace(t.Cliente), strings.TrimSpace(t.Servicio)
	t.Estado = "solicitado"
	if t.ProfesionalID == 0 {
		return Turno{}, regla("profesional_obligatorio", "El profesional es obligatorio")
	}
	if err := validarDescripcion(t.Cliente, t.Servicio); err != nil {
		return Turno{}, err
	}
	if t.Canal == "" {
		t.Canal = "app"
	}
	if t.Canal != "app" && t.Canal != "presencial" {
		return Turno{}, regla("canal_invalido", "El canal debe ser app o presencial")
	}
	if t.ClienteID != nil {
		c, err := s.repo.Cliente(ctx, *t.ClienteID)
		if errors.Is(err, ErrNoEncontrado) {
			return Turno{}, regla("cliente_invalido", "El cliente registrado no existe")
		}
		if err != nil {
			return Turno{}, err
		}
		t.Cliente = c.Nombre
	}
	if _, err := s.repo.Profesional(ctx, t.ProfesionalID); err != nil {
		if errors.Is(err, ErrNoEncontrado) {
			return Turno{}, regla("profesional_invalido", "El profesional no existe")
		}
		return Turno{}, err
	}
	err := s.repo.Crear(ctx, &t)
	if err == nil && s.avisos != nil {
		if a, ok := s.avisos.(AvisadorNuevos); ok {
			var creador uint
			if t.UsuarioID != nil {
				creador = *t.UsuarioID
			}
			a.AvisarNuevo(creador, Aviso{Tipo: "turno_nuevo", ID: t.ID})
		}
	}
	return t, err
}

func validarDescripcion(cliente, servicio string) error {
	if cliente == "" {
		return regla("cliente_obligatorio", "El cliente es obligatorio")
	}
	if servicio == "" {
		return regla("servicio_obligatorio", "El servicio es obligatorio")
	}
	return nil
}

func (s *Servicio) Listar(ctx context.Context, filtro Filtro) ([]Turno, error) {
	if filtro.Estado != "" && !estadoValido(filtro.Estado) {
		return nil, regla("estado_invalido", "Estado no válido")
	}
	return s.repo.Listar(ctx, filtro)
}

func (s *Servicio) Profesionales(ctx context.Context) ([]Profesional, error) {
	return s.repo.Profesionales(ctx)
}

func (s *Servicio) Obtener(ctx context.Context, id uint) (Turno, error) {
	return s.repo.Obtener(ctx, id)
}

type Correccion struct {
	Cliente  string `json:"cliente"`
	Servicio string `json:"servicio"`
}

func (s *Servicio) Actualizar(ctx context.Context, id uint, datos Correccion) (Turno, error) {
	datos.Cliente, datos.Servicio = strings.TrimSpace(datos.Cliente), strings.TrimSpace(datos.Servicio)
	if err := validarDescripcion(datos.Cliente, datos.Servicio); err != nil {
		return Turno{}, err
	}
	return s.repo.Modificar(ctx, id, func(t *Turno) error {
		if t.Estado == "finalizado" || t.Estado == "cancelado" {
			return regla("turno_cerrado", "Un turno cerrado no se puede modificar")
		}
		if t.Estado == "en_atencion" {
			return regla("atencion_iniciada", "Los datos solo se corrigen antes de iniciar la atención")
		}
		t.Cliente, t.Servicio = datos.Cliente, datos.Servicio
		return nil
	})
}

func (s *Servicio) CambiarEstado(ctx context.Context, id uint, estado string) (Turno, error) {
	if !estadoValido(estado) {
		return Turno{}, regla("estado_invalido", "Estado no permitido: "+estado)
	}
	t, err := s.repo.Modificar(ctx, id, func(t *Turno) error {
		if !transicionPermitida(t.Estado, estado) && !(s.cancelarConPago && cancelacionTrasAtencion(t.Estado, estado)) {
			return regla("transicion_prohibida", "De "+t.Estado+" no se puede pasar a "+estado)
		}
		t.Estado = estado
		if estado == "avisado" {
			ahora := time.Now().UTC()
			t.AvisadoEn = &ahora
		}
		return nil
	})
	var sqlError interface{ SQLState() string }
	if errors.As(err, &sqlError) && sqlError.SQLState() == "P8909" {
		return Turno{}, regla("transicion_prohibida", "El turno finalizado no tiene un pago pendiente")
	}
	if err == nil && t.UsuarioID != nil && s.avisos != nil {
		s.avisos.Enviar(*t.UsuarioID, Aviso{Tipo: "estado_cambiado", ID: t.ID, Estado: t.Estado})
	}
	return t, err
}

func (s *Servicio) Borrar(ctx context.Context, id uint) error {
	return s.repo.Borrar(ctx, id, func(t Turno) error {
		if t.Estado != "solicitado" && t.Estado != "cancelado" {
			return regla("borrado_prohibido", "Solo se borran turnos solicitados o cancelados")
		}
		return nil
	})
}
