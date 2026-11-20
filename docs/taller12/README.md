# Semana 12 — Barbershift

Rama `taller12`, basada en el trabajo completo de Semana 11 (`275cd51`). El PR #1 de taller10 hacia main permanece abierto; esta entrega no requiere fusionarlo. El conjunto incluye la auditoría SQL, CORS, el límite de login y el usuario restringido de PostgreSQL.

## Preparar y arrancar con Docker

1. Encender Docker Desktop. Copiar `.env.example` a `.env` solo si no existe; si existe, completar las variables nuevas conservando las anteriores.
2. Elegir `POSTGRES_DB` y `POSTGRES_USER` (por ejemplo, `barbershift_s12` y `barbershift_migrador`). El usuario migrador debe ser distinto de `barbershift_api`, reservado para la aplicación.
3. Definir secretos diferentes en `POSTGRES_PASSWORD`, `API_DB_PASSWORD` y `CLAVE_FIRMA`. Usar valores alfanuméricos largos para las contraseñas de conexión. Completar `CLAVE_DEMO_ANA` y `CLAVE_DEMO_LUIS`. La colección de demostración usa ana-2026 y luis-2026; son cuentas ficticias locales. Si se eligen otras claves, ajustar la colección localmente.

```powershell
docker compose config --quiet
docker compose up -d --build
docker compose ps -a
```

`db` crea el rol de ejecución mediante `db/inicializar_api.sh` solo cuando el volumen está vacío. Cuando está saludable, `migrar` ejecuta `/servidor -migrar -permisos-api` con la conexión administrativa, crea las cinco tablas de GORM, siembra los datos y concede permisos explícitos. Solo cuando ese proceso termina correctamente arranca `api`, cuya conexión usa `barbershift_api`. El contenedor migrar en estado Exited (0) es el resultado esperado.

La API se publica en localhost:8083 (o PUERTO); PostgreSQL solo está disponible dentro de la red de Compose. API recibe su contraseña de base y la firma JWT; no recibe POSTGRES_PASSWORD ni claves de siembra. El proceso normal no ejecuta AutoMigrate ni Sembrar. Los privilegios están en `internal/migracion/permisos_api.sql`, incorporado al binario. El esquema de sqlc en `db/schema.sql` sigue siendo solo para generar consultas: no sustituye las cinco tablas y relaciones de GORM.

Proyecto y volumen nuevos: `barbershift-taller12` / `datos_taller12`. Los datos de taller11 y Hito 2 se conservan en sus volúmenes anteriores. Cambiar variables de contraseña sobre un volumen existente no cambia los usuarios ya creados; no borrar datos para cambiar una clave. La configuración heredada `compose.hito2.yaml` se conserva para la demostración antigua y usa su cuenta administrativa; no representa el mínimo privilegio de S12.

Para cambios posteriores de modelos: detener API, volver a ejecutar el servicio migrar con la imagen actualizada y después iniciar API. `docker compose down` seguido de `docker compose up -d --build` fuerza esa secuencia sin borrar los registros. La API sola no cambia el esquema.

## Verificar

```powershell
npm ci --ignore-scripts --no-audit --no-fund
npm run demo:test
go build ./...
go test ./... -count=1
npm run api:lint
```

Bruno espera la API en 8083; para otro puerto se puede usar desde docs/hito2_bruno: `npx bru run --env Local --env-var baseUrl=http://127.0.0.1:18083`. La preparación de Bruno crea un turno nuevo para no repetir una transición gastada. Antes de repetir la colección cuando exista el límite de login, reiniciar solo API o esperar a que se libere la ventana.

`go test` necesita `TEST_DATABASE_URL` con una cuenta de prueba capaz de crear un esquema temporal para la integración existente. Sin esa variable, dicha prueba se omite. Esto no prueba por sí solo el mínimo privilegio: las evidencias `reto_*.txt`, `reto_crud.json` y Bruno se obtuvieron con la API conectada realmente como `barbershift_api`.

Prueba de DROP en una base propia, con rollback obligatorio (psql dentro del contenedor):

```powershell
docker compose exec -T db psql -U barbershift_api -d barbershift_s12 -c "BEGIN" -c "DROP TABLE turnos" -c "ROLLBACK"
docker compose exec -T db psql -U barbershift_migrador -d barbershift_s12 -c "\du"
```

Sustituir base y migrador por los nombres elegidos. La prueba por socket selecciona el rol con `-U`; la validación adjunta también autenticó por TCP con su contraseña. Resultado esperado: `must be owner of table turnos`. El rollback evita un borrado incluso si hubiera una configuración incorrecta.

Para reproducir desde cero usar un proyecto y volumen descartables, con otro PUERTO: `docker compose -p prueba-s12 up -d --build`. Solo tras verificar que esos recursos pertenecen a esa prueba se puede ejecutar `docker compose -p prueba-s12 down -v` y volver a arrancar. `-v` borra sus datos. Para detener conservando datos usar `docker compose down` sin `-v`.

## Ejecutar Go fuera del contenedor

Usar una base propia accesible desde Windows. Con una conexión del dueño/migrador en DATABASE_URL, ejecutar `go run . -migrar`; en S12 crear previamente el rol barbershift_api con un administrador y aplicar los privilegios con `go run . -migrar -permisos-api`. Después sustituir DATABASE_URL por la conexión restringida, definir CLAVE_FIRMA y ejecutar `go run .`. Las claves demo solo se necesitan para la primera siembra. Nunca ejecutar -reset sobre datos que deban conservarse; además requiere -migrar explícito.

## Procedencia

Pruebas del 19 de noviembre de 2026, Windows, equipo de Erick, asistidas por Codex. Base inicial en contenedor barbershift-s12-base (15432); API en 18083. Reto en proyecto separado barbershift-s12-validacion, sin publicar PostgreSQL. Contraseñas aleatorias locales en archivos ignorados `.env.s12-*`; no forman parte de Git ni del paquete. Las evidencias deben conservar esta procedencia si el compañero aún no las ha repetido.

## CORS y límite de login

El origen permitido es http://localhost:5173. OPTIONS recibe permiso antes del guardia; orígenes distintos no reciben Access-Control-Allow-Origin. curl y Bruno pueden ejecutar peticiones autorizadas desde otros orígenes. El límite de POST /login es cinco solicitudes por minuto por IP de conexión; la sexta devuelve 429 con Retry-After. Los demás endpoints conservan sus códigos. Ver cors.md y decisiones D2–D4.

Para repetir la ráfaga, reiniciar la API y enviar siete veces seguidas, en menos de un minuto y sin otros logins:

```powershell
docker compose restart api
curl.exe -sS -i -X POST http://localhost:8083/login -H "Content-Type: application/json" --data-binary "@docs/taller12/login_malo.json"
```

Reiniciar otra vez antes de Bruno. Guardar las salidas nuevas con su procedencia en UTF-8; no reemplazar las evidencias de Erick afirmando que se ejecutaron en otro equipo. La prueba TestLimiteLoginPorConexion necesita TEST_DATABASE_URL y verifica credenciales incorrectas, cabeceras falsas, alias IPv4/IPv6 y aislamiento entre IP.
