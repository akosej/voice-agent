# 📁 Estructura del Proyecto

```
agentCommad/
│
├── 📄 main.go                      # Versión completa (CGO + PortAudio + Vosk)
├── 📄 main_simple.go              # Versión simplificada (texto, sin voz)
├── 📄 main_vosk_http.go          # Versión HTTP (recomendada) ⭐
│
├── 📄 go.mod                      # Dependencias Go
├── 📄 go.sum
├── 📄 .gitignore
│
├── 📚 Documentación
│   ├── README.md                  # Documentación principal
│   ├── QUICKSTART.md             # Guía de inicio rápido
│   ├── IMPLEMENTATION_GUIDE.md   # Comparación de versiones
│   ├── INSTALL_WINDOWS.md        # Instalación detallada Windows
│   └── PROJECT_STRUCTURE.md      # Este archivo
│
├── 📦 internal/                   # Paquetes internos
│   │
│   ├── audio/                     # Módulo de captura de audio
│   │   └── capture.go            # Implementación con PortAudio
│   │
│   ├── speech/                    # Módulo de reconocimiento
│   │   └── recognizer.go         # Integración con Vosk
│   │
│   └── commands/                  # Módulo de procesamiento de comandos
│       └── processor.go           # Lógica de comandos y acciones
│
├── 🔧 scripts/                    # Scripts de utilidad
│   ├── setup.ps1                 # Instalación automatizada
│   └── download_model.ps1        # Descarga modelo de Vosk
│
├── 💡 examples/                   # Ejemplos de uso
│   └── custom_commands.go        # Cómo agregar comandos personalizados
│
├── 📂 model/                      # Modelo de Vosk (descargado)
│   ├── am/                       # Modelo acústico
│   ├── conf/                     # Configuración
│   ├── graph/                    # Grafo de lenguaje
│   └── ...
│
└── 🔨 Compilados
    ├── voice-agent.exe           # Versión completa (si compila)
    ├── voice-agent-simple.exe    # Versión simple ✅
    └── voice-agent-http.exe      # Versión HTTP ✅
```

## 📝 Descripción de Archivos Clave

### Versiones Principales

| Archivo | Descripción | Complejidad | Recomienda |
|---------|-------------|-------------|------------|
| `main.go` | Versión completa con PortAudio | 🔴 Alta | Producción avanzada |
| `main_vosk_http.go` | Usa vosk-server HTTP | 🟢 Baja | **Recomendada** ⭐ |
| `main_simple.go` | Solo texto, sin voz | 🟢 Mínima | Testing/desarrollo |

### Módulos Internos

#### `internal/audio/`
- **capture.go**: Captura audio del micrófono usando PortAudio
- Formato: PCM 16kHz mono (requerido por Vosk)

#### `internal/speech/`
- **recognizer.go**: Wrapper de Vosk-API
- Convierte audio → texto
- Maneja resultados parciales y finales

#### `internal/commands/`
- **processor.go**: Procesa comandos reconocidos
- Mapeo de keywords → acciones
- Comandos predefinidos extensibles

## 🎯 Flujo de Datos

### Versión Completa (main.go)
```
Micrófono → PortAudio → []int16 → Vosk → Texto → CommandProcessor → Acción
```

### Versión HTTP (main_vosk_http.go)
```
Archivo WAV → HTTP POST → vosk-server → JSON → CommandProcessor → Acción
```

### Versión Simple (main_simple.go)
```
Teclado → Texto → CommandProcessor → Acción
```

## 🔧 Configuración

### Variables de Entorno (Versión Completa)
```powershell
$env:CGO_ENABLED = "1"                    # Habilitar CGO
$env:CGO_CFLAGS = "-IC:/portaudio/include"
$env:CGO_LDFLAGS = "-LC:/portaudio/lib"
```

### Constantes Principales

**Audio (capture.go):**
```go
SampleRate      = 16000  // 16kHz (Vosk requirement)
FramesPerBuffer = 1024   // Buffer size
Channels        = 1      // Mono
```

**Vosk Server (main_vosk_http.go):**
```go
VoskServerURL = "http://localhost:2700"
```

## 📊 Dependencias

### Go (go.mod)
```go
require (
    github.com/alphacep/vosk-api/go        // Vosk bindings
    github.com/gordonklaus/portaudio       // Audio capture
)
```

### Python (para vosk-server)
```
vosk>=0.3.45
websockets
aiohttp
```

### Sistema (Windows)
- MinGW-w64 (gcc)
- PortAudio DLL
- Python 3.8+

## 🎨 Extensibilidad

### Agregar Nuevos Comandos
Ver: [examples/custom_commands.go](examples/custom_commands.go)

```go
processor.RegisterCommand(commands.Command{
    Keywords: []string{"mi comando"},
    Action: func() error {
        // Tu código aquí
        return nil
    },
})
```

### Agregar Nuevo Modelo de Idioma
1. Descargar modelo de https://alphacephei.com/vosk/models
2. Extraer en `model/`
3. Reiniciar vosk-server con nuevo path

## 🔐 Seguridad y Privacidad

- ✅ Todo procesado localmente
- ✅ No hay llamadas a internet (excepto descarga de modelo)
- ✅ Audio no se guarda ni transmite
- ✅ Sin telemetría

## 📈 Rendimiento

### main.go (Completa)
- Latencia: ~100-200ms
- Memoria: ~200-300MB
- CPU: 5-15%

### main_vosk_http.go
- Latencia: ~200-300ms (+ red local)
- Memoria: ~50MB (Go) + ~150MB (vosk-server)
- CPU: 3-8% (Go) + 10-20% (vosk-server)

### main_simple.go
- Latencia: N/A
- Memoria: ~10MB
- CPU: <1%

## 🚀 Despliegue

### Desarrollo
```bash
go run main_vosk_http.go
```

### Producción
```bash
go build -ldflags="-s -w" -o voice-agent.exe main_vosk_http.go
```

### Docker (futuro)
```dockerfile
FROM golang:1.21 AS builder
# ... build steps
```

## 📚 Recursos Adicionales

- [Vosk API Docs](https://alphacephei.com/vosk/)
- [Modelos Vosk](https://alphacephei.com/vosk/models)
- [PortAudio Docs](http://www.portaudio.com/docs/)
- [Go CGO Guide](https://golang.org/cmd/cgo/)

---

**Última actualización:** Diciembre 2025
