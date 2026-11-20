# Auditoría SQL — Semana 12

Revisión del código de Barbershift al comenzar el punto 1 (base taller11 `275cd51`, dependencias actualizadas). Búsqueda real guardada en `auditoria.txt`, excluyendo las pruebas. Cada coincidencia tiene una fila; una coincidencia no equivale a una vulnerabilidad.

Comando: `git grep -n -E -f docs/taller12/patrones.txt -- "*.go" ":(exclude)*_test.go"`.

| Línea y expresión | ¿Arma SQL? | ¿Llega dato del cliente? | Revisión y acción |
|---|---|---|---|
| `internal/sesion/guardia.go:45` · `responder(w, http.StatusForbidden, "solo el rol "+rol+" puede hacer esto")` | No: mensaje o dirección | No usado como SQL | Concatenación ajena a la base; sin cambio. |
| `internal/sesion/usuarios.go:36` · `err := db.Where("nombre = ?", e.nombre).First(&existente).Error` | Sí | Sí en Login; constante interna en Sembrar | Where con ?; nombre siempre como valor separado, no como condición SQL. |
| `internal/sesion/usuarios.go:74` · `if err := m.DB.Where("nombre = ?", pedido.Usuario).Limit(1).Find(&u).Error; err != nil {` | Sí | Sí en Login; constante interna en Sembrar | Where con ?; nombre siempre como valor separado, no como condición SQL. |
| `internal/turnos/filas/consultas.sql.go:19` · `row := q.db.QueryRowContext(ctx, bloquearTurno, id)` | Ejecuta SQL fijo | Sí, ID y datos de turno tipados | sqlc usa $1…$5; consulta constante en db/consultas.sql. No editar el archivo generado. |
| `internal/turnos/filas/consultas.sql.go:41` · `row := q.db.QueryRowContext(ctx, buscarTurno, id)` | Ejecuta SQL fijo | Sí, ID y datos de turno tipados | sqlc usa $1…$5; consulta constante en db/consultas.sql. No editar el archivo generado. |
| `internal/turnos/filas/consultas.sql.go:71` · `result, err := q.db.ExecContext(ctx, guardarTurno,` | Ejecuta SQL fijo | Sí, ID y datos de turno tipados | sqlc usa $1…$5; consulta constante en db/consultas.sql. No editar el archivo generado. |
| `internal/turnos/filas/db.go:13` · `ExecContext(context.Context, string, ...interface{}) (sql.Result, error)` | No: firma de interfaz | No aquí | La firma acepta SQL y argumentos; las llamadas concretas están revisadas arriba. |
| `internal/turnos/filas/db.go:15` · `QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error)` | No: firma de interfaz | No aquí | La firma acepta SQL y argumentos; las llamadas concretas están revisadas arriba. |
| `internal/turnos/filas/db.go:16` · `QueryRowContext(context.Context, string, ...interface{}) *sql.Row` | No: firma de interfaz | No aquí | La firma acepta SQL y argumentos; las llamadas concretas están revisadas arriba. |
| `internal/turnos/manejadores.go:46` · `f := Filtro{Estado: r.URL.Query().Get("estado")}` | No: lee parámetros HTTP | Sí | URL.Query no ejecuta SQL; Servicio valida y el repositorio recibe valores separados. |
| `internal/turnos/manejadores.go:47` · `if valor := r.URL.Query().Get("profesional_id"); valor != "" {` | No: lee parámetros HTTP | Sí | URL.Query no ejecuta SQL; Servicio valida y el repositorio recibe valores separados. |
| `internal/turnos/repositorio.go:41` · `return db.Order("dia_semana, inicio_minuto, id")` | Sí | No en el texto SQL | Order usa columnas constantes. Find recibe el destino; los filtros previos están parametrizados. |
| `internal/turnos/repositorio.go:42` · `}).Order("id").Find(&lista).Error` | Sí | No en el texto SQL | Order usa columnas constantes. Find recibe el destino; los filtros previos están parametrizados. |
| `internal/turnos/repositorio.go:48` · `err := r.db.WithContext(ctx).First(&p, id).Error` | Sí | Sí, ID de ruta o cuerpo | ID uint; la ruta pasa por ParseUint antes del repositorio. |
| `internal/turnos/repositorio.go:54` · `err := r.db.WithContext(ctx).First(&c, id).Error` | Sí | Sí, ID de ruta o cuerpo | ID uint; la ruta pasa por ParseUint antes del repositorio. |
| `internal/turnos/repositorio.go:64` · `q := r.db.WithContext(ctx).Order("hora_solicitud ASC, id ASC")` | Sí | No en el texto SQL | Order usa columnas constantes. Find recibe el destino; los filtros previos están parametrizados. |
| `internal/turnos/repositorio.go:66` · `q = q.Where("profesional_id = ?", f.ProfesionalID)` | Sí | Sí, filtro de la URL | Marcador ?; el valor viaja como argumento. profesional_id se convierte a uint; estado tiene lista permitida. |
| `internal/turnos/repositorio.go:69` · `q = q.Where("estado = ?", f.Estado)` | Sí | Sí, filtro de la URL | Marcador ?; el valor viaja como argumento. profesional_id se convierte a uint; estado tiene lista permitida. |
| `internal/turnos/repositorio.go:71` · `err := q.Find(&lista).Error` | Sí | No en el texto SQL | Order usa columnas constantes. Find recibe el destino; los filtros previos están parametrizados. |
| `internal/turnos/repositorio.go:77` · `err := r.db.WithContext(ctx).First(&t, id).Error` | Sí | Sí, ID de ruta o cuerpo | ID uint; la ruta pasa por ParseUint antes del repositorio. |
| `internal/turnos/repositorio.go:85` · `if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error; err != nil {` | Sí | Sí, ID de ruta o cuerpo | ID uint; la ruta pasa por ParseUint antes del repositorio. |
| `internal/turnos/repositorio.go:99` · `if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&t, id).Error; err != nil {` | Sí | Sí, ID de ruta o cuerpo | ID uint; la ruta pasa por ParseUint antes del repositorio. |
| `internal/turnos/servicio.go:100` · `return Turno{}, regla("estado_invalido", "Estado no permitido: "+estado)` | No: mensaje o dirección | No usado como SQL | Concatenación ajena a la base; sin cambio. |
| `internal/turnos/servicio.go:104` · `return regla("transicion_prohibida", "De "+t.Estado+" no se puede pasar a "+estado)` | No: mensaje o dirección | No usado como SQL | Concatenación ajena a la base; sin cambio. |
| `main.go:76` · `Addr:         ":" + cfg.Puerto,` | No: mensaje o dirección | No usado como SQL | Concatenación ajena a la base; sin cambio. |
| `main.go:82` · `log.Println("Servidor ejecutándose en http://localhost:" + cfg.Puerto)` | No: mensaje o dirección | No usado como SQL | Concatenación ajena a la base; sin cambio. |

