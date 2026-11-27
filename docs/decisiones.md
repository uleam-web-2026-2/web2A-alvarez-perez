# Decisiones

Una sección por decisión, con este formato exacto. Lo que se evalúa no es la
opción elegida, sino el argumento: por qué esa y qué pasaría con la otra.

## D1 · ¿Quién pone el estado al crear?

**Opciones:** que lo mande quien crea, o que lo ponga siempre el servidor.

**Qué elegimos:** el servidor fija `solicitado` y la hora de solicitud. Desde la semana 10, el DTO de creación ignora el estado enviado y el servicio fija `solicitado`.

**Por qué, en nuestro negocio:** el profesional debe aceptar la solicitud antes de incorporarla a su cola. El cliente no debe crearse un turno en atención ni elegir una hora anterior para adelantar su posición.

**Qué pasaría con la otra opción:** aceptar cualquier estado enviado permitiría saltarse la aceptación y las reglas de atención. El historial dejaría de representar lo ocurrido.

## Semana 4 · D1 · Configuración al arrancar

**Decisión:** `DATABASE_URL` es obligatoria porque contiene la contraseña.
`PUERTO` usa `8083` por defecto y `TIEMPO_ESPERA_SEGUNDOS` usa `5`.

**Por qué:** La conexión a la base no debe inventarse ni apuntar a una base
equivocada. El puerto y el tiempo de espera no son secretos y tienen valores
razonables para que el servidor arranque en la máquina de otra persona.

**Qué descartamos:** No usamos valores por defecto para `DATABASE_URL`, porque
eso ocultaría un error de configuración y podría intentar conectarse con datos
incorrectos.

## Hito 1 · D2 · Visitantes sin cuenta

**Opciones:** exigir un Cliente registrado para cada turno, o admitir visitantes.

**Qué elegimos:** `ClienteID` es opcional. `Turno.cliente` conserva el nombre de la visita y `canal` distingue app y presencial.

**Por qué, en nuestro negocio:** la barbería puede atender a quien llega sin smartphone o sin cuenta. El profesional registra el visitante y comparte la cola ordenada por solicitud.

**Qué pasaría con la otra opción:** se obligaría a registrar una cuenta para una atención presencial. La opción elegida introduce redundancia en el nombre, que documentamos como el nombre usado en esa visita.

## Hito 1 · D3 · Franjas semanales

**Opciones:** guardar solamente una frase con el horario, o añadir franjas estructuradas.

**Qué elegimos:** Horario tiene día y minutos de inicio y fin. `Profesional.horario` conserva un resumen legible.

**Por qué, en nuestro negocio:** un profesional puede trabajar varias franjas. Los enteros permiten comprobar sus límites y preparar una validación automática futura. El catálogo debe mantener el resumen consistente con las franjas.

**Qué pasaría con la otra opción:** interpretar texto libre dificultaría comparar horarios. Este hito muestra las franjas, pero la aceptación según disponibilidad todavía es manual.

## Hito 1 · D4 · Estados terminales y aviso

**Opciones:** permitir cualquier cambio de estado, o validar un ciclo explícito.

**Qué elegimos:** finalizar y cancelar cierran la visita. Solo se cancela antes de iniciar atención. La API registra la fecha del aviso al entrar en `avisado`.

**Por qué, en nuestro negocio:** una atención terminada no debe volver a la cola ni confundirse con otra visita. El profesional comunica el aviso y confirma presencia manualmente.

**Qué pasaría con la otra opción:** reabrir turnos alteraría el historial. Enviar mensajes automáticos requeriría otra integración, que no está implementada en el hito.

## Hito 1 · D5 · Una instalación por barbería

**Opciones:** compartir una base entre establecimientos, o desplegar una instalación por barbería al inicio.

**Qué elegimos:** una instalación y una base por establecimiento. La suscripción y su cobro se administran fuera del sistema.

**Por qué, en nuestro negocio:** limita el alcance inicial y evita mezclar colas de locales distintos sin un modelo de separación. En Hito 2 la demo implementa JWT y permisos por rol, con datos ficticios; la propiedad individual queda pendiente.

