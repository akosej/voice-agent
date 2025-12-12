# Script de instalación rápida

Write-Host "🤖 Instalación del Agente de Voz Local" -ForegroundColor Cyan
Write-Host "======================================" -ForegroundColor Cyan
Write-Host ""

# 1. Verificar Go
Write-Host "1️⃣  Verificando Go..." -ForegroundColor Yellow
if (Get-Command go -ErrorAction SilentlyContinue) {
    $goVersion = go version
    Write-Host "   ✅ $goVersion" -ForegroundColor Green
} else {
    Write-Host "   ❌ Go no está instalado" -ForegroundColor Red
    Write-Host "   Descarga Go desde: https://go.dev/dl/" -ForegroundColor Yellow
    exit 1
}

# 2. Verificar GCC (para CGO)
Write-Host "2️⃣  Verificando GCC (para compilar bindings C)..." -ForegroundColor Yellow
if (Get-Command gcc -ErrorAction SilentlyContinue) {
    $gccVersion = gcc --version | Select-Object -First 1
    Write-Host "   ✅ $gccVersion" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  GCC no encontrado" -ForegroundColor Yellow
    Write-Host "   Instala MinGW-w64 desde: https://www.mingw-w64.org/" -ForegroundColor Yellow
    Write-Host "   O ejecuta: choco install mingw" -ForegroundColor Cyan
}

# 3. Descargar dependencias
Write-Host "3️⃣  Descargando dependencias de Go..." -ForegroundColor Yellow
go mod download
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ Dependencias descargadas" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  Puede requerir configuración adicional" -ForegroundColor Yellow
}

# 4. Verificar/Descargar modelo Vosk
Write-Host "4️⃣  Verificando modelo de Vosk..." -ForegroundColor Yellow
if (Test-Path "model") {
    Write-Host "   ✅ Modelo ya existe" -ForegroundColor Green
} else {
    Write-Host "   📥 Descargando modelo (~39MB)..." -ForegroundColor Cyan
    & .\scripts\download_model.ps1
}

Write-Host ""
Write-Host "🎉 ¡Instalación completada!" -ForegroundColor Green
Write-Host ""
Write-Host "▶️  Para ejecutar el agente:" -ForegroundColor Cyan
Write-Host "   go run main.go" -ForegroundColor White
Write-Host ""
Write-Host "📋 Comandos de voz disponibles:" -ForegroundColor Cyan
Write-Host "   • 'abrir navegador'" -ForegroundColor White
Write-Host "   • 'abrir calculadora'" -ForegroundColor White
Write-Host "   • 'bloc de notas'" -ForegroundColor White
Write-Host "   • 'salir' / 'cerrar'" -ForegroundColor White
Write-Host ""
