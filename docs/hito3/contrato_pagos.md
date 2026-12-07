# Barbershift · Contrato de pagos simulados para el Hito 3

Documento para coordinar la integración entre Erick y Ángel. El backend de este contrato está publicado en `origin/hito3-pagos-erick` (`a27ce5e`). Las rutas todavía no están habilitadas en la API pública.

## Reglas acordadas

- El profesional finaliza la atención. Cuando el turno está `finalizado`, el cliente dueño puede revisar el total y confirmar el **pago simulado**. El profesional no inicia el cobro.
- Si se aprueba, el turno pasa de `finalizado` a `pagado`. Si se rechaza, sigue `finalizado` y el cliente puede crear otro intento. Mientras haya un pago `pendiente`, la web no ofrece otro cobro y la API impide abrir un segundo intento.
- Precios en USD, calculados por el servidor con el código de servicio guardado en el turno: `corte` 400 centavos, `barba` 300, `corte_barba` 500. La web no manda el monto ni el porcentaje. Si un turno antiguo no tiene un servicio identificable de forma inequívoca, se devuelve `422` y se corrige el dato antes de cobrar.
- `BIENVENIDA10` da 10 % en el primer pago aprobado de una cuenta cuyo origen de campaña quedó registrado al llegar desde el enlace de la publicación. Un uso por cuenta. Con el cupón los totales son 360, 270 y 450 centavos, respectivamente.
- La vigencia abarca siete días calendario, incluido el día de publicación, en Ecuador continental. La fecha real de inicio se completa antes de publicar. Se considera vigente hasta antes de la medianoche posterior al séptimo día. Si una solicitud elegible entra a la cola durante la vigencia, conserva el descuento aunque se procese después. Un rechazo libera la reserva del cupón. Un intento nuevo vuelve a validar la elegibilidad y la vigencia.

## Rutas que consume la web

Todas requieren `Authorization: Bearer <JWT>`. Solo el cliente dueño del turno puede consultar o confirmar un pago. Sin sesión, `401`; cuenta sin permiso, `403`; turno inexistente, `404`. Las respuestas REST siguen el formato `{ "ok": true, "datos": ... }` o `{ "ok": false, "error": { "codigo": "...", "mensaje": "..." } }`.

| Ruta | Para qué sirve | Respuesta |
| --- | --- | --- |
| `GET /turnos/{id}/pago` | Carga el resumen antes de confirmar y consulta el último intento. | `200` con el total, el cupón aplicable y el intento actual o `null`. |
| `POST /turnos/{id}/pago` | Confirma el cobro simulado o abre otro intento tras un rechazo. | `202` al guardar la solicitud en la cola. Repetir el mismo intento devuelve `200` con su estado actual. |

### Consultar · `GET /turnos/42/pago`

Ejemplo de un turno finalizado con un cupón elegible y sin intentos previos:

```json
{
  "ok": true,
  "datos": {
    "turno_id": 42,
    "estado_turno": "finalizado",
    "puede_confirmar": true,
    "resumen": {
      "moneda": "USD",
      "monto_centavos": 500,
      "cupon_aplicable": "BIENVENIDA10",
      "descuento_centavos": 50,
      "total_centavos": 450
    },
    "intento": null
  }
}
```

`resumen` indica qué puede ofrecerse para una **nueva** confirmación. Mientras el turno no esté finalizado o ya esté pagado, puede ser `null`. Si el cupón no aplica, `cupon_aplicable` es `null`, descuento `0` y el total es el precio del servicio. Un intento existente incluye sus propios importes inmutables. La web usa esos importes al mostrar un pago ya aceptado, rechazado o aprobado.

### Confirmar · `POST /turnos/42/pago`

Cabecera obligatoria `Idempotency-Key: <UUID nuevo para esta confirmación>`. La web usa la misma clave si repite **la misma petición** por doble clic, un problema de red o una respuesta que no llegó. Solo genera otra clave para un intento voluntario después de un rechazo confirmado.