**Qué pasaría con la otra opción:** sería necesario añadir la entidad Barbería y comprobar su alcance en todas las consultas, además de autenticación y autorización. La solución elegida aumenta el trabajo de despliegue si crece el número de locales.

## Semana 7 · D1 · Qué nivel lleva cada ruta

| Ruta | Nivel | Por qué |
| --- | --- | --- |
| `POST /login` | Pública | Es la puerta para obtener el token que identifica al cliente o profesional. |
| `GET /profesionales` | Pública | Los visitantes necesitan conocer profesionales y horarios antes de solicitar un turno. |
| `GET /turnos` y `GET /turnos/{id}` | Con sesión | La cola y el detalle contienen nombres de clientes y solo deben consultarse por usuarios identificados. |
| `POST /turnos` | Con sesión | Un cliente solicita su turno y un profesional puede registrar una visita presencial; ambos casos requieren identidad. |
| `PUT /turnos/{id}` y `DELETE /turnos/{id}` | Con sesión | Cliente y profesional pueden corregir o retirar una solicitud según las reglas del negocio. |
| `PATCH /turnos/{id}` | Solo profesional | Solo el rol profesional puede aceptar, avisar, iniciar, finalizar o cancelar. No se comprueba aún la asignación individual. |

## Semana 7 · D2 · La ruta de un solo rol

**Decisión:** `PATCH /turnos/{id}` es exclusiva del rol `profesional`.

**Por qué:** el profesional verifica la jornada, la presencia del cliente y el avance real del servicio. Un cliente puede solicitar o borrar una solicitud; la cancelación mediante PATCH exige profesional. No debe marcar una atención como iniciada o finalizada ni alterar el orden de la cola.

**Qué descartamos:** permitir que ambos roles cambien el estado. Eso permitiría que un cliente confirme una atención inexistente o la finalice antes de recibir el servicio; una futura excepción de cancelación del cliente se agregará como permiso específico.

## Semana 7 · D3 · La transición prohibida

**Transición:** de `finalizado` a `en_cola`.

**Por qué el negocio no la permite:** una atención finalizada ya representa una visita cerrada. Reabrirla mezclaría el historial y el orden de llegada; si el cliente necesita otra atención se crea un turno nuevo.

**Qué responde y dónde se valida:** responde `422` con código `transicion_prohibida` y el mensaje `De finalizado no se puede pasar a en_cola`. La tabla `siguientes` y `transicionPermitida` viven en `internal/turnos/estado.go`; `Servicio.CambiarEstado` aplica la regla sin depender de HTTP.


## Semana 8 · estructura

**Elección:** capas por responsabilidad dentro del paquete `internal/turnos`.
No añadimos carpetas anidadas para cada capa: los archivos hacen visible la separación
sin multiplicar paquetes para una sola entidad principal.

| Carpeta / archivo | Responsabilidad |
|---|---|
| `main.go` | Configuración, conexión, migración, semillas y arranque HTTP. |
| `internal/servidor/servidor.go` | Compone el router real, el login y las dependencias. La integración usa esta misma función. |
| `internal/turnos/rutas.go` | Registro de rutas, sesión obligatoria y rol profesional para PATCH. |
| `internal/turnos/manejadores.go` | Parámetros/JSON, llamada al servicio y respuesta HTTP; no importa GORM. |
| `internal/turnos/servicio.go` | Validaciones, creación, corrección y cambio de estado; depende de la interfaz Repositorio, no de HTTP. |
| `internal/turnos/estado.go` | Única tabla de transiciones, compartida por API y pruebas; sin HTTP ni GORM. |
| `internal/turnos/repositorio.go` | Interfaz Repositorio y adaptador GORM: consultas, contexto y transacciones PostgreSQL. |
| `internal/turnos/modelos.go`, `errores.go` | Entidades y errores de negocio. Los tags GORM se conservan por sencillez. |
| `internal/sesion` | Cuentas, bcrypt, JWT y guardias. No se expone CRUD de usuarios. |
| `internal/respuesta`, `internal/middleware` | Entrada/salida HTTP, registro y recuperación. |

