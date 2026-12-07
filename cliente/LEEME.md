# Ejecutar el cliente Barbershift

La web publicada está en <https://barbershift-web.onrender.com>. Esta guía sirve para trabajar con el cliente de esta rama en un equipo local.

## Requisitos

Node.js y npm. La versión probada es Node.js 24.18.0. Para usar una API local también hacen falta Docker Desktop y Docker Compose.

## Instalación y arranque

Desde la raíz del repositorio en PowerShell:

```powershell
npm --prefix cliente ci
$env:VITE_API_URL = 'http://localhost:8083'
npm --prefix cliente run dev -- --host localhost --port 5173
```

Abre <http://localhost:5173>. Ajusta `VITE_API_URL` al puerto de tu API antes de iniciar Vite. Por ejemplo, si usas el entorno aislado de esta revisión, la dirección es `http://localhost:18083`. La API debe permitir el origen `http://localhost:5173`. No se asume que la API publicada permita este origen local.

Para arrancar la API local, configura tus propias variables a partir de `.env.example` y sigue la guía de la raíz. El proveedor de IA necesita sus propias variables y clave en el entorno de la API; nunca añadas claves ni `.env` a Git. El cliente no necesita una clave de IA.

La rama publicada puede incluir funciones que aún no estén en esta rama. Revisa el commit del despliegue antes de comparar pantallas o reportar un problema.
