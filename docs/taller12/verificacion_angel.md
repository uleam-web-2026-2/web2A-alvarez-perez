# Verificación adicional en el equipo de Ángel

El 19 de noviembre de 2026, Codex integró el paquete recibido de Erick en una
copia separada de la rama `taller12` y ejecutó estas comprobaciones en el equipo
de Ángel. Se usaron datos ficticios, el puerto local 18084 y un proyecto Compose
aislado llamado `codex-s12-validacion`, con una base nueva propia.

- `docker compose config --quiet` pasó; `up -d --build` construyó la imagen,
  arrancó PostgreSQL, completó el servicio de migración y levantó la API.
- `go build ./...` y `go test -v ./... -count=1` pasaron. La prueba de
  integración con PostgreSQL y la del límite de login se ejecutaron sin
  omitirlas; la salida está en `go_test_angel.txt`.
- La colección Bruno pasó 7 de 7 peticiones: la preparación respondió 201 y las
  seis evaluadas 401, 200, 200, 403, 200 y 422. La salida está en
  `bruno_angel.txt`.
- Se comprobaron los dos orígenes CORS y que un PATCH autorizado desde el
  origen ajeno sigue ejecutándose. Tras reiniciar la API, siete intentos de
  login inválidos dieron cinco 401 y dos 429 con `Retry-After: 60`. La salida
  generada por estas comprobaciones está en `comprobaciones_angel.txt`.
- El rol `barbershift_api` no era superusuario ni podía crear roles o bases.
  Dentro de una transacción se intentó borrar `turnos`; PostgreSQL rechazó el
  `DROP` y se ejecutó `ROLLBACK`. El resultado está en el mismo archivo.
- El contrato OpenAPI pasó Redocly sin errores ni avisos de validación.

Esta verificación complementa las evidencias del equipo de Erick; no cambia su
procedencia. La prueba `-race` y los ensayos de volumen desde cero registrados
por Erick no se repitieron en el equipo de Ángel. Se detuvieron los servicios
aislados sin borrar su volumen ni modificar las bases de otros proyectos.
