// Package pagos coordina los intentos de pago simulados y sus mensajes durables.
package pagos

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"sistema-barberia/internal/turnos"
)

const (
	codigoCupon   = "BIENVENIDA10"
	moneda        = "USD"
	pendiente     = "pendiente"
	aprobado      = "aprobado"
	rechazado     = "rechazado"
	motivoRechazo = "pago_simulado_rechazado"
)

type problema struct {
	http    int
	codigo  string
	mensaje string
}

func (p *problema) Error() string { return p.codigo }

var (
	sinPermiso        = &problema{403, "sin_permiso", "Solo el cliente dueño del turno puede gestionar su pago"}
	sinTurno          = &problema{404, "turno_no_encontrado", "El turno no existe"}
	sinPrecio         = &problema{422, "servicio_sin_precio", "El servicio guardado no tiene un precio reconocido"}
	cuponInvalido     = &problema{422, "cupon_no_aplicable", "El cupón no aplica a este intento"}
	noFinalizado      = &problema{409, "turno_no_finalizado", "El turno todavía no está finalizado"}
	yaPagado          = &problema{409, "turno_ya_pagado", "El turno ya tiene un pago aprobado"}
	pagoPendiente     = &problema{409, "pago_pendiente", "Ya hay un intento de pago pendiente"}
	conflictoClave    = &problema{409, "idempotencia_en_conflicto", "La clave ya se usó con otros datos"}
	solicitudInvalida = &problema{400, "solicitud_invalida", "Indica una clave de idempotencia UUID, método de prueba y cupón válidos"}
)

type Campana struct {
	Origen string
	inicio time.Time
	fin    time.Time
}

// NuevaCampana cubre siete días calendario en Ecuador continental.
func NuevaCampana(origen, fecha string) (Campana, error) {
	if origen == "" && fecha == "" {
		return Campana{}, nil
	}
	zona := time.FixedZone("Ecuador continental", -5*60*60)
	inicio, err := time.ParseInLocation(time.DateOnly, fecha, zona)
	if err != nil || strings.TrimSpace(origen) == "" || len(origen) > 50 {
		return Campana{}, errors.New("configura origen de campaña y fecha inicial AAAA-MM-DD")
	}
	return Campana{Origen: origen, inicio: inicio, fin: inicio.AddDate(0, 0, 7)}, nil
}

type Servicio struct {
	db        *gorm.DB
	campana   Campana
	ahora     func() time.Time
	despertar func()
}

func Nuevo(db *gorm.DB, campana Campana) *Servicio {
	return &Servicio{db: db, campana: campana, ahora: time.Now}
}

type peticion struct {
	Metodo string `json:"metodo_prueba"`
	Cupon  string `json:"cupon"`
}

type intento struct {
	Orden     int64
	ID        string `gorm:"default:gen_random_uuid();primaryKey"`
	TurnoID   uint
	UsuarioID uint
	Clave     string
	Metodo    string
	Estado    string
	Monto     int
	Cupon     bool
	Total     int
}

func (intento) TableName() string { return "public.intentos_pago" }

type Resumen struct {
	Moneda    string  `json:"moneda"`
	Monto     int     `json:"monto_centavos"`
	Cupon     *string `json:"cupon_aplicable"`
	Descuento int     `json:"descuento_centavos"`
	Total     int     `json:"total_centavos"`
}

type IntentoRespuesta struct {
	ID        string  `json:"intento_id"`
	Estado    string  `json:"estado"`
	Moneda    string  `json:"moneda"`
	Monto     int     `json:"monto_centavos"`
	Cupon     *string `json:"cupon"`
	Descuento int     `json:"descuento_centavos"`
	Total     int     `json:"total_centavos"`
	Motivo    *string `json:"motivo"`
}

type Respuesta struct {
	TurnoID        uint              `json:"turno_id"`
	EstadoTurno    string            `json:"estado_turno"`
	PuedeConfirmar bool              `json:"puede_confirmar"`
	Resumen        *Resumen          `json:"resumen"`
	Intento        *IntentoRespuesta `json:"intento"`
}

func monto(servicio string) int {
	// El turno histórico conserva el nombre exacto del servicio del catálogo.
	switch strings.ToLower(strings.TrimSpace(servicio)) {
	case "corte":
		return 400
	case "barba":
		return 300
	case "corte_barba", "corte y barba":
		return 500
	default:
		return 0
	}
}

func total(monto int, cupon bool) int {
	if cupon {
		return monto * 9 / 10
	}
	return monto
}

func texto(s string) *string { return &s }

func vista(t turnos.Turno, i intento) Respuesta {
	r := Respuesta{TurnoID: t.ID, EstadoTurno: t.Estado}
	if i.ID == "" {
		return r
	}
	in := &IntentoRespuesta{ID: i.ID, Estado: i.Estado, Moneda: moneda, Monto: i.Monto, Descuento: i.Monto - i.Total, Total: i.Total}
	if i.Cupon {
		in.Cupon = texto(codigoCupon)
	}
	if i.Estado == rechazado {
		in.Motivo = texto(motivoRechazo)
	}
	r.Intento = in
	return r
}