**Flujo:** HTTP → manejador → servicio → repositorio → PostgreSQL. El manejador
convierte ErrorRegla en 422 y ErrNoEncontrado en 404; el negocio no elige códigos HTTP.

**Por qué:** permite cambiar la forma de guardar sin reescribir rutas ni reglas.
Para otra base se sustituye el adaptador y se ajustan conexión/migraciones. Los modelos
aún tienen tags GORM; no afirmamos independencia absoluta del ORM. Una estructura
con más paquetes sería razonable al crecer, pero hoy añade navegación sin otra entidad
de negocio con operaciones completas.

**Correcciones al separar:** se eliminó la duplicación de transiciones; PATCH y sus
pruebas usan la misma tabla. Repetir el estado actual se rechaza. PUT ya no exige un
estado que después ignora: solo recibe nombre/servicio y solo antes de atender.
El repositorio bloquea el turno con SELECT FOR UPDATE antes de validar y guardar;
dos aceptaciones simultáneas producen un 200 y un 422. El borrado usa el mismo criterio
atómico. La semilla de usuarios no sobrescribe cuentas existentes al reiniciar.

**Comprobación:** pruebas HTTP sobre el router real para todas las rutas protegidas;
prueba PostgreSQL de login, roles, CRUD, estados y concurrencia, en esquema aislado;
colección Bruno 0–6 y validador OpenAPI. Ver `docs/hito2_capturas` para resultados.

**Alcance:** los permisos actuales se aplican por rol, no por propiedad del turno.
Login/guardias mantienen el formato del taller, documentado explícitamente. Las consultas
de clientes y horarios marcadas `(plan)` no se implementan antes del hito. El bloqueo
de fila no impide dos atenciones simultáneas en turnos diferentes: esa regla sigue manual.

**IA:** ChatGPT/Codex ayudó a reorganizar, corregir, documentar y verificar estos cambios.
Cada integrante debe revisarlos, explicarlos y registrar sus propios commits con la declaración.

## Semana 10 · transacciones

### D1 · El caso

Las operaciones públicas actuales de turnos modifican una sola fila. La semilla
inicial sí inserta profesionales, horarios, clientes y turnos en una transacción,
pero no es un caso de uso público de cobro. Por eso razonamos el ejemplo
`ConfirmarYCobrar`: confirmar la reserva y crear el pago deben quedar juntos;
si la segunda escritura falla, confirmar sin pago dejaría información incoherente.
Si Barbershift creciera para cobrar al finalizar una atención, finalizar el turno
y registrar su pago necesitaría la misma garantía.

### D2 · Opciones que consideramos

1. Dejar `Guardar` y `CrearPago` separados como en el ejemplo. El servicio no
   depende de GORM y admite falsos, pero falla la atomicidad: el primer cambio
   puede persistir si el segundo falla.
2. Definir en el repositorio una operación de negocio atómica, por ejemplo
   `ConfirmarYCobrar`, que valide el estado bajo bloqueo y realice ambas
   escrituras en una transacción del adaptador. El servicio depende solo de
   la interfaz y un falso puede simular éxito o fallo sin base de datos.

### D3 · La que elegimos y por qué

Elegiríamos la segunda para un cobro futuro: el repositorio controla el inicio,
la confirmación y el rollback de ambas escrituras. La comprobación del estado
debe hacerse con bloqueo dentro de esa misma transacción para evitar cobros
duplicados concurrentes. La regla de transición puede seguir siendo código de
negocio llamado desde una función de validación compartida. El contrato HTTP
actual y los manejadores no cambiarían por esta decisión de almacenamiento.

### D4 · La que descartamos y por qué

Descartamos dos llamadas independientes al repositorio: devolver un error no
revierte una confirmación ya guardada. También descartamos pasar `*gorm.DB` o
`*sql.Tx` al servicio, porque lo acoplaría a un adaptador y dificultaría las
pruebas con un repositorio falso.

### D5 · Con sqlc

