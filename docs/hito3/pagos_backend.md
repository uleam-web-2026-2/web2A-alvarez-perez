# Backend de pagos simulados

El backend se activa con `PAGOS_HABILITADOS=true`. La API y el procesador se ejecutan por separado. El procesador usa `-procesar-pagos` con `PAGOS_DATABASE_URL` del rol restringido `barbershift_pagos`. La API usa `DATABASE_URL` del rol `barbershift_api`.

## Levantar una copia local

1. Completa los valores de `.env.example` en tu `.env`. Usa una base de prueba y nombres de proyecto de Compose distintos de los que ya contienen datos. En un volumen nuevo, `PAGOS_DB_PASSWORD` permite que el script de inicialización cree el rol del procesador. En una base existente, un administrador debe aprovisionar el rol con acceso a esa base antes de correr la migración. No reinicies ni borres el volumen existente.
2. Configura `PAGOS_CAMPANA_ORIGEN` con el valor de `ref` que quedará guardado en la cuenta y `PAGOS_CAMPANA_INICIO` con la fecha local `AAAA-MM-DD`. Deja ambos vacíos para probar pagos sin cupón.
3. Ejecuta `docker compose --profile pagos up --build -d`. La migración crea las tablas y concede los permisos de ambos roles. Si usas binarios, ejecuta primero la migración con el rol migrador y luego inicia la API y el procesador con sus roles respectivos.
4. Para probar recuperación, ejecuta `docker compose --profile pagos stop pagos`. Confirma un turno finalizado y verifica el `202` y el intento `pendiente`. Ejecuta `docker compose --profile pagos start pagos` y vuelve a consultar el mismo intento.

## Interfaz para Ángel

- `GET /turnos/{id}/pago` devuelve el resumen y el último intento al cliente propietario. `POST /turnos/{id}/pago` recibe `{"metodo_prueba":"aprobacion","cupon":"BIENVENIDA10"}`. El cupón es opcional. Para simular rechazo envía `"metodo_prueba":"rechazo"`.
- Envía una cabecera `Idempotency-Key` con un UUID. Conserva la clave al reenviar la misma confirmación. Genera otra clave para un reintento voluntario tras rechazo.
- Usa los centavos del servidor y muestra `pendiente`, `aprobado` o `rechazado`. Al recibir `pago_actualizado` por WebSocket, vuelve a consultar el `GET`. Consulta también al volver a la pantalla para recuperar un aviso perdido. La web debe enviar solo el código de simulación y el cupón.
- La campaña dura siete días calendario desde su inicio en Ecuador continental. El descuento de 10 % se reserva en el primer intento elegible y se libera cuando se rechaza. Una vez aprobado el primer pago, no se ofrece el cupón en otro turno.

## Prueba de integración

`TestPagosPostgresCuponReintentoYCobroUnico` usa una **base PostgreSQL desechable** y reinicia sus tablas. Define `TEST_PAGOS_DATABASE_URL` con el rol de administración y `TEST_PAGOS_API_URL` y `TEST_PAGOS_WORKER_URL` con los roles restringidos creados para esa misma base. Ejecuta `go test ./internal/servidor -run '^TestPagosPostgres' -count=1 -v`. La prueba cubre elegibilidad, expiración, rechazo, reintento, solicitudes simultáneas y entrega duplicada. El caso de recuperación real se comprobó arrancando el procesador después de guardar la solicitud pendiente.

Quedan la pantalla de pagos, la demostración visual integrada y la publicación. La rama de pagos se mantiene separada de `main`.
## Pantalla web integrada

Para activar el botón de pago en la compilación de Vite define `VITE_PAGOS_HABILITADOS=true` junto con `VITE_API_URL`. La API también debe tener `PAGOS_HABILITADOS=true`. El cliente dueño abre **Consultar pago** en un turno finalizado o **Ver comprobante** tras la aprobación.

Para reproducir la prueba local, usa un turno ficticio finalizado de Corte y barba de un cliente con el origen de campaña configurado. Marca `BIENVENIDA10` y selecciona rechazo. Confirma con el procesador detenido y verifica que el pago quede pendiente. Arranca el procesador y espera el aviso de rechazo. Vuelve a aplicar el cupón, selecciona aprobación y pulsa **Reintentar pago**. El comprobante debe mostrar USD 4,50. El turno debe quedar pagado y la base debe contener un intento rechazado y uno aprobado.