```json
{
  "metodo_prueba": "aprobacion",
  "cupon": "BIENVENIDA10"
}
```

`metodo_prueba` vale `aprobacion` o `rechazo`. El formulario identifica las tarjetas ficticias de la guía y manda solo ese código. No manda ni guarda números de tarjeta, vencimiento o CVV. `cupon` es opcional. La web confirma el resumen mostrado antes de enviar. Si el cupón elegido dejó de aplicar, la API devuelve `422 cupon_no_aplicable` para que el cliente revise el total sin descuento y confirme de nuevo.

Respuesta `202`, también cuando pagos esté apagado:

```json
{
  "ok": true,
  "datos": {
    "turno_id": 42,
    "estado_turno": "finalizado",
    "puede_confirmar": false,
    "resumen": null,
    "intento": {
      "intento_id": "918d17cb-15ab-43ee-a56d-53fd59e6120f",
      "estado": "pendiente",
      "moneda": "USD",
      "monto_centavos": 500,
      "cupon": "BIENVENIDA10",
      "descuento_centavos": 50,
      "total_centavos": 450,
      "motivo": null
    }
  }
}
```

La consulta posterior devuelve el mismo formato. En una **aprobación**, `estado_turno` pasa a `pagado`, `intento.estado` a `aprobado`, `puede_confirmar` queda en `false` y se conservan los importes. En un **rechazo**, `estado_turno` sigue en `finalizado`, `intento.estado` pasa a `rechazado`, `motivo` vale `pago_simulado_rechazado` y `puede_confirmar` vuelve a `true`. El `resumen` del próximo intento se recalcula y puede ofrecer un cupón distinto o ninguno si ya expiró.

Ejemplo `200` después de un rechazo. Aquí el cupón sigue vigente para otro intento:

```json
{
  "ok": true,
  "datos": {
    "turno_id": 42,
    "estado_turno": "finalizado",
    "puede_confirmar": true,
    "resumen": {"moneda":"USD","monto_centavos":500,"cupon_aplicable":"BIENVENIDA10","descuento_centavos":50,"total_centavos":450},
    "intento": {
      "intento_id": "918d17cb-15ab-43ee-a56d-53fd59e6120f",
      "estado": "rechazado",
      "moneda": "USD",
      "monto_centavos": 500,
      "cupon": "BIENVENIDA10",
      "descuento_centavos": 50,
      "total_centavos": 450,
      "motivo": "pago_simulado_rechazado"
    }
  }
}
```

| Error de confirmación | Código HTTP | Qué hace la web |
| --- | --- | --- |
| `solicitud_invalida` (incluye clave de idempotencia ausente o inválida) | `400` | Corrige la petición antes de enviarla. |
| `turno_no_finalizado` | `409` | Muestra que debe esperar a que termine la atención. |
| `pago_pendiente` | `409` | Consulta el estado. No inicia otro intento. |
| `turno_ya_pagado` | `409` | Consulta y muestra el pago aprobado. |
| `idempotencia_en_conflicto` | `409` | La misma clave llegó con datos distintos. Consulta el intento antes de continuar. |
| `cupon_no_aplicable` | `422` | Vuelve a mostrar el resumen para que el cliente decida si confirma sin cupón. |
| `servicio_sin_precio` | `422` | El turno necesita una corrección. No se calcula desde el texto visible. |

### Aviso WebSocket

Se envía al dueño del turno cuando la API principal confirma el resultado. La web recibe el aviso y vuelve a consultar `GET /turnos/{id}/pago`; esa consulta sigue siendo la fuente de verdad si el cliente se reconecta o pierde un aviso.

```json
{"tipo":"pago_actualizado","id":42,"intento_id":"918d17cb-15ab-43ee-a56d-53fd59e6120f","estado":"aprobado"}
```

