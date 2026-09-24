# Decisiones

Una sección por decisión, con este formato exacto. Lo que se evalúa no es la
opción elegida, sino el argumento: por qué esa y qué pasaría con la otra.

## D1 · ¿Quién pone el estado al crear?

**Opciones:** que lo mande quien crea, o que lo ponga siempre el servidor.

**Qué elegimos:** …

**Por qué, en nuestro negocio:** …

**Qué pasaría con la otra opción:** …

## Semana 4 · D1 · Configuración al arrancar

**Decisión:** `DATABASE_URL` es obligatoria porque contiene la contraseña.
`PUERTO` usa `8083` por defecto y `TIEMPO_ESPERA_SEGUNDOS` usa `5`.

**Por qué:** La conexión a la base no debe inventarse ni apuntar a una base
equivocada. El puerto y el tiempo de espera no son secretos y tienen valores
razonables para que el servidor arranque en la máquina de otra persona.

**Qué descartamos:** No usamos valores por defecto para `DATABASE_URL`, porque
eso ocultaría un error de configuración y podría intentar conectarse con datos
incorrectos.
