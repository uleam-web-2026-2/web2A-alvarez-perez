# Despliegue HTTPS de la API de Barbershift

La rama `hito3-despliegue-erick` prepara un servicio Docker en Render. Render termina TLS y reenvía HTTP al contenedor en `PORT`. La API y MCP comparten proceso y dominio, por lo que `/salud` comprueba que dicho proceso responde. La prueba autenticada de GraphQL comprueba además la conexión a la base. La documentación del commit se sirve en `/api.html`.

## Preparar PostgreSQL en Neon

1. Crea una base dedicada para Barbershift. En **Connect**, copia dos URLs directas: una del migrador propietario y otra del usuario restringido. Usa TLS en ambas. Con el controlador pgx de este proyecto se puede usar `sslmode=verify-full&sslrootcert=system&channel_binding=require` con los parámetros que indique Neon.
2. Desde el SQL Editor, como dueño, crea el rol con una contraseña aleatoria y exclusiva. Reemplaza el marcador localmente. Usa SQL, ya que un rol con privilegios elevados no sirve para la API.

   ```sql
   CREATE ROLE barbershift_api LOGIN PASSWORD '<clave_aleatoria>'
     NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
   SELECT pg_has_role('barbershift_api', 'neon_superuser', 'member');
   ```

   La última consulta debe devolver `false`. No reutilices una base compartida: los permisos del migrador revocan privilegios de `PUBLIC` en el esquema `public`.
3. En una terminal local y con la conexión del migrador, ejecuta `go run . -migrar -permisos-api -sin-turnos-demo`. Define `DATABASE_URL` con la URL del dueño y `CLAVE_DEMO_ANA`, `CLAVE_DEMO_LUIS` y `CLAVE_DEMO_EVA` con contraseñas distintas y aleatorias para las cuentas de evaluación. Guarda los secretos solo en tu entorno local. El comando carga el catálogo inicial y las cuentas, sin clientes ni turnos ficticios. No uses `-reset`. Si las cuentas ya existen, migrar conserva sus contraseñas. Comprueba sus credenciales antes de hacer público el servicio.
4. Para ejecutar la API usa únicamente la URL de `barbershift_api`. Conserva la conexión del dueño fuera de Render, para migraciones manuales.

## Configurar Render

Publica primero `hito3-despliegue-erick`. En Render, selecciona esa rama del repositorio y crea un **Web Service** con Docker, o importa el `render.yaml` desde la misma rama. Comprueba la instancia elegida antes de confirmar. El Blueprint fija `/salud` como health check y deja el despliegue automático desactivado. Solo define la API de Barbershift.

| Variable | Valor |
| --- | --- |
| `DATABASE_URL` | URL TLS de Neon con el usuario `barbershift_api`. |
| `CLAVE_FIRMA` | Secreto aleatorio generado para este despliegue, distinto del local. |
| `ORIGENES_PERMITIDOS` | Origen exacto del frontend HTTPS, sin `/` final. Si haces una prueba desde la web local, puedes añadir temporalmente `http://localhost:5173` separado por coma. Retíralo antes de la evaluación pública. |
| `HOST_PUBLICO_MCP` | Dominio exacto asignado a la API, como `barbershift-api.onrender.com`, sin esquema ni puerto. Si Render asigna un sufijo, actualízalo antes de probar MCP. |
| `PROVEEDOR_IA`, `GEMINI_API_KEY`, `GEMINI_MODELO` | Configura estos valores en Render para que la sugerencia use Gemini, o usa las variables `GROQ_API_KEY` y `GROQ_MODELO` con `PROVEEDOR_IA=groq`. |
| `CABECERA_IP`, `PROXIES_CONFIABLES` | Déjalas vacías hasta confirmar que el proxy inmediato sobrescribe `CF-Connecting-IP` y conocer su IP de conexión. Si es un proxy local confiable, usa `CABECERA_IP=CF-Connecting-IP` y los CIDR concretos que observaste, como `127.0.0.1/32,::1/128`. |

Render asigna `PORT`. `PUERTO` se conserva para ejecuciones locales. La API nunca usa el primer valor de `X-Forwarded-For` como identidad. Sin un proxy configurado el límite de acceso se aplica a la IP de conexión. Si el servicio recibe todo desde un mismo proxy, ese límite puede agrupar usuarios. Comprueba el comportamiento en el despliegue antes de la evaluación.

Para dar más margen al modelo en Render configura `TIEMPO_IA_SEGUNDOS=9` y `TIEMPO_ESPERA_SEGUNDOS=12`. Sin `TIEMPO_IA_SEGUNDOS`, la integración conserva los cuatro segundos del entorno local. El registro `motivo=tiempo_agotado` distingue ese caso de un error genérico del proveedor.

## Verificar la versión publicada

1. Abre `https://<dominio>/salud` y `https://<dominio>/api.html`. Deben devolver 200 con certificado válido. Comprueba que el deploy corresponde al commit elegido.
2. Entra a la web con un profesional y abre **Reportes**. Usa las dos consultas de [graphql.md](graphql.md) con un rango en el que existan turnos. Deben responder con `data`; sin JWT espera 401 y con JWT cliente, 403.
3. Configura el asistente con `https://<dominio>/mcp` y `Authorization: Bearer <JWT>` de una cuenta cliente. Verifica que lista cuatro herramientas y que `mis_turnos` devuelve los turnos de esa cuenta. Prueba también el rechazo sin token. Usa la cabecera para evitar que el JWT aparezca en URLs o capturas.
4. Verifica que la web publicada recibe CORS para su origen exacto y que un origen ajeno no lo recibe. Prueba el aviso en vivo por `wss://`. Desde el exterior comprueba que cambiar `X-Forwarded-For` en los intentos de login no evita el 429.

### Evidencia de preparación

`TestAPIHTTPSDetrasDeProxy` prueba HTTPS con un certificado de prueba confiado por el cliente, un proxy inverso y PostgreSQL. Comprueba salud, contrato, CORS, ambos reportes, sesión y roles, handshake y consulta de MCP, y el origen de WebSocket. Eso valida la preparación local. Queda anotar las URLs, región, commit publicado y evidencia de la corrida exterior en Render/Neon.

Documentación de referencia: [Render Web Services](https://render.com/docs/web-services), [Render Blueprint](https://render.com/docs/blueprint-spec), [Neon: conexiones](https://neon.com/docs/connect/connect-from-any-app).
