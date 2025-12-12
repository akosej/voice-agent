# 🎯 Guía de Implementación - Agente de Voz Local

## 🔀 Tres Versiones Disponibles

### 1️⃣ Versión Completa (main.go) - ⭐ MÁS POTENTE
**Reconocimiento en tiempo real con Vosk y PortAudio**

✅ Ventajas:
- Reconocimiento en tiempo real desde micrófono
- Baja latencia (~100-200ms)
- Totalmente integrado

❌ Desventajas:
- Requiere CGO y compiladores C (MinGW en Windows)
- Dependencias nativas (PortAudio, libvosk)
- Configuración compleja

**Uso:**
```bash
go run main.go
```

---

### 2️⃣ Versión HTTP (main_vosk_http.go) - ⭐ RECOMENDADA
**Usa vosk-server como servicio independiente**

✅ Ventajas:
- **Sin dependencias CGO** - Solo Go puro
- Fácil de compilar y distribuir
- Vosk-server maneja toda la complejidad
- Multiplataforma sin problemas

❌ Desventajas:
- Requiere vosk-server corriendo (Python)
- Latencia ligeramente mayor

**Instalación de vosk-server:**
```bash
# 1. Instalar vosk-server
pip install vosk websockets

# 2. Descargar modelo
curl -LO https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip
unzip vosk-model-small-es-0.42.zip

# 3. Iniciar servidor
python -m vosk.server --model-path vosk-model-small-es-0.42 --port 2700
```

**Uso:**
```bash
go run main_vosk_http.go
```

---

### 3️⃣ Versión Simple (main_simple.go) - ⭐ PARA PRUEBAS
**Entrada de texto simulando voz**

✅ Ventajas:
- Sin dependencias externas
- Perfecto para desarrollo y pruebas
- Compila en cualquier parte

❌ Desventajas:
- No tiene reconocimiento de voz real
- Solo entrada de texto

**Uso:**
```bash
go run main_simple.go
```

---

## 🎯 ¿Cuál Elegir?

### Para Producción → main_vosk_http.go
- Más fácil de mantener
- Sin problemas de compilación
- Despliegue simple

### Para Máximo Rendimiento → main.go
- Si puedes configurar CGO
- Necesitas latencia mínima
- Aplicación standalone

### Para Desarrollo → main_simple.go
- Prototipado rápido
- Testing de lógica de comandos
- Sin configuración

---

## 📦 Instalación Rápida (Versión HTTP)

### Windows:
```powershell
# 1. Instalar Python y pip
winget install Python.Python.3.11

# 2. Instalar vosk-server
pip install vosk websockets aiohttp

# 3. Descargar modelo
Invoke-WebRequest -Uri "https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip" -OutFile "model.zip"
Expand-Archive model.zip
Rename-Item .\vosk-model-small-es-0.42 model

# 4. Iniciar vosk-server (en una terminal)
python -m vosk.server --model-path model --port 2700

# 5. Ejecutar agente (en otra terminal)
go run main_vosk_http.go
```

### Linux/macOS:
```bash
# 1. Instalar dependencias
pip3 install vosk websockets aiohttp

# 2. Descargar y extraer modelo
wget https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip
unzip vosk-model-small-es-0.42.zip
mv vosk-model-small-es-0.42 model

# 3. Iniciar servidor
python3 -m vosk.server --model-path model --port 2700 &

# 4. Ejecutar agente
go run main_vosk_http.go
```

---

## 🔧 Captura de Audio para Versión HTTP

Para capturar audio del micrófono y enviarlo a vosk-server, usa:

### Windows - PowerShell:
```powershell
# Con FFmpeg
ffmpeg -f dshow -i audio="Microphone" -acodec pcm_s16le -ar 16000 -ac 1 audio.wav
```

### Linux:
```bash
# Con arecord
arecord -r 16000 -c 1 -f S16_LE -t wav -d 5 audio.wav

# Con FFmpeg
ffmpeg -f alsa -i default -ar 16000 -ac 1 -t 5 audio.wav
```

### macOS:
```bash
# Con FFmpeg
ffmpeg -f avfoundation -i ":0" -ar 16000 -ac 1 -t 5 audio.wav
```

---

## 🚀 Compilar Binarios

### Versión HTTP (recomendada):
```bash
# Windows
go build -o voice-agent.exe main_vosk_http.go

# Linux/macOS
go build -o voice-agent main_vosk_http.go
```

### Versión Simple:
```bash
go build -o voice-agent-simple.exe main_simple.go
```

---

## 📊 Comparación de Rendimiento

| Característica | main.go | main_vosk_http.go | main_simple.go |
|----------------|---------|-------------------|----------------|
| Compilación | Difícil (CGO) | Fácil | Muy fácil |
| Latencia | ~100ms | ~200ms | N/A |
| Memoria | ~200MB | ~50MB | ~10MB |
| Dependencias | Muchas | Python | Ninguna |
| Tiempo real | ✅ | ✅ (con script) | ❌ |
| Portabilidad | ⚠️ | ✅ | ✅ |

---

## 🎤 Integración de Captura de Audio

Para la versión HTTP, crea un script de captura continua:

**capture_audio.ps1** (Windows):
```powershell
while ($true) {
    # Capturar 3 segundos de audio
    ffmpeg -f dshow -i audio="Microphone" -acodec pcm_s16le -ar 16000 -ac 1 -t 3 -y temp.wav 2>$null
    
    # Enviar a Go agent
    .\voice-agent.exe temp.wav
    
    Start-Sleep -Milliseconds 100
}
```

---

## 🔐 Privacidad

✅ **Todas las versiones son 100% locales**
- No envían datos a internet
- No usan APIs cloud
- Audio procesado solo en tu máquina

---

## 📚 Recursos

- **Vosk**: https://alphacephei.com/vosk/
- **Modelos**: https://alphacephei.com/vosk/models
- **Vosk Python**: https://github.com/alphacep/vosk-api/tree/master/python
- **PortAudio**: http://www.portaudio.com/

---

**✨ Recomendación Final:**

Usa **main_vosk_http.go** para empezar rápidamente sin complicaciones de CGO.
Cuando necesites máximo rendimiento, migra a **main.go**.
