CREATE TABLE IF NOT EXISTS public.pagos_presenciales (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    turno_id bigint NOT NULL REFERENCES public.turnos(id) ON DELETE CASCADE,
    estado text NOT NULL CHECK (estado IN ('pendiente', 'aprobado', 'vencido', 'anulado')),
    vence_en timestamptz NOT NULL
);

ALTER TABLE public.pagos_presenciales
    ADD COLUMN IF NOT EXISTS medio text NOT NULL DEFAULT 'efectivo' CHECK (medio IN ('efectivo', 'deuna')),
    ADD COLUMN IF NOT EXISTS comprobante text,
    ADD COLUMN IF NOT EXISTS referencia text GENERATED ALWAYS AS
        (CASE WHEN medio = 'deuna' THEN 'DEUNA-' || id::text END) STORED;

CREATE UNIQUE INDEX IF NOT EXISTS pago_presencial_referencia
    ON public.pagos_presenciales (referencia) WHERE referencia IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS pago_presencial_activo
    ON public.pagos_presenciales (turno_id) WHERE estado IN ('pendiente', 'aprobado');

-- La cancelación y ambos medios se coordinan bajo el bloqueo del turno.
CREATE OR REPLACE FUNCTION public.anular_pagos_del_turno() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $f$
DECLARE activos bigint;
DECLARE tarjetas bigint;
BEGIN
    IF NEW.estado <> 'cancelado' OR OLD.estado = 'cancelado' THEN
        RETURN NEW;
    END IF;
    UPDATE public.pagos_presenciales SET estado = 'anulado'
      WHERE turno_id = OLD.id AND estado = 'pendiente' AND vence_en > clock_timestamp();
    GET DIAGNOSTICS activos = ROW_COUNT;
    UPDATE public.pagos_presenciales SET estado = 'vencido'
      WHERE turno_id = OLD.id AND estado = 'pendiente';
    UPDATE public.intentos_pago SET estado = 'anulado'
      WHERE turno_id = OLD.id AND estado = 'pendiente';
    GET DIAGNOSTICS tarjetas = ROW_COUNT;
    IF OLD.estado = 'finalizado' AND activos + tarjetas = 0 THEN
        RAISE EXCEPTION 'No hay un pago pendiente para cancelar' USING ERRCODE = 'P8909';
    END IF;
    RETURN NEW;
END
$f$;

ALTER TABLE public.intentos_pago DROP CONSTRAINT IF EXISTS intentos_pago_estado_check;
ALTER TABLE public.intentos_pago ADD CONSTRAINT intentos_pago_estado_check
    CHECK (estado IN ('pendiente', 'aprobado', 'rechazado', 'anulado'));

DROP TRIGGER IF EXISTS anular_pagos_del_turno ON public.turnos;
CREATE TRIGGER anular_pagos_del_turno BEFORE UPDATE OF estado ON public.turnos
    FOR EACH ROW EXECUTE FUNCTION public.anular_pagos_del_turno();

CREATE OR REPLACE FUNCTION public.validar_pago_tarjeta() RETURNS trigger
LANGUAGE plpgsql SET search_path = pg_catalog, public AS $f$
BEGIN
    UPDATE public.pagos_presenciales SET estado = 'vencido'
      WHERE turno_id = NEW.turno_id AND estado = 'pendiente' AND vence_en <= clock_timestamp();
    IF EXISTS (SELECT 1 FROM public.pagos_presenciales
               WHERE turno_id = NEW.turno_id AND estado IN ('pendiente', 'aprobado')) THEN
        RAISE EXCEPTION 'El turno tiene un pago presencial activo' USING ERRCODE = 'P8908';
    END IF;
    RETURN NEW;
END
$f$;

DROP TRIGGER IF EXISTS validar_pago_tarjeta ON public.intentos_pago;
CREATE TRIGGER validar_pago_tarjeta BEFORE INSERT ON public.intentos_pago
    FOR EACH ROW EXECUTE FUNCTION public.validar_pago_tarjeta();

DO $permisos$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'barbershift_api') THEN
        GRANT SELECT, INSERT, UPDATE ON public.pagos_presenciales TO barbershift_api;
    END IF;
END
$permisos$;
