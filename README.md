# Punto de partida · Hilo Servidor

Este repositorio es el **punto de partida mínimo** del hilo Servidor: el
servidor Chi con los dos middleware del curso y la envoltura de respuestas.
No trae ninguna ruta de negocio: esas las escriben ustedes.

Úsenlo solo si **no tienen el repositorio de la semana 2**. Si lo tienen,
sigan trabajando sobre el suyo: no hace falta empezar de nuevo.

## Qué trae

```
main.go                      el servidor: middleware, 404, 405 y una ruta de prueba
go.mod                       el módulo y Chi
internal/respuesta/          la envoltura del curso: Exito y Error
internal/middleware/         Registro (con el código real) y Recuperacion
docs/contrato_respuestas.md  la forma de todas las respuestas
docs/decisiones.md           el formato para escribir sus decisiones
```

## Cómo arrancarlo

```bash
go mod tidy
go run .
```

Debe imprimir `Servidor en http://localhost:8080`.

## Compruébenlo antes de seguir

Con Bruno o con curl, pidan estas cuatro y comparen con lo que responde:

| Petición | Código | Cuerpo |
| --- | --- | --- |
| `GET /salud` | 200 | `{"datos":{"estado":"vivo"},"ok":true}` |
| `GET /explotar` | 500 | `{"error":{"codigo":"error_interno",…},"ok":false}` |
| `GET /nada` | 404 | `{"error":{"codigo":"ruta_no_encontrada",…},"ok":false}` |
| `POST /salud` | 405 | `{"error":{"codigo":"metodo_no_permitido",…},"ok":false}` |

Y miren la terminal: cada una debe haber dejado su línea en el log, **incluido
el 500 de `/explotar`**. Si el 500 no aparece en el log, el orden de los
middleware está invertido.

## Lo primero que tienen que cambiar: el nombre del módulo

El proyecto se llama `inicio-hilo-servidor`. Ese nombre aparece en cuatro
lugares: la primera línea de `go.mod` y tres `import`.

**No los editen uno por uno.** Usen el reemplazo global del editor —en VS Code,
`Ctrl+Shift+H` (en Mac `Cmd+Shift+H`)— y reemplacen en toda la carpeta:

```
buscar:     inicio-hilo-servidor
reemplazar: github.com/uleam-web-2026-2/servA-perez-lopez
```

…con el nombre de su repositorio, claro. Son cuatro coincidencias y quedan
las cuatro corregidas de una sola vez.

Después, `go mod tidy` y `go run .` para comprobar que sigue arrancando.

Si prefieren la terminal, en macOS o Linux con Git Bash:

```bash
grep -rl inicio-hilo-servidor --include=*.go --include=go.mod . \
  | xargs sed -i 's|inicio-hilo-servidor|SU/NOMBRE/DE/MODULO|g'
```

## De aquí en adelante

En la semana 3 van a agregar `internal/<su negocio>` con `modelos.go`,
`manejadores.go` y `semilla.go`, y van a conectar PostgreSQL con GORM. El
enunciado del taller les dice exactamente dónde va cada cosa; en `main.go`
está marcado el lugar con un comentario.

## Una advertencia sobre `.Debug()`

Cuando conecten GORM, el `AutoMigrate` con `.Debug()` imprime **unas veinte
consultas a `information_schema`** cada vez que arranca el programa. Son de
GORM preguntando qué tablas y columnas ya existen: no las escribieron ustedes
y **no cuentan** para nada.

Importa porque en el taller tienen que mostrar que su listado con `Preload`
hace **dos** consultas. Para contarlas bien: arranquen el servidor, esperen a
que termine de imprimir todo eso, y recién entonces carguen la página. Las
consultas que aparezcan después son las suyas.
