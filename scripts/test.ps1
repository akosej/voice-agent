# Script de verificacion simple

Write-Host "=== Verificacion del Proyecto ===" -ForegroundColor Cyan
Write-Host ""

# Verificar Go
Write-Host "Verificando Go..." -ForegroundColor Yellow
if (Get-Command go -ErrorAction SilentlyContinue) {
    go version
    Write-Host "  OK: Go esta instalado" -ForegroundColor Green
} else {
    Write-Host "  ERROR: Go no esta instalado" -ForegroundColor Red
}
Write-Host ""

# Compilar version simple
Write-Host "Compilando version simple..." -ForegroundColor Yellow
$simpleResult = go build -o test-simple.exe main_simple.go 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: Compilacion exitosa" -ForegroundColor Green
    if (Test-Path "test-simple.exe") {
        Remove-Item "test-simple.exe"
    }
} else {
    Write-Host "  ERROR: Fallo la compilacion" -ForegroundColor Red
    Write-Host $simpleResult
}
Write-Host ""

# Compilar version HTTP
Write-Host "Compilando version HTTP..." -ForegroundColor Yellow
$httpResult = go build -o test-http.exe main_vosk_http.go 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "  OK: Compilacion exitosa" -ForegroundColor Green
    if (Test-Path "test-http.exe") {
        Remove-Item "test-http.exe"
    }
} else {
    Write-Host "  ERROR: Fallo la compilacion" -ForegroundColor Red
    Write-Host $httpResult
}
Write-Host ""

# Verificar Python
Write-Host "Verificando Python (opcional)..." -ForegroundColor Yellow
if (Get-Command python -ErrorAction SilentlyContinue) {
    python --version
    Write-Host "  OK: Python esta instalado" -ForegroundColor Green
} else {
    Write-Host "  AVISO: Python no esta instalado (necesario para vosk-server)" -ForegroundColor Yellow
}
Write-Host ""

# Verificar modelo
Write-Host "Verificando modelo..." -ForegroundColor Yellow
if (Test-Path "model") {
    Write-Host "  OK: Carpeta model/ encontrada" -ForegroundColor Green
} else {
    Write-Host "  AVISO: Carpeta model/ no encontrada" -ForegroundColor Yellow
    Write-Host "  Ejecuta: .\scripts\download_model.ps1" -ForegroundColor Cyan
}
Write-Host ""

Write-Host "=== Verificacion Completada ===" -ForegroundColor Cyan
Write-Host ""
Write-Host "Para ejecutar:" -ForegroundColor Cyan
Write-Host "  go run main_simple.go       (version texto)" -ForegroundColor White
Write-Host "  go run main_vosk_http.go    (version con voz)" -ForegroundColor White
Write-Host ""
Write-Host "Lee QUICKSTART.md para mas informacion" -ForegroundColor Cyan
