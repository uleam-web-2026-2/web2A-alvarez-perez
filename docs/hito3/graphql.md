# Reportes de Barbershift por GraphQL

La pantalla **Reportes** del rol profesional usa `POST /graphql` con el JWT de sesión. El cliente recibe 403 y una petición sin token recibe 401. Los reportes cuentan turnos según `hora_solicitud`. El primer reporte agrupa por el estado actual y el segundo por el día de solicitud en Ecuador continental. No se exponen datos de clientes ni se calculan cobros.

Las fechas `desde` y `hasta` son inclusivas, en formato `AAAA-MM-DD`, y el periodo admite hasta 366 días. Un periodo sin turnos devuelve listas vacías. Usa, por ejemplo, `{"desde":"2026-12-01","hasta":"2026-12-06"}` como variables de cada consulta:

```graphql
query TurnosPorEstado($desde: String!, $hasta: String!) {
  turnosPorEstado(desde: $desde, hasta: $hasta) { estado cantidad }
}
```

```graphql
query TurnosPorFecha($desde: String!, $hasta: String!) {
  turnosPorFecha(desde: $desde, hasta: $hasta) { fecha cantidad }
}
```

El motor impone profundidad 6, longitud de consulta de 4096 bytes y hasta ocho reportes por petición. Esta consulta de introspección supera el límite de profundidad y se rechaza antes de ejecutar resolutores:

```graphql
{ __type(name:"Query") { fields { type { ofType { ofType { ofType { name } } } } } } }
```

El esquema público está en `docs/esquema.graphql`. Si cambia, actualiza también el esquema embebido de `internal/reportes/`. Los resolutores solo llaman al servicio de turnos. Las agregaciones se hacen con consultas parametrizadas en PostgreSQL y usando el rol de la API.

Las pruebas `TestGraphQLRechazaSinSesionOtroRolYProfundidadExcesiva` y `TestGraphQLAgregaTurnosPorEstadoYFechaLocalEnPostgres` ejercitan el router. La segunda requiere `TEST_DATABASE_URL` y crea un esquema temporal.

Implementación y pruebas con asistencia de Codex.
