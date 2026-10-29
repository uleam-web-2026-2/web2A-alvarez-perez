# Hito 1 · Ficha del negocio

**Pareja:** Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue  
**Paralelo:**  A  
**Producto:** Barbershift  
**Mercado inicial:** Barberías de Manta, Ecuador.  
**Negocio en una línea:** Ofrecemos a barberías una aplicación mediante suscripción mensual por establecimiento para mostrar profesionales y horarios, organizar sus colas y comunicar a sus clientes el avance de su turno.

**Modelo de cobro:** la barbería paga por el uso, mantenimiento y actualizaciones. El cliente final no paga por entrar en la cola. El precio se fijará con un piloto comercial; no hay una tarifa ni ingresos propios validados. La rentabilidad depende de que las mensualidades cubran alojamiento, soporte y captación, y de que las barberías renueven.

**Alcance del producto:** una instalación y una base de datos por barbería en esta primera versión. El catálogo de profesionales y clientes registrados se carga administrativamente. Los servicios y especialidades son descripciones, no catálogos con precios. La gestión comercial de las suscripciones se lleva fuera de la aplicación. Se contemplan clientes registrados y visitantes. No se ofrecen reservas a una hora exacta: la cola conserva el orden de solicitud. El Hito 2 implementa el servidor con JWT y permisos por rol; las pantallas siguen siendo bocetos y el aviso automático queda para una etapa posterior.

## 1. Negocio de referencia

Nuestro referente es el negocio de aplicaciones de Will Baker, presentado por Starter Story en el episodio «The Lazy Method: How I Build $10K/Month Apps». Sus productos son Glowly, orientado a personas interesadas en su apariencia facial, y Overload, dirigido a quienes registran entrenamientos para desarrollar musculatura. Ofrece funciones digitales mediante suscripciones dentro de las aplicaciones. En la entrevista, Baker declara ingresos mensuales aproximados de USD 10.000 para Glowly y USD 800 para Overload. Estas cifras corresponden a lo declarado por el fundador, no a una previsión de ingresos de nuestro proyecto.

Su enfoque consiste en mejorar ideas con demanda existente, concentrarse en una función fácil de mostrar y captar usuarios mediante anuncios pagados. Tomamos como referencia ese enfoque de desarrollo y comercialización. Nuestra adaptación se dirige a barberías: cada establecimiento pagará una suscripción mensual por el uso del sistema, mantenimiento y actualizaciones. Sus profesionales y clientes utilizarán la aplicación para organizar la atención. El precio se definirá después de validar la disposición de las barberías a pagar.

