# 🚀 Inicio Rápido - Agente de Voz Local

## ⚡ Opción 1: Versión Simple (Sin Voz Real)
**Perfecto para probar la lógica de comandos**

```bash
# Compilar
go build -o voice-agent-simple.exe main_simple.go

# Ejecutar
.\voice-agent-simple.exe
```

Luego escribe comandos como:
- `navegador` → Abre el navegador
- `calculadora` → Abre la calculadora
- `salir` → Cierra el programa

---

## ⚡ Opción 2: Versión HTTP (CON Reconocimiento de Voz) ⭐ RECOMENDADA

### Paso 1: Instalar vosk-server
```powershell
# Instalar dependencias Python
pip install vosk websockets aiohttp
```

### Paso 2: Descargar modelo de Vosk
```powershell
# Descargar modelo español pequeño (~39MB)
Invoke-WebRequest -Uri "https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip" -OutFile "model.zip"
Expand-Archive model.zip -DestinationPath .
Rename-Item vosk-model-small-es-0.42 model
Remove-Item model.zip
```

### Paso 3: Iniciar vosk-server
**Terminal 1:**
```powershell
python -m vosk.server --model-path model --port 2700
```

Deberías ver:
```
INFO:root:Starting vosk server on port 2700
```

### Paso 4: Ejecutar el agente
**Terminal 2:**
```powershell
# Compilar
go build -o voice-agent-http.exe main_vosk_http.go

# Ejecutar
.\voice-agent-http.exe
```

### Paso 5: Capturar audio y reconocer
```powershell
# Capturar 5 segundos de audio (necesitas ffmpeg)
ffmpeg -f dshow -i audio="Microphone" -acodec pcm_s16le -ar 16000 -ac 1 -t 5 test.wav

# Procesar el audio
# En el agente, escribe: test.wav
```

---

## 📦 Instalación de FFmpeg (para captura de audio)

### Windows:
```powershell
# Con Chocolatey
choco install ffmpeg

# O con winget
winget install Gyan.FFmpeg

# O descargar de: https://ffmpeg.org/download.html
```

---

## 🎯 Prueba Rápida sin Micrófono

Usa archivos de audio de prueba:

### Generar audio de prueba:
```powershell
# Archivo de prueba (3 segundos de silencio + tono)
ffmpeg -f lavfi -i "sine=frequency=1000:duration=3" -ar 16000 -ac 1 test_beep.wav
```

---

## 🎤 Script de Captura Continua

**capture_loop.ps1:**
```powershell
# Captura audio continuamente y lo envía al agente

$micName = "Microphone"  # Ajusta según tu micrófono

Write-Host "🎤 Capturando audio del micrófono: $micName"
Write-Host "Presiona Ctrl+C para detener"
Write-Host ""

while ($true) {
    # Capturar 3 segundos
    $output = "audio_$(Get-Date -Format 'yyyyMMdd_HHmmss').wav"
    
    ffmpeg -f dshow -i audio="$micName" -acodec pcm_s16le `
           -ar 16000 -ac 1 -t 3 -y $output 2>$null
    
    if (Test-Path $output) {
        Write-Host "🎵 Audio capturado: $output"
        
        # Enviar al agente (descomentar cuando esté listo)
        # .\voice-agent-http.exe $output
        
        # Limpieza
        # Remove-Item $output
    }
    
    Start-Sleep -Milliseconds 500
}
```

---

## 🔊 Listar Dispositivos de Audio

Para saber el nombre exacto de tu micrófono:

```powershell
ffmpeg -list_devices true -f dshow -i dummy
```

Busca líneas como:
```
[dshow @ ...] "Microphone (Realtek HD Audio)"
```

---

## ✅ Verificación

### 1. Verificar Go:
```powershell
go version
# Debe mostrar: go version go1.21.x windows/amd64
```

### 2. Verificar Python:
```powershell
python --version
# Debe mostrar: Python 3.x
```

### 3. Verificar vosk:
```powershell
pip show vosk
# Debe mostrar: Name: vosk, Version: 0.3.x
```

### 4. Verificar FFmpeg:
```powershell
ffmpeg -version
# Debe mostrar: ffmpeg version x.x
```

---

## 🚨 Solución de Problemas

### "python no se reconoce como comando"
```powershell
# Instalar Python
winget install Python.Python.3.11

# Agregar al PATH (reiniciar terminal después)
```

### "vosk-server no inicia"
```powershell
# Reinstalar dependencias
pip uninstall vosk websockets aiohttp
pip install vosk websockets aiohttp
```

### "No audio input device found"
```powershell
# Verificar dispositivos
ffmpeg -list_devices true -f dshow -i dummy

# Dar permisos de micrófono:
# Windows Settings > Privacy > Microphone > Allow apps
```

### "Connection refused to localhost:2700"
```powershell
# Verificar que vosk-server está corriendo
netstat -an | Select-String "2700"

# Debe mostrar: TCP    0.0.0.0:2700    LISTENING
```

---

## 📝 Comandos Disponibles

Una vez que todo esté funcionando, puedes usar estos comandos de voz:

- 🌐 **"abrir navegador"** / **"navegador"**
- 🔢 **"abrir calculadora"** / **"calculadora"**
- 📝 **"bloc de notas"** / **"notepad"**
- 👋 **"salir"** / **"cerrar"**

---

## 🎓 Siguiente Paso: Agregar Tus Comandos

Edita [internal/commands/processor.go](internal/commands/processor.go) para agregar nuevos comandos.

Ejemplo:
```go
cp.RegisterCommand(Command{
    Keywords:    []string{"hora", "qué hora es"},
    Description: "Muestra la hora actual",
    Action: func() error {
        fmt.Println(time.Now().Format("15:04:05"))
        return nil
    },
})
```

---

**¿Preguntas?** Revisa [IMPLEMENTATION_GUIDE.md](IMPLEMENTATION_GUIDE.md) para más detalles.

**¡Feliz reconocimiento de voz! 🎤**
