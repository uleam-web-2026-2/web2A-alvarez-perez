# Hito 1 · Guion de exposición de Barbershift

**Aplicaciones Web II A**  
**Álvarez Montero Ángel Ronny · Cevallos Pérez Erick Josue**

Exposición: viernes 2 de octubre de 2026. Entrega en GitHub: jueves 1 de octubre, hasta las 23:59, hora de Ecuador.

## Organización del tiempo

| Tiempo | Actividad |
|---|---|
| 0:00 a 0:20 | Decir el número de pareja cuando corresponda. El docente abre el PDF y sortea quién empieza. |
| 0:20 a 4:05 | Cinco diapositivas, máximo 45 segundos por cada una. |
| 4:05 a 4:55 | Dos preguntas individuales, unos 25 segundos por respuesta. |
| 4:55 a 5:00 | Registro de notas. |

Ambos integrantes deben hablar. Propuesta para ensayar: quien empiece presenta las diapositivas 1, 3 y 5, y su compañero la 2 y la 4. Los dos deben poder explicar todo el trabajo porque el docente sortea el inicio y elige las preguntas. En cada diapositiva se dice únicamente la frase adaptada, sin leer el recuadro de cumplimiento ni abrir el addendum. No es necesario ocupar los 45 segundos completos.

## Las cinco frases

### 1. El negocio

> Nuestro negocio es Barbershift: vende un sistema de turnos a barberías de Manta y cobra una suscripción mensual. Se basa en The Lazy Method, de Will Baker. Un caso parecido que cerró fue Vaniday, que luego se relanzó, y nuestra hipótesis es que captar usuarios y operar en varios mercados puede costar más que el margen de las reservas.

### 2. Adaptación al Ecuador

> Nuestras restricciones son el acceso incompleto a internet, la falta de smartphone en parte de la población y la diversidad de medios de pago. Las dos primeras cambiaron nuestro modelo: agregamos el canal app o presencial y permitimos un cliente registrado opcional para atender visitantes. La tercera evita exigir tarjeta para entrar a la cola.

### 3. Modelo de datos

> Nuestro modelo tiene cuatro entidades: Profesional, Horario, Cliente y Turno. Un profesional tiene varios horarios y turnos. Un cliente registrado puede tener varios turnos, pero un visitante no necesita cuenta. El diagrama completo y los structs están en el enlace.

### 4. Máquina de estados

> Turno empieza en solicitado, pasa a en_cola cuando el profesional acepta, a avisado cuando comunica el aviso, a en_atencion cuando inicia y termina en finalizado. Antes de iniciar puede cancelarse. No se permite pasar de finalizado a en_cola, porque una nueva visita necesita otro turno para conservar el historial.

### 5. API y pantallas

> Tenemos seis endpoints para cuatro pantallas previstas. El profesional entra por Cola de atención y consume GET /turnos con su filtro. Esta es la respuesta real de GET /turnos?estado=erroneo, con código 422: el servidor rechaza un estado desconocido y devuelve el error estado_invalido. Los roles están diseñados y la autenticación queda pendiente.

## Respuestas a las cinco preguntas publicadas

Estas respuestas sirven para practicar. Cada integrante debe explicarlas con sus propias palabras y sostener la decisión del proyecto.

### ¿De qué depende que su negocio gane dinero? Si eso falla, ¿qué pasa?

Depende de que las barberías renueven la mensualidad y de que el ingreso cubra captación, alojamiento y soporte. Si abandonan el sistema o atenderlas cuesta más que la cuota, perdemos dinero. El piloto en Manta debe medir uso, renovaciones y costo de soporte antes de fijar el precio. Las cifras de Will Baker son autodeclaradas y no pronostican nuestros ingresos.

Apoyo: [referente](hito1_ficha_del_negocio.md#1-negocio-de-referencia) y [contraste](hito1_ficha_del_negocio.md#2-caso-de-contraste).

### Por la restricción local elegida, ¿qué cambió en su modelo y por qué?

El acceso incompleto a internet y a smartphones nos llevó a permitir ingreso presencial. Agregamos `Turno.canal` y dejamos `cliente_id` opcional. Así el profesional registra a un visitante con su nombre en la misma cola, sin obligarlo a crear una cuenta. Los datos del INEC son nacionales y el servidor sigue necesitando conexión.

Apoyo: [adaptación al Ecuador](hito1_ficha_del_negocio.md#3-adaptación-al-ecuador).

### ¿Por qué una cosa es entidad y no atributo? ¿Por qué ese tipo de Go?

Horario es entidad porque cada profesional puede tener varias franjas con día, inicio y fin propios. Una frase no permite validar esos límites. Guardamos minutos como enteros para compararlos. En Turno usamos `time.Time` para la solicitud y `*time.Time` para el aviso, porque el aviso puede no existir todavía. El teléfono es texto para conservar prefijos y ceros.

Apoyo: [modelo y structs](hito1_ficha_del_negocio.md#4-modelo-de-datos), código en [modelos.go](../internal/turnos/modelos.go).

### ¿Qué pasa si se hace la transición prohibida y dónde se valida en el código?

Volver de finalizado a en_cola mezclaría dos visitas y alteraría el historial. `actualizar` lee el estado guardado y llama a `transicionPermitida`. Si la función rechaza el cambio, responde 422 con `transicion_prohibida` antes de guardar. La base también condiciona la actualización al estado leído para detectar un avance concurrente. Una nueva visita crea otro turno.

Apoyo: [reglas de estado](hito1_ficha_del_negocio.md#5-máquina-de-estados), [manejadores.go](../internal/turnos/manejadores.go) y [pruebas de transiciones](../internal/turnos/estados_test.go).

### Una pantalla necesita un dato: ¿qué endpoint se lo da y qué devuelve exactamente?

Cola de atención usa `GET /turnos?profesional_id=1&estado=en_cola`. Devuelve 200 con `ok: true` y `datos`, una lista de turnos ordenada por solicitud e ID. Cada turno incluye cliente, servicio, canal, estado y fechas. Si no hay resultados, `datos` es una lista vacía. Un estado inválido devuelve 422 con `ok: false` y el objeto `error`.

Apoyo: [mapa de endpoints](hito1_ficha_del_negocio.md#7-mapa-de-endpoints-por-rol) y [respuestas reales](hito1_addendum.md#f-capturas-de-respuestas).

## Puntos que deben quedar claros

- La barbería paga la suscripción de Barbershift. El cliente paga su corte directamente al local.
- No hay un precio, entrevistas, clientes comerciales ni ingresos propios comprobados.
- El prototipo tiene seis rutas funcionales y un boceto estático. No incluye autenticación ni autorización por rol.
- El profesional comunica el aviso manualmente. La API registra `avisado_en`, pero no envía WhatsApp, SMS ni push.
- El orden del listado funciona. Presencia, disponibilidad y elección del siguiente turno siguen a cargo del profesional.
- El PUT requiere `cliente`, `servicio` y `estado`; enviar solo `estado` no satisface el contrato actual. Las referencias, el canal y la fecha inicial permanecen iguales.
- Los nombres y demás datos de la demostración son ficticios.

**Declaración de IA:** ChatGPT/Codex ayudó a redactar este guion a partir de la ficha, la rúbrica y el servidor. El ensayo y la defensa corresponden a los integrantes.
