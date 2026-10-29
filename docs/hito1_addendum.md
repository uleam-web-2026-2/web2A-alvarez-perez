# Hito 1 · Addendum técnico

> Documento histórico de la entrega del Hito 1. Las rutas, permisos, estructura y
> pruebas evolucionaron: para ejecutar y demostrar la versión actual, consultar
> [la guía del Hito 2](hito2_guia.md), [la hoja](hito2_hoja.md) y OpenAPI.
> Las capturas y los conteos de este addendum describen aquella entrega, no la actual.

**Producto:** Barbershift  
**Pareja:** Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue  
**Asignatura y paralelo:** A  
**Mercado:** Manta, Ecuador. Suscripción mensual por barbería.

## A. Estructura del proyecto

```text
.
├── main.go                         Arranque, conexión, migración y registro de rutas.
├── go.mod / go.sum                 Dependencias de Go, Chi, GORM y PostgreSQL.
├── .env.example                   Ejemplo de configuración sin credenciales reales.
├── .gitignore                     Excluye configuración privada y archivos de construcción.
├── compose.hito1.yaml              Entorno local de demostración con Go y PostgreSQL.
├── internal/
│   ├── config/                    Variables de entorno, validación y prueba.
│   ├── middleware/                Registro HTTP y recuperación de errores inesperados.
│   ├── respuesta/                 Envoltura uniforme de éxito y error.
│   └── turnos/
│       ├── modelos.go             Cuatro entidades y reglas de transición.
│       ├── manejadores.go         Seis rutas de negocio, validaciones y consultas.
│       ├── semilla.go             Profesionales, horarios y clientes ficticios.
│       ├── manejadores_test.go    Pruebas HTTP de entrada inválida.
│       └── estados_test.go        Transiciones permitidas y prohibidas.
└── docs/                          Ficha, addendum, presentación, boceto y evidencias.
    └── evidencias/                Salidas originales de pruebas y respuestas HTTP.
```

