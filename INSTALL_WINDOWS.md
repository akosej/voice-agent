# Instrucciones de Instalación Manual - Windows

## ⚠️ IMPORTANTE: Requisitos Previos

Este proyecto usa **CGO** (bindings de C en Go), por lo que necesitas configurar tu entorno primero.

## 📋 Pasos de Instalación

### 1. Instalar MinGW-w64 (Compilador GCC)

**Opción A - Con Chocolatey (recomendado):**
```powershell
choco install mingw
```

**Opción B - Instalador manual:**
1. Descargar desde: https://www.mingw-w64.org/downloads/#mingw-builds
2. Instalar en `C:\mingw-w64`
3. Agregar al PATH: `C:\mingw-w64\bin`

Verificar:
```powershell
gcc --version
```

### 2. Instalar PortAudio

**Opción A - Precompilado:**
1. Descargar desde: http://files.portaudio.com/download.html
2. Extraer en `C:\portaudio`
3. Agregar al PATH las DLLs

**Opción B - Compilar desde fuente:**
```powershell
git clone https://github.com/PortAudio/portaudio.git
cd portaudio
mkdir build
cd build
cmake .. -G "MinGW Makefiles"
mingw32-make
```

### 3. Variables de Entorno

```powershell
# Habilitar CGO
$env:CGO_ENABLED = "1"

# Si PortAudio está en ubicación personalizada
$env:CGO_CFLAGS = "-IC:/portaudio/include"
$env:CGO_LDFLAGS = "-LC:/portaudio/lib -lportaudio"
```

### 4. Instalar libvosk

Descargar DLLs de Vosk desde:
https://github.com/alphacep/vosk-api/releases

Extraer y copiar `libvosk.dll` a la carpeta del proyecto o a `C:\Windows\System32`

### 5. Instalar dependencias de Go

```powershell
cd d:\DevOps\tools\agent\cmd\agentCommad
go mod download
go mod tidy
```

### 6. Descargar modelo de Vosk

```powershell
.\scripts\download_model.ps1
```

### 7. Compilar y ejecutar

```powershell
# Compilar
go build -o voice-agent.exe main.go

# Ejecutar
.\voice-agent.exe
```

## 🔧 Solución de Problemas

### Error: "gcc: command not found"
- Instalar MinGW-w64 y agregarlo al PATH

### Error: "PortAudio not found"
- Verificar que las DLLs estén en el PATH
- Configurar CGO_CFLAGS y CGO_LDFLAGS

### Error: "libvosk.dll not found"
- Descargar desde GitHub releases de Vosk
- Copiar la DLL a la carpeta del ejecutable

### Error: "build constraints exclude all Go files"
- Ejecutar: `set CGO_ENABLED=1`
- Reiniciar el terminal

## 📌 Alternativa Simplificada

Si tienes problemas con la compilación, puedes usar una solución más simple con **go-vosk** o **google/speech** con modelos offline.

O usar **whisper.cpp** con bindings de Go:
```bash
go get github.com/ggerganov/whisper.cpp/bindings/go
```

## 🐳 Opción Docker (Recomendado para desarrollo)

Ver `docker/Dockerfile` para una imagen con todas las dependencias preinstaladas.
