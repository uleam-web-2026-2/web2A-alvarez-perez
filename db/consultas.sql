-- name: BuscarTurno :one
SELECT id, usuario_id, profesional_id, cliente_id, cliente, servicio, estado, canal, hora_solicitud, avisado_en
FROM turnos WHERE id = $1;

-- name: BloquearTurno :one
SELECT id, usuario_id, profesional_id, cliente_id, cliente, servicio, estado, canal, hora_solicitud, avisado_en
FROM turnos WHERE id = $1 FOR UPDATE;

-- name: GuardarTurno :execrows
UPDATE turnos SET cliente = $2, servicio = $3, estado = $4, avisado_en = $5
WHERE id = $1;