func cargarTurno(db *gorm.DB, id uint, bloquear bool) (turnos.Turno, error) {
	var t turnos.Turno
	if bloquear {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.First(&t, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = sinTurno
	}
	return t, err
}

func ultimo(db *gorm.DB, id uint) (intento, error) {
	var i intento
	err := db.Where("turno_id = ?", id).Order("orden DESC").Limit(1).Find(&i).Error
	return i, err
}

// El bloqueo por cuenta serializa confirmaciones de distintos turnos y sus resultados.
func bloquearCuenta(db *gorm.DB, id uint) error {
	return db.Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", "barbershift:pago:"+strconv.FormatUint(uint64(id), 10)).Error
}

func autorizacion(t turnos.Turno, uid uint) error {
	if t.UsuarioID == nil || *t.UsuarioID != uid {
		return sinPermiso
	}
	return nil
}

func (s *Servicio) elegible(db *gorm.DB, uid uint) (bool, error) {
	ahora := s.ahora()
	c := s.campana
	if c.Origen == "" || ahora.Before(c.inicio) || !ahora.Before(c.fin) {
		return false, nil
	}
	var origen string
	if err := db.Raw("SELECT origen FROM public.usuarios WHERE id = ?", uid).Scan(&origen).Error; err != nil {
		return false, err
	}
	if origen != c.Origen {
		return false, nil
	}
	var n int64
	err := db.Model(&intento{}).Where("usuario_id = ? AND estado IN ('pendiente','aprobado')", uid).Count(&n).Error
	return n == 0, err
}

func (s *Servicio) resumen(db *gorm.DB, t turnos.Turno, i intento, uid uint) (Respuesta, error) {
	r := vista(t, i)
	if t.Estado != "finalizado" || i.Estado == pendiente {
		return r, nil
	}
	m := monto(t.Servicio)
	if m == 0 {
		return r, sinPrecio
	}
	p, err := s.elegible(db, uid)
	if err != nil {
		return r, err
	}
	r.PuedeConfirmar = true
	r.Resumen = &Resumen{Moneda: moneda, Monto: m, Total: total(m, p), Descuento: m - total(m, p)}
	if p {
		r.Resumen.Cupon = texto(codigoCupon)
	}
	return r, nil
}

func (s *Servicio) Consultar(ctx context.Context, uid, id uint) (r Respuesta, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		t, e := cargarTurno(tx, id, false)
		if e != nil {
			return e
		}
		if e = autorizacion(t, uid); e != nil {
			return e
		}
		i, e := ultimo(tx, id)
		if e != nil {
			return e
		}
		r, e = s.resumen(tx, t, i, uid)
		return e
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	return
}

func (s *Servicio) Confirmar(ctx context.Context, uid, id uint, clave string, p peticion) (r Respuesta, nueva bool, err error) {
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := bloquearCuenta(tx, uid); e != nil {
			return e
		}
		t, e := cargarTurno(tx, id, true)
		if e != nil {
			return e
		}
		if e = autorizacion(t, uid); e != nil {
			return e
		}

		var i intento
		if e = tx.Where("usuario_id = ? AND clave = ?", uid, clave).Limit(1).Find(&i).Error; e != nil {
			return e
		}
		conCupon := p.Cupon != ""
		if i.ID != "" {
			if i.TurnoID != id || i.Metodo != p.Metodo || i.Cupon != conCupon {
				return conflictoClave
			}
			actual, e := ultimo(tx, id)
			if e != nil {
				return e
			}
			r, e = s.resumen(tx, t, actual, uid)
			r.Intento = vista(t, i).Intento
			return e
		}
		if t.Estado == "pagado" {
			return yaPagado
		}
		if t.Estado != "finalizado" {
			return noFinalizado
		}
		i, e = ultimo(tx, id)
		if e != nil {
			return e
		}
		if i.Estado == pendiente {
			return pagoPendiente
		}
		m := monto(t.Servicio)
		if m == 0 {
			return sinPrecio
		}
		if conCupon {
			valido, e := s.elegible(tx, uid)
			if e != nil {
				return e
			}
			if !valido {
				return cuponInvalido
			}
		} else {
			var n int64
			if e = tx.Model(&intento{}).Where("usuario_id = ? AND cupon AND estado = 'pendiente'", uid).Count(&n).Error; e != nil {
				return e
			}
			if n > 0 {
				return pagoPendiente
			}
		}
		i = intento{TurnoID: id, UsuarioID: uid, Clave: clave, Metodo: p.Metodo, Cupon: conCupon, Estado: pendiente, Monto: m, Total: total(m, conCupon)}
		if e = tx.Omit("orden").Create(&i).Error; e != nil {
			return e
		}
		if e = publicarSolicitud(tx, i); e != nil {
			return e
		}
		r, nueva = vista(t, i), true
		return nil
	})
	return
}
