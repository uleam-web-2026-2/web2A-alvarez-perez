# Decisiones

Una sección por decisión, con este formato exacto. Lo que se evalúa no es la
opción elegida, sino el argumento: por qué esa y qué pasaría con la otra.

## D1 · ¿Quién pone el estado al crear?

**Opciones:** que lo mande quien crea, o que lo ponga siempre el servidor.

**Qué elegimos:** el servidor fija `solicitado` y la hora de solicitud. Si el cliente envía otro estado inicial, responde 422.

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

**Por qué, en nuestro negocio:** limita el alcance inicial y evita mezclar colas de locales distintos sin un modelo de separación. La demo no implementa permisos de usuario y solo usa datos ficticios.

**Qué pasaría con la otra opción:** sería necesario añadir la entidad Barbería y comprobar su alcance en todas las consultas, además de autenticación y autorización. La solución elegida aumenta el trabajo de despliegue si crece el número de locales.
