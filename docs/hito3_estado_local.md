# Estado local del Hito 3

Actualizado: 6 de diciembre de 2026
Rama: `codex/hito3-companero`
HEAD local: `c28bd43` (integración de `origin/hito3-base-erick`)
Base inicial: `3e2f658` (`main`, PR #2)
El estado de commits y publicación se consulta en el historial de esta rama. Este informe también registra los cambios de la base PostgreSQL y los procesos que solo existen en el equipo local.

Este documento registra el trabajo local actual y los problemas de integración observados. No afirma que el Hito 3 esté completo.

## Cambios locales

Los archivos de implementación aparecen sin seguimiento en Git (`??`); todavía no forman parte de un commit.

### Cliente web

Se creó `cliente/` con React, TypeScript y Vite:

- `cliente/src/App.tsx`: portada, registro e ingreso, áreas de cliente y profesional, turnos, solicitud con sugerencia IA, pago de demostración, clientes, horarios, reportes y aviso de privacidad.
- `cliente/src/api.ts`: cliente HTTP, envoltura de respuestas, manejo de errores, sesión local y conexión WebSocket; usa `http://localhost:8083` por defecto.
- `cliente/src/styles.css`: estilos adaptables.
- `cliente/src/main.tsx`, `cliente/src/vite-env.d.ts`: inicialización y tipos de Vite.
- `cliente/index.html`, `cliente/vite.config.ts`, `cliente/tsconfig.json`, `cliente/package.json`, `cliente/package-lock.json`: configuración y dependencias.
- `cliente/public/og.svg`, `cliente/public/_redirects`: imagen Open Graph y regla de rutas estáticas.

La carpeta local también contiene `cliente/node_modules/`, `cliente/dist/` y `cliente/tsconfig.tsbuildinfo`, generados al instalar y compilar; no son código fuente que deba agregarse al repositorio.

### Bloque de IA

Se crearon archivos bajo `internal/`:

- `internal/asistente/asistente.go` y `asistente_test.go`: lógica de sugerencias y validación con el catálogo.
- `internal/modelos/elegir.go`, `gemini.go`, `groq.go` y `proveedores_test.go`: selección y adaptadores de proveedor.
- `internal/transporte/asistente.go` y `asistente_test.go`: manejador HTTP y pruebas.

El manejador de IA todavía no está montado en el router existente; su integración requiere coordinación con el responsable de la API.

### Base del servidor de Erick integrada localmente

Se hizo `git fetch origin hito3-base-erick` y un `git merge --ff-only origin/hito3-base-erick`, que avanzó esta rama desde `3e2f658` hasta `c28bd43`. La base añade `POST /registro`, `GET /sesion`, `GET /clientes`, `GET /profesionales/{id}/horarios` y permisos de turno por usuario. También actualiza OpenAPI y añade pruebas y documentación del bloque. Estos cambios ya están en la rama local, sin `push`.

### Catálogo de servicios

Se añadió `GET /servicios` como ruta pública en `internal/turnos/rutas.go`. El catálogo local devuelve `corte` (USD 10.00), `barba` (USD 5.00) y `corte_barba` (USD 14.00), en centavos según el contrato confirmado. Se documentó en `docs/openapi.yaml` y se regeneró `docs/api.html`. Hay una prueba de la respuesta y sus valores en `internal/turnos/catalogos_test.go`.

## Conexión local y error de catálogo

El cliente estaba abierto en `http://127.0.0.1:5173/`, pero el servidor actual solo autoriza CORS para `http://localhost:5173`. Cambié la pestaña local a `http://localhost:5173/`; desde esa dirección el cliente obtiene los profesionales de la API.

El bloque inicial de Erick dejaba pendiente `GET /servicios`; esta rama ahora implementa esa ruta. Después de reiniciar el contenedor, `GET http://localhost:8083/servicios` responde HTTP 200 con los tres servicios. La portada debe recargarse en `http://localhost:5173/` para retirar el mensaje de error que pudo quedar del 404 anterior.

Comprobación observada:

- `GET http://localhost:8083/profesionales` respondió HTTP 200 y devolvió 3 profesionales.
- `GET http://localhost:8083/servicios` respondió HTTP 200 y devolvió los tres servicios del catálogo de demostración.
- El contrato inicial del Hito 3 sí propone `GET /servicios` con respuesta `{ "ok": true, "datos": [...] }`.
- Una petición de registro para el usuario demo ya existente respondió 409, lo que confirma que la ruta procesa el JSON y que el esquema local acepta las columnas nuevas; no se creó ninguna cuenta.

El código integrado registra `POST /registro` y `GET /sesion`, además de las consultas de clientes y horarios. El catálogo tiene servicios de demostración confirmados en el contrato; todavía no es configurable por API ni se guarda en PostgreSQL. Otras funciones (pagos, GraphQL, MCP y montaje de IA) siguen pendientes. No añadí datos ficticios al cliente para ocultar errores del servidor.

## Procesos locales iniciados

- Vite sirve el cliente en el puerto `5173`.
- El contenedor local `barbershift-hito2-api-local` sirve la API en el puerto `8083`, contra la base PostgreSQL de Hito 2.
- La base `barbershift-hito2-db-1` está iniciada y saludable.

El arranque normal de Compose intentó migrar y sembrar las cuentas de demostración, pero se detuvo porque faltaba la clave de demostración de `eva`. El API local se inició sin ejecutar la migración y luego se reinició para cargar el código integrado y `GET /servicios`. Para habilitar registro en esta base local, añadí de forma idempotente las columnas `origen` (texto, no nulo, vacío por defecto) y `acepta_contacto` (booleano, no nulo, falso por defecto) a `public.usuarios`. No sembré cuentas nuevas; el rol local de Compose es `demo`, por lo que no se requieren los grants del rol `barbershift_api`. Se utilizó una clave de firma temporal solo en el entorno del proceso; su valor no se guarda aquí. No edité `.env` ni ejecuté un reinicio destructivo de la base.

Al recrear el contenedor local, se necesitará volver a proporcionar una clave de firma. Para el flujo habitual, completar la configuración local de Compose y de las cuentas demo corresponde al responsable del servidor. Usa `http://localhost:5173/` en vez de `127.0.0.1` mientras el CORS del API solo permita `localhost`.

## Verificaciones realizadas

- `npm --prefix cliente run build`: compilación completada correctamente.
- `docker exec barbershift-hito2-api-local go test ./...`: suite Go completada correctamente, incluidas las pruebas nuevas de `/servicios`.
- `npm run api:lint`: OpenAPI válido con una advertencia porque el nuevo `GET /servicios` no declara respuestas 4xx.
- `npm run api:docs`: documentación HTML regenerada.
- `GET /servicios` y `GET /profesionales`: ambos respondieron HTTP 200 después de reiniciar el API.

## Pendientes de integración

1. Ejecutar la migración oficial del servidor en el entorno compartido con las credenciales demo configuradas; la base local quedó adaptada para registro sin sembrar usuarios.
2. Coordinar el montaje de la ruta de IA y la configuración del servicio antes de presentar ese flujo como funcional.
3. Pagos, GraphQL y MCP siguen pendientes de integración.
4. Recargar el navegador y continuar verificando las pantallas con el API local.

Hasta ese trabajo, la portada y la lectura de profesionales funcionan localmente; las pantallas que necesitan rutas aún ausentes mostrarán errores del servidor.
