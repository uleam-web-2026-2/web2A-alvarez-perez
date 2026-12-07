CREATE SCHEMA IF NOT EXISTS mensajeria;
CREATE SCHEMA IF NOT EXISTS pagos;

CREATE TABLE IF NOT EXISTS public.intentos_pago (
    orden bigint GENERATED ALWAYS AS IDENTITY UNIQUE,
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turno_id bigint NOT NULL REFERENCES public.turnos(id),
    usuario_id bigint NOT NULL REFERENCES public.usuarios(id),
    clave uuid NOT NULL,
    metodo text NOT NULL CHECK (metodo IN ('aprobacion', 'rechazo')),
    estado text NOT NULL DEFAULT 'pendiente' CHECK (estado IN ('pendiente','aprobado','rechazado')),
    monto integer NOT NULL CHECK (monto IN (300,400,500)),
    cupon boolean NOT NULL,
    total integer NOT NULL CHECK (total = CASE WHEN cupon THEN monto * 9 / 10 ELSE monto END),
    UNIQUE (usuario_id, clave)
);
CREATE UNIQUE INDEX IF NOT EXISTS pago_activo_o_aprobado
    ON public.intentos_pago (turno_id) WHERE estado IN ('pendiente', 'aprobado');
CREATE UNIQUE INDEX IF NOT EXISTS pago_cupon_reservado_o_usado
    ON public.intentos_pago (usuario_id) WHERE cupon AND estado IN ('pendiente', 'aprobado');
CREATE INDEX IF NOT EXISTS pago_por_turno ON public.intentos_pago (turno_id, orden DESC);
CREATE INDEX IF NOT EXISTS pago_por_usuario ON public.intentos_pago (usuario_id, estado);

CREATE TABLE IF NOT EXISTS mensajeria.solicitudes_pago (
    intento_id uuid PRIMARY KEY,
    cuerpo jsonb NOT NULL,
    procesado_en timestamptz
);
CREATE TABLE IF NOT EXISTS mensajeria.resultados_pago (
    intento_id uuid PRIMARY KEY,
    cuerpo jsonb NOT NULL,
    aplicado_en timestamptz
);
CREATE INDEX IF NOT EXISTS solicitudes_pendientes ON mensajeria.solicitudes_pago (intento_id) WHERE procesado_en IS NULL;
CREATE INDEX IF NOT EXISTS resultados_pendientes ON mensajeria.resultados_pago (intento_id) WHERE aplicado_en IS NULL;

CREATE TABLE IF NOT EXISTS pagos.procesamientos (
    intento_id uuid PRIMARY KEY,
    cuerpo jsonb NOT NULL
);

DO $permisos$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'barbershift_api') THEN
        GRANT USAGE ON SCHEMA mensajeria TO barbershift_api;
        GRANT SELECT, INSERT, UPDATE ON public.intentos_pago TO barbershift_api;
        GRANT USAGE ON SEQUENCE public.intentos_pago_orden_seq TO barbershift_api;
        GRANT INSERT ON mensajeria.solicitudes_pago TO barbershift_api;
        GRANT SELECT, UPDATE (aplicado_en) ON mensajeria.resultados_pago TO barbershift_api;
    END IF;
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'barbershift_pagos') THEN
        GRANT USAGE ON SCHEMA mensajeria, pagos TO barbershift_pagos;
        GRANT SELECT, UPDATE (procesado_en) ON mensajeria.solicitudes_pago TO barbershift_pagos;
        GRANT SELECT (intento_id), INSERT ON mensajeria.resultados_pago TO barbershift_pagos;
        GRANT SELECT, INSERT ON pagos.procesamientos TO barbershift_pagos;
    END IF;
END
$permisos$;
