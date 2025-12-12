# 🤖 Agente de Reconocimiento de Voz Local

Sistema de reconocimiento de comandos de voz **100% local** sin usar APIs externas. Utiliza **Vosk** para reconocimiento offline.

## 🚀 Características

- ✅ **100% Local** - No requiere conexión a internet
- ✅ **Reconocimiento en español** - Modelo optimizado para español
- ✅ **3 versiones disponibles** - Desde simple hasta avanzada
- ✅ **Comandos personalizables** - Fácil de extender
- ✅ **Multiplataforma** - Windows, Linux, macOS
- ✅ **Sin CGO** - Versión HTTP sin dependencias de C

## 📦 Inicio Rápido (5 minutos)

### Versión Simple (Sin Voz - Solo para Probar)
```bash
go run main_simple.go
```

### Versión HTTP (CON Reconocimiento de Voz) ⭐ RECOMENDADA
```bash
# 1. Instalar vosk-server
pip install vosk websockets

# 2. Descargar modelo (~39MB)
# Ver: https://alphacephei.com/vosk/models

# 3. Iniciar servidor (Terminal 1)
python -m vosk.server --model-path model --port 2700

# 4. Ejecutar agente (Terminal 2)
go run main_vosk_http.go
```

👉 **[Ver Guía Completa de Inicio Rápido](QUICKSTART.md)**

## 📋 Requisitos Previos

### Windows

1. **PortAudio** (para captura de audio):
   ```powershell
   # Con Chocolatey
   choco install portaudio
   
   # O descargar manualmente de: http://www.portaudio.com/download.html
   ```

2. **GCC** (para compilar bindings de C):
   ```powershell
   # Con Chocolatey
   choco install mingw
   
   # O instalar MSYS2/MinGW-w64
   ```

### Linux

```bash
# Debian/Ubuntu
sudo apt-get install portaudio19-dev libvosk-dev

# Fedora
sudo dnf install portaudio-devel

# Arch
sudo pacman -S portaudio
```

### macOS

```bash
brew install portaudio
```

## 📥 Instalación

### 1. Clonar/Descargar el proyecto

```bash
cd d:\DevOps\tools\agent\cmd\agentCommad
```

### 2. Descargar el modelo de Vosk

Descargar un modelo en español desde: https://alphacephei.com/vosk/models

**Recomendado para español:**
- **vosk-model-small-es-0.42** (~39MB) - Ligero y rápido
- **vosk-model-es-0.42** (~1.4GB) - Más preciso

```bash
# Opción 1: Modelo pequeño (recomendado)
curl -LO https://alphacephei.com/vosk/models/vosk-model-small-es-0.42.zip
unzip vosk-model-small-es-0.42.zip
mv vosk-model-small-es-0.42 model

# Opción 2: Modelo completo (mejor precisión)
curl -LO https://alphacephei.com/vosk/models/vosk-model-es-0.42.zip
unzip vosk-model-es-0.42.zip
mv vosk-model-es-0.42 model
```

**Estructura final:**
```
agentCommad/
├── model/
│   ├── am/
│   ├── conf/
│   ├── graph/
│   └── ...
├── main.go
└── internal/
```

### 3. Descargar dependencias

```bash
go mod download
go mod tidy
```

## ▶️ Ejecutar

```bash
go run main.go
```

O compilar y ejecutar:

```bash
go build -o voice-agent.exe
./voice-agent.exe
```

## 🎤 Comandos de Voz Disponibles

| Comando | Acción |
|---------|--------|
| "abrir navegador" | Abre el navegador web |
| "abrir calculadora" | Abre la calculadora |
| "bloc de notas" | Abre el bloc de notas |
| "qué hora es" | Muestra la hora actual |
| "salir" / "cerrar" | Cierra el agente |

## 🔧 Agregar Comandos Personalizados

Editar `internal/commands/processor.go`:

```go
cp.RegisterCommand(Command{
    Keywords:    []string{"reproducir música", "música"},
    Description: "Reproduce música",
    Action: func() error {
        // Tu código aquí
        cmd := exec.Command("spotify.exe")
        return cmd.Start()
    },
})
```

## 🛠️ Arquitectura

```
┌─────────────────┐
│   Micrófono     │
└────────┬────────┘
         │ Audio PCM 16kHz
         ▼
┌─────────────────┐
│ AudioCapture    │ (PortAudio)
│  capture.go     │
└────────┬────────┘
         │ []int16
         ▼
┌─────────────────┐
│ VoskRecognizer  │ (Vosk Offline)
│  recognizer.go  │
└────────┬────────┘
         │ string (texto)
         ▼
┌─────────────────┐
│ CommandProc     │
│  processor.go   │
└────────┬────────┘
         │
         ▼
    Ejecutar Acción
```

## 🐛 Resolución de Problemas

### Error: "no se encontró el modelo"
- Asegúrate de que la carpeta `model/` existe en la raíz del proyecto
- Verifica que dentro de `model/` estén las subcarpetas `am/`, `conf/`, `graph/`

### Error: "PortAudio not found"
```bash
# Windows: Agregar portaudio al PATH o copiar DLL
# Linux: sudo apt-get install portaudio19-dev
```

### Error de compilación con CGO
```bash
# Windows: Instalar MinGW-w64
# Verificar: gcc --version
set CGO_ENABLED=1
```

### Audio no se captura
- Verifica que el micrófono esté conectado
- Comprueba los permisos de micrófono en Windows
- Prueba con: `PortAudio.GetDevices()` para listar dispositivos

## 📊 Rendimiento

- **Latencia**: ~100-200ms
- **Memoria**: ~150-300MB (depende del modelo)
- **CPU**: ~5-15% (en procesamiento activo)
- **Tamaño del modelo**: 39MB (pequeño) / 1.4GB (completo)

## 🔐 Privacidad

- ✅ Todo el procesamiento es **local**
- ✅ **No se envían datos** a servidores externos
- ✅ **No requiere internet** después de descargar el modelo
- ✅ El audio **no se graba** ni almacena

## 📚 Recursos

- **Vosk API**: https://alphacephei.com/vosk/
- **Modelos Vosk**: https://alphacephei.com/vosk/models
- **PortAudio**: http://www.portaudio.com/
- **Vosk Go Bindings**: https://github.com/alphacep/vosk-api/tree/master/go

## 📝 Licencia

Este proyecto es de código abierto. Úsalo libremente.

## 🤝 Contribuir

¿Mejoras? ¡Pull requests bienvenidos!

---

**Desarrollado con ❤️ para reconocimiento de voz offline**
