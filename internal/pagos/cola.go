package pagos

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"gorm.io/gorm"

	"sistema-barberia/internal/turnos"
)

const (
	tipoSolicitud = "pago.solicitado.v1"
	tipoResultado = "pago.resuelto.v1"
)

type solicitud struct {
	Tipo      string  `json:"tipo"`
	MensajeID string  `json:"mensaje_id"`
	IntentoID string  `json:"intento_id"`
	TurnoID   uint    `json:"turno_id"`
	Moneda    string  `json:"moneda"`
	Monto     int     `json:"monto_centavos"`
	Cupon     *string `json:"cupon"`
	Descuento int     `json:"descuento_centavos"`
	Total     int     `json:"total_centavos"`
	Metodo    string  `json:"metodo_prueba"`
}

type resultado struct {
	Tipo      string  `json:"tipo"`
	MensajeID string  `json:"mensaje_id"`
	IntentoID string  `json:"intento_id"`
	TurnoID   uint    `json:"turno_id"`
	Moneda    string  `json:"moneda"`
	Total     int     `json:"total_centavos"`
	Estado    string  `json:"estado"`
	Motivo    *string `json:"motivo"`
}

type mensaje struct {
	ID     string
	Cuerpo []byte
}

func publicarSolicitud(tx *gorm.DB, i intento) error {
	var cupon *string
	if i.Cupon {
		cupon = texto(codigoCupon)
	}
	m := solicitud{Tipo: tipoSolicitud, MensajeID: i.ID, IntentoID: i.ID, TurnoID: i.TurnoID, Moneda: moneda, Monto: i.Monto, Cupon: cupon, Descuento: i.Monto - i.Total, Total: i.Total, Metodo: i.Metodo}
	cuerpo, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return tx.Exec("INSERT INTO mensajeria.solicitudes_pago (intento_id,cuerpo) VALUES (?,CAST(? AS jsonb))", i.ID, string(cuerpo)).Error
}

