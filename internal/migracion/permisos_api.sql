-- Nombres reales creados por GORM (Profesional -> profesionals).
-- Se ejecuta como migrador despuÃ©s de AutoMigrate y de las semillas.
REVOKE ALL ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON SCHEMA public FROM barbershift_api;
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM PUBLIC, barbershift_api;
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM PUBLIC, barbershift_api;
GRANT USAGE ON SCHEMA public TO barbershift_api;
GRANT SELECT ON TABLE public.profesionals, public.horarios, public.clientes, public.usuarios TO barbershift_api;
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE public.turnos TO barbershift_api;
GRANT USAGE ON SEQUENCE public.turnos_id_seq TO barbershift_api;

GRANT INSERT ON TABLE public.usuarios TO barbershift_api;
GRANT USAGE ON SEQUENCE public.usuarios_id_seq TO barbershift_api;