El adaptador GORM usaría `db.Transaction`; el de sqlc abriría una transacción
con `BeginTx`, pasaría `tx` a `Queries.WithTx` y ejecutaría ahí las dos
consultas. Confirmaría solo si ambas funcionan y, ante cualquier error, haría
rollback. Cada adaptador usa su propia transacción; no se mezclan herramientas.
El servicio y las pruebas con falso seguirían usando la misma interfaz. Se
necesitaría además una prueba PostgreSQL por adaptador que fuerce un fallo
en el segundo paso y compruebe que ninguna escritura quedó guardada.
El repositorio sqlc actual ya usa ese patrón para bloquear, validar y guardar
un turno, pero todavía no implementa cobros ni dos escrituras de negocio.

### D6 · Archivos

Para este razonamiento se actualizó `docs/decisiones.md`; no se añadieron
modelos, rutas ni pagos. `servicio.go` y los manejadores no cambian por el
reto de transacciones. Las consultas existentes y su adaptador están en
`db/consultas.sql` e `internal/turnos/repositorio_sqlc.go`.


## Semana 11 · el contenedor

Evidencias obtenidas el 12 de noviembre de 2026 en Windows, en el equipo de Erick, con ayuda de Codex.

### D1 · Qué entra en la imagen

La etapa `compilacion` incluye Go 1.27, las dependencias y el código; compila con `CGO_ENABLED=0`. La imagen final contiene distroless y `/servidor`, y ejecuta como `65532`. `imagenes.txt` registró 1,64 GB de uso en disco para compilación y 38,9 MB para la final (contenido: 391 MB y 11,7 MB). Son las dos medidas distintas que muestra Docker; `tamano_bytes.txt` conserva el tamaño de contenido en bytes.

Sin `.dockerignore`, `.env` llegaría al contexto y a `/src` en la etapa de compilación, aunque este Dockerfile no lo copiaría a la etapa final, que solo recibe `/servidor`. Excluirlo protege también la etapa intermedia y su caché. Excluimos Git, variables locales, herramientas Node, binarios y evidencias innecesarias; `.env.example` sí entra como plantilla sin secretos.

### D2 · Dónde está la base, vista desde el contenedor

La prueba inicial con `localhost:5433` falló porque buscaba PostgreSQL dentro del contenedor de la API. Para la ejecución independiente usamos `host.docker.internal:5433`, el puerto publicado en Windows por la base aislada `barbershift-s11-base`. Tanto `go run` como la imagen consultaron esa misma base, con variables equivalentes. No usamos ni borramos las bases de Hito 1/Hito 2. En otro servidor habría que usar la dirección real del servicio de base de datos; Compose permite sustituir este acceso a través del anfitrión por el nombre del servicio y su puerto interno.

### D3 · Los puertos

Usamos `-p 127.0.0.1:8083:8083`: el primer 8083 es el puerto de Windows al que llama Bruno; el segundo es el del contenedor y coincide con `PUERTO=8083`. El prefijo limita la publicación a esta máquina. Si el número de la derecha no coincide con el puerto del servidor, no se alcanza la API; el de la izquierda puede cambiar si se ajusta la dirección en Bruno. Detuvimos `go run` antes de publicar ese mismo puerto.

### D4 · La hora

Para el mismo turno `1`, Windows devolvió `hora_solicitud: 2026-11-12T20:27:59.669238-05:00` y distroless devolvió `2026-11-13T01:27:59.669238Z`. Son el mismo instante: el desplazamiento `-05:00` equivale a sumar cinco horas para expresarlo en UTC (`Z`), incluso pasando al día siguiente. Se compararon como fechas con zona y resultaron iguales. La lectura de PostgreSQL y la zona local del proceso explican la representación distinta: distroless usa UTC; Windows estaba en UTC-5. No cambió el registro.

Decidimos conservar los instantes con zona y convertir a `America/Guayaquil` al presentarlos al usuario. No modificamos el código Go ni desplazamos artificialmente las fechas almacenadas. Para la cola de la barbería, ordenar o comparar cadenas sin interpretar su zona podría mostrar horas equivocadas. Las respuestas completas están en `docs/taller11/peticiones.md`.

## Semana 11 · reto: la API y la base, juntas

### D5 · Cómo encuentra la API a la base

