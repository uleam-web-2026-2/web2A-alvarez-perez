param([switch]$SinArrancar)
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)
if ($SinArrancar) {
    node scripts/verificar-hito2.mjs --sin-arrancar
} else {
    node scripts/verificar-hito2.mjs
}
if ($LASTEXITCODE -ne 0) { throw 'La verificación no terminó correctamente.' }