Resultado: 26 coincidencias; no se encontró texto del cliente concatenado al SQL. No se reescribieron consultas que ya usaban parámetros. Los nombres de columnas de Order son constantes y los ID son numéricos antes de llegar a First. Las tres consultas de `db/consultas.sql` también se revisaron: todas son constantes con parámetros posicionales.

Prueba real en `inyeccion.txt`: el filtro `solicitado` devolvió registros (200); el payload `' OR 1=1 --` recibió 422 y el ID `1 OR 1=1`, 400. Ninguno devolvió registros extra. La prueba PostgreSQL de `postgres_test.go` verifica además el repositorio directamente, sin la validación HTTP: el filtro normal devuelve datos y el payload devuelve cero filas.

Las ubicaciones corresponden a esta captura inicial. El reto cambia main.go y añade migraciones; su revisión complementaria se documenta al final de este archivo.

## Revisión complementaria del reto

La segunda búsqueda (`auditoria_despues.txt`, con --untracked para incluir el archivo nuevo) produjo 27 coincidencias. Conserva las 24 de internal/sesion y turnos; main.go mantiene dos concatenaciones de dirección/mensaje, ahora en las líneas 52 y 57. La nueva coincidencia es `internal/migracion/migracion.go:48`: `tx.Exec(permisosAPI)`. Ejecuta SQL estático de permisos incorporado con go:embed, solo bajo `-migrar -permisos-api`; no recibe texto HTTP, nombres dinámicos ni secretos. No introduce concatenación de entradas del cliente.

También se revisó `db/inicializar_api.sh`: psql usa `:'clave_api'` para citar la contraseña como literal y `:"base"` para citar el identificador de base. Son variables de instalación, no entradas HTTP. Los privilegios y nombres de tablas de permisos_api.sql son constantes. AutoMigrate/DropTable solo están en el comando de migración; DropTable requiere -migrar -reset explícito y no se utilizó en estas verificaciones.
