# Windows — Semana 12

Docker Desktop estaba detenido; se inició antes de las pruebas. Se utilizaron procesos ocultos y puertos 15432 (base de línea de base) y 18083 (API de prueba), sin modificar contenedores previos. Las pruebas HTTP usan curl.exe, no el alias curl de PowerShell 5.

Las salidas se guardaron en UTF-8 desde Python, evitando la redirección UTF-16 de PowerShell 5. Los archivos .sh están fijados a LF en .gitattributes para que Docker pueda ejecutarlos en Linux al clonar desde Windows. Las pruebas Go se ejecutaron con TEST_DATABASE_URL para no omitir PostgreSQL. Los reportes Bruno omiten cabeceras y cuerpos para no escribir JWT. Los archivos vacíos go_build_*.txt y compose_validacion.txt reflejan éxito sin salida, no una prueba omitida.