Los structs, tags GORM/JSON y la justificación de tipos están en la [sección 4 de la ficha](hito1_ficha_del_negocio.md#4-modelo-de-datos). Las rutas se registran en `Manejador.Rutas`, dentro de `manejadores.go`; no existe un archivo separado `rutas.go`. La semilla solo carga profesionales si la tabla está vacía. La demo usa una base independiente. El catálogo se administra fuera de las seis rutas del hito.

## B. Configuración y secretos

| Variable | Para qué sirve | Ejemplo sin datos reales |
|---|---|---|
| DATABASE_URL | Conexión PostgreSQL. Obligatoria; el arranque falla si falta. | `host=localhost port=5432 user=usuario_demo password=CAMBIAR dbname=barbershift sslmode=disable` |
| PUERTO | Puerto HTTP; predeterminado 8083. | `8083` |
| TIEMPO_ESPERA_SEGUNDOS | Tiempo de espera HTTP; entero positivo, predeterminado 5. | `5` |
| TZ | Zona horaria del contenedor de demostración. | `America/Guayaquil` |

**Archivo de ejemplo:** [`.env.example`](../.env.example). `internal/config/config.go` valida la configuración. `.env` y `.env.atras` están excluidos de Git; no deben agregarse manualmente. Las credenciales de `compose.hito1.yaml` son exclusivamente de demostración. La API de esta demo se publica en `127.0.0.1:8083` y PostgreSQL no expone un puerto al equipo anfitrión.

Los documentos y evidencias usan datos ficticios. No se afirma haber auditado todo el historial anterior del repositorio. Antes de publicar, se deben revisar los archivos seleccionados para no incluir configuraciones privadas.

**Arranque con Docker Desktop activo**, desde la raíz:

```powershell
docker compose -f compose.hito1.yaml up -d
docker compose -f compose.hito1.yaml exec -T api go test ./...
curl.exe -i http://localhost:8083/profesionales
```

La primera ejecución descarga imágenes y dependencias. Con Go 1.25 y PostgreSQL propios, copiar `.env.example` a `.env`, completar la conexión local y ejecutar `go run .`. No usar `-reset` con datos que se quieran conservar: elimina tablas.

## C. Pruebas

Se ejecutó `go test ./...` en Go 1.25. Resultado: **20 casos aprobados**, distribuidos en cuatro funciones de prueba, incluidos subcasos. Los manejadores de entrada inválida usan `httptest` y terminan antes de acceder a la base. Las comprobaciones HTTP adicionales sí usaron PostgreSQL.

| Prueba o grupo | Casos | Qué cubre |
|---|---:|---|
| TestCrear / JSON inválido | 1 | Un cuerpo mal formado responde 400. |
| TestCrear / estado inválido | 1 | Un estado desconocido responde 422. |
| TestCrear / profesional obligatorio | 1 | Rechaza una solicitud sin profesional. |
| TestCrear / cliente obligatorio | 1 | Rechaza un nombre vacío. |
| TestCrear / servicio obligatorio | 1 | Rechaza un servicio vacío. |
| TestVerUnoIDInvalido | 1 | Un ID no numérico responde 400. |
| TestTransiciones / avance | 4 | Aceptar, avisar, iniciar y finalizar. |
| TestTransiciones / cancelación | 3 | Cancelar desde solicitado, en_cola y avisado. |
| TestTransiciones / prohibiciones | 4 | No reabre finalizados, no salta al final, no reactiva cancelados ni cancela una atención iniciada. |
| TestTransiciones / otros | 2 | Conserva un estado abierto válido y rechaza estados desconocidos. |
| Prueba de configuración | 1 | Falla cuando falta DATABASE_URL. |
| **Total Go** | **20** | **Todos aprobados.** |

También se aprobaron **20 comprobaciones HTTP** contra la base de demostración: listado, creación, ciclo completo, cancelación y borrado, estados terminales, entradas inválidas y respuestas JSON 404/405. La creación verifica que el servidor controle la hora de solicitud y el estado inicial. Resultado detallado: [verificacion_api.json](evidencias/verificacion_api.json).

**Captura de `go test ./...`:**

![Salida de pruebas Go y resumen HTTP](hito1_pruebas.png)

[Salida original de Go](evidencias/go_test.txt). La imagen presenta la salida real capturada del contenedor en una página de evidencias para facilitar la lectura; no es una captura de una ventana de terminal. Estos resultados no prueban autenticación, notificaciones automáticas ni una interfaz funcional.

## D. Boceto de la pantalla principal

La pantalla del profesional es **Cola de atención**. Consume `GET /turnos?profesional_id=1` y, opcionalmente, agrega `&estado=en_cola`. `GET /profesionales` aporta nombre, especialidades y horarios. El listado ordena por hora de solicitud y, ante empate, por ID.

Muestra orden, cliente, servicio, hora, canal y **estado en una columna visible**. «Ver turno» conduce al detalle previsto para consultar, avanzar o cancelar. «Registrar visitante» permite planificar el ingreso presencial. Una lista vacía se muestra como ausencia de turnos, no como error.

![Boceto de la cola con campos, filtros y estados](hito1_boceto.png)

[Boceto HTML](hito1_boceto.html). Es estático y usa datos ficticios. Los botones no realizan peticiones. La vista del cliente debe limitarse a su turno cuando se implemente autenticación; el filtro por profesional no sustituye ese control.

## E. Diagrama de secuencia del caso de uso principal

**Caso:** solicitar un turno con el profesional elegido. La pantalla es el diseño previsto; las operaciones API y PostgreSQL ya existen. El alta no reserva una hora exacta: queda en `solicitado` hasta que el profesional acepte.

```mermaid
sequenceDiagram
    actor Cliente
    participant Pantalla as Solicitar turno (boceto)
    participant API as Servidor Go / Chi
    participant BD as PostgreSQL
    Cliente->>Pantalla: Consulta profesionales y horarios
    Pantalla->>API: GET /profesionales
    API->>BD: SELECT profesionales y horarios (Preload)
    BD-->>API: Perfiles y franjas semanales
    API-->>Pantalla: 200, ok=true, datos=[...]
    Cliente->>Pantalla: Elige profesional, nombre y servicio
    Pantalla->>API: POST /turnos con profesional_id, cliente, servicio, canal
    API->>API: Valida JSON, campos, canal y estado inicial
    alt Entrada inválida
        API-->>Pantalla: 400 o 422, ok=false, error
        Pantalla-->>Cliente: Muestra la regla que debe corregir
    else Entrada válida
        API->>BD: Consulta profesional y cliente_id si fue enviado
        BD-->>API: Resultado de existencia
        alt Referencia inexistente
            API-->>Pantalla: 422, ok=false, error
            Pantalla-->>Cliente: Solicita corregir la selección
        else Referencias válidas
            API->>API: Fija solicitado, hora del servidor y aviso vacío
            API->>BD: INSERT turno
            BD-->>API: Turno con ID
            API-->>Pantalla: 201, ok=true, datos=turno
            Pantalla-->>Cliente: Muestra solicitud pendiente de aceptación
        end
    end
    Note over API,BD: Un fallo de base responde 500 con la envoltura de error.
```

Luego el profesional consulta la cola y usa `PUT /turnos/{id}` para aceptar. El servidor verifica las transiciones de la [sección 5 de la ficha](hito1_ficha_del_negocio.md#5-máquina-de-estados). La revisión de jornada, presencia y comunicación del aviso es manual en este hito.

## F. Capturas de respuestas

**Caso correcto:** `GET /turnos/1` devuelve HTTP 200 y el turno de prueba.

![Petición real, HTTP 200 y cuerpo del turno](hito1_respuesta_ok.png)

[Salida original de curl](evidencias/respuesta_ok.txt).

**Error de validación:** `GET /turnos?estado=erroneo` devuelve HTTP 422, código `estado_invalido` y mensaje `Estado no válido`.

![Petición real, HTTP 422 y envoltura de error](hito1_respuesta_error.png)

[Salida original de curl](evidencias/respuesta_error.txt). Las imágenes conservan petición, código HTTP y contenido reales; únicamente se formatea el JSON. Se generaron contra el servidor local y la base de demostración.

**Declaración de IA:** se utilizó ChatGPT/Codex para preparar este addendum, el boceto y las evidencias, revisar el código y ejecutar comprobaciones. La pareja debe revisar y explicar los resultados. La declaración general está en la sección 8 de la ficha.