`DATABASE_URL` usa `host=db port=5432`: Compose registra el nombre del servicio en su red. 5432 es el puerto del servidor PostgreSQL dentro de esa red. El 5433 era un puerto publicado en Windows y no interviene en esta comunicación. No usamos `host.docker.internal`.

### D6 · El orden de arranque

La primera ejecución desde una base vacía pasó. La API esperó a que el `healthcheck` de PostgreSQL estuviera sano mediante `depends_on: condition: service_healthy`. El chequeo usa TCP (`-h 127.0.0.1`) para no confundir el servidor temporal que inicializa PostgreSQL por socket con el servidor final listo. Se verificaron tres arranques consecutivos con volumen nuevo; el detalle real está en `arranques_limpios.txt`. No se inventó un fallo previo: el orden se configuró antes de la primera prueba.

Las claves de demostración también deben existir para la primera siembra; se reciben del entorno. Las cuentas ya creadas conservan sus claves, por lo que cambiar las variables no cambia esas cuentas.

### D7 · Dónde quedan los datos

El volumen `datos_taller11` monta `/var/lib/postgresql/data`; Compose lo separa mediante el proyecto `barbershift-taller11`. `docker compose down` retira contenedores y red pero conserva ese volumen. Creamos un turno marcador y verificamos su mismo ID, servicio y cantidad total de turnos después de `down` y `up`. La evidencia está en `persistencia.txt`. `down -v` sí borra el volumen y sus registros; solo se utilizó en la base nueva de este taller durante las tres pruebas, nunca en las bases anteriores.

### D8 · Los secretos

`compose.yaml` recibe las contraseñas y claves desde variables locales en `.env` y falla con un mensaje claro si faltan. No contiene contraseñas literales. `.gitignore` y `.dockerignore` excluyen los archivos `.env` y `.env.*`, salvo `.env.example`, que solo declara nombres y marcadores. El paquete de entrega tampoco incluye archivos de variables reales. La API recibe su conexión interna desde Compose; el `DATABASE_URL` del `.env` habitual no se reemplaza.

### D9 · Lo que se publica en la máquina

Solo se publica la API en `127.0.0.1:8083` (o `PUERTO` si se cambia). PostgreSQL no publica puertos del anfitrión; por eso no colisiona con la base de semanas anteriores ni con PostgreSQL instalado en Windows. Para consultas administrativas usamos `docker compose exec db psql -U USUARIO -d BASE` con los nombres de nuestra configuración local. El servidor conserva su usuario no privilegiado definido en el Dockerfile.