**Enlace:** [Starter Story: The Lazy Method: How I Build $10K/Month Apps](https://www.starterstory.com/stories/the-lazy-method-how-i-build-10k-month-apps), publicado el 12 de agosto de 2026. El desglose de las aplicaciones y sus ingresos aparece en el segmento «Business breakdown», desde 01:24.

## 2. Caso de contraste

Vaniday ofrecía una plataforma para buscar establecimientos de belleza y reservar servicios. Es comparable porque conectaba a clientes con profesionales y digitalizaba su atención. Su primera etapa terminó con un cierre anunciado en diciembre de 2019. La propia revista de Vaniday documenta ese cierre y el relanzamiento de 2020; por eso analizamos el fracaso de aquella etapa, sin afirmar que la marca desapareció definitivamente.

Nuestra hipótesis es que sostener una plataforma en varios mercados exige gastos de captación y operación que pueden superar el margen de las reservas. Es una hipótesis de la pareja, no una causa demostrada por el cierre. Para Barbershift proponemos empezar en Manta, vender una herramienta de uso cotidiano a barberías y cobrar una mensualidad por establecimiento. Antes de expandirnos mediremos renovaciones y costo de soporte. La suscripción tampoco garantiza éxito: una barbería puede cancelar si no percibe utilidad.

**Fuente:** [Vaniday, «Second time lucky? Vaniday relaunches», 3 de julio de 2020](https://magazine.vaniday.com/second-time-lucky-vaniday-relaunches/). [Noticia del cierre, con actualización sobre el relanzamiento](https://vulcanpost.com/683922/vaniday-shuts-down-in-singapore/).

## 3. Adaptación al Ecuador

Las estadísticas siguientes son nacionales. Orientan el piloto en Manta; no representan una encuesta a las barberías de esa ciudad.

1. **Acceso a internet incompleto.** En julio de 2025, el 71,3 % de los hogares ecuatorianos tenía acceso a internet. Para el piloto en Manta no podemos exigir que toda incorporación a la cola se haga desde casa. El profesional podrá registrar al visitante en el local y colocarlo en la misma cola, sin prioridad sobre quienes usen la aplicación. **Efecto en el modelo:** `Turno.canal` distingue `app` y `presencial`; `cliente_id` es opcional y `cliente` guarda el nombre necesario para atender al visitante. El servidor sí requiere conexión; no se declara funcionamiento sin internet. [INEC, TIC 2025](https://www.ecuadorencifras.gob.ec/tecnologias-de-la-informacion-y-comunicacion-tic/).
2. **No todos disponen de teléfono inteligente.** El mismo informe registra un 59,3 % de personas de cinco años y más con smartphone activado. No equivale al porcentaje entre adultos de Manta, pero impide asumir acceso universal. El servicio se plantea como web y mantiene atención presencial. Si el cliente no puede consultar el estado, el profesional comunica el aviso presencialmente o por llamada y registra `avisado_en`. **Efecto:** recibir un aviso no exige una notificación push ni instalar una aplicación nativa. La comunicación automática no está implementada en este hito. [INEC, definición del indicador](https://www.ecuadorencifras.gob.ec/tecnologias-de-la-informacion-y-comunicacion-tic/).
3. **Diversidad de medios de pago.** El BCE describe efectivo, tarjetas, transferencias y billeteras como alternativas disponibles en Ecuador. En el piloto no condicionaremos la entrada a la cola a poseer una tarjeta. El servicio de barbería se paga directamente al local con sus medios habituales; la suscripción de Barbershift puede abonarse por transferencia y verificarse administrativamente. **Efecto:** `Turno` no tiene un estado «pagado» ni depende de una pasarela. La cobranza de suscripciones queda fuera del alcance técnico inicial. [BCE, 27 de enero de 2026](https://www.bce.fin.ec/economiatricolor/educacion-financiera-y-monetaria/articulos/efectivo-versus-tarjeta-de-credito-existen-mas-de-dos-opciones-para-pagar-tus-cuentas/).

**Qué cambió en el modelo por estas restricciones:** incorporamos el canal de ingreso y permitimos turnos de visitantes sin registro previo. Conservamos el nombre en cada turno. El profesional puede registrar y avisar a personas que no usan la aplicación, sin cambiar el orden de la cola. Estas decisiones se validarán en el piloto de Manta.

## 4. Modelo de datos

El negocio tiene cuatro entidades. En Hito 2 se agrega la tabla de acceso Usuario, independiente de Cliente y Profesional; no tiene registro ni CRUD público. Las tablas muestran atributos persistentes; las colecciones `Horarios` y `Turnos` de los structs expresan las relaciones y no son columnas adicionales. `Profesional.horario` es el resumen legible y debe mantenerse consistente con sus franjas `Horario` cuando se administre el catálogo.

### Entidad: Profesional

| Atributo | Tipo | Obligatorio | Ejemplo |
|---|---|---|---|
| id | número entero | sí | 1 |
| nombre | texto | sí | Carlos |
| especialidades | texto | sí | Fade y barba |
| horario | texto | sí | Lunes a sábado, 10:00 a 18:00 |

### Entidad: Horario

| Atributo | Tipo | Obligatorio | Ejemplo |
|---|---|---|---|
| id | número entero | sí | 1 |
| profesional_id | referencia a Profesional | sí | 1 |
| dia_semana | uno de: 0, 1, 2, 3, 4, 5, 6 | sí | 1 (lunes) |
| inicio_minuto | número entero | sí | 600 (10:00) |
| fin_minuto | número entero | sí | 1080 (18:00) |

### Entidad: Cliente

| Atributo | Tipo | Obligatorio | Ejemplo |
|---|---|---|---|
| id | número entero | sí | 1 |
| nombre | texto | sí | Cliente de prueba 1 |
| telefono | texto | no | Sin registrar |

### Entidad: Turno

| Atributo | Tipo | Obligatorio | Ejemplo |
|---|---|---|---|
| id | número entero | sí | 1 |
| profesional_id | referencia a Profesional | sí | 1 |
| cliente_id | referencia a Cliente | no | 1, o null para visitante |
| cliente | texto | sí | Cliente de prueba 1 |
| servicio | texto | sí | Corte fade |
| estado | uno de: solicitado, en_cola, avisado, en_atencion, finalizado, cancelado | sí | solicitado |
| canal | uno de: app, presencial | sí | app |
| hora_solicitud | fecha y hora | sí | 2026-09-30T15:00:00Z |
| avisado_en | fecha y hora | no | null hasta avisar |

### Tabla de acceso: Usuario (Hito 2)

| Atributo | Tipo | Uso |
|---|---|---|
| id | entero | Clave primaria; se usa como sub del JWT |
| nombre | texto único | Nombre de acceso |
| rol | texto | cliente o profesional |
| clave_hash | texto | Hash bcrypt; nunca se devuelve en JSON |

Es independiente de Cliente y Profesional. La semilla crea Ana y Luis solo si no
existen; un reinicio no sobrescribe sus credenciales. No hay registro ni CRUD.

### Relaciones

| Entidades | Cardinalidad | Frase |
|---|---|---|
| Profesional - Horario | 1 a 0..N | Un profesional tiene cero o más franjas; cada franja pertenece a un profesional. |
| Profesional - Turno | 1 a 0..N | Un profesional atiende muchos turnos; cada turno elige exactamente un profesional. |
| Cliente - Turno | 0..1 a 0..N | Un cliente registrado puede tener varios turnos; un turno puede pertenecer a un cliente o ser de un visitante. |

### Structs en Go

Los siguientes structs corresponden a `internal/turnos/modelos.go`. Los identificadores los genera la base. El servicio exige nombre de cliente y servicio no vacíos, valida el profesional y el cliente registrado si existe, fija el estado inicial y valida el canal. Las transiciones se verifican con `transicionPermitida`; las restricciones de `Horario` están en GORM/PostgreSQL.

```go
import "time"

type Profesional struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	Nombre         string    `gorm:"not null" json:"nombre"`
	Especialidades string    `gorm:"not null" json:"especialidades"`
	Horario        string    `gorm:"not null" json:"horario"`
	Horarios       []Horario `json:"horarios"`
	Turnos         []Turno   `json:"-"`
}

// Horario almacena una franja semanal; domingo=0, lunes=1, ..., sábado=6.
type Horario struct {
	ID            uint `gorm:"primaryKey" json:"id"`
	ProfesionalID uint `gorm:"not null;index" json:"profesional_id"`
	DiaSemana     int  `gorm:"not null;check:dia_semana >= 0 AND dia_semana <= 6" json:"dia_semana"`
	InicioMinuto  int  `gorm:"not null;check:inicio_minuto >= 0 AND inicio_minuto < 1440" json:"inicio_minuto"`
	FinMinuto     int  `gorm:"not null;check:fin_minuto > inicio_minuto AND fin_minuto <= 1440" json:"fin_minuto"`
}

type Cliente struct {
	ID       uint    `gorm:"primaryKey" json:"id"`
	Nombre   string  `gorm:"not null" json:"nombre"`
	Telefono string  `json:"telefono"`
	Turnos   []Turno `json:"-"`
}

type Turno struct {
	ID            uint       `gorm:"primaryKey" json:"id"`
	ProfesionalID uint       `gorm:"not null;index" json:"profesional_id"`
	ClienteID     *uint      `gorm:"index" json:"cliente_id"`
	Cliente       string     `gorm:"not null" json:"cliente"`
	Servicio      string     `gorm:"not null" json:"servicio"`
	Estado        string     `gorm:"not null;default:solicitado" json:"estado"`
	Canal         string     `gorm:"not null;default:app" json:"canal"`
	HoraSolicitud time.Time  `gorm:"not null" json:"hora_solicitud"`
	AvisadoEn     *time.Time `json:"avisado_en"`
}
```

**Decisión de tipos que tuvimos que pensar:** usamos `time.Time` para la solicitud, con fecha y zona horaria; `*time.Time` para el aviso porque todavía puede no haber ocurrido. `*uint` permite que un visitante no tenga `cliente_id`. El teléfono es texto para conservar prefijos y ceros. Cada franja semanal guarda minutos desde medianoche: 600 representa 10:00 y permite comparar límites sin interpretar frases. Los estados y canales son listas cerradas validadas, aunque Go los represente como `string`.

### Diagrama del modelo completo

```mermaid
erDiagram
    PROFESIONAL ||--o{ HORARIO : dispone
    PROFESIONAL ||--o{ TURNO : atiende
    CLIENTE o|--o{ TURNO : registra
    PROFESIONAL {
        int id PK
        string nombre
        string especialidades
        string horario
    }
    HORARIO {
        int id PK
        int profesional_id FK
        int dia_semana
        int inicio_minuto
        int fin_minuto
    }
    CLIENTE {
        int id PK
        string nombre
        string telefono
    }
    TURNO {
        int id PK
        int profesional_id FK
        int cliente_id FK "opcional"
        string cliente
        string servicio
        string estado
        string canal
        datetime hora_solicitud
        datetime avisado_en "opcional"
    }
```

**Decisión discutible del modelo y por qué la tomamos:** conservamos `Turno.cliente` aun cuando existe `Cliente.nombre`, como el nombre mostrado al registrar esa visita; también permite atender visitantes sin cuenta. A cambio, hay redundancia que debe controlarse. `Horario` sí es entidad porque un profesional puede tener varias franjas semanales; no alcanza una sola frase si después se automatiza la disponibilidad. Servicio y especialidades quedan como texto porque el alcance inicial no administra precios, duración ni un catálogo independiente.

## 5. Máquina de estados

**Entidad con estados:** Turno.

| Estado | Qué significa |
|---|---|
| solicitado **(inicial)** | El servidor recibió la solicitud y el profesional aún debe aceptarla. |
| en_cola | El profesional aceptó la solicitud y el cliente espera. |
| avisado | El profesional comunicó que se aproxima la atención y registró el aviso. |
| en_atencion | El profesional empezó el servicio. |
| finalizado | El servicio terminó; estado terminal. |
| cancelado | El turno se canceló antes de iniciar; estado terminal. |

| De | A | Quién la hace | Condición |
|---|---|---|---|
| Sin turno | solicitado | Cliente o profesional | Profesional existente, nombre y servicio válidos. El servidor fija el estado y la hora. |
| solicitado | en_cola | Profesional (permiso por rol) | Revisa su jornada y acepta la solicitud. |
| en_cola | avisado | Profesional (permiso por rol) | Comunica el aviso al aproximarse la atención. Se registra la hora. |
| avisado | en_atencion | Profesional (permiso por rol) | El cliente está presente y comienza el servicio. |
| en_atencion | finalizado | Profesional (permiso por rol) | Terminó el servicio. |
| solicitado | cancelado | Profesional (permiso actual de Hito 2) | Desiste antes de la aceptación. |
| en_cola | cancelado | Profesional (permiso actual de Hito 2) | Desiste mientras espera. |
| avisado | cancelado | Profesional (permiso actual de Hito 2) | Desiste o no podrá acudir antes de empezar. |

**Transición prohibida y por qué:** de `finalizado` a `en_cola`. Reabrir una atención terminada mezclaría dos visitas y alteraría el historial y el orden de llegada. Se crea un turno nuevo. El servidor responde 422 con `transicion_prohibida` en PATCH; `Servicio.CambiarEstado` aplica `transicionPermitida` de `estado.go`. También prohíbe saltar de solicitado a finalizado, reactivar cancelados y cancelar una atención ya iniciada. Un estado terminal no admite modificaciones. PUT corrige nombre y servicio antes de iniciar atención, sin recibir estado. PATCH rechaza también repetir el estado actual.

**Alcance de la validación:** el servidor comprueba el estado anterior, el siguiente y las reglas de datos; el profesional verifica presencia, disponibilidad y aviso. Todavía no se automatizan esas comprobaciones físicas. JWT identifica la cuenta y su rol; no se comprueba la propiedad del turno. La cola se lista por `hora_solicitud` e `id`; el bloqueo automático para impedir dos atenciones simultáneas queda para una etapa posterior.

### Diagrama de estados

```mermaid
stateDiagram-v2
    [*] --> solicitado : cliente o profesional registra
    solicitado --> en_cola : profesional acepta
    en_cola --> avisado : profesional comunica el aviso
    avisado --> en_atencion : profesional inicia el servicio
    en_atencion --> finalizado : profesional termina
    solicitado --> cancelado : profesional cancela
    en_cola --> cancelado : profesional cancela
    avisado --> cancelado : profesional cancela
    finalizado --> [*]
    cancelado --> [*]
    note right of finalizado
        PROHIBIDO: finalizado a en_cola.
        Una nueva visita requiere otro turno.
    end note
```

## 6. Roles y permisos

En Hito 2 existen autenticación JWT y autorización por rol. La tabla Usuario es
independiente de Cliente/Profesional: no se afirma que cada usuario accede solo a
sus turnos. Los filtros de listado no son controles de propiedad.

| Acción | Cliente | Profesional |
|---|---|---|
| Consultar perfiles y horarios | Sí, también sin sesión | Sí, también sin sesión |
| Crear turnos por app o presenciales | Sí | Sí |
| Consultar turnos | Sí | Sí |
| Corregir nombre/servicio antes de atender | Sí | Sí |
| Aceptar, avisar, iniciar, finalizar o cancelar antes de atender | No (403) | Sí |
| Borrar solicitado o cancelado | Sí | Sí |
| Modificar o borrar finalizado | No | No |

La propiedad individual, el permiso específico de cancelación para el cliente y
la restricción del canal presencial son mejoras futuras, no permisos implementados.

## 7. Mapa de endpoints por rol

Contrato actual: [openapi.yaml](openapi.yaml). Negocio responde con `ok` y `datos`
o `error`; login devuelve `token` y sus guardias `error` como texto. Una lista vacía
responde 200 con `datos: []`. Las pantallas siguen siendo bocetos.

| Endpoint | Acceso | Uso | Respuesta y reglas |
|---|---|---|---|
| POST /login | Público | Iniciar sesión | 200/token; 400 JSON, 401 credenciales, 500 servidor |
| GET /profesionales | Público | Elegir profesional | 200 perfiles con franjas; 500 base |
| POST /turnos | Ambos roles | Solicitar o registrar visitante | 201 solicitado; 400 JSON; 401 sesión; 422 campos/referencias; 500 base |
| GET /turnos | Ambos roles | Cola, con filtros profesional_id/estado | 200 lista ordenada; 400 ID; 401 sesión; 422 estado; 500 base |
| GET /turnos/{id} | Ambos roles | Detalle | 200; 400 ID; 401 sesión; 404 inexistente; 500 base |
| PUT /turnos/{id} | Ambos roles | Corregir nombre/servicio antes de atender | 200; 400 campos/JSON/ID; 401 sesión; 404 inexistente; 422 regla; 500 base |
| PATCH /turnos/{id} | Profesional | Avanzar/cancelar | 200; 400 JSON/ID; 401 sesión; 403 rol; 404 inexistente; 422 transición; 500 base |
| DELETE /turnos/{id} | Ambos roles | Borrar solicitado/cancelado | 200; 400 ID; 401 sesión; 404 inexistente; 422 regla; 500 base |
| GET /clientes (plan) | Con sesión, previsto | Consultar catálogo de clientes | No implementado; hoy 404. Contrato futuro 200/401/404/500 |
| GET /profesionales/{id}/horarios (plan) | Con sesión, previsto | Consultar franjas por profesional | No implementado; hoy 404. Contrato futuro 200/401/404/500 |

Las dos consultas `(plan)` amplían el mapa para el contrato completo del Hito 2;
no agregan código ni CRUD de otras entidades. Usuario solo sirve para login.

### Matriz pantalla × endpoint

| Pantalla prevista | Operaciones |
|---|---|
| Inicio de sesión | POST /login |
| Elegir profesional | GET /profesionales |
| Solicitar turno | GET /profesionales, POST /turnos |
| Cola de atención | GET /profesionales, GET /turnos |
| Detalle del turno | GET, PUT, PATCH y DELETE /turnos/{id} |

Las rutas están en `internal/turnos/rutas.go`; HTTP en `manejadores.go`, negocio en
`servicio.go`/`estado.go`, base en `repositorio.go`. El login se compone en
`internal/servidor/servidor.go`. Los cambios de un mismo turno se serializan con
bloqueo de fila; no se impide automáticamente atender dos turnos diferentes a la vez.

## 8. Declaración de IA

Se utilizó ChatGPT/Codex para investigar y redactar las secciones 1 a 7, proponer el modelo, revisar y ajustar el servidor, ejecutar pruebas y preparar diagramas, boceto, evidencias y presentación. La pareja definió Barbershift, el mercado en Manta y la suscripción mensual; debe revisar y poder explicar todas las decisiones entregadas. Esta declaración debe incluirse también en el cuerpo de los commits correspondientes.
