# Script de verificacion del proyecto

Write-Host "Verificacion del Agente de Voz Local" -ForegroundColor Cyan
Write-Host "=======================================" -ForegroundColor Cyan
Write-Host ""

$allGood = $true

# 1. Verificar Go
Write-Host "1️⃣  Verificando Go..." -ForegroundColor Yellow
if (Get-Command go -ErrorAction SilentlyContinue) {
    $goVersion = go version
    Write-Host "   ✅ $goVersion" -ForegroundColor Green
} else {
    Write-Host "   ❌ Go no está instalado" -ForegroundColor Red
    $allGood = $false
}

# 2. Verificar estructura del proyecto
Write-Host "2️⃣  Verificando estructura del proyecto..." -ForegroundColor Yellow
$requiredFiles = @(
    "main.go",
    "main_simple.go",
    "main_vosk_http.go",
    "go.mod",
    "README.md",
    "QUICKSTART.md",
    "internal/audio/capture.go",
    "internal/speech/recognizer.go",
    "internal/commands/processor.go"
)

foreach ($file in $requiredFiles) {
    if (Test-Path $file) {
        Write-Host "   ✅ $file" -ForegroundColor Green
    } else {
        Write-Host "   ❌ $file faltante" -ForegroundColor Red
        $allGood = $false
    }
}

# 3. Compilar versión simple
Write-Host "3️⃣  Compilando versión simple..." -ForegroundColor Yellow
go build -o voice-agent-simple-test.exe main_simple.go 2>$null
if (Test-Path "voice-agent-simple-test.exe") {
    Write-Host "   ✅ Compilación exitosa" -ForegroundColor Green
    Remove-Item "voice-agent-simple-test.exe"
} else {
    Write-Host "   ❌ Error en compilación" -ForegroundColor Red
    $allGood = $false
}

# 4. Compilar versión HTTP
Write-Host "4️⃣  Compilando versión HTTP..." -ForegroundColor Yellow
go build -o voice-agent-http-test.exe main_vosk_http.go 2>$null
if (Test-Path "voice-agent-http-test.exe") {
    Write-Host "   ✅ Compilación exitosa" -ForegroundColor Green
    Remove-Item "voice-agent-http-test.exe"
} else {
    Write-Host "   ❌ Error en compilación" -ForegroundColor Red
    $allGood = $false
}

# 5. Verificar Python (opcional)
Write-Host "5️⃣  Verificando Python (para vosk-server)..." -ForegroundColor Yellow
if (Get-Command python -ErrorAction SilentlyContinue) {
    $pythonVersion = python --version
    Write-Host "   ✅ $pythonVersion" -ForegroundColor Green
    
    # Verificar vosk
    $voskInstalled = python -c "import vosk; print(vosk.__version__)" 2>$null
    if ($voskInstalled) {
        Write-Host "   ✅ vosk instalado: v$voskInstalled" -ForegroundColor Green
    } else {
        Write-Host "   ⚠️  vosk no instalado (pip install vosk)" -ForegroundColor Yellow
    }
} else {
    Write-Host "   ⚠️  Python no instalado (opcional para vosk-server)" -ForegroundColor Yellow
}

# 6. Verificar modelo
Write-Host "6️⃣  Verificando modelo de Vosk..." -ForegroundColor Yellow
if (Test-Path "model") {
    $modelSize = (Get-ChildItem -Path "model" -Recurse | Measure-Object -Property Length -Sum).Sum / 1MB
    Write-Host "   ✅ Modelo encontrado (~$([math]::Round($modelSize, 2)) MB)" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  Modelo no encontrado (ejecuta: .\scripts\download_model.ps1)" -ForegroundColor Yellow
}

# Resumen
Write-Host ""
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor Cyan
if ($allGood) {
    Write-Host "✅ Todas las verificaciones pasaron!" -ForegroundColor Green
    Write-Host ""
    Write-Host "🚀 Puedes ejecutar:" -ForegroundColor Cyan
    Write-Host "   • go run main_simple.go" -ForegroundColor White
    Write-Host "   • go run main_vosk_http.go" -ForegroundColor White
    Write-Host ""
    Write-Host "📖 Lee QUICKSTART.md para empezar" -ForegroundColor Cyan
} else {
    Write-Host "⚠️  Hay algunos problemas que necesitan atención" -ForegroundColor Yellow
    Write-Host "   Revisa los mensajes anteriores" -ForegroundColor Yellow
}
Write-Host "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━" -ForegroundColor Cyan
Write-Host ""

# Test rápido de go.mod
Write-Host "🔧 Verificando dependencias..." -ForegroundColor Yellow
go mod verify 2>$null
if ($LASTEXITCODE -eq 0) {
    Write-Host "   ✅ go.mod válido" -ForegroundColor Green
} else {
    Write-Host "   ⚠️  Ejecuta: go mod tidy" -ForegroundColor Yellow
}

Write-Host ""
Write-Host "✨ Verificación completada" -ForegroundColor Green