Referencias utilizadas: [orden de arranque de Compose](https://docs.docker.com/compose/how-tos/startup-order/) y [red y nombres de servicios](https://docs.docker.com/compose/how-tos/networking/).

## Semana 12 · la seguridad de la API

### D1 · Lo que encontramos y cerramos

La búsqueda inicial produjo 26 coincidencias; todas están revisadas en `docs/taller12/auditoria.md`. Los filtros GORM usan `?`, los identificadores llegan como `uint` y sqlc utiliza consultas constantes con `$1` a `$5`. Las cadenas de ordenación son constantes. No encontramos concatenación de texto del cliente en SQL y no inventamos una consulta vulnerable para corregirla. El filtro normal devolvió datos; el payload recibió 422 y el ID malicioso 400. Una prueba adicional llama al repositorio directamente y comprueba que el payload no devuelve ninguna fila.

Los permisos de turnos siguen siendo por rol, no por propietario del registro. La separación por usuario queda fuera de este taller y debe considerarse para el hito 3.


### D2 · El origen que puede leer nuestras respuestas

Se permite exclusivamente `http://localhost:5173`, el origen previsto para el frontend local que aún no existe. No usamos `*`; localhost y 127.0.0.1 son orígenes distintos. CORS es el primer middleware del router real (`internal/servidor`), antes del guardia, para resolver OPTIONS sin token. Permitimos todos los métodos de la API y Authorization/Content-Type.

El preflight permitido respondió 200 con Access-Control-Allow-Origin; el ajeno también respondió 200, pero sin esa cabecera. curl desde malo.example pudo cambiar un turno nuevo a en_cola con el JWT profesional: CORS controla lo que un navegador permite leer, no reemplaza autenticación, rol ni validación. Al publicar el frontend se deberá sustituir/agregar su origen HTTPS exacto mediante revisión de configuración.

### D3 · El límite del login

Elegimos cinco solicitudes por minuto por IP de conexión para una sola instancia de demostración. Se cuentan también los accesos correctos; el tope permite los dos logins de la colección y frena la ráfaga de contraseñas antes de bcrypt. Solo envuelve POST /login con r.With: los turnos siguen pasando por sus guardias y reglas normales. El contador es una ventana deslizante en memoria; reiniciar el proceso lo vacía y varias instancias no compartirían la cuenta.

En la ráfaga real, las primeras cinco peticiones devolvieron 401 y las peticiones 6 y 7 devolvieron 429, ambas con Retry-After: 60. Tras reiniciar el proceso, Bruno volvió a producir 401/200/200/403/200/422; la preparación también dio 201. logs_seis.txt conserva todo el registro, incluidos los logins y las peticiones preparatorias. El contrato documenta 429 como text/plain, que es la respuesta real del middleware.

### D4 · Detrás de un proxy

ClientIPFromRemoteAddr toma la IP de la conexión TCP. porIP la lee del contexto y CanonicalizeIP normaliza IPv4/IPv6 y agrupa IPv6 por /64. No usamos X-Forwarded-For ni X-Real-IP del cliente: una prueba varía esas cabeceras y los puertos y confirma que no renuevan la cuota; la representación IPv4 mapeada a IPv6 tampoco la evade. Una IP distinta sí dispone de otra cuota.

Detrás de un proxy o del NAT de Docker, la conexión puede mostrar la IP de ese intermediario y varios usuarios compartirían el límite. Antes de desplegar habría que definir qué proxies son confiables, filtrar el acceso directo y elegir un resolvedor acorde; aceptar cualquier X-Forwarded-For permitiría eludir la cuota. El límite local no constituye por sí solo una defensa distribuida.

## Semana 12 · reto: mínimo privilegio en la base

### D5 · Con qué usuario se conecta la API

`barbershift_api` es un rol LOGIN sin SUPERUSER, CREATEDB, CREATEROLE, REPLICATION, BYPASSRLS ni pertenencia a roles administrativos. No es dueño de ninguna tabla ni de la base. Solo tiene CONNECT a la base, USAGE al esquema public, SELECT sobre profesionals/horarios/clientes/usuarios y SELECT/INSERT/UPDATE/DELETE sobre turnos. Para generar el ID al crear turnos tiene USAGE en turnos_id_seq; no recibe permisos sobre las otras secuencias. Los catálogos y usuarios se crean en la siembra, por eso durante las peticiones solo necesitan lectura. Ni CREATE de esquema ni TEMP ni TRUNCATE son necesarios.

Las seis peticiones conservaron 401/200/200/403/200/422. DROP TABLE turnos respondió `must be owner of table turnos`, y el ensayo terminó con ROLLBACK. Tampoco pudo cambiar usuarios ni crear tablas. Las pruebas por TCP comprobaron current_user y session_user; no se infirió el rol solo del archivo de configuración. Las salidas están en docs/taller12/reto_*.txt.

### D6 · Quién crea y cambia las tablas

El usuario de POSTGRES_USER (s12_migrador en la prueba) crea el esquema mediante el servicio migrar y es su dueño. Conserva los privilegios administrativos de la imagen PostgreSQL y su conexión solo se entrega al proceso de migración, no a la API. Tras la salud de db, `/servidor -migrar -permisos-api` ejecuta AutoMigrate, semillas y permisos en una transacción; api depende de su terminación exitosa. No basta con esperar a que PostgreSQL responda si aún faltan tablas. El script de inicialización crea barbershift_api únicamente sobre un volumen vacío.

El arranque normal no migra ni siembra. Si cambia un modelo, iniciar solo API no actualiza la base: hay que ejecutar la migración con el dueño antes. Conservar -reset exige -migrar explícito; no se usó contra los datos anteriores. La configuración de Hito 2 sigue siendo una demostración administrativa separada. El esquema parcial para sqlc no reemplaza las tablas creadas por GORM.

### D7 · Lo que esto no frena

Una inyección con la cuenta de la API todavía podría leer las tablas concedidas (incluidos hashes de usuarios) y crear, alterar o borrar filas de turnos. No podría borrar tablas, modificar usuarios, administrar roles ni crear tablas. Por eso el mínimo privilegio complementa la parametrización, la validación, JWT y los permisos por rol; no los sustituye. Los límites por propietario y la protección de secretos siguen siendo responsabilidades independientes.

Referencias: [GRANT PostgreSQL 16](https://www.postgresql.org/docs/16/sql-grant.html), [CREATE ROLE](https://www.postgresql.org/docs/16/sql-createrole.html) y [orden de arranque de Compose](https://docs.docker.com/compose/how-tos/startup-order/).

Validación del conjunto S12: CORS, ráfaga, colección completa con el usuario restringido, arranque después de down -v sobre el volumen descartable de esta tarea y go test -race ./... con PostgreSQL. Salidas en docs/taller12; realizadas en el equipo de Erick, con Codex. Los commits de integración del compañero deben declarar su intervención y cualquier verificación adicional sin atribuirle estas ejecuciones.

Referencias de las defensas: [httprate](https://github.com/go-chi/httprate), [resolución de IP de chi](https://pkg.go.dev/github.com/go-chi/chi/v5/middleware) y [CORS de chi](https://github.com/go-chi/cors).

## Semana 13 · los avisos en tiempo real

### D1 · Por qué WebSocket y no SSE ni sondeo

Barbershift avisa a la persona que creó un turno cuando cambia su estado, desde
el servidor hacia el cliente. El sondeo dejaría un retraso de hasta el intervalo
elegido y repetiría consultas aunque nada cambiara. SSE bastaría para este flujo
unidireccional, pero el hito exige WebSocket y también se contempla un cliente
móvil o de escritorio. A cambio mantenemos conexiones y memoria por usuario,
revisamos origen y sesión y debemos tratar conexiones lentas o interrumpidas.

### D2 · Quién recibe cada aviso

La llave de `Avisos` es el ID de usuario del JWT. El manejador de creación toma
ese mismo ID de la sesión y lo guarda en `Turno.UsuarioID`; no usa el nombre de
la visita como identidad ni acepta un dueño del cuerpo. Tras confirmar el cambio
de estado, el servicio avisa a ese ID. Cada conexión tiene un canal acotado: si
está lleno se pierde el aviso. El mapa vive en memoria, de modo que dos copias
de la API no comparten avisos; haría falta un mecanismo compartido para eso.
Los turnos anteriores sin dueño no generan avisos individuales.

### D3 · El token en la dirección

La API del navegador no permite poner `Authorization` en el constructor
WebSocket. `/ws` queda fuera del guardia de cabecera y valida el JWT antes de
aceptar la conexión. El origen restringe qué página web puede conectarse, pero
no reemplaza la sesión: un cliente no navegador puede elegir sus cabeceras.
`middleware.Registro` escribe `r.URL.Path`, no la consulta; otros proxies o
registros podrían guardar el token de la URL. No se suben tokens a Git. La
sesión se valida al conectar; si vence después, la conexión actual no se cierra
automáticamente. Para producción habría que definir su cierre o renovación.

## Semana 13 · reto: lo nuevo, al negocio

### D4 · Cómo sabe a quién avisar

Cada conexión se registra con el ID y el rol del JWT verificado. Cuando se
guarda un turno, el servicio emite un evento de negocio con el ID del creador,
sin decidir qué rol lo recibe. El adaptador `Avisos` elige las conexiones del
rol profesional y excluye todas las del creador, incluso si este es profesional;
no envía el aviso al rol cliente para que lo filtre. Como el rol queda asociado
al conectar, un cambio de rol no se refleja en esa conexión hasta volver a
conectar; en producción se necesitaría invalidación o revalidación explícita.
