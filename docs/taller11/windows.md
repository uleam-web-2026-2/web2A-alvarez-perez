# Semana 11 en Windows

Ejecución real: 12 de noviembre de 2026, equipo de Erick, con ayuda de Codex.

- Docker Desktop estaba apagado: faltaba la tubería `dockerDesktopLinuxEngine`. Se inició Docker Desktop y se esperó a que respondiera el motor Linux. `hello-world` funcionó. No fue necesario modificar WSL ni el código Go.
- Entorno: Windows/amd64, Go local 1.27.1, Docker Desktop 4.77.0, motor 29.5.3. Se usaron las imágenes indicadas en el taller: `golang:1.27` y `gcr.io/distroless/static-debian13:nonroot`.
- Se creó una base nueva de demostración `barbershift-s11-base` publicada en `127.0.0.1:5433`. Los contenedores y volúmenes anteriores de Hito 1/Hito 2 se conservaron. Las variables de `go run` se cargaron desde `.env.s11-local` al proceso para no sustituir el `DATABASE_URL` habitual.
- `.env.docker` contiene la misma configuración de prueba; primero usó `localhost` para registrar el fallo y después `host.docker.internal`. Sus valores se escribieron sin comillas externas ni comentarios al final de la línea, como requiere `docker run --env-file`.
- Se añadieron a `.env` únicamente variables ausentes para el taller. No se publicaron claves ni tokens. Los informes Bruno omiten cuerpos y cabeceras; las respuestas del GET 3 son datos ficticios y se guardaron por separado.
- `go build ./...`, `go test -v ./... -count=1` (incluido PostgreSQL) y las colecciones Bruno registradas pasaron. La prueba Go usa un esquema temporal y lo limpia al terminar; no se utilizó `-reset`.
- La misma hora se expresó con `-05:00` en Windows y `Z` en distroless; D4 documenta los valores observados.
