# Barbershift

API para organizar colas por profesional en barberías de Manta. Una instalación y una base por establecimiento; suscripción comercial administrada fuera de la aplicación.

**Aplicaciones Web II A** · Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue

## Semana 12

El router permite CORS desde `http://localhost:5173` y limita `POST /login` a cinco solicitudes por minuto por IP. La configuración actual de `compose.yaml` separa PostgreSQL, la migración y la API con el rol restringido `barbershift_api`. Preparación, permisos y reproducción: [guía de Semana 12](docs/taller12/README.md). Las salidas reales están en [peticiones](docs/taller12/peticiones.md) y las decisiones en [docs/decisiones.md](docs/decisiones.md).

## Hito 2

- [Hoja de una página](docs/hito2_hoja.md): usuarios, seis peticiones y matriz de permisos.
- [Guía de preparación y preguntas](docs/hito2_guia.md).
- [Contrato OpenAPI](docs/openapi.yaml) y [documentación HTML](docs/api.html).
- [Colección de Bruno](docs/hito2_bruno) y [evidencias](docs/hito2_capturas).
- [Decisiones y estructura](docs/decisiones.md#semana-8--estructura).

## Ejecutar

Requisitos: Docker Desktop; Node.js 22.12 o posterior para Redocly/Bruno CLI. La API usa Go 1.25 y PostgreSQL 16 dentro de los contenedores.

1. Copiar `.env.example` a `.env` **solo si no existe**. Cambiar `CLAVE_FIRMA` por un secreto aleatorio y completar `CLAVE_DEMO_ANA` y `CLAVE_DEMO_LUIS` para la primera creación de las cuentas; mantenerlas fuera de Git. La colección Bruno contiene claves ficticias de demostración: para usar otras, actualizar las peticiones de login de la colección. Compose configura su propia conexión de demostración; `DATABASE_URL` de `.env` sirve para una instalación local sin Docker.
2. Con Docker Desktop encendido, ejecutar:

```powershell
docker compose -f compose.hito2.yaml up -d
npm ci --ignore-scripts --no-audit --no-fund
npx @redocly/cli lint docs/openapi.yaml --format=stylish
docker compose -f compose.hito2.yaml exec -T api go test ./...
npm run demo:test
```

La API se publica en `http://localhost:8083`; PostgreSQL no publica puertos. La primera ejecución descarga dependencias. Hito 2 conserva sus datos en un volumen independiente del Hito 1. No encender ambas APIs a la vez en el mismo puerto. Detener con `docker compose -f compose.hito2.yaml stop` conserva los datos.

Para revisar y guardar resultados: `powershell -ExecutionPolicy Bypass -File scripts/verificar-hito2.ps1`. Crea turnos ficticios de ensayo; las pruebas PostgreSQL usan un esquema temporal propio. El reporte original de Bruno queda en `.build/` (ignorado); las evidencias públicas ocultan JWT. Después de cambiar OpenAPI, regenerar HTML con `npm run api:docs`.

En Bruno, abrir `docs/hito2_bruno`, elegir **Local**, ejecutar 0 antes del turno y después 1–6. La preparación renueva el token profesional, crea una solicitud y prepara/reutiliza el registro finalizado. Los IDs y tokens viven en memoria y no se suben al repositorio.

Sin Docker: Go y PostgreSQL propios, completar `DATABASE_URL` y `CLAVE_FIRMA` en `.env`, preparar primero el esquema con `go run . -migrar` y una conexión de migrador; después usar la conexión de la API y ejecutar `go run .`. Para la integración real, definir también `TEST_DATABASE_URL`. Sin ella, `go test ./...` ejecuta las pruebas de reglas, JWT y router, pero omite la integración PostgreSQL. **`-migrar -reset` elimina tablas**; no se usa en la demostración ni en las pruebas.

## Flujo y capas

`HTTP → Manejador → Servicio → Repositorio → PostgreSQL`

- `internal/turnos/rutas.go`: exige sesión y limita PATCH al profesional.
- `manejadores.go`: interpreta peticiones y traduce resultados a HTTP; no consulta GORM.
- `servicio.go` y `estado.go`: validaciones y transiciones sin HTTP.
- `repositorio.go` y `repositorio_sqlc.go`: GORM para la mayoría de operaciones; sqlc busca y modifica con bloqueo de fila.
- `modelos.go`: Profesional, Horario, Cliente y Turno.
- `internal/sesion`: cuenta de acceso independiente, bcrypt y JWT de una hora.
- `internal/servidor`: compone el mismo router usado por la aplicación y las pruebas.

`solicitado → en_cola → avisado → en_atencion → finalizado`; cancelación antes de iniciar atención. Repetir un estado o reabrir un turno terminal responde 422.

Login y perfiles son públicos. Las seis operaciones de turnos requieren sesión; PATCH además requiere profesional. PUT solo recibe nombre y servicio antes de atender; DELETE solo admite solicitado/cancelado. [Contrato de respuestas](docs/contrato_respuestas.md).

**Alcance:** los permisos son por rol, sin propiedad individual de turnos. No hay frontend funcional, notificaciones, pagos ni reserva de hora exacta. La disponibilidad y el aviso son manuales. Las consultas de clientes y horarios marcadas `(plan)` se documentan para después del hito; actualmente no existen. La tabla Usuario no tiene registro ni CRUD público.

## Hito 1 y uso de IA

[Ficha actualizada del negocio](docs/hito1_ficha_del_negocio.md) · [Addendum histórico](docs/hito1_addendum.md) · [Presentación PDF](docs/hito1_presentacion_.pdf) · [Presentación editable](docs/hito1_presentacion_.pptx).

Las evidencias del Hito 1 son históricas; las actuales están en `docs/hito2_capturas/`. Se utilizó ChatGPT/Codex para análisis, reorganización del servidor, pruebas y materiales. Cada integrante debe revisar y comprender el trabajo, hacer sus propios commits y declarar la IA en el cuerpo. Los commits y el push final no se atribuyen ni se dan por hechos automáticamente.