Para un rechazo, `estado` vale `rechazado`. `id` siempre identifica el turno.

## Contrato de mensajes en PostgreSQL

La implementación usa una instancia de PostgreSQL con esquemas y roles separados. La API conserva los turnos e intentos visibles del cliente. El procesador iniciado con `-procesar-pagos` conserva su registro en el esquema `pagos`. El esquema `mensajeria` contiene los mensajes y su estado de entrega. Ambos procesos se comunican mediante la cola.

### API → pagos · `mensajeria.solicitudes_pago`

```json
{
  "tipo": "pago.solicitado.v1",
  "mensaje_id": "918d17cb-15ab-43ee-a56d-53fd59e6120f",
  "intento_id": "918d17cb-15ab-43ee-a56d-53fd59e6120f",
  "turno_id": 42,
  "moneda": "USD",
  "monto_centavos": 500,
  "cupon": "BIENVENIDA10",
  "descuento_centavos": 50,
  "total_centavos": 450,
  "metodo_prueba": "aprobacion"
}
```

La API revisa el dueño, el estado del turno y la elegibilidad. Guarda el intento y el mensaje en una misma transacción. Si aplica el cupón, reserva el uso de la cuenta dentro de esa transacción. Los importes reflejan el precio y el descuento admitidos al confirmar. Pagos comprueba que los importes son consistentes y aplica el descuento autorizado en la simulación. No consulta usuarios ni turnos de la API principal.

### Pagos → API · `mensajeria.resultados_pago`

```json
{
  "tipo": "pago.resuelto.v1",
  "mensaje_id": "593d4303-4e70-48df-844f-f4642bc7d171",
  "intento_id": "918d17cb-15ab-43ee-a56d-53fd59e6120f",
  "turno_id": 42,
  "estado": "aprobado",
  "moneda": "USD",
  "total_centavos": 450,
  "motivo": null
}
```

Si es rechazado, `estado` vale `rechazado` y `motivo` vale `pago_simulado_rechazado`. El total representa lo que se intentó cobrar, incluso si fue rechazado. La API valida el `intento_id`, el turno, la moneda y el total contra el intento guardado. Solo aplica el resultado al intento activo. Una entrega repetida de un resultado ya aplicado no cambia el turno ni vuelve a emitir el aviso.

### Entrega, recuperación y cobro único

1. El servicio de pagos consulta las solicitudes pendientes con bloqueo de filas para que dos procesos no tomen la misma a la vez. Como la simulación no llama a un banco, puede guardar el resultado, publicar el mensaje y marcar procesada la solicitud en una transacción corta. Si esa transacción falla, la solicitud queda disponible.
2. El registro privado del procesador impide repetir un cobro para el mismo `intento_id` con una restricción única. La API también impide tener dos intentos activos o dos aprobaciones para el mismo turno, incluso si llegan peticiones simultáneas.
3. La API consume el resultado y lo confirma con el cambio del intento. Si se aprueba, marca `pagado` y consume el cupón. Si se rechaza, conserva `finalizado` y libera el cupón. Emite el aviso después de confirmar la transacción.
4. Para la demo, usar un intervalo inicial de consulta de tres segundos. Con pagos apagado, `POST` debe devolver `202` y `GET` debe mostrar `pendiente`. Al encenderlo, medir que el resultado llegue en menos de un minuto sin reenviar. Probar además doble clic, entrega duplicada y rechazo seguido de confirmación nueva.

## División y punto de entrega

- **Erick** completó el backend y verificó la cola, el cupón, los reintentos y la idempotencia con PostgreSQL local.
- **Ángel y su IA** pueden conectar el formulario a estas rutas al recibir la rama. `docs/hito3/pagos_backend.md` contiene la guía de arranque local.
- Antes de unir ramas, comprueben en la web el aviso, los importes con cupón y los estados del intento. Quedan pendientes la integración visual y la publicación.
