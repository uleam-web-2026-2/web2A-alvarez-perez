-- Esquema para sqlc; las tablas las sigue creando GORM con AutoMigrate.
CREATE TABLE turnos (
    id bigserial PRIMARY KEY,
    usuario_id bigint,
    profesional_id bigint NOT NULL,
    cliente_id bigint,
    cliente text NOT NULL,
    servicio text NOT NULL,
    estado text NOT NULL,
    canal text NOT NULL,
    hora_solicitud timestamptz NOT NULL,
    avisado_en timestamptz
);
