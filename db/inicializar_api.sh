#!/bin/sh
# Solo lo ejecuta PostgreSQL al inicializar el volumen vacío.
set -eu
: "${API_DB_PASSWORD:?Falta API_DB_PASSWORD}"
psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --set=ON_ERROR_STOP=1 --set=base="$POSTGRES_DB" <<'SQL'
\getenv clave_api API_DB_PASSWORD
CREATE ROLE barbershift_api LOGIN PASSWORD :'clave_api' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
REVOKE ALL ON DATABASE :"base" FROM PUBLIC;
GRANT CONNECT ON DATABASE :"base" TO barbershift_api;
SQL

if [ -n "${PAGOS_DB_PASSWORD:-}" ]; then
    psql --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" --set=ON_ERROR_STOP=1 --set=base="$POSTGRES_DB" <<'PAGO_SQL'
\getenv clave_pagos PAGOS_DB_PASSWORD
CREATE ROLE barbershift_pagos LOGIN PASSWORD :'clave_pagos' NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
GRANT CONNECT ON DATABASE :"base" TO barbershift_pagos;
PAGO_SQL
fi
