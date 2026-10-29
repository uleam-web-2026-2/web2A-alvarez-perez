# Hito 2 · Preparación y ensayo

Esta guía acompaña a la hoja de una página. No hay diapositivas. Todo usa datos ficticios.

## Encender desde cero

1. Abrir Docker Desktop. En la raíz, copiar `.env.example` a `.env` solo si aún no existe y cambiar `CLAVE_FIRMA` por un secreto aleatorio. Nunca subir `.env`.
2. Ejecutar `docker compose -f compose.hito2.yaml up -d`. Es otra base y otro proyecto Compose que Hito 1. No ejecutar ambos servidores a la vez en el puerto 8083. PostgreSQL no publica puertos al anfitrión, por lo que no necesita cambiarse al 5433.
3. Ejecutar `npm ci --ignore-scripts --no-audit --no-fund` una vez para instalar las herramientas fijadas.
4. Ejecutar `npx @redocly/cli lint docs/openapi.yaml --format=stylish` y `docker compose -f compose.hito2.yaml exec -T api go test ./...`. El contenedor define `TEST_DATABASE_URL`: la prueba PostgreSQL crea y elimina únicamente un esquema de prueba propio. No omitir esa prueba en el ensayo.
5. Abrir en Bruno la carpeta `docs/hito2_bruno` y elegir **Local**. Ejecutar **0 Preparar turno**. El script inicia sesión como Luis, obtiene un profesional y reutiliza/prepara el registro finalizado de la petición 6. La respuesta principal crea el turno nuevo para 4 y 5.
6. Dejar Bruno en la petición 1. Los tokens e IDs se guardan solo en variables de ejecución de Bruno. Si se cierra Bruno o vence Luis, repetir 0. No copiar JWT en archivos ni ejecutar 0 durante los cinco minutos.

Para una comprobación automatizada equivalente: `npm run demo:test`. Ejecuta la colección completa, incluidos sus scripts y sus siete tests. Cada ejecución crea una solicitud nueva; no elimina turnos anteriores. El registro finalizado de la petición 6 se reutiliza.

La consulta de la petición 3 es la misma ruta que la 1. La petición 5 consume la solicitud: repetirla produce 422. Antes de otro ensayo, repetir 0. La petición 6 siempre intenta reabrir el registro finalizado y no lo modifica.

## Recorrido de cinco minutos

| Tiempo | Acción |
|---|---|
| 0:00–0:25 | `git status` y `git log -1`. El commit mostrado debe estar entregado antes del cierre. |
| 0:25–1:00 | Validador; señalar `security` y respuestas 401, 403 y 422 en `docs/openapi.yaml`. |
| 1:00–1:50 | Bruno 1, 2 y 3: 401, token, 200. |
| 1:50–2:35 | Bruno 4 y 5: Ana recibe 403, Luis acepta y recibe 200. |
| 2:35–3:20 | Bruno 6: finalizado → en_cola da 422. Ejecutar las pruebas. |
| 3:20–3:50 | Mostrar `internal/turnos/manejadores.go` y `estado.go`, y la sección de estructura. |
| 3:50–4:50 | Una pregunta a cada integrante. |
| 4:50–5:00 | Registro de notas. |

El teclado se sortea: cualquiera debe poder hacer las demostraciones 1–2 o 3–5. Ensayar en menos de cuatro minutos deja margen. Las capturas son respaldo; no sustituyen la demostración en vivo.

## Las seis preguntas, con el código que hay que entender

1. **¿Dónde se exige token?** En `internal/turnos/rutas.go`, `conSesion := r.With(tokens.Autenticar)`. Las seis operaciones de turnos se registran sobre ese grupo. La composición general está en `internal/servidor/servidor.go`.
2. **¿Qué lleva el JWT?** `sub` identifica la cuenta; `nombre` y `rol` describen al usuario; `iat` indica emisión y `exp` caducidad (una hora). Es firmado con HS256, no cifrado. Cambiar el rol sin volver a firmar con el secreto invalida la firma y produce 401. Ver `internal/sesion/tokens.go` y su prueba.
3. **¿Por qué PATCH es de profesional?** Aceptar, avisar e iniciar/finalizar representan hechos de la atención que el profesional comprueba. Ana no puede confirmarlos por su cuenta. El Hito 2 tampoco permite cancelar por PATCH al cliente; una excepción futura requeriría otra regla explícita.
4. **¿Qué prueba detecta una ruta desprotegida?** `TestIntegracionRutasExigenToken` usa el router real y prueba las seis operaciones sin credenciales. Si una deja de responder 401, falla. La integración con PostgreSQL además recorre login, 403, éxito y rechazo del cambio de estado.
5. **¿Por qué 422?** El JSON se pudo leer (no es 400) y Luis sí tiene permiso (no es 403), pero reabrir una visita finalizada viola el negocio. `estado.go` contiene la única tabla de transiciones; `Servicio.CambiarEstado` la aplica. `responderError` convierte el rechazo del negocio a HTTP 422.
6. **¿Por qué estas capas?** HTTP, reglas y base cambian por motivos distintos. El servicio depende de la interfaz `Repositorio`. Cambiar PostgreSQL exige otro adaptador y ajustar la conexión/migración; los manejadores y la tabla de estados no cambian. Los modelos aún conservan tags GORM: esta separación es práctica para el tamaño del curso, no una independencia absoluta del ORM.

## Antes del cierre

- Revisar `docs/hito2_hoja.md`, contrato, colección, capturas y estructura; comprobar enlaces.
- Ejecutar las seis peticiones después del último cambio de código. `npm run api:docs` regenera el HTML si se modifica OpenAPI.
- Ambos deben revisar y comprender la entrega, hacer sus propios commits y declarar el uso de IA. No cambiar la autoría para simular participación.
- Verificar `git remote -v`: debe apuntar a `uleam-web-2026-2/web2A-alvarez-perez`.
- Hacer push antes del **jueves 29 de octubre de 2026, 23:59**. Comprobar en GitHub que la hoja y el código aparecen. La presencia local no equivale a entrega.
- Presentarse el **viernes 30 de octubre, 09:00**, preparados antes de que llamen a la pareja. No marcar el ensayo ni el push como hechos sin realizarlos.

## Alcance consciente

Hay autorización por rol, pero no vinculación entre Usuario y Cliente/Profesional: no se afirma «solo sus turnos». Los catálogos se siembran administrativamente. Las dos consultas marcadas `(plan)` en OpenAPI son futuras y hoy responden 404. Tampoco hay notificaciones, cobro, citas a hora exacta ni exclusión automática de dos turnos distintos en atención. El bloqueo de fila sí evita que dos peticiones sobrescriban el estado de un mismo turno.

Referencias de herramientas: [scripts y variables de Bruno](https://docs.usebruno.com/testing/script/javascript-reference), [validador Redocly](https://redocly.com/docs/cli/commands/lint).

IA: se utilizó ChatGPT/Codex para revisar y reorganizar el código, preparar pruebas, contrato, colección y documentación, y comprobar el entorno local. La explicación y la entrega corresponden a los integrantes.
