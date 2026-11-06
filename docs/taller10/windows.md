# Semana 10 en Windows

- Go está disponible localmente. `go build -buildvcs=false ./...` terminó correctamente.
- `go test -buildvcs=false -v ./... -count=1` terminó correctamente; la prueba PostgreSQL se omitió porque `TEST_DATABASE_URL` no está configurada.
- `npm run api:lint` terminó correctamente con Redocly instalado en el proyecto.
- `docker compose -f compose.hito2.yaml up -d` no pudo iniciar porque el motor Linux de Docker Desktop no estaba disponible. Por eso no se ejecutaron las pruebas PostgreSQL dentro de Compose ni `npm run demo:test`.
- No se borraron volúmenes ni datos. `.env` se conservó sin cambios.