// ProcesarSolicitud reclama una fila y persiste el cobro simulado y su resultado
// en una transacción. Al reiniciar, las solicitudes sin confirmar siguen disponibles.
func ProcesarSolicitud(ctx context.Context, db *gorm.DB) (hecho bool, err error) {
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m mensaje
		e := tx.Raw(`SELECT intento_id AS id,cuerpo FROM mensajeria.solicitudes_pago
			WHERE procesado_en IS NULL ORDER BY intento_id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&m).Error
		if e != nil || m.ID == "" {
			return e
		}

		var guardado mensaje
		if e = tx.Raw("SELECT intento_id AS id,cuerpo FROM pagos.procesamientos WHERE intento_id = ?", m.ID).Scan(&guardado).Error; e != nil {
			return e
		}
		cuerpo := guardado.Cuerpo
		if guardado.ID == "" {
			var p solicitud
			if e = json.Unmarshal(m.Cuerpo, &p); e != nil {
				return e
			}
			if !solicitudValida(p, m.ID) {
				return errors.New("mensaje de pago inválido")
			}
			var id string
			if e = tx.Raw("SELECT gen_random_uuid()::text").Scan(&id).Error; e != nil {
				return e
			}
			r := resultado{Tipo: tipoResultado, MensajeID: id, IntentoID: p.IntentoID, TurnoID: p.TurnoID, Moneda: moneda, Total: p.Total, Estado: aprobado}
			if p.Metodo == "rechazo" {
				r.Estado = rechazado
				r.Motivo = texto(motivoRechazo)
			}
			cuerpo, e = json.Marshal(r)
			if e != nil {
				return e
			}
			if e = tx.Exec("INSERT INTO pagos.procesamientos (intento_id,cuerpo) VALUES (?,CAST(? AS jsonb))", m.ID, string(cuerpo)).Error; e != nil {
				return e
			}
		}
		if e = tx.Exec("INSERT INTO mensajeria.resultados_pago (intento_id,cuerpo) VALUES (?,CAST(? AS jsonb)) ON CONFLICT (intento_id) DO NOTHING", m.ID, string(cuerpo)).Error; e != nil {
			return e
		}
		hecho = true
		return tx.Exec("UPDATE mensajeria.solicitudes_pago SET procesado_en = now() WHERE intento_id = ?", m.ID).Error
	})
	return hecho, err
}

func solicitudValida(p solicitud, id string) bool {
	return p.Tipo == tipoSolicitud && p.IntentoID == id && p.MensajeID == id && p.TurnoID > 0 &&
		p.Moneda == moneda && (p.Monto == 300 || p.Monto == 400 || p.Monto == 500) &&
		(p.Cupon == nil || *p.Cupon == codigoCupon) && p.Total == total(p.Monto, p.Cupon != nil) &&
		p.Descuento == p.Monto-p.Total && (p.Metodo == "aprobacion" || p.Metodo == "rechazo")
}

// AplicarResultado publica el aviso solo tras confirmar la transacción del resultado.
func (s *Servicio) AplicarResultado(ctx context.Context, avisos turnos.Avisador) (hecho bool, err error) {
	var destinatario uint
	var aviso turnos.Aviso
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m mensaje
		e := tx.Raw(`SELECT intento_id AS id,cuerpo FROM mensajeria.resultados_pago
			WHERE aplicado_en IS NULL ORDER BY intento_id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&m).Error
		if e != nil || m.ID == "" {
			return e
		}
		hecho = true
		var i intento
		if e = tx.Where("id = ?", m.ID).Limit(1).Find(&i).Error; e != nil {
			return e
		}
		var r resultado
		if json.Unmarshal(m.Cuerpo, &r) != nil || !resultadoValido(r, i) {
			slog.Error("resultado de pago descartado", "intento_id", m.ID)
			return aplicado(tx, m.ID)
		}
		if e = bloquearCuenta(tx, i.UsuarioID); e != nil {
			return e
		}
		t, e := cargarTurno(tx, i.TurnoID, true)
		if e != nil {
			return e
		}
		if e = tx.First(&i, "id = ?", m.ID).Error; e != nil {
			return e
		}
		if i.Estado != pendiente {
			return aplicado(tx, m.ID)
		}
		if t.Estado != "finalizado" || autorizacion(t, i.UsuarioID) != nil {
			return errors.New("el turno cambió antes de aplicar su pago")
		}
		if r.Estado == aprobado {
			if e = tx.Model(&t).Update("estado", "pagado").Error; e != nil {
				return e
			}
		}
		if e = tx.Model(&i).Update("estado", r.Estado).Error; e != nil {
			return e
		}
		destinatario = i.UsuarioID
		aviso = turnos.Aviso{Tipo: "pago_actualizado", ID: t.ID, Estado: r.Estado, IntentoID: i.ID}
		return aplicado(tx, m.ID)
	})
	if err == nil && destinatario != 0 && avisos != nil {
		avisos.Enviar(destinatario, aviso)
	}
	return
}

func aplicado(tx *gorm.DB, id string) error {
	return tx.Exec("UPDATE mensajeria.resultados_pago SET aplicado_en = now() WHERE intento_id = ?", id).Error
}

func resultadoValido(r resultado, i intento) bool {
	if i.ID == "" || r.Tipo != tipoResultado || !uuidValido.MatchString(r.MensajeID) || r.IntentoID != i.ID ||
		r.TurnoID != i.TurnoID || r.Moneda != moneda || r.Total != i.Total {
		return false
	}
	return (r.Estado == aprobado && i.Metodo == "aprobacion" && r.Motivo == nil) ||
		(r.Estado == rechazado && i.Metodo == "rechazo" && r.Motivo != nil && *r.Motivo == motivoRechazo)
}

// Consumir drena pendientes al arrancar y cada tres segundos, con un límite
// por ciclo para que una ráfaga no impida atender una señal de cierre.
func Consumir(ctx context.Context, nombre string, paso func(context.Context) (bool, error)) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		for n := 0; n < 50 && ctx.Err() == nil; n++ {
			hecho, err := paso(ctx)
			if err != nil && ctx.Err() == nil {
				slog.Error("consumo de pagos", "cola", nombre, "error", err)
			}
			if err != nil || !hecho {
				break
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
