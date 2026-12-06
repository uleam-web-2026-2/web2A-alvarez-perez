# Semana 10 · Peticiones

La columna «Antes» corresponde a la ejecución de Bruno sobre el Hito 2
en la rama `taller10`, antes de modificar la API; incluyó la preparación 0.

| Petición | Antes | Después |
| --- | --- | --- |
| 1 sin token | 401 | 401 |
| 2 login | 200 | 200 |
| 3 con token | 200 | 200 |
| 4 rol sin permiso | 403 | 403 |
| 5 cambio permitido | 200 | 200 |
| 6 transición prohibida | 422 | 422 |

El servicio ya usa la interfaz `turnos.Repositorio` y no importa GORM.
En la línea de base, el POST con `id` y `estado` distinto de solicitado
se rechazaba con 422; el servicio descartaba el id, pero validaba el estado.

Después de conectar sqlc, Bruno pasó las siete peticiones incluida la preparación.
El mismo POST con `id: 999` y `estado: finalizado` respondió 201: asignó
el id 11 y el estado `solicitado`. El id es propio de esta ejecución.
