package turnos

import (
	"context"
	"time"
)

var _ RepositorioReportes = (*RepositorioGORM)(nil)

func (r *RepositorioGORM) ContarPorEstado(ctx context.Context, inicio, fin time.Time) ([]TotalPorEstado, error) {
	resultado := []TotalPorEstado{}
	err := r.db.WithContext(ctx).Model(&Turno{}).
		Select("estado, COUNT(*) AS cantidad").
		Where("hora_solicitud >= ? AND hora_solicitud < ?", inicio, fin).
		Group("estado").Order("estado").Scan(&resultado).Error
	return resultado, err
}

func (r *RepositorioGORM) ContarPorFecha(ctx context.Context, inicio, fin time.Time) ([]TotalPorFecha, error) {
	resultado := []TotalPorFecha{}
	err := r.db.WithContext(ctx).Model(&Turno{}).
		Select("TO_CHAR(hora_solicitud AT TIME ZONE 'America/Guayaquil', 'YYYY-MM-DD') AS fecha, COUNT(*) AS cantidad").
		Where("hora_solicitud >= ? AND hora_solicitud < ?", inicio, fin).
		Group("fecha").Order("fecha").Scan(&resultado).Error
	return resultado, err
}

func (r *RepositorioGORM) ContarPorMedioPago(ctx context.Context, inicio, fin time.Time) ([]TotalPorMedioPago, error) {
	resultado := []TotalPorMedioPago{}
	err := r.db.WithContext(ctx).Raw(`SELECT medio, COUNT(*) AS cantidad
		FROM public.turnos t
		JOIN (
			SELECT turno_id, 'tarjeta' AS medio FROM public.intentos_pago WHERE estado = 'aprobado'
			UNION ALL
			SELECT turno_id, medio FROM public.pagos_presenciales WHERE estado = 'aprobado'
		) p ON p.turno_id = t.id
		WHERE t.estado = 'pagado' AND t.hora_solicitud >= ? AND t.hora_solicitud < ?
		GROUP BY medio ORDER BY medio`, inicio, fin).Scan(&resultado).Error
	return resultado, err
}
