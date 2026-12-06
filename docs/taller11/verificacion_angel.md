# Verificación adicional en el equipo de Ángel

El 12 de noviembre de 2026, Codex comprobó el paquete recibido de Erick en una
copia separada del repositorio, usando Docker Desktop y un proyecto Compose
aislado llamado `codex-s11-validacion`. Se configuró el puerto local 18083 y una
base nueva de demostración, sin usar las bases anteriores del proyecto.

- `docker compose config --quiet` terminó correctamente.
- `docker compose up -d --build` construyó la imagen y arrancó la API tras
  esperar a que PostgreSQL estuviera saludable.
- `go test ./... -count=1`, ejecutado en la etapa de compilación y conectado a
  la base de prueba mediante `TEST_DATABASE_URL`, terminó sin fallos.
- La colección Bruno, ejecutada contra el puerto 18083, pasó 7 de 7 peticiones:
  preparación 201 y después 401, 200, 200, 403, 200 y 422.
- Para comprobar persistencia se consultaron la cantidad y los ID de turnos
  antes y después de `docker compose down` seguido de `up -d`, sin `-v`.
  Ambos resultados fueron `4:1,2,3,4`.

Esta comprobación adicional no sustituye las evidencias de los tres arranques
limpios que Erick registró en su equipo. No se repitieron aquí esos tres
arranques desde volúmenes vacíos ni se eliminaron datos de los otros proyectos.
