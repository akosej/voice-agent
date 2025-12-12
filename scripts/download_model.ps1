# Script para descargar el modelo de Vosk en español

$modelUrl = "https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip"
$modelZip = "vosk-model-small-es-0.42.zip"
$modelDir = "vosk-model-small-es-0.42"
$targetDir = "model"

Write-Host "🔽 Descargando modelo de Vosk para español..." -ForegroundColor Cyan

# Descargar modelo
if (-not (Test-Path $modelZip)) {
    Invoke-WebRequest -Uri $modelUrl -OutFile $modelZip
    Write-Host "✅ Modelo descargado" -ForegroundColor Green
} else {
    Write-Host "⚠️  El archivo ya existe, omitiendo descarga" -ForegroundColor Yellow
}

# Extraer
Write-Host "📦 Extrayendo archivo..." -ForegroundColor Cyan
Expand-Archive -Path $modelZip -DestinationPath . -Force

# Renombrar
if (Test-Path $targetDir) {
    Remove-Item -Recurse -Force $targetDir
}
Rename-Item -Path $modelDir -NewName $targetDir

Write-Host "✅ Modelo instalado en ./model/" -ForegroundColor Green
Write-Host "🗑️  Limpiando archivos temporales..." -ForegroundColor Cyan
Remove-Item $modelZip

Write-Host ""
Write-Host "🎉 ¡Listo! Ahora puedes ejecutar: go run main.go" -ForegroundColor Green
