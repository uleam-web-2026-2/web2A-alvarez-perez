# Semana 13 · Preparación

Cada turno nuevo guarda `usuario_id` tomado del JWT de quien lo crea; el nombre
de la visita y `cliente_id` siguen cumpliendo su función anterior. El cuerpo no
puede elegir el dueño. El cambio de estado emite el aviso después de confirmar
la transacción y solo si existe un dueño. Los turnos anteriores conservan
`usuario_id = NULL`: no se puede deducir su dueño con seguridad a partir del
nombre de la visita y no se les envían avisos hasta asociarlos mediante un
procedimiento futuro autorizado.

La migración agrega la columna y un segundo usuario de demostración, `eva`, del
rol cliente. Para una instalación local, completar `CLAVE_DEMO_EVA` en `.env`
antes de ejecutar `docker compose up -d --build`. La siembra no cambia claves de
usuarios ya existentes. Para las pruebas, usar claves ficticias y mantener
`.env` fuera de Git. Los permisos restringidos de la API se mantienen.

La línea de base y las pruebas de esta carpeta se ejecutaron en el equipo de
Ángel con Codex, sobre una base de pruebas aislada y datos ficticios.
