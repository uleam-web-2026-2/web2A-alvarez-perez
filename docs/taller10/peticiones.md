# Semana 10 · Peticiones

La columna «Antes» corresponde a la ejecución de Bruno sobre el Hito 2
en la rama `taller10`, antes de modificar la API; incluyó la preparación 0.

| Petición | Antes | Después |
| --- | --- | --- |
| 1 sin token | 401 | Pendiente |
| 2 login | 200 | Pendiente |
| 3 con token | 200 | Pendiente |
| 4 rol sin permiso | 403 | Pendiente |
| 5 cambio permitido | 200 | Pendiente |
| 6 transición prohibida | 422 | Pendiente |

El servicio ya usa la interfaz `turnos.Repositorio` y no importa GORM.
En la línea de base, el POST con `id` y `estado` distinto de solicitado
se rechazaba con 422; el servicio descartaba el id, pero validaba el estado.